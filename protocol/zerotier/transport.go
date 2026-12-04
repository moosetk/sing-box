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

func (d wireDialer) ListenPacket(ctx context.Context, network, address string, _ netip.AddrPort) (net.PacketConn, error) {
	return d.dialer.ListenPacket(ctx, M.ParseSocksaddr(address))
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
