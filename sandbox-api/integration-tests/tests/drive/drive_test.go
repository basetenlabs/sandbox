package tests

import (
	"net/http"
	"os"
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

// TestMountedDriveReadCacheSize needs a drive the sandbox under test may
// attach, so it only runs in a deployed sandbox: DRIVE_TEST_NAME names it.
func TestMountedDriveReadCacheSize(t *testing.T) {
	driveName := os.Getenv("DRIVE_TEST_NAME")
	if driveName == "" {
		t.Skip("DRIVE_TEST_NAME is not set: no drive to mount")
	}
	const mountPath = "/tmp/drive-read-cache-test"
	resp, err := common.MakeRequest(http.MethodPost, "/drives/mount", map[string]interface{}{
		"driveName": driveName,
		"mountPath": mountPath,
	})
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	defer func() {
		resp, err := common.MakeRequest(http.MethodDelete, "/drives/mount"+mountPath, nil)
		require.NoError(t, err)
		resp.Body.Close()
	}()

	// blfs fallocates the whole cache on the root tmpfs, so the flag it was
	// started with is the guest memory each mount takes.
	var process map[string]interface{}
	resp, err = common.MakeRequestAndParse(http.MethodPost, "/process", map[string]interface{}{
		"command":           "sh -c \"cat /proc/[0-9]*/cmdline | tr '\\\\0' '\\\\n' | grep cacheCapacityMB\"",
		"cwd":               "/",
		"waitForCompletion": true,
	}, &process)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Contains(t, process["logs"], "-cacheCapacityMB=32\n")
}
