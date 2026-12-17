package cleaner

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sungjunlee/aibris/internal/types"
)

func TestAuditTargetSetExclusionReasons(t *testing.T) {
	root := t.TempDir()
	ownerPath := filepath.Join(root, "owner")
	childPath := filepath.Join(ownerPath, "child")
	if err := os.MkdirAll(childPath, 0o700); err != nil {
		t.Fatal(err)
	}
	owner := types.DebrisInfo{
		Category: types.CategoryNodeModules,
		Tool:     types.ToolNodeModules,
		ID:       "owner",
		Path:     ownerPath,
	}
	set := NewAuditTargetSet([]types.DebrisInfo{owner, owner})
	first := set.Consume(owner)
	second := set.Consume(owner)
	if !first || !second {
		t.Fatal("duplicate target keys were not consumable twice")
	}
	if set.Consume(owner) {
		t.Fatal("consumed target was consumable again")
	}

	onlyOwner := NewAuditTargetSet([]types.DebrisInfo{owner})
	tests := []struct {
		name string
		path string
		want CleanAuditReason
	}{
		{name: "missing path", path: filepath.Join(root, "missing"), want: CleanReasonMissingPath},
		{name: "empty path", path: "", want: CleanReasonMissingPath},
		{name: "duplicate path", path: ownerPath, want: CleanReasonDuplicatePath},
		{name: "nested path", path: childPath, want: CleanReasonNestedTarget},
		{name: "containing path", path: root, want: CleanReasonOverlapTarget},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := types.DebrisInfo{Category: types.CategoryNodeModules, Tool: types.ToolNodeModules, ID: tt.name, Path: tt.path}
			if got := onlyOwner.ExclusionReason(item); got != tt.want {
				t.Fatalf("ExclusionReason(%q) = %q; want %q", tt.path, got, tt.want)
			}
		})
	}
}

func TestAgeDisplayFormatsPolicyDurations(t *testing.T) {
	tests := []struct {
		age  time.Duration
		want string
	}{
		{age: 0, want: "0d"},
		{age: time.Hour, want: "1h"},
		{age: 36 * time.Hour, want: "36h"},
		{age: 7 * 24 * time.Hour, want: "7d"},
		{age: 90 * time.Minute, want: "1h30m0s"},
	}
	for _, tt := range tests {
		if got := AgeDisplay(tt.age); got != tt.want {
			t.Errorf("AgeDisplay(%v) = %q; want %q", tt.age, got, tt.want)
		}
	}
}
