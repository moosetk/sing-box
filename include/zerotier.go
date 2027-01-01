//go:build with_zerotier

package include

import (
	"github.com/sagernet/sing-box/adapter/endpoint"
	"github.com/sagernet/sing-box/protocol/zerotier"
)

func registerZeroTierEndpoint(registry *endpoint.Registry) {
	zerotier.RegisterEndpoint(registry)
}
