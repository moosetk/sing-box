//go:build with_zerotier

package zerotier

import (
	"context"
	"testing"

	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/json"
	"github.com/sagernet/sing/service"
)

type stubEndpointOptionsRegistry struct{}

func (stubEndpointOptionsRegistry) OptionTypes() []string {
	return []string{C.TypeZeroTier}
}

func (stubEndpointOptionsRegistry) CreateOptions(endpointType string) (any, bool) {
	if endpointType == C.TypeZeroTier {
		return new(option.ZeroTierEndpointOptions), true
	}
	return nil, false
}

func endpointParseContext() context.Context {
	return service.ContextWith[option.EndpointOptionsRegistry](context.Background(), stubEndpointOptionsRegistry{})
}

func parseEndpointJSON(t *testing.T, content string) option.Endpoint {
	t.Helper()
	var endpoint option.Endpoint
	err := json.UnmarshalContext(endpointParseContext(), []byte(content), &endpoint)
	if err != nil {
		t.Fatalf("unmarshal endpoint: %v", err)
	}
	return endpoint
}

func TestParseZeroTierEndpointOptions(t *testing.T) {
	t.Parallel()
	endpoint := parseEndpointJSON(t, `{
		"type": "zerotier",
		"tag": "zt-ep",
		"network_id": "0123456789abcdef",
		"state_directory": "zerotier-state",
		"accept_routes": true,
		"mtu": 1400,
		"moons": [{"world": "ffffffffffffffff", "seed": "aabbccddee"}]
	}`)
	if endpoint.Type != C.TypeZeroTier || endpoint.Tag != "zt-ep" {
		t.Fatalf("type/tag = %s/%s", endpoint.Type, endpoint.Tag)
	}
	options, ok := endpoint.Options.(*option.ZeroTierEndpointOptions)
	if !ok {
		t.Fatalf("options type %T", endpoint.Options)
	}
	if options.NetworkID != "0123456789abcdef" {
		t.Fatalf("network_id = %q", options.NetworkID)
	}
	if options.StateDirectory != "zerotier-state" || !options.AcceptRoutes || options.MTU != 1400 {
		t.Fatalf("unexpected options: %+v", options)
	}
	if len(options.Moons) != 1 || options.Moons[0].World != "ffffffffffffffff" || options.Moons[0].Seed != "aabbccddee" {
		t.Fatalf("moons = %+v", options.Moons)
	}
}

func TestParseZeroTierEndpointRejectsUnknownType(t *testing.T) {
	t.Parallel()
	var endpoint option.Endpoint
	err := json.UnmarshalContext(endpointParseContext(), []byte(`{"type":"tailscale","tag":"ts"}`), &endpoint)
	if err == nil {
		t.Fatal("expected unknown type error")
	}
}

func TestNewEndpointValidatesConfig(t *testing.T) {
	t.Parallel()
	logger := log.NewNOPFactory().Logger()
	ctx := context.Background()

	_, err := NewEndpoint(ctx, nil, logger, "zt-ep", option.ZeroTierEndpointOptions{})
	if err == nil {
		t.Fatal("expected missing network_id error")
	}

	_, err = NewEndpoint(ctx, nil, logger, "zt-ep", option.ZeroTierEndpointOptions{NetworkID: "not-a-network-id"})
	if err == nil {
		t.Fatal("expected invalid network_id error")
	}

	_, err = NewEndpoint(ctx, nil, logger, "zt-ep", option.ZeroTierEndpointOptions{
		NetworkID:      "0123456789abcdef",
		IdentitySecret: "not-an-identity",
	})
	if err == nil {
		t.Fatal("expected invalid identity_secret error")
	}

	_, err = NewEndpoint(ctx, nil, logger, "zt-ep", option.ZeroTierEndpointOptions{
		NetworkID: "0123456789abcdef",
		MTU:       1,
	})
	if err == nil {
		t.Fatal("expected invalid mtu error")
	}

	_, err = NewEndpoint(ctx, nil, logger, "zt-ep", option.ZeroTierEndpointOptions{
		NetworkID: "0123456789abcdef",
		Moons:     []option.ZeroTierMoonOptions{{World: "bad", Seed: "also-bad"}},
	})
	if err == nil {
		t.Fatal("expected invalid moon error")
	}
}
