package cleaner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sungjunlee/aibris/internal/types"
)

func TestPhysicalInventoryCountsNestedAliasesOnce(t *testing.T) {
	root := t.TempDir()
	owner := filepath.Join(root, "848f")
	nested := filepath.Join(owner, "proj")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatal(err)
	}
	items := []types.DebrisInfo{
		{ID: "a", Path: owner, Size: 400, Category: types.CategoryWorktree},
		{ID: "b", Path: owner, Size: 400, Category: types.CategoryWorktree},
		{ID: "c", Path: owner, Size: 400, Category: types.CategoryWorktree},
		{ID: "nested", Path: nested, Size: 50, Category: types.CategoryNodeModules},
	}

	units := PhysicalInventory(items)
	if len(units) != 1 {
		t.Fatalf("physical units = %d; want 1 outer owner", len(units))
	}
	if units[0].Path != owner || units[0].Size != 400 {
		t.Fatalf("physical unit = %+v; want owner path and 400 bytes", units[0])
	}
}

func TestPhysicalInventoryKeepsUnkeyedRows(t *testing.T) {
	items := []types.DebrisInfo{
		{ID: "a", Size: 10},
		{ID: "b", Size: 20},
	}
	units := PhysicalInventory(items)
	if len(units) != 2 {
		t.Fatalf("unkeyed units = %d; want 2", len(units))
	}
}

func TestFilterTargetsWithoutScanEvidenceFailsClosedWithoutIdentity(t *testing.T) {
	missingIdentity := types.DebrisInfo{
		Category:                 types.CategoryBuildCache,
		Tool:                     types.ToolBuildCache,
		ID:                       "required-missing",
		Path:                     "/aibris-test-home/cache/missing",
		ScanPathEvidenceRequired: true,
	}
	presentIdentity := types.DebrisInfo{
		Category:                 types.CategoryBuildCache,
		Tool:                     types.ToolBuildCache,
		ID:                       "required-present",
		Path:                     "/aibris-test-home/cache/present",
		ScanPathEvidenceRequired: true,
		ScanPathIdentity:         "1:2",
	}
	notRequired := types.DebrisInfo{
		Category: types.CategoryNodeModules,
		Tool:     types.ToolNodeModules,
		ID:       "not-required",
		Path:     "/aibris-test-home/project/node_modules",
	}

	filtered, protections := FilterTargetsWithoutScanEvidence(
		[]types.DebrisInfo{missingIdentity, presentIdentity, notRequired},
	)
	if len(filtered) != 2 || filtered[0].ID != presentIdentity.ID || filtered[1].ID != notRequired.ID {
		t.Fatalf("filtered targets = %+v; want present and not-required targets", filtered)
	}
	if len(protections) != 1 || protections[AuditItemKey(missingIdentity)] != CleanReasonScanEvidenceUnavailable {
		t.Fatalf("protections = %+v; want scan evidence refusal for %q",
			protections, AuditItemKey(missingIdentity))
	}
}
