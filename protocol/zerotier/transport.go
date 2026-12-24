//go:build with_zerotier

package zerotier

import (
	"context"
	"fmt"
	"net"
	"net/netip"

	zttransport "github.com/metacubex/zerotier-go/transport"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing/common"
	"github.com/sagernet/sing/common/control"
	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

type wireDialer struct {
	dialer N.Dialer
}

func (d wireDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return d.dialer.DialContext(ctx, network, M.ParseSocksaddr(address))
}

// ListenPacket binds the exact UDP address requested by zerotier-go.
//
// sing-box DefaultDialer.ListenPacket ignores destination.Port and always binds
// DialerOptions.UDPBindPort (usually 0). That breaks ZeroTier listen_port /
// secondary_port: the engine sees "bound port X instead of Y", drops shared UDP
// sockets, and only keeps connected-UDP fallback (logged at debug). Bind with
// net.ListenConfig instead, reusing the dialer's UDP listener control when
// available so bind_interface / netns / fragment options still apply.
func (d wireDialer) ListenPacket(ctx context.Context, network, address string, _ netip.AddrPort) (net.PacketConn, error) {
	listenConfig := net.ListenConfig{}
	if controlFunc := udpListenerControl(d.dialer); controlFunc != nil {
		listenConfig.Control = controlFunc
	}
	return listenConfig.ListenPacket(ctx, network, address)
}

// udpListenerControlProvider matches the UDP listener control exposed by
// sing-box DefaultDialer (upstream dropped the former dialer.UDPListener
// interface; the method and its single control.Func return remain).
type udpListenerControlProvider interface {
	UDPListenerControl() control.Func
}

func udpListenerControl(value any) control.Func {
	for value != nil {
		if listener, ok := value.(udpListenerControlProvider); ok {
			return listener.UDPListenerControl()
		}
		upstream, ok := value.(interface{ Upstream() any })
		if !ok {
			return nil
		}
		value = upstream.Upstream()
	}
	return nil
}

func transportInterfaces(networkManager adapter.NetworkManager) zttransport.InterfaceProvider {
	if networkManager == nil {
		return nil
	}
	return func() ([]zttransport.Interface, error) {
		finder := networkManager.InterfaceFinder()
		if finder == nil {
			return nil, nil
		}
		return common.Map(finder.Interfaces(), func(it control.Interface) zttransport.Interface {
			return zttransport.Interface{
				Name:      it.Name,
				Flags:     it.Flags,
				Addresses: it.Addresses,
			}
		}), nil
	}
}

func transportLog(logger logger.ContextLogger) zttransport.LogFunc {
	return func(level zttransport.LogLevel, format string, arguments ...interface{}) {
		message := fmt.Sprintf(format, arguments...)
		if level == zttransport.LogInfo {
			logger.Info(message)
		} else {
			logger.Debug(message)
		}
	}
}
