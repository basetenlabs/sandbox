package tests

import (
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

// validationPortNumber is the port an upgrade starts the new binary on to
// validate it (process.ValidationPort).
const validationPortNumber = 19999

// liveInstancePort is the port the second instance of this test listens on.
const liveInstancePort = 18081

// startIsolatedInstance starts another copy of the API under test, with the
// isolation on, on port. It returns a stop function, also run at cleanup.
func startIsolatedInstance(t *testing.T, user string, port int) func() {
	t.Helper()
	binary := common.GetEnv("SANDBOX_API_BINARY", "/tmp/sandbox-api")
	_, err := os.Stat(binary)
	require.NoError(t, err, "SANDBOX_API_BINARY must point at the sandbox-api binary under test")

	dir := t.TempDir()
	logs, err := os.Create(filepath.Join(dir, "api.log"))
	require.NoError(t, err)
	cmd := exec.Command(binary, "-p", strconv.Itoa(port))
	cmd.Env = append(os.Environ(),
		"BASETEN_SANDBOX_API_ISOLATION=true",
		"BASETEN_SANDBOX_USER="+user,
		"SANDBOX_STATE_FILE="+filepath.Join(dir, "state.json"),
		"SANDBOX_LOG_DIR="+filepath.Join(dir, "logs"),
	)
	cmd.Stdout, cmd.Stderr = logs, logs
	require.NoError(t, cmd.Start())

	stopped := false
	stop := func() {
		if stopped {
			return
		}
		stopped = true
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		_ = logs.Close()
	}
	t.Cleanup(stop)

	url := "http://127.0.0.1:" + strconv.Itoa(port)
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(500 * time.Millisecond) {
		resp, err := http.Get(url + "/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return stop
			}
		}
	}
	log, _ := os.ReadFile(filepath.Join(dir, "api.log"))
	t.Fatalf("the API instance on port %d did not become healthy:\n%s", port, log)
	return stop
}

// An upgrade's validation instance is gone, and its rules are left behind: the
// next live instance drops the validation port's rules, or a workload could not
// serve on that port, and keeps its own port isolated.
func TestLiveInstanceDropsTheValidationPortsRules(t *testing.T) {
	user := requireIsolation(t)

	// A validation instance of a previous release, gone with its rules still in
	// the kernel: what an upgrade leaves when its validation ends.
	stopValidation := startIsolatedInstance(t, user, validationPortNumber)
	stopValidation()

	// Nothing serves the validation port any more, so this test does: the rules
	// decide whether a workload reaches it.
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})}
	listener, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(validationPortNumber))
	require.NoError(t, err)
	defer listener.Close()
	go func() { _ = server.Serve(listener) }()
	defer server.Close()

	require.Equal(t, noResponse, runProcess(t, probe("127.0.0.1:"+strconv.Itoa(validationPortNumber))),
		"a workload process reached the validation port while its rules were installed")

	// A live instance starting now drops the validation port's rules, and
	// isolates its own.
	stopLive := startIsolatedInstance(t, user, liveInstancePort)
	defer stopLive()

	require.Equal(t, strconv.Itoa(http.StatusOK), runProcess(t, probe("127.0.0.1:"+strconv.Itoa(validationPortNumber))),
		"a workload process cannot serve on the validation port once a live instance dropped its rules")
	require.Equal(t, noResponse, runProcess(t, probe("127.0.0.1:"+strconv.Itoa(liveInstancePort))),
		"a workload process reached the live instance")
}
