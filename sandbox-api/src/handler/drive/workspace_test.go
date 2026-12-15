package drive

import "testing"

// Drive buckets are named after the Blaxel workspace ID. Reading the Baseten
// team ID instead asks the filer for a bucket that is not the drive's, and the
// mount fails with "drive access denied".
func TestInfraWorkspaceIDReadsBlaxelWorkspace(t *testing.T) {
	t.Setenv("BL_WORKSPACE_ID", "AADKIA")
	t.Setenv("BASETEN_SANDBOX_TEAM_ID", "2qjjdjq")
	if got := infraWorkspaceID(); got != "aadkia" {
		t.Fatalf("infraWorkspaceID() = %q, want %q", got, "aadkia")
	}
}

func TestDriveNameStripsBlaxelWorkspaceSuffix(t *testing.T) {
	t.Setenv("BL_WORKSPACE_ID", "AADKIA")
	t.Setenv("BASETEN_SANDBOX_TEAM_ID", "2qjjdjq")
	if got := extractDriveNameFromInfraId("drv-mydrive-aadkia"); got != "mydrive" {
		t.Fatalf("extractDriveNameFromInfraId = %q, want %q", got, "mydrive")
	}
}
