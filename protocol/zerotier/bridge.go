//go:build with_zerotier

package zerotier

import (
	"fmt"
	"net/netip"
	"strings"
	"syscall"
	"time"

	"github.com/metacubex/zerotier-go"
	"github.com/sagernet/sing-box/common/dialer"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-box/service/oomkiller"
	"github.com/sagernet/sing-tun"
	"github.com/sagernet/sing-tun/gtcpip/header"
	"github.com/sagernet/sing/common"
	"github.com/sagernet/sing/common/buf"
	E "github.com/sagernet/sing/common/exceptions"
)

const systemDeviceReadBufferSize = 65535 + tun.PacketOffset

func (t *Endpoint) effectiveMTU(config zerotier.NetworkConfigData) uint32 {
	mtu := config.MTU
	switch {
	case mtu == 0:
		mtu = zerotier.DefaultNetworkMTU
	case mtu < zerotier.MinNetworkMTU:
		mtu = zerotier.MinNetworkMTU
	case mtu > zerotier.MaxNetworkMTU:
		mtu = zerotier.MaxNetworkMTU
	}
	if t.mtuLimit != 0 && t.mtuLimit < mtu {
		mtu = t.mtuLimit
	}
	return mtu
}

func (t *Endpoint) linkConfig(config zerotier.NetworkConfigData, mtu uint32) zerotier.NetworkConfigData {
	linkConfig := config
	linkConfig.MTU = mtu
	if !t.acceptRoutes {
		linkConfig.Routes = nil
	}
	return linkConfig
}

func splitAssigned(assigned []netip.Prefix) (v4 []netip.Prefix, v6 []netip.Prefix, inet4 netip.Addr, inet6 netip.Addr) {
	for _, prefix := range assigned {
		addr := prefix.Addr().Unmap()
		if addr.Is4() {
			v4 = append(v4, netip.PrefixFrom(addr, prefix.Bits()))
			if !inet4.IsValid() {
				inet4 = addr
			}
		} else if addr.Is6() {
			v6 = append(v6, netip.PrefixFrom(addr, prefix.Bits()))
			if !inet6.IsValid() {
				inet6 = addr
			}
		}
	}
	return
}

func (t *Endpoint) applyNetworkConfig(config zerotier.NetworkConfigData) error {
	t.operationMu.Lock()
	defer t.operationMu.Unlock()
	if !t.started.Load() {
		return E.New("ZeroTier is not ready yet")
	}
	t.stateMu.RLock()
	ipLink := t.ipLink
	oldConfig := t.currentConfig
	oldMTU := t.currentMTU
	t.stateMu.RUnlock()
	if ipLink == nil {
		return E.New("ZeroTier is not ready yet")
	}
	if len(config.Assigned) == 0 {
		return E.New("ZeroTier controller assigned no managed addresses")
	}
	mtu := t.effectiveMTU(config)
	if err := ipLink.ApplyNetworkConfig(t.linkConfig(config, mtu)); err != nil {
		return err
	}
	replaceStack := !oldConfig.ManagedAddressesEqual(config) || oldMTU != mtu || (t.systemInterface && t.systemTun == nil) || (!t.systemInterface && t.stack == nil)
	if t.systemInterface {
		if err := t.applySystemInterface(config, mtu, replaceStack); err != nil {
			return err
		}
	} else if replaceStack {
		if err := t.replaceUserStack(config, mtu); err != nil {
			return err
		}
	} else {
		t.stateMu.Lock()
		t.currentConfig = config
		t.currentMTU = mtu
		t.stateMu.Unlock()
	}
	t.networkReady.Store(true)
	action := "joined"
	if oldConfig.NetworkID != 0 {
		action = "updated"
	}
	t.logger.Info("ZeroTier network ", formatNetworkID(config.NetworkID), " (", config.Name, ") ", action)
	t.logger.Info("assigned addresses: ", formatAssignedAddresses(config.Assigned))
	t.logger.Info("route table: ", formatRouteTable(config.Routes))
	t.logger.Info("network MTU: ", mtu)
	return nil
}

func (t *Endpoint) replaceUserStack(config zerotier.NetworkConfigData, mtu uint32) error {
	v4, v6, inet4, inet6 := splitAssigned(config.Assigned)
	memoryTun := tun.NewMemoryTun(tun.MemoryTunOptions{
		MTU: int(mtu),
		Outbound: func(packetBuffers []*buf.Buffer) {
			t.writePacketsToZeroTier(packetBuffers)
		},
	})
	stack, err := tun.NewGo(tun.StackOptions{
		Context:         t.ctx,
		Tun:             memoryTun,
		TunOptions:      tun.Options{MTU: mtu, Inet4Address: v4, Inet6Address: v6},
		UDPTimeout:      t.udpTimeout,
		Handler:         t,
		Logger:          t.logger,
		InterfaceFinder: t.network.InterfaceFinder(),
		MemoryPressure:  oomkiller.MemoryPressure(t.ctx),
	})
	if err != nil {
		memoryTun.Close()
		return err
	}
	if err = stack.Start(); err != nil {
		stack.Close()
		memoryTun.Close()
		return err
	}
	t.stateMu.Lock()
	oldStack := t.stack
	oldMemoryTun := t.memoryTun
	t.stack = stack
	t.memoryTun = memoryTun
	t.inet4Address = inet4
	t.inet6Address = inet6
	t.currentMTU = mtu
	t.currentConfig = config
	t.stateMu.Unlock()
	if oldStack != nil {
		_ = oldStack.Close()
	}
	if oldMemoryTun != nil {
		_ = oldMemoryTun.Close()
	}
	return nil
}

func (t *Endpoint) writePacketsToZeroTier(packetBuffers []*buf.Buffer) {
	defer buf.ReleaseMulti(packetBuffers)
	t.stateMu.RLock()
	ipLink := t.ipLink
	t.stateMu.RUnlock()
	if ipLink == nil {
		return
	}
	for _, packetBuffer := range packetBuffers {
		err := ipLink.WritePacket(packetBuffer.Bytes())
		if err != nil {
			t.logger.Debug(E.Cause(err, "write ZeroTier packet"))
		}
	}
}

func (t *Endpoint) deliverIPPacket(packet []byte) {
	if len(packet) == 0 {
		return
	}
	t.stateMu.RLock()
	memoryTun := t.memoryTun
	systemTun := t.systemTun
	t.stateMu.RUnlock()
	if memoryTun != nil {
		if err := memoryTun.WriteBuffers([]*buf.Buffer{buf.As(packet)}); err != nil && !E.IsClosed(err) {
			t.logger.Debug(E.Cause(err, "write packet to user stack"))
		}
		return
	}
	if systemTun != nil {
		err := t.writeSystemPackets(systemTun, [][]byte{packet})
		if err != nil && !E.IsClosed(err) {
			t.logger.Debug(E.Cause(err, "write packet to system interface"))
		}
	}
}

func (t *Endpoint) applySystemInterface(config zerotier.NetworkConfigData, mtu uint32, replace bool) error {
	v4, v6, inet4, inet6 := splitAssigned(config.Assigned)
	tunMTU := mtu
	if t.systemInterfaceMTU != 0 {
		tunMTU = t.systemInterfaceMTU
	}
	tunName := t.systemTunName
	if tunName == "" {
		tunName = t.systemInterfaceName
		if tunName == "" {
			tunName = tun.CalculateInterfaceName("zerotier")
		}
		t.systemTunName = tunName
	}
	var inet4Route, inet6Route []netip.Prefix
	if t.acceptRoutes {
		for _, route := range config.Routes {
			if !route.Target.IsValid() {
				continue
			}
			if route.Target.Addr().Is4() {
				inet4Route = append(inet4Route, route.Target)
			} else {
				inet6Route = append(inet6Route, route.Target)
			}
		}
	}
	tunOptions := tun.Options{
		Name:              tunName,
		MTU:               tunMTU,
		GSO:               true,
		InterfaceScope:    true,
		Inet4Address:      v4,
		Inet6Address:      v6,
		Inet4RouteAddress: inet4Route,
		Inet6RouteAddress: inet6Route,
		InterfaceMonitor:  t.network.InterfaceMonitor(),
		InterfaceFinder:   t.network.InterfaceFinder(),
		Logger:            t.logger,
		DNSMode:           tun.DNSModeDisabled,
	}
	t.stateMu.RLock()
	current := t.systemTun
	t.stateMu.RUnlock()
	if current != nil && !replace {
		if err := current.UpdateOptions(tunOptions); err == nil {
			t.stateMu.Lock()
			t.inet4Address = inet4
			t.inet6Address = inet6
			t.currentMTU = mtu
			t.currentConfig = config
			t.stateMu.Unlock()
			return nil
		}
	}
	systemTun, err := tun.New(tunOptions)
	if err != nil {
		return err
	}
	if err = systemTun.Start(); err != nil {
		_ = systemTun.Close()
		return err
	}
	systemDialer, err := dialer.NewDefault(t.ctx, option.DialerOptions{
		AbstractDialerOptions: option.AbstractDialerOptions{
			BindInterface: tunName,
		},
	})
	if err != nil {
		_ = systemTun.Close()
		return err
	}
	readLoopDone := make(chan struct{})
	t.stateMu.Lock()
	oldTun := t.systemTun
	oldDone := t.systemReadDone
	t.systemTun = systemTun
	t.systemDialer = systemDialer
	t.systemReadDone = readLoopDone
	t.inet4Address = inet4
	t.inet6Address = inet6
	t.currentMTU = mtu
	t.currentConfig = config
	t.stateMu.Unlock()
	if oldTun != nil {
		_ = oldTun.Close()
		if oldDone != nil {
			<-oldDone
		}
	}
	go func() {
		t.readSystemTun(systemTun, int(tunMTU))
		close(readLoopDone)
	}()
	t.logger.Info("started system interface ", tunName)
	return nil
}

func (t *Endpoint) readSystemTun(tunInterface tun.Tun, mtu int) {
	linuxTUN, isLinuxTUN := tunInterface.(tun.LinuxTUN)
	if isLinuxTUN && linuxTUN.BatchSize() > 1 {
		t.readSystemTunLinux(linuxTUN, linuxTUN.BatchSize(), mtu)
		return
	}
	darwinTUN, isDarwinTUN := tunInterface.(tun.DarwinTUN)
	if isDarwinTUN {
		t.readSystemTunDarwin(darwinTUN)
		return
	}
	readBuffer := make([]byte, systemDeviceReadBufferSize)
	for {
		readN, err := tunInterface.Read(readBuffer)
		if err != nil {
			if E.IsClosed(err) {
				return
			}
			t.logger.Error(E.Cause(err, "read system interface"))
			return
		}
		if readN <= tun.PacketOffset {
			continue
		}
		packet := make([]byte, readN-tun.PacketOffset)
		copy(packet, readBuffer[tun.PacketOffset:readN])
		t.writePacketsToZeroTier([]*buf.Buffer{buf.As(packet)})
	}
}

func (t *Endpoint) readSystemTunLinux(tunInterface tun.LinuxTUN, batchSize int, mtu int) {
	packetBuffers := make([]*buf.Buffer, batchSize)
	readBuffers := make([][]byte, batchSize)
	packetSizes := make([]int, batchSize)
	outbound := make([]*buf.Buffer, 0, batchSize)
	packetSize := mtu
	for i := range packetBuffers {
		packetBuffers[i] = buf.NewSize(packetSize)
	}
	defer buf.ReleaseMulti(packetBuffers)
	for {
		for i, packetBuffer := range packetBuffers {
			packetBuffer.Reset()
			readBuffers[i] = packetBuffer.FreeBytes()[:mtu]
		}
		packetCount, readErr := tunInterface.BatchRead(readBuffers, 0, packetSizes)
		for i := range packetCount {
			packetBuffers[i].Truncate(packetSizes[i])
			outbound = append(outbound, packetBuffers[i])
			packetBuffers[i] = buf.NewSize(packetSize)
		}
		if len(outbound) > 0 {
			t.writePacketsToZeroTier(outbound)
			clear(outbound)
			outbound = outbound[:0]
		}
		if readErr != nil {
			if E.IsClosed(readErr) {
				return
			}
			t.logger.Error(E.Cause(readErr, "batch read system interface"))
			return
		}
	}
}

func (t *Endpoint) readSystemTunDarwin(tunInterface tun.DarwinTUN) {
	for {
		packetBuffers, readErr := tunInterface.BatchRead(0, 0)
		outbound := packetBuffers[:0]
		for _, packetBuffer := range packetBuffers {
			if packetBuffer.IsEmpty() {
				packetBuffer.Release()
				continue
			}
			outbound = append(outbound, packetBuffer)
		}
		if len(outbound) > 0 {
			t.writePacketsToZeroTier(outbound)
		}
		if readErr != nil {
			if E.IsClosed(readErr) || E.IsMulti(readErr, syscall.EBADF) {
				return
			}
			t.logger.Error(E.Cause(readErr, "batch read system interface"))
			return
		}
	}
}

func (t *Endpoint) writeSystemPackets(tunInterface tun.Tun, packets [][]byte) error {
	if len(packets) == 0 {
		return nil
	}
	linuxTUN, isLinuxTUN := tunInterface.(tun.LinuxTUN)
	if isLinuxTUN {
		headroom := linuxTUN.FrontHeadroom()
		buffers := make([][]byte, len(packets))
		var temporary []*buf.Buffer
		for i, packet := range packets {
			buffer := buf.NewSize(headroom + len(packet))
			buffer.Resize(headroom, 0)
			common.Must1(buffer.Write(packet))
			buffer.ExtendHeader(headroom)
			buffers[i] = buffer.Bytes()
			temporary = append(temporary, buffer)
		}
		_, err := linuxTUN.BatchWrite(buffers, headroom)
		buf.ReleaseMulti(temporary)
		return err
	}
	darwinTUN, isDarwinTUN := tunInterface.(tun.DarwinTUN)
	if isDarwinTUN {
		buffers := make([]*buf.Buffer, len(packets))
		for i, packet := range packets {
			buffer := buf.NewSize(len(packet))
			common.Must1(buffer.Write(packet))
			buffers[i] = buffer
		}
		err := darwinTUN.BatchWrite(buffers)
		buf.ReleaseMulti(buffers)
		return err
	}
	for _, packet := range packets {
		if tun.PacketOffset == 0 {
			if _, err := tunInterface.Write(packet); err != nil {
				return err
			}
			continue
		}
		writeBuffer := make([]byte, tun.PacketOffset+len(packet))
		tun.PacketFillHeader(writeBuffer[:tun.PacketOffset], header.IPVersion(packet))
		copy(writeBuffer[tun.PacketOffset:], packet)
		if _, err := tunInterface.Write(writeBuffer); err != nil {
			return err
		}
	}
	return nil
}

func (t *Endpoint) runInboundFrames() {
	batch := make([]zerotier.Frame, 0, frameBatchSize)
	for {
		select {
		case <-t.loopCtx.Done():
			return
		case frame, ok := <-t.frameCh:
			if !ok {
				return
			}
			batch = append(batch, frame)
			for len(batch) < frameBatchSize {
				select {
				case next := <-t.frameCh:
					batch = append(batch, next)
				default:
					goto process
				}
			}
		process:
			t.processInboundFrames(batch)
			batch = batch[:0]
		}
	}
}

func (t *Endpoint) processInboundFrames(frames []zerotier.Frame) {
	for _, packet := range t.decodeInboundFrames(frames) {
		t.deliverIPPacket(packet)
	}
}

func (t *Endpoint) decodeInboundFrames(frames []zerotier.Frame) [][]byte {
	t.stateMu.RLock()
	ipLink := t.ipLink
	t.stateMu.RUnlock()
	if ipLink == nil {
		return nil
	}
	var packets [][]byte
	for _, frame := range frames {
		packet, err := ipLink.HandleFrame(frame)
		if err != nil {
			t.logger.Debug(E.Cause(err, "handle ZeroTier frame"))
			continue
		}
		if len(packet) > 0 {
			packets = append(packets, packet)
		}
	}
	return packets
}

func (t *Endpoint) runNetworkConfig() {
	for {
		select {
		case <-t.loopCtx.Done():
			return
		case config, ok := <-t.configCh:
			if !ok {
				return
			}
			drain := true
			for drain {
				select {
				case newer := <-t.configCh:
					config = newer
				default:
					drain = false
				}
			}
			if err := t.applyNetworkConfig(config); err != nil {
				t.logger.Warn(E.Cause(err, "apply ZeroTier network configuration"))
			}
		}
	}
}

func (t *Endpoint) enqueueFrame(frame zerotier.Frame) {
	payload := frame.Payload
	if len(payload) > 0 {
		copied := make([]byte, len(payload))
		copy(copied, payload)
		frame.Payload = copied
	}
	select {
	case t.frameCh <- frame:
	default:
		now := time.Now()
		t.frameDropMu.Lock()
		t.frameDropCount++
		var dropped uint64
		if t.frameDropLast.IsZero() || now.Sub(t.frameDropLast) >= frameDropLogInterval {
			dropped = t.frameDropCount
			t.frameDropCount = 0
			t.frameDropLast = now
		}
		t.frameDropMu.Unlock()
		if dropped != 0 {
			t.logger.Warn("dropped ", dropped, " inbound frames because the bridge queue is full")
		}
	}
}

func formatAssignedAddresses(assigned []netip.Prefix) string {
	if len(assigned) == 0 {
		return "(none)"
	}
	parts := make([]string, 0, len(assigned))
	for _, prefix := range assigned {
		parts = append(parts, prefix.String())
	}
	return strings.Join(parts, ", ")
}

func formatRouteTable(routes []zerotier.NetworkRoute) string {
	if len(routes) == 0 {
		return "(none)"
	}
	parts := make([]string, 0, len(routes))
	for _, route := range routes {
		if route.Via.IsValid() {
			parts = append(parts, route.Target.String()+" via "+route.Via.String())
		} else {
			parts = append(parts, route.Target.String())
		}
	}
	return strings.Join(parts, ", ")
}

func formatNetworkID(networkID uint64) string {
	return fmt.Sprintf("%016x", networkID)
}
