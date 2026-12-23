//go:build linux

package tests

import (
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/basetenlabs/sandbox/sandbox-api/integration_tests/common"
	"github.com/stretchr/testify/require"
)

// These tests watch the WireGuard handshakes the API sends, so they must share
// a host with it. A handshake initiation is a 148-byte message of type 1.
const handshakeInitiationSize = 148

func isHandshakeInitiation(payload []byte) bool {
	return len(payload) == handshakeInitiationSize && payload[0] == 1
}

// fakePeer listens where the tunnel's peer endpoint points and reports when
// each handshake initiation arrives. It never answers, so the handshake never
// completes.
func fakePeer(t *testing.T) (endpoint string, initiations <-chan time.Time) {
	t.Helper()
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	ch := make(chan time.Time, 64)
	go func() {
		buf := make([]byte, 2048)
		for {
			n, _, err := conn.ReadFromUDP(buf)
			if err != nil {
				return
			}
			if isHandshakeInitiation(buf[:n]) {
				ch <- time.Now()
			}
		}
	}()
	return conn.LocalAddr().String(), ch
}

// connectTunnel applies cfg and disconnects the tunnel when the test ends. It
// skips the test where the API cannot create a tunnel.
func connectTunnel(t *testing.T, cfg map[string]interface{}) {
	t.Helper()
	// A tunnel left by an earlier test would keep the interface and port.
	if resp, err := common.MakeRequest(http.MethodDelete, "/network/tunnel", nil); err == nil {
		resp.Body.Close()
	}
	resp, err := common.MakeRequest(http.MethodPut, "/network/tunnel/config", map[string]interface{}{
		"config": buildTunnelConfigBase64(cfg),
	})
	require.NoError(t, err)
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode == http.StatusInternalServerError {
		t.Skipf("the API cannot create a tunnel here: %s", body)
	}
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
	t.Cleanup(func() {
		if resp, err := common.MakeRequest(http.MethodDelete, "/network/tunnel", nil); err == nil {
			resp.Body.Close()
		}
	})
}

// TestTunnelRetriesFirstHandshakeEverySecond: a gateway that has not been told
// about the sandbox yet drops its first handshake. The API must resend it
// every second rather than wait for WireGuard's own 5 s retry.
func TestTunnelRetriesFirstHandshakeEverySecond(t *testing.T) {
	endpoint, initiations := fakePeer(t)
	cfg := validTunnelConfig()
	cfg["peer_endpoint"] = endpoint
	connectTunnel(t, cfg)

	seen := 0
	deadline := time.After(4 * time.Second)
	for seen < 3 {
		select {
		case <-initiations:
			seen++
		case <-deadline:
			t.Fatalf("got %d handshake initiations in 4 s, want at least 3", seen)
		}
	}
}

// TestTunnelRenewsSessionAfterStandby steps the wall clock ahead of the
// monotonic clock, which is what a resume from standby looks like to the
// sandbox. The next packet into the tunnel must start a new handshake at once,
// where WireGuard alone would wait out its 5 s handshake retry.
func TestTunnelRenewsSessionAfterStandby(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("stepping the clock needs root")
	}
	endpoint, initiations := fakePeer(t)
	cfg := validTunnelConfig()
	cfg["peer_endpoint"] = endpoint
	// A /24 gives the tunnel interface a connected route to send into.
	cfg["local_ip"] = "10.99.0.1/24"
	cfg["allowed_ips"] = []string{"10.99.0.0/24"}
	connectTunnel(t, cfg)

	// Wait for the fast first-handshake retries to end.
	var last time.Time
	for quiet := false; !quiet; {
		select {
		case last = <-initiations:
		case <-time.After(1500 * time.Millisecond):
			quiet = true
		}
	}
	require.False(t, last.IsZero(), "no handshake initiation at all")

	out, err := net.Dial("udp4", "10.99.0.2:9")
	require.NoError(t, err)
	defer out.Close()

	// Control: without a wake, a packet does not start a handshake this soon
	// after the previous one.
	_, err = out.Write([]byte("before"))
	require.NoError(t, err)
	select {
	case <-initiations:
		t.Fatal("a packet started a handshake without a wake")
	case <-time.After(500 * time.Millisecond):
	}

	const step = 3 * time.Second
	stepClock := func(d time.Duration) error {
		tv := syscall.NsecToTimeval(time.Now().Add(d).UnixNano())
		return syscall.Settimeofday(&tv)
	}
	if err := stepClock(step); err != nil {
		t.Skipf("cannot step the clock: %v", err)
	}
	defer stepClock(-step)

	_, err = out.Write([]byte("after"))
	require.NoError(t, err)
	select {
	case <-initiations:
	case <-time.After(1500 * time.Millisecond):
		t.Fatal("no new handshake within 1.5 s of the first packet after a wake")
	}
}

// TestTunnelFirstHandshakeIgnoresGuestRouteToEndpoint gives the guest an
// unreachable route covering the peer endpoint (workloads add 2000::/3 to stay
// off public IPv6). The first handshake must leave on the uplink straight
// away, through the pinned peer route, rather than fail and wait for a retry.
// route_all rewrites the default routes, so this only runs in a scratch
// network namespace: root, and no default route to lose.
func TestTunnelFirstHandshakeIgnoresGuestRouteToEndpoint(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	ip := func(args ...string) (string, error) {
		out, err := exec.Command("ip", args...).CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	for _, family := range []string{"-4", "-6"} {
		out, err := ip(family, "route", "show", "default")
		if err != nil {
			t.Skipf("ip is not usable: %v: %s", err, out)
		}
		if out != "" {
			t.Skip("the host has a default route: run this in a scratch network namespace")
		}
	}

	const peerIP = "2001:db8:2::1"
	setup := [][]string{
		{"link", "add", "sbxup0", "type", "veth", "peer", "name", "sbxup1"},
		{"link", "set", "sbxup0", "up"},
		{"link", "set", "sbxup1", "up"},
		{"-6", "addr", "add", "2001:db8:1::2/64", "dev", "sbxup0", "nodad"},
		{"-6", "neigh", "add", "2001:db8:1::1", "lladdr", "02:00:00:00:00:01", "dev", "sbxup0"},
		{"-6", "route", "add", "default", "via", "2001:db8:1::1", "dev", "sbxup0", "onlink"},
		{"-6", "route", "add", "unreachable", "2000::/3"},
	}
	t.Cleanup(func() {
		ip("-6", "route", "del", "unreachable", "2000::/3")
		ip("link", "del", "sbxup0")
	})
	for _, args := range setup {
		out, err := ip(args...)
		require.NoError(t, err, "ip %v: %s", args, out)
	}

	// Sniff the far end of the uplink for the handshake.
	htons := func(v uint16) uint16 { return v<<8 | v>>8 }
	fd, err := syscall.Socket(syscall.AF_PACKET, syscall.SOCK_RAW, int(htons(syscall.ETH_P_IPV6)))
	require.NoError(t, err)
	defer syscall.Close(fd)
	far, err := net.InterfaceByName("sbxup1")
	require.NoError(t, err)
	require.NoError(t, syscall.Bind(fd, &syscall.SockaddrLinklayer{Protocol: htons(syscall.ETH_P_IPV6), Ifindex: far.Index}))
	tv := syscall.NsecToTimeval(int64(100 * time.Millisecond))
	require.NoError(t, syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &tv))

	cfg := validTunnelConfig()
	cfg["peer_endpoint"] = "[" + peerIP + "]:51820"
	cfg["route_all"] = true
	start := time.Now()
	connectTunnel(t, cfg)

	// Ethernet (14) + IPv6 (40) + UDP (8) headers, then the WireGuard message.
	const ipv6, udp, payload = 14, 54, 62
	frame := make([]byte, 2048)
	for time.Since(start) < 3*time.Second {
		n, _, err := syscall.Recvfrom(fd, frame, 0)
		if err != nil || n < payload {
			continue
		}
		if frame[ipv6+6] == syscall.IPPROTO_UDP &&
			net.IP(frame[ipv6+24:ipv6+40]).Equal(net.ParseIP(peerIP)) &&
			binary.BigEndian.Uint16(frame[udp+2:]) == 51820 &&
			isHandshakeInitiation(frame[payload:n]) {
			// Sent after the pin, the handshake leaves as the device comes up.
			// Sent before it, it fails and the first retry is a second later.
			if took := time.Since(start); took > 700*time.Millisecond {
				t.Fatalf("first handshake reached the uplink after %s: it was sent before the peer route was pinned", took)
			}
			return
		}
	}
	t.Fatal("no handshake reached the uplink in 3 s")
}
