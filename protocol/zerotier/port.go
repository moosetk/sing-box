//go:build with_zerotier

package zerotier

import (
	"net/netip"

	"github.com/sagernet/sing-box/adapter"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-tun"
	"github.com/sagernet/sing-tun/gtcpip/header"
	E "github.com/sagernet/sing/common/exceptions"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

func (t *Endpoint) PortAddresses() (netip.Addr, netip.Addr) {
	t.stateMu.RLock()
	defer t.stateMu.RUnlock()
	return t.inet4Address, t.inet6Address
}

func (t *Endpoint) PortMTU() uint32 {
	t.stateMu.RLock()
	defer t.stateMu.RUnlock()
	if t.systemInterface {
		if t.systemInterfaceMTU != 0 {
			return t.systemInterfaceMTU
		}
	}
	if t.currentMTU != 0 {
		return t.currentMTU
	}
	return 0
}

func (t *Endpoint) UpstreamPort() any {
	t.stateMu.RLock()
	defer t.stateMu.RUnlock()
	return t.stack
}

func (t *Endpoint) JudgeFlow(network uint8, source netip.AddrPort, destination netip.AddrPort, firstPacket []byte) tun.FlowVerdict {
	inet4Address, inet6Address := t.PortAddresses()
	if destination.Addr() == inet4Address || destination.Addr() == inet6Address {
		if t.systemInterface {
			return tun.FlowVerdict{Action: tun.ActionAccept}
		}
		return adapter.JudgeHostFlow(t.ctx, t.network, t.logger, network, source, destination)
	}
	return adapter.JudgeFlow(t.router, adapter.InboundContext{Inbound: t.Tag(), InboundType: t.Type()}, network, source, destination, firstPacket)
}

func (t *Endpoint) NewDNSPacket(payload []byte, source M.Socksaddr, destination M.Socksaddr, writer N.PacketWriter) {
	ctx := log.ContextWithNewID(t.ctx)
	var metadata adapter.InboundContext
	metadata.Inbound = t.Tag()
	metadata.InboundType = t.Type()
	metadata.Network = N.NetworkUDP
	metadata.Source = source
	metadata.Destination = destination
	metadata.Protocol = C.ProtocolDNS
	t.logger.InfoContext(ctx, "inbound DNS packet from ", source)
	t.router.HijackDNSPacket(ctx, payload, writer, metadata)
}

func (t *Endpoint) AttachReturn(returnPath tun.Return) error {
	t.returnAccess.Lock()
	defer t.returnAccess.Unlock()
	if t.returnPath == returnPath {
		return nil
	}
	if t.returnPath != nil {
		return E.New("return path already attached")
	}
	t.returnPath = returnPath
	return nil
}

func (t *Endpoint) DetachReturn(returnPath tun.Return) error {
	t.returnAccess.Lock()
	defer t.returnAccess.Unlock()
	if t.returnPath == returnPath {
		t.returnPath = nil
	}
	return nil
}

func (t *Endpoint) WritePackets(packets [][]byte) error {
	if !t.started.Load() {
		return E.New("ZeroTier is not ready yet")
	}
	t.stateMu.RLock()
	ipLink := t.ipLink
	inet4Address := t.inet4Address
	inet6Address := t.inet6Address
	t.stateMu.RUnlock()
	if ipLink == nil {
		return E.New("ZeroTier is not ready yet")
	}
	var unmatched [][]byte
	for _, packet := range packets {
		err := ipLink.WritePacket(packet)
		if err != nil {
			unmatched = append(unmatched, packet)
		}
	}
	if len(unmatched) == 0 {
		return nil
	}
	t.returnAccess.Lock()
	returnPath := t.returnPath
	t.returnAccess.Unlock()
	if returnPath == nil {
		return nil
	}
	headroom := returnPath.ReturnHeadroom()
	var replies [][]byte
	for _, packet := range unmatched {
		source := inet4Address
		if header.IPVersion(packet) == header.IPv6Version {
			source = inet6Address
		}
		reply, replyOk := tun.BuildICMPError(packet, tun.ICMPErrorNoRoute, source, 0, headroom)
		if replyOk {
			replies = append(replies, reply)
		}
	}
	if len(replies) > 0 {
		returnPath.ReturnPackets(replies)
	}
	return nil
}
