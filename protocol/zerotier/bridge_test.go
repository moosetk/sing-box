//go:build with_zerotier

package zerotier

import (
	"bytes"
	"context"
	"net/netip"
	"path/filepath"
	"testing"
	"time"

	"github.com/metacubex/zerotier-go"
	"github.com/metacubex/zerotier-go/iplink"
	"github.com/sagernet/sing-box/log"
)

const testNetworkID = uint64(0x0123456789abcdef)

type recordingFrameSender struct {
	address zerotier.Address
}

func (s *recordingFrameSender) Address() zerotier.Address { return s.address }

func (s *recordingFrameSender) SendFrame(uint64, zerotier.MAC, uint16, []byte) error {
	return nil
}

func TestFormatHelpers(t *testing.T) {
	t.Parallel()
	if got := formatNetworkID(testNetworkID); got != "0123456789abcdef" {
		t.Fatalf("formatNetworkID = %q", got)
	}
	if got := formatAssignedAddresses(nil); got != "(none)" {
		t.Fatalf("empty assigned = %q", got)
	}
	assigned := []netip.Prefix{
		netip.MustParsePrefix("10.144.0.10/16"),
		netip.MustParsePrefix("fd00:1234::10/64"),
	}
	if got := formatAssignedAddresses(assigned); got != "10.144.0.10/16, fd00:1234::10/64" {
		t.Fatalf("assigned = %q", got)
	}
	if got := formatRouteTable(nil); got != "(none)" {
		t.Fatalf("empty routes = %q", got)
	}
	routes := []zerotier.NetworkRoute{
		{Target: netip.MustParsePrefix("10.144.0.0/16")},
		{Target: netip.MustParsePrefix("192.168.10.0/24"), Via: netip.MustParseAddr("10.144.0.1")},
	}
	if got := formatRouteTable(routes); got != "10.144.0.0/16, 192.168.10.0/24 via 10.144.0.1" {
		t.Fatalf("routes = %q", got)
	}
}

func TestSplitAssignedAndLinkConfig(t *testing.T) {
	t.Parallel()
	v4, v6, inet4, inet6 := splitAssigned([]netip.Prefix{
		netip.MustParsePrefix("10.144.0.10/16"),
		netip.MustParsePrefix("fd00:1234::10/64"),
		netip.MustParsePrefix("10.144.0.11/16"),
	})
	if len(v4) != 2 || len(v6) != 1 || inet4.String() != "10.144.0.10" || inet6.String() != "fd00:1234::10" {
		t.Fatalf("splitAssigned v4=%v v6=%v inet4=%s inet6=%s", v4, v6, inet4, inet6)
	}
	endpoint := &Endpoint{acceptRoutes: false, mtuLimit: 1400}
	config := zerotier.NetworkConfigData{
		MTU:      2800,
		Assigned: []netip.Prefix{netip.MustParsePrefix("10.144.0.10/16")},
		Routes:   []zerotier.NetworkRoute{{Target: netip.MustParsePrefix("0.0.0.0/0")}},
	}
	if mtu := endpoint.effectiveMTU(config); mtu != 1400 {
		t.Fatalf("effectiveMTU = %d", mtu)
	}
	linkConfig := endpoint.linkConfig(config, 1400)
	if linkConfig.MTU != 1400 || linkConfig.Routes != nil {
		t.Fatalf("linkConfig = %+v", linkConfig)
	}
	endpoint.acceptRoutes = true
	linkConfig = endpoint.linkConfig(config, 1400)
	if len(linkConfig.Routes) != 1 {
		t.Fatalf("accept_routes should keep controller routes: %+v", linkConfig.Routes)
	}
}

func TestStateFSRejectsPathTraversal(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	store := newStateFS(context.Background(), directory)
	if _, err := store.resolve("../identity.secret"); err == nil {
		t.Fatal("expected traversal to be rejected")
	}
	path, err := store.resolve("identity.secret")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != directory || filepath.Base(path) != "identity.secret" {
		t.Fatalf("resolve path = %s", path)
	}
	if err = store.WriteFile("identity.secret", []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := store.Open("identity.secret")
	if err != nil {
		t.Fatal(err)
	}
	_ = file.Close()
	if err = store.Remove("identity.secret"); err != nil {
		t.Fatal(err)
	}
}

func TestEnqueueFrameCopiesPayload(t *testing.T) {
	t.Parallel()
	endpoint := &Endpoint{
		frameCh: make(chan zerotier.Frame, 1),
	}
	payload := []byte{0x45, 0x00, 0x00, 0x14}
	endpoint.enqueueFrame(zerotier.Frame{NetworkID: testNetworkID, EtherType: zerotier.EtherTypeIPv4, Payload: payload})
	payload[0] = 0xff
	frame := <-endpoint.frameCh
	if bytes.Equal(frame.Payload, payload) || !bytes.Equal(frame.Payload, []byte{0x45, 0x00, 0x00, 0x14}) {
		t.Fatalf("payload was not copied: %x", frame.Payload)
	}
}

func TestHandleFrameKeepsL2InIPLinkAndReturnsL3(t *testing.T) {
	t.Parallel()
	link, err := iplink.New(testNetworkID, &recordingFrameSender{address: zerotier.NewAddress(0x0f1b56d269)})
	if err != nil {
		t.Fatal(err)
	}
	if err = link.ApplyNetworkConfig(zerotier.NetworkConfigData{
		NetworkID: testNetworkID,
		Assigned:  []netip.Prefix{netip.MustParsePrefix("10.144.0.10/16")},
	}); err != nil {
		t.Fatal(err)
	}

	ipv4Payload := []byte{0x45, 0, 0, 20, 0, 0, 0, 0, 64, 1, 0, 0, 10, 144, 0, 1, 10, 144, 0, 10}
	packet, err := link.HandleFrame(zerotier.Frame{NetworkID: testNetworkID, EtherType: zerotier.EtherTypeIPv4, Payload: ipv4Payload})
	if err != nil || !bytes.Equal(packet, ipv4Payload) {
		t.Fatalf("IPv4 packet=%x err=%v", packet, err)
	}

	packet, err = link.HandleFrame(zerotier.Frame{NetworkID: testNetworkID + 1, EtherType: zerotier.EtherTypeIPv4, Payload: ipv4Payload})
	if err != nil || packet != nil {
		t.Fatalf("foreign network packet=%x err=%v", packet, err)
	}

	// ARP stays in iplink (L2). A short ARP payload should not be forwarded as L3.
	packet, err = link.HandleFrame(zerotier.Frame{NetworkID: testNetworkID, EtherType: zerotier.EtherTypeARP, Payload: make([]byte, 28)})
	if err != nil {
		t.Fatalf("ARP HandleFrame error: %v", err)
	}
	if len(packet) != 0 {
		t.Fatalf("ARP frame should not enter the L3 stack, packet=%x", packet)
	}
}

func TestProcessInboundFramesDeliversIPv4Only(t *testing.T) {
	t.Parallel()
	link, err := iplink.New(testNetworkID, &recordingFrameSender{address: zerotier.NewAddress(0x0f1b56d269)})
	if err != nil {
		t.Fatal(err)
	}
	if err = link.ApplyNetworkConfig(zerotier.NetworkConfigData{
		NetworkID: testNetworkID,
		Assigned:  []netip.Prefix{netip.MustParsePrefix("10.144.0.10/16")},
	}); err != nil {
		t.Fatal(err)
	}
	endpoint := &Endpoint{ipLink: link, logger: nopTestLogger()}
	ipv4Payload := []byte{0x45, 0, 0, 20, 0, 0, 0, 0, 64, 1, 0, 0, 10, 144, 0, 1, 10, 144, 0, 10}
	frames := []zerotier.Frame{
		{NetworkID: testNetworkID, EtherType: zerotier.EtherTypeIPv4, Payload: ipv4Payload},
		{NetworkID: testNetworkID, EtherType: zerotier.EtherTypeARP, Payload: make([]byte, 28)},
		{NetworkID: testNetworkID + 1, EtherType: zerotier.EtherTypeIPv4, Payload: ipv4Payload},
	}
	packets := endpoint.decodeInboundFrames(frames)
	if len(packets) != 1 || !bytes.Equal(packets[0], ipv4Payload) {
		t.Fatalf("decodeInboundFrames=%v", packets)
	}
}

func TestCloseStopsFrameAndConfigLoops(t *testing.T) {
	endpoint := &Endpoint{
		ctx:      context.Background(),
		frameCh:  make(chan zerotier.Frame, 1),
		configCh: make(chan zerotier.NetworkConfigData, 1),
	}
	endpoint.loopCtx, endpoint.loopCancel = context.WithCancel(context.Background())
	endpoint.workers.Add(2)
	go func() {
		defer endpoint.workers.Done()
		endpoint.runInboundFrames()
	}()
	go func() {
		defer endpoint.workers.Done()
		endpoint.runNetworkConfig()
	}()
	done := make(chan struct{})
	go func() {
		if err := endpoint.close(); err != nil {
			t.Errorf("close: %v", err)
		}
		// second close must not block
		if err := endpoint.close(); err != nil {
			t.Errorf("second close: %v", err)
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("close did not stop frame/config loops")
	}
}

func nopTestLogger() log.ContextLogger {
	return log.NewNOPFactory().Logger()
}
