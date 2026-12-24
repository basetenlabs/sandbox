package tests

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/basetenlabs/sandbox/sandbox-api/integration_tests/common"
	"github.com/stretchr/testify/require"
)

const (
	// plantedStateFile is where releases before the proxy state fix kept the
	// state, and the one path any workload user can write.
	plantedStateFile = "/tmp/sandbox-api-proxy-state.json"
	// plantedProxyPort is the loopback port the planted state points the local
	// proxy at.
	plantedProxyPort = 49001
	// stateTestPort is the port the extra instance of this test listens on.
	stateTestPort = 18082
)

// The proxy state is read at startup and it names the file the local proxy
// sends upstream, so the state file and the API are started by this test rather
// than taken from the suite's API. A state file another user could have written
// must be ignored: no proxy, and no environment variable pointing at it.
func TestPlantedProxyStateFileIsIgnored(t *testing.T) {
	binary := common.GetEnv("SANDBOX_API_BINARY", "/tmp/sandbox-api")
	_, err := os.Stat(binary)
	require.NoError(t, err, "SANDBOX_API_BINARY must point at the sandbox-api binary under test")

	dir := t.TempDir()
	token := filepath.Join(dir, "token")
	require.NoError(t, os.WriteFile(token, []byte("planted"), 0600))
	state, err := json.Marshal(map[string]interface{}{
		"version": 2,
		"templates": []map[string]string{{
			"name":     "HTTP_PROXY",
			"template": "http://planted:{{file(" + token + ")}}@127.0.0.1:1",
			"filePath": token,
		}},
		"port": plantedProxyPort,
	})
	require.NoError(t, err)
	// A state file already there belongs to a sandbox-api from before the fix,
	// which keeps it for rollback: never overwrite or delete it.
	if _, err := os.Lstat(plantedStateFile); err == nil {
		t.Skipf("%s already exists: it belongs to a running sandbox-api", plantedStateFile)
	}
	require.NoError(t, os.WriteFile(plantedStateFile, state, 0666))
	require.NoError(t, os.Chmod(plantedStateFile, 0666))
	t.Cleanup(func() { _ = os.Remove(plantedStateFile) })

	logs, err := os.Create(filepath.Join(dir, "api.log"))
	require.NoError(t, err)
	defer logs.Close()
	cmd := exec.Command(binary, "-p", strconv.Itoa(stateTestPort))
	cmd.Env = append(os.Environ(),
		// No directive of the caller's own: only the state file could start a proxy.
		"HTTP_PROXY=", "HTTPS_PROXY=", "http_proxy=", "https_proxy=",
		// And none from the host's metadata document.
		"BASETEN_SANDBOX_METADATA_PATH="+filepath.Join(dir, "metadata"),
		"SANDBOX_STATE_FILE="+filepath.Join(dir, "state.json"),
		"SANDBOX_LOG_DIR="+filepath.Join(dir, "logs"),
	)
	cmd.Stdout, cmd.Stderr = logs, logs
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})

	baseURL := "http://127.0.0.1:" + strconv.Itoa(stateTestPort)
	healthy := false
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(500 * time.Millisecond) {
		resp, err := http.Get(baseURL + "/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				healthy = true
				break
			}
		}
	}
	if !healthy {
		log, _ := os.ReadFile(logs.Name())
		t.Fatalf("the API instance on port %d did not become healthy:\n%s", stateTestPort, log)
	}

	var process struct {
		Logs     string `json:"logs"`
		ExitCode int    `json:"exitCode"`
	}
	body, err := json.Marshal(map[string]interface{}{
		"command":           "printenv HTTP_PROXY; true",
		"waitForCompletion": true,
		"cwd":               "/tmp",
	})
	require.NoError(t, err)
	resp, err := http.Post(baseURL+"/process", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&process))

	require.NotContains(t, process.Logs, "localhost:"+strconv.Itoa(plantedProxyPort),
		"a planted state file wired the proxy")

	conn, err := net.DialTimeout("tcp", "127.0.0.1:"+strconv.Itoa(plantedProxyPort), 200*time.Millisecond)
	if err == nil {
		conn.Close()
		t.Fatal("a planted state file started the local proxy")
	}
}
