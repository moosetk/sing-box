//go:build with_zerotier

package zerotier

import (
	"context"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/metacubex/zerotier-go"
	"github.com/metacubex/zerotier-go/iplink"
	zttransport "github.com/metacubex/zerotier-go/transport"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/endpoint"
	"github.com/sagernet/sing-box/common/dialer"
	"github.com/sagernet/sing-box/common/iponly"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/bufio"
	E "github.com/sagernet/sing/common/exceptions"
	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"github.com/sagernet/sing/service"
	"github.com/sagernet/sing/service/filemanager"
)

const (
	defaultStateDirectory  = "zerotier"
	frameQueueSize         = 2048
	frameBatchSize         = 64
	frameDropLogInterval   = 10 * time.Second
	identityCollisionRetry = 30 * time.Second
)

var (
	_ adapter.Endpoint     = (*Endpoint)(nil)
	_ tun.Handler          = (*Endpoint)(nil)
	_ tun.Port             = (*Endpoint)(nil)
	_ tun.PortWithUpstream = (*Endpoint)(nil)
	_ N.Dialer             = (*Endpoint)(nil)
)

type moonConfig struct {
	world uint64
	seed  zerotier.Address
}

type Endpoint struct {
	endpoint.Adapter
	ctx            context.Context
	router         adapter.Router
	logger         logger.ContextLogger
	dnsRouter      adapter.DNSRouter
	network        adapter.NetworkManager
	queryOptions   adapter.DNSQueryOptions
	detour         string
	outboundDialer N.Dialer
	bindInterface  string

	networkID             uint64
	configuredIdentity    zerotier.Identity
	hasConfiguredIdentity bool
	planet                *zerotier.World
	moons                 []moonConfig
	stateDirectory        string
	stateStore            zerotier.StateStore
	systemInterface       bool
	systemInterfaceName   string
	systemInterfaceMTU    uint32
	acceptRoutes          bool
	mtuLimit              uint32
	physicalMTU           int
	listenPort            int
	secondaryPort         int
	tcpFallbackMode       zttransport.TCPFallbackMode
	tcpFallbackRelay      string
	udpTimeout            time.Duration
	lowBandwidth          bool
	encryptedHello        bool

	operationMu sync.Mutex
	started     atomic.Bool

	frameCh  chan zerotier.Frame
	configCh chan zerotier.NetworkConfigData

	loopCtx       context.Context
	loopCancel    context.CancelFunc
	runtimeCancel context.CancelFunc
	workers       sync.WaitGroup

	stateMu        sync.RWMutex
	node           *zerotier.Node
	ipLink         *iplink.Link
	wire           *zttransport.Transport
	memoryTun      *tun.MemoryTun
	stack          *tun.Go
	systemTun      tun.Tun
	systemDialer   *dialer.DefaultDialer
	systemReadDone chan struct{}
	systemTunName  string
	inet4Address   netip.Addr
	inet6Address   netip.Addr
	currentMTU     uint32
	currentConfig  zerotier.NetworkConfigData
	networkReady   atomic.Bool

	returnAccess sync.Mutex
	returnPath   tun.Return

	frameDropMu    sync.Mutex
	frameDropCount uint64
	frameDropLast  time.Time

	identityCollisionRetryAt time.Time
	closeOnce                sync.Once
}

func RegisterEndpoint(registry *endpoint.Registry) {
	endpoint.Register[option.ZeroTierEndpointOptions](registry, C.TypeZeroTier, NewEndpoint)
}

func NewEndpoint(ctx context.Context, router adapter.Router, logger log.ContextLogger, tag string, options option.ZeroTierEndpointOptions) (adapter.Endpoint, error) {
	if options.NetworkID == "" {
		return nil, E.New("missing ZeroTier network_id")
	}
	networkID, err := zerotier.ParseNetworkID(options.NetworkID)
	if err != nil {
		return nil, E.Cause(err, "parse network_id")
	}
	var configuredIdentity zerotier.Identity
	var hasConfiguredIdentity bool
	if options.IdentitySecret != "" {
		configuredIdentity, err = zerotier.ParseIdentity(options.IdentitySecret)
		if err != nil {
			return nil, E.Cause(err, "parse identity_secret")
		}
		if !configuredIdentity.HasPrivate() {
			return nil, E.Cause(zerotier.ErrPrivateKey, "identity_secret must contain private keys")
		}
		if err = configuredIdentity.Validate(); err != nil {
			return nil, E.Cause(err, "validate identity_secret")
		}
		hasConfiguredIdentity = true
	}
	if options.MTU != 0 && (options.MTU < zerotier.MinNetworkMTU || options.MTU > zerotier.MaxNetworkMTU) {
		return nil, E.New("mtu must be between ", zerotier.MinNetworkMTU, " and ", zerotier.MaxNetworkMTU)
	}
	if options.PhysicalMTU != 0 && (options.PhysicalMTU < zerotier.MinPhysicalMTU || options.PhysicalMTU > zerotier.MaxPhysicalMTU) {
		return nil, E.New("physical_mtu must be between ", zerotier.MinPhysicalMTU, " and ", zerotier.MaxPhysicalMTU)
	}
	tcpFallbackMode, err := zttransport.ParseTCPFallbackMode(options.TCPFallbackMode)
	if err != nil {
		return nil, err
	}
	var moons []moonConfig
	for _, moon := range options.Moons {
		world, seed, parseErr := zerotier.ParseOrbit(moon.World, moon.Seed)
		if parseErr != nil {
			return nil, E.Cause(parseErr, "parse moon")
		}
		moons = append(moons, moonConfig{world: world, seed: seed})
	}
	var planet *zerotier.World
	if options.Planet != "" {
		planetPath := filemanager.BasePath(ctx, os.ExpandEnv(options.Planet))
		planetPath, _ = filepath.Abs(planetPath)
		planetData, readErr := filemanager.ReadFile(ctx, planetPath)
		if readErr != nil {
			return nil, E.Cause(readErr, "read planet file")
		}
		parsedPlanet, parseErr := zerotier.ParsePlanet(planetData)
		if parseErr != nil {
			return nil, E.Cause(parseErr, "parse planet file")
		}
		planet = &parsedPlanet
	}
	stateDirectory := options.StateDirectory
	if stateDirectory == "" {
		stateDirectory = defaultStateDirectory
	}
	stateDirectory = filemanager.BasePath(ctx, os.ExpandEnv(stateDirectory))
	stateDirectory, _ = filepath.Abs(stateDirectory)
	udpTimeout := time.Duration(options.UDPTimeout)
	if udpTimeout == 0 {
		udpTimeout = C.UDPTimeout
	}
	outboundDialer, err := dialer.NewWithOptions(dialer.Options{
		Context:          ctx,
		Options:          options.DialerOptions,
		RemoteIsDomain:   true,
		ResolverOnDetour: true,
		NewDialer:        true,
	})
	if err != nil {
		return nil, err
	}
	var queryOptions adapter.DNSQueryOptions
	if resolveDialer, isResolveDialer := outboundDialer.(dialer.ResolveDialer); isResolveDialer {
		queryOptions = resolveDialer.QueryOptions()
	}
	return &Endpoint{
		Adapter:               endpoint.NewAdapterWithDialerOptions(C.TypeZeroTier, tag, []string{N.NetworkTCP, N.NetworkUDP}, options.DialerOptions),
		ctx:                   ctx,
		router:                router,
		logger:                logger,
		dnsRouter:             service.FromContext[adapter.DNSRouter](ctx),
		network:               service.FromContext[adapter.NetworkManager](ctx),
		queryOptions:          queryOptions,
		detour:                options.Detour.Tag,
		outboundDialer:        outboundDialer,
		bindInterface:         options.BindInterface,
		networkID:             networkID,
		configuredIdentity:    configuredIdentity,
		hasConfiguredIdentity: hasConfiguredIdentity,
		planet:                planet,
		moons:                 moons,
		stateDirectory:        stateDirectory,
		systemInterface:       options.SystemInterface,
		systemInterfaceName:   options.SystemInterfaceName,
		systemInterfaceMTU:    options.SystemInterfaceMTU,
		acceptRoutes:          options.AcceptRoutes,
		mtuLimit:              options.MTU,
		physicalMTU:           int(options.PhysicalMTU),
		listenPort:            int(options.ListenPort),
		secondaryPort:         int(options.SecondaryPort),
		tcpFallbackMode:       tcpFallbackMode,
		tcpFallbackRelay:      options.TCPFallbackRelay,
		udpTimeout:            udpTimeout,
		lowBandwidth:          options.LowBandwidth,
		encryptedHello:        options.EncryptedHello,
		frameCh:               make(chan zerotier.Frame, frameQueueSize),
		configCh:              make(chan zerotier.NetworkConfigData, 8),
	}, nil
}

func (t *Endpoint) Start(stage adapter.StartStage, scope *adapter.Scope) error {
	switch stage {
	case adapter.StartStateInitialize:
		if err := filemanager.MkdirAll(t.ctx, t.stateDirectory, 0o700); err != nil {
			return E.Cause(err, "create state directory")
		}
		store, err := zerotier.NewFileStore(newStateFS(t.ctx, t.stateDirectory))
		if err != nil {
			return E.Cause(err, "create state store")
		}
		t.stateStore = store
	case adapter.StartStateStart:
		return nil
	case adapter.StartStatePostStart:
		if err := t.postStart(); err != nil {
			return err
		}
		scope.Add(t.close)
	}
	return nil
}

func (t *Endpoint) postStart() error {
	t.operationMu.Lock()
	defer t.operationMu.Unlock()
	if err := t.startRuntimeLocked(); err != nil {
		return err
	}
	t.loopCtx, t.loopCancel = context.WithCancel(t.ctx)
	t.workers.Add(2)
	go func() {
		defer t.workers.Done()
		t.runInboundFrames()
	}()
	go func() {
		defer t.workers.Done()
		t.runNetworkConfig()
	}()
	t.started.Store(true)
	return nil
}

func (t *Endpoint) startRuntimeLocked() error {
	if !t.identityCollisionRetryAt.IsZero() {
		retryAfter := time.Until(t.identityCollisionRetryAt)
		if retryAfter > 0 {
			return E.New("configured ZeroTier identity ", t.configuredIdentity.Address(), " can retry in ", retryAfter.Round(time.Second), ": ", zerotier.ErrIdentityCollision)
		}
		t.identityCollisionRetryAt = time.Time{}
	}
	wireConfig := zttransport.Config{
		Dialer:           wireDialer{dialer: t.outboundDialer},
		Interfaces:       transportInterfaces(t.network),
		InterfaceName:    t.bindInterface,
		SharedUDP:        t.detour == "",
		PrimaryPort:      t.listenPort,
		SecondaryPort:    t.secondaryPort,
		TCPFallbackMode:  t.tcpFallbackMode,
		TCPFallbackRelay: t.tcpFallbackRelay,
		Log:              transportLog(t.logger),
	}
	wire, err := zttransport.New(wireConfig)
	if err != nil {
		return err
	}
	runtimeCtx, runtimeCancel := context.WithCancel(t.ctx)
	node, err := zerotier.NewNode(zerotier.NodeConfig{
		Identity:       t.configuredIdentity,
		Store:          t.stateStore,
		Sender:         wire,
		Planet:         t.planet,
		PhysicalMTU:    t.physicalMTU,
		LowBandwidth:   t.lowBandwidth,
		EncryptedHello: t.encryptedHello,
		DirectPaths:    wire.DirectPaths,
		OnEvent: func(event zerotier.Event) {
			t.handleNodeEvent(event)
		},
		OnNetworkConfig: func(config zerotier.NetworkConfigData) {
			t.enqueueNetworkConfig(config)
		},
		OnFrame: func(frame zerotier.Frame) {
			t.enqueueFrame(frame)
		},
	})
	if err != nil {
		runtimeCancel()
		_ = wire.Close()
		return err
	}
	ipLink, err := iplink.New(t.networkID, node)
	if err != nil {
		runtimeCancel()
		_ = wire.Close()
		_ = node.Close()
		return err
	}
	t.stateMu.Lock()
	t.node = node
	t.ipLink = ipLink
	t.wire = wire
	t.runtimeCancel = runtimeCancel
	t.stateMu.Unlock()
	if err = wire.Start(runtimeCtx, node); err != nil {
		t.shutdownRuntimeLocked()
		return err
	}
	for _, moon := range t.moons {
		if err = node.Orbit(moon.world, moon.seed); err != nil {
			t.shutdownRuntimeLocked()
			return E.Cause(err, "orbit world ", formatNetworkID(moon.world))
		}
	}
	if err = node.Join(t.networkID); err != nil {
		t.shutdownRuntimeLocked()
		return err
	}
	t.workers.Add(2)
	go func() {
		defer t.workers.Done()
		node.RunBackgroundTasks(runtimeCtx)
	}()
	go func() {
		defer t.workers.Done()
		ipLink.RunBackgroundTasks(runtimeCtx)
	}()
	t.logger.Info("using ZeroTier identity ", node.Address(), "; identity and node state are persisted in the state directory")
	if len(t.moons) > 0 {
		t.logger.Info("orbited ", len(t.moons), " configured moon(s)")
	}
	t.logger.Info("ZeroTier node ", node.Address(), " starting on network ", formatNetworkID(t.networkID))
	return nil
}

func (t *Endpoint) shutdownRuntimeLocked() {
	t.networkReady.Store(false)
	t.stateMu.Lock()
	runtimeCancel := t.runtimeCancel
	wire := t.wire
	node := t.node
	stack := t.stack
	memoryTun := t.memoryTun
	systemTun := t.systemTun
	readDone := t.systemReadDone
	t.runtimeCancel = nil
	t.wire = nil
	t.node = nil
	t.ipLink = nil
	t.stack = nil
	t.memoryTun = nil
	t.systemTun = nil
	t.systemDialer = nil
	t.systemReadDone = nil
	t.stateMu.Unlock()
	if runtimeCancel != nil {
		runtimeCancel()
	}
	if wire != nil {
		_ = wire.Close()
		wire.Wait()
	}
	if node != nil {
		_ = node.Close()
	}
	if systemTun != nil {
		_ = systemTun.Close()
		if readDone != nil {
			<-readDone
		}
	}
	if stack != nil {
		_ = stack.Close()
	}
	if memoryTun != nil {
		_ = memoryTun.Close()
	}
}

func (t *Endpoint) close() error {
	var err error
	t.closeOnce.Do(func() {
		t.operationMu.Lock()
		defer t.operationMu.Unlock()
		t.started.Store(false)
		if t.loopCancel != nil {
			t.loopCancel()
		}
		t.shutdownRuntimeLocked()
		t.workers.Wait()
	})
	return err
}

func (t *Endpoint) enqueueNetworkConfig(config zerotier.NetworkConfigData) {
	t.stateMu.RLock()
	node := t.node
	t.stateMu.RUnlock()
	if node == nil {
		return
	}
	network, ok := node.Network(t.networkID)
	if !ok || network.Status != zerotier.NetworkStatusOK || !network.Config.Equal(config) {
		return
	}
	select {
	case t.configCh <- config:
	default:
		select {
		case <-t.configCh:
		default:
		}
		select {
		case t.configCh <- config:
		default:
		}
	}
}

func (t *Endpoint) handleNodeEvent(event zerotier.Event) {
	switch event.Type {
	case zerotier.EventNodeUp:
		t.logger.Info("node ", event.NodeAddress, " initialized; authorize this ID on network ", formatNetworkID(t.networkID))
	case zerotier.EventNodeOnline:
		t.logger.Info("node ", event.NodeAddress, " is online via ", event.Endpoint)
	case zerotier.EventNodeOffline:
		t.logger.Warn("node ", event.NodeAddress, " is offline")
	case zerotier.EventNodeIdentityCollision:
		t.logger.Error("identity collision for node ", event.NodeAddress)
		go t.recoverIdentityCollision()
	case zerotier.EventNetworkConfigPending:
		// Join returns before the controller answers. Self-hosted controllers often
		// need moons/planet or WHOIS never resolves — keep this visible at info.
		t.logger.Info("network ", formatNetworkID(event.NetworkID), " waiting for controller configuration; ensure moons/planet can reach controller ", zerotier.Controller(event.NetworkID))
	case zerotier.EventNetworkConfigReady:
		t.logger.Info("network ", formatNetworkID(event.NetworkID), " controller configuration accepted")
	case zerotier.EventNetworkConfigChanged:
		t.logger.Debug("network ", formatNetworkID(event.NetworkID), " controller configuration update accepted")
	case zerotier.EventNetworkAccessDenied:
		t.networkReady.Store(false)
		t.logger.Warn("network ", formatNetworkID(event.NetworkID), " access denied")
	case zerotier.EventNetworkNotFound:
		t.networkReady.Store(false)
		t.logger.Warn("network ", formatNetworkID(event.NetworkID), " not found or controller unsupported")
	case zerotier.EventNetworkAuthenticationRequired:
		authURL, err := event.Authentication.LoginURL()
		if err != nil {
			t.logger.Warn("network ", formatNetworkID(event.NetworkID), " authentication required: ", err)
			return
		}
		t.logger.Info("network ", formatNetworkID(event.NetworkID), " authentication required; complete login at ", authURL)
	case zerotier.EventNetworkLeft:
		t.networkReady.Store(false)
		t.logger.Warn("network ", formatNetworkID(event.NetworkID), " was left")
	}
}

func (t *Endpoint) recoverIdentityCollision() {
	t.operationMu.Lock()
	defer t.operationMu.Unlock()
	if !t.started.Load() {
		return
	}
	if t.hasConfiguredIdentity {
		t.identityCollisionRetryAt = time.Now().Add(identityCollisionRetry)
		t.logger.Error("configured identity ", t.configuredIdentity.Address(), " collided and cannot be rotated; retry after ", identityCollisionRetry)
		return
	}
	t.logger.Warn("rotating auto-generated identity after collision")
	t.shutdownRuntimeLocked()
	if err := zerotier.RotateIdentityState(t.stateStore); err != nil {
		t.logger.Error(E.Cause(err, "rotate identity state"))
		return
	}
	if err := t.startRuntimeLocked(); err != nil {
		t.logger.Error(E.Cause(err, "restart after identity rotation"))
	}
}

func (t *Endpoint) DialContext(ctx context.Context, network string, destination M.Socksaddr) (net.Conn, error) {
	switch network {
	case N.NetworkTCP:
		t.logger.InfoContext(ctx, "outbound connection to ", destination)
	case N.NetworkUDP:
		t.logger.InfoContext(ctx, "outbound packet connection to ", destination)
	}
	if !t.started.Load() || !t.networkReady.Load() {
		return nil, E.New("ZeroTier is not ready yet")
	}
	if destination.IsDomain() {
		destinationAddresses, err := t.dnsRouter.Lookup(ctx, destination.Fqdn, adapter.DNSQueryOptions{})
		if err != nil {
			return nil, err
		}
		return N.DialSerial(ctx, t, network, destination, destinationAddresses)
	}
	t.stateMu.RLock()
	systemDialer := t.systemDialer
	stack := t.stack
	ipLink := t.ipLink
	inet4Address := t.inet4Address
	inet6Address := t.inet6Address
	t.stateMu.RUnlock()
	if systemDialer != nil {
		return systemDialer.DialContext(ctx, network, destination)
	}
	if ipLink != nil {
		if err := ipLink.ValidateDestination(destination.Addr); err != nil {
			return nil, err
		}
	}
	if stack == nil {
		return nil, E.New("ZeroTier is not ready yet")
	}
	local := inet4Address
	if destination.IsIPv6() {
		local = inet6Address
	}
	if !local.IsValid() {
		return nil, E.New("missing ZeroTier address for ", destination)
	}
	switch N.NetworkName(network) {
	case N.NetworkTCP:
		return stack.DialTCP(ctx, local, destination.AddrPort())
	case N.NetworkUDP:
		return stack.DialUDP(netip.AddrPortFrom(local, 0), destination.AddrPort())
	default:
		return nil, E.Extend(N.ErrUnknownNetwork, network)
	}
}

func (t *Endpoint) listenPacketWithAddress(ctx context.Context, destination M.Socksaddr) (net.PacketConn, error) {
	if !t.started.Load() || !t.networkReady.Load() {
		return nil, E.New("ZeroTier is not ready yet")
	}
	t.stateMu.RLock()
	systemDialer := t.systemDialer
	stack := t.stack
	ipLink := t.ipLink
	inet4Address := t.inet4Address
	inet6Address := t.inet6Address
	t.stateMu.RUnlock()
	if systemDialer != nil {
		return systemDialer.ListenPacket(ctx, destination)
	}
	if ipLink != nil && destination.IsIP() {
		if err := ipLink.ValidateDestination(destination.Addr); err != nil {
			return nil, err
		}
	}
	if stack == nil {
		return nil, E.New("ZeroTier is not ready yet")
	}
	local := inet4Address
	if destination.IsIPv6() {
		local = inet6Address
	}
	if !local.IsValid() {
		return nil, E.New("missing ZeroTier address for ", destination)
	}
	return stack.ListenUDP(netip.AddrPortFrom(local, 0))
}

func (t *Endpoint) ListenPacket(ctx context.Context, destination M.Socksaddr) (net.PacketConn, error) {
	t.logger.InfoContext(ctx, "outbound packet connection to ", destination)
	if destination.IsDomain() {
		destinationAddresses, err := t.dnsRouter.Lookup(ctx, destination.Fqdn, adapter.DNSQueryOptions{})
		if err != nil {
			return nil, err
		}
		var errors []error
		for _, address := range destinationAddresses {
			packetConn, packetErr := t.listenPacketWithAddress(ctx, M.SocksaddrFrom(address, destination.Port))
			if packetErr == nil {
				return bufio.NewNATPacketConn(bufio.NewPacketConn(iponly.NewPacketConn(t.logger, packetConn)), M.SocksaddrFrom(address, destination.Port), destination), nil
			}
			errors = append(errors, packetErr)
		}
		return nil, E.Errors(errors...)
	}
	packetConn, err := t.listenPacketWithAddress(ctx, destination)
	if err != nil {
		return nil, err
	}
	return iponly.NewPacketConn(t.logger, packetConn), nil
}

func (t *Endpoint) NewConnectionEx(_ context.Context, conn net.Conn, source M.Socksaddr, destination M.Socksaddr, onClose N.CloseHandlerFunc) {
	ctx := log.ContextWithNewID(t.ctx)
	var metadata adapter.InboundContext
	metadata.Inbound = t.Tag()
	metadata.InboundType = t.Type()
	metadata.Source = source
	addr4, addr6 := t.PortAddresses()
	switch destination.Addr {
	case addr4:
		destination.Addr = netip.AddrFrom4([4]uint8{127, 0, 0, 1})
	case addr6:
		destination.Addr = netip.IPv6Loopback()
	}
	metadata.Destination = destination
	t.logger.InfoContext(ctx, "inbound connection from ", source)
	t.logger.InfoContext(ctx, "inbound connection to ", metadata.Destination)
	t.router.RouteConnectionEx(ctx, conn, metadata, onClose)
}

func (t *Endpoint) NewPacketConnectionEx(_ context.Context, conn N.PacketConn, source M.Socksaddr, destination M.Socksaddr, onClose N.CloseHandlerFunc) {
	ctx := log.ContextWithNewID(t.ctx)
	var metadata adapter.InboundContext
	metadata.Inbound = t.Tag()
	metadata.InboundType = t.Type()
	metadata.Source = source
	originDestination := destination
	addr4, addr6 := t.PortAddresses()
	switch destination.Addr {
	case addr4:
		destination.Addr = netip.AddrFrom4([4]uint8{127, 0, 0, 1})
	case addr6:
		destination.Addr = netip.IPv6Loopback()
	}
	if destination != originDestination {
		metadata.OriginDestination = originDestination
		conn = bufio.NewNATPacketConn(bufio.NewNetPacketConn(conn), originDestination, destination)
	}
	metadata.Destination = destination
	t.logger.InfoContext(ctx, "inbound packet connection from ", source)
	t.logger.InfoContext(ctx, "inbound packet connection to ", metadata.Destination)
	t.router.RoutePacketConnectionEx(ctx, conn, metadata, onClose)
}
