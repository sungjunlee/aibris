package scanreport

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sungjunlee/aibris/internal/types"
)

func TestStripEstimateFailsClosedOnGetwdError(t *testing.T) {
	items, _ := stripCWDTestFixture(t)
	sentinel := errors.New("getwd failed")
	got, err := stripEstimateWithGetwd(items, testPolicy(), func() (string, error) {
		return "", sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("err = %v; want %v", err, sentinel)
	}
	if got != 0 {
		t.Fatalf("Getwd error strip estimate = %d; want 0", got)
	}
}

func TestStripEstimateExcludesCurrentWorkingDirectory(t *testing.T) {
	items, base := stripCWDTestFixture(t)
	active := filepath.Join(base, "active")

	t.Chdir(active)
	got, err := StripEstimate(items, testPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Fatalf("cwd-inside strip = %d; want 0 (clean --strip would refuse)", got)
	}

	t.Chdir(base)
	got, err = StripEstimate(items, testPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if got != 2*1024*1024*1024 {
		t.Fatalf("outside cwd strip = %d; want 2 GiB", got)
	}
}

func stripCWDTestFixture(t *testing.T) ([]types.DebrisInfo, string) {
	t.Helper()
	base := t.TempDir()
	active := filepath.Join(base, "active")
	subtree := filepath.Join(active, "node_modules")
	if err := os.MkdirAll(subtree, 0o755); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-30 * 24 * time.Hour)
	items := []types.DebrisInfo{{
		ID: "active", Tool: types.ToolCodex, Category: types.CategoryWorktree,
		Status: types.WorktreeActive, Path: active, Size: 3 * 1024 * 1024 * 1024, ModTime: old,
		StrippableBytes: 2 * 1024 * 1024 * 1024,
		StrippablePaths: []string{subtree},
	}}
	return items, base
}
