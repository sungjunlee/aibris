package adapter

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sungjunlee/aibris/internal/testutil"
	"github.com/sungjunlee/aibris/internal/types"
)

func writeStripFixtureFile(t *testing.T, root, rel string, size int) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bytes.Repeat([]byte("x"), size), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestWorktreeAdapter_ScanReportsStrippableSeparatelyFromDeletable(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	checkout := filepath.Join(home, ".codex", "worktrees", "abc", "proj")
	createWorktreeGit(t, checkout, filepath.Join(home, "main-repo"), "abc")
	writeStripFixtureFile(t, checkout, "package.json", 16)
	writeStripFixtureFile(t, checkout, "node_modules/dep/index.js", 4096)
	writeStripFixtureFile(t, checkout, "android/build/out.bin", 8192)
	writeStripFixtureFile(t, checkout, "android/app/build/out.bin", 2048)
	writeStripFixtureFile(t, checkout, "ios/Pods/Manifest.lock", 512)
	writeStripFixtureFile(t, checkout, "src/main.kt", 100)

	results, err := (&WorktreeAdapter{}).Scan(context.Background(), types.ScanOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	r := results[0]

	canonicalCheckout := resolvedExistingPath(checkout)
	wantPaths := []string{
		filepath.Join(canonicalCheckout, "node_modules"),
		filepath.Join(canonicalCheckout, "android", "build"),
		filepath.Join(canonicalCheckout, "android", "app", "build"),
		filepath.Join(canonicalCheckout, "ios", "Pods"),
	}
	if !reflect.DeepEqual(r.StrippablePaths, wantPaths) {
		t.Fatalf("StrippablePaths = %v; want %v", r.StrippablePaths, wantPaths)
	}
	if min := int64(4096 + 8192 + 2048 + 512); r.StrippableBytes < min {
		t.Errorf("StrippableBytes = %d; want at least %d", r.StrippableBytes, min)
	}
	if r.Size <= r.StrippableBytes {
		t.Errorf("deletable Size = %d must exceed strippable bytes %d", r.Size, r.StrippableBytes)
	}
}

func TestWorktreeAdapter_StripInventoryDirectWorktree(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	checkout := filepath.Join(home, "worktrees", "direct")
	createWorktreeGit(t, checkout, filepath.Join(home, "main-repo"), "direct")
	writeStripFixtureFile(t, checkout, "yarn.lock", 8)
	writeStripFixtureFile(t, checkout, "node_modules/dep/index.js", 4096)

	results, err := (&WorktreeAdapter{}).Scan(context.Background(), types.ScanOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	want := filepath.Join(resolvedExistingPath(checkout), "node_modules")
	if !reflect.DeepEqual(results[0].StrippablePaths, []string{want}) {
		t.Fatalf("StrippablePaths = %v; want [%s]", results[0].StrippablePaths, want)
	}
	if results[0].StrippableBytes <= 0 {
		t.Errorf("StrippableBytes = %d; want > 0", results[0].StrippableBytes)
	}
}

func TestWorktreeAdapter_StripInventoryPythonVenvFlutterAndNestedNodeModules(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	checkout := filepath.Join(home, ".codex", "worktrees", "multi", "proj")
	createWorktreeGit(t, checkout, filepath.Join(home, "main-repo"), "multi")
	writeStripFixtureFile(t, checkout, "pyproject.toml", 8)
	writeStripFixtureFile(t, checkout, ".venv/lib/python/site.py", 4096)
	writeStripFixtureFile(t, checkout, "pubspec.yaml", 8)
	writeStripFixtureFile(t, checkout, "build/app.dill", 2048)
	writeStripFixtureFile(t, checkout, "functions/package.json", 16)
	writeStripFixtureFile(t, checkout, "functions/node_modules/dep/index.js", 1024)
	// Deeper than one child must stay out of inventory.
	writeStripFixtureFile(t, checkout, "apps/web/package.json", 16)
	writeStripFixtureFile(t, checkout, "apps/web/node_modules/dep/index.js", 512)

	results, err := (&WorktreeAdapter{}).Scan(context.Background(), types.ScanOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	canonicalCheckout := resolvedExistingPath(checkout)
	wantPaths := []string{
		filepath.Join(canonicalCheckout, ".venv"),
		filepath.Join(canonicalCheckout, "build"),
		filepath.Join(canonicalCheckout, "functions", "node_modules"),
	}
	if !reflect.DeepEqual(results[0].StrippablePaths, wantPaths) {
		t.Fatalf("StrippablePaths = %v; want %v", results[0].StrippablePaths, wantPaths)
	}
	if min := int64(4096 + 2048 + 1024); results[0].StrippableBytes < min {
		t.Errorf("StrippableBytes = %d; want at least %d", results[0].StrippableBytes, min)
	}
}

func TestWorktreeAdapter_StripInventoryRequiresMarkersAndFixedPositions(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	checkout := filepath.Join(home, ".codex", "worktrees", "def", "proj")
	createWorktreeGit(t, checkout, filepath.Join(home, "main-repo"), "def")
	// No JS manifest: node_modules must not be inventoried.
	writeStripFixtureFile(t, checkout, "node_modules/dep/index.js", 4096)
	// A node_modules at a non-fixed depth must not be discovered.
	writeStripFixtureFile(t, checkout, "sub/dir/node_modules/index.js", 4096)
	// An android dir without build output contributes nothing.
	writeStripFixtureFile(t, checkout, "android/src/Main.kt", 10)

	results, err := (&WorktreeAdapter{}).Scan(context.Background(), types.ScanOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].StrippableBytes != 0 || len(results[0].StrippablePaths) != 0 {
		t.Fatalf("unexpected strippable inventory: %d %v",
			results[0].StrippableBytes, results[0].StrippablePaths)
	}
}

func TestWorktreeAdapter_StripInventoryDoesNotFollowSymlinks(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	checkout := filepath.Join(home, ".codex", "worktrees", "links", "proj")
	createWorktreeGit(t, checkout, filepath.Join(home, "main-repo"), "links")
	writeStripFixtureFile(t, checkout, "package.json", 10)
	outsideAndroid := filepath.Join(home, "shared-android")
	writeStripFixtureFile(t, outsideAndroid, "build/out.bin", 4096)
	outsideModules := filepath.Join(home, "shared-node-modules")
	writeStripFixtureFile(t, outsideModules, "dep/index.js", 4096)
	if err := os.Symlink(outsideAndroid, filepath.Join(checkout, "android")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if err := os.Symlink(outsideModules, filepath.Join(checkout, "node_modules")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	// A real ios/ with a symlinked intermediate: ios/Pods is fine to inventory
	// only if no component on the way is a symlink.
	outsideIOS := filepath.Join(home, "shared-ios-build")
	writeStripFixtureFile(t, outsideIOS, "out.bin", 4096)
	writeStripFixtureFile(t, checkout, "ios/Pods/pod.txt", 10)
	if err := os.Symlink(outsideIOS, filepath.Join(checkout, "ios", "build")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	results, err := (&WorktreeAdapter{}).Scan(context.Background(), types.ScanOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	got := results[0].StrippablePaths
	want := string(filepath.Separator) + filepath.Join("proj", "ios", "Pods")
	if len(got) != 1 || !strings.HasSuffix(got[0], want) {
		t.Fatalf("StrippablePaths = %v; want only the real ios/Pods", got)
	}
}

func TestWorktreeAdapter_StripInventorySkipsOrphanedUnits(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	checkout := filepath.Join(home, ".codex", "worktrees", "orphaned", "proj")
	os.MkdirAll(checkout, 0755)
	content := "gitdir: " + filepath.Join(home, "gone", ".git", "worktrees", "orphaned") + "\n"
	os.WriteFile(filepath.Join(checkout, ".git"), []byte(content), 0644)
	writeStripFixtureFile(t, checkout, "package.json", 16)
	writeStripFixtureFile(t, checkout, "node_modules/dep/index.js", 4096)

	results, err := (&WorktreeAdapter{}).Scan(context.Background(), types.ScanOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Status != types.WorktreeOrphaned {
		t.Fatalf("Status = %q; want orphaned", results[0].Status)
	}
	if results[0].StrippableBytes != 0 || len(results[0].StrippablePaths) != 0 {
		t.Fatalf("orphaned unit must carry no strippable inventory: %d %v",
			results[0].StrippableBytes, results[0].StrippablePaths)
	}
}
