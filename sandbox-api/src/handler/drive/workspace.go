package drive

import (
	"os"
	"strings"
)

// workspaceIDEnv holds the Blaxel workspace ID. Drive buckets are named after
// it (drv-{drive}-{workspace id}), so drives must read it and not
// BASETEN_SANDBOX_TEAM_ID, which is the Baseten team ID and differs.
const workspaceIDEnv = "BL_WORKSPACE_ID"

// infraWorkspaceID returns the lowercased Blaxel workspace ID, or "" when unset.
func infraWorkspaceID() string {
	return strings.ToLower(os.Getenv(workspaceIDEnv))
}
