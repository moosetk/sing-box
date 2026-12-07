//go:build with_zerotier

package zerotier

import (
	"context"
	"net"
	"net/netip"
	"strconv"
	"testing"

	M "github.com/sagernet/sing/common/metadata"
)

type ignorePortDialer struct{}

func (ignorePortDialer) DialContext(context.Context, string, M.Socksaddr) (net.Conn, error) {
	return nil, net.ErrClosed
}

func (ignorePortDialer) ListenPacket(ctx context.Context, destination M.Socksaddr) (net.PacketConn, error) {
	// Mimic sing-box DefaultDialer: ignore destination.Port and bind :0.
	return (&net.ListenConfig{}).ListenPacket(ctx, "udp4", "0.0.0.0:0")
}

func TestWireDialerListenPacketHonorsAddressPort(t *testing.T) {
	listener, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	wantedPort := listener.LocalAddr().(*net.UDPAddr).Port
	_ = listener.Close()

	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(wantedPort))
	conn, err := wireDialer{dialer: ignorePortDialer{}}.ListenPacket(context.Background(), "udp4", address, netip.AddrPort{})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	gotPort := conn.LocalAddr().(*net.UDPAddr).Port
	if gotPort != wantedPort {
		t.Fatalf("ListenPacket bound %d, want %d", gotPort, wantedPort)
	}
}
