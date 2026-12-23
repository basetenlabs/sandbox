package tests

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/basetenlabs/sandbox/sandbox-api/integration_tests/common"
	"github.com/stretchr/testify/require"
)

func TestDetachDriveNotMounted(t *testing.T) {
	for name, path := range map[string]string{
		"missing path":    "/drives/mount/tmp/never-mounted-drive",
		"plain directory": "/drives/mount/tmp",
	} {
		t.Run(name, func(t *testing.T) {
			resp, err := common.MakeRequest(http.MethodDelete, path, nil)
			require.NoError(t, err)
			defer resp.Body.Close()
			require.Equal(t, http.StatusNotFound, resp.StatusCode)
		})
	}
}

// TestMountStartsBlfsWithSmallReadCache checks the read cache size blfs is
// started with: blfs fallocates it in full on the root tmpfs, so it is guest
// memory taken by every mount. A stand-in blfs records its arguments; the test
// needs to share a host with the API, and skips where a real blfs is installed.
func TestMountStartsBlfsWithSmallReadCache(t *testing.T) {
	const blfs = "/usr/local/bin/blfs"
	if _, err := os.Stat(blfs); err == nil {
		t.Skip("a real blfs is installed, not replacing it")
	}
	argsFile := filepath.Join(os.TempDir(), fmt.Sprintf("fake-blfs-args-%d", os.Getpid()))
	script := filepath.Join(t.TempDir(), "blfs")
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\necho \"$@\" > "+argsFile+"\nexit 1\n"), 0o755))
	install := exec.Command("install", "-D", "-m", "0755", script, blfs)
	remove := exec.Command("rm", "-f", blfs, argsFile)
	if os.Geteuid() != 0 {
		// CI runs the tests unprivileged but with passwordless sudo.
		install = exec.Command("sudo", append([]string{"-n"}, install.Args...)...)
		remove = exec.Command("sudo", append([]string{"-n"}, remove.Args...)...)
	}
	if out, err := install.CombinedOutput(); err != nil {
		t.Skipf("cannot install a stand-in blfs: %v: %s", err, out)
	}
	defer remove.Run()

	resp, err := common.MakeRequest(http.MethodPost, "/drives/mount", map[string]any{
		"driveName": "read-cache-test",
		"mountPath": "/tmp/read-cache-test-drive",
	})
	require.NoError(t, err)
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if strings.Contains(string(body), "environment variable not set") {
		t.Skipf("the API has no workspace ID, so it never starts blfs: %s", body)
	}
	// The stand-in exits at once, so the mount itself fails.
	require.Equal(t, http.StatusInternalServerError, resp.StatusCode, string(body))

	args, err := os.ReadFile(argsFile)
	require.NoError(t, err, "blfs was not started: %s", body)
	require.Contains(t, strings.Fields(string(args)), "-cacheCapacityMB=32")
}
