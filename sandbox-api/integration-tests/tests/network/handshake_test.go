//go:build linux

package tests

import (
	"io"
	"net"
	"net/http"
	"strings"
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
// skips the test where the API cannot create a TUN device.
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
	// Any other failure to set the tunnel up is a regression, not a skip.
	if resp.StatusCode == http.StatusInternalServerError && strings.Contains(string(body), "failed to create TUN device") {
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
	deadline := time.After(5 * time.Second)
	for seen < 3 {
		select {
		case <-initiations:
			seen++
		case <-deadline:
			t.Fatalf("got %d handshake initiations in 5 s, want at least 3", seen)
		}
	}
}
