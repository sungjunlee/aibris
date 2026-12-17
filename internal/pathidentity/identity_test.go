package pathidentity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPathIdentityCapturesStableIdentityAndRejectsSymlinks(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "target.txt")
	if err := os.WriteFile(file, []byte("payload"), 0o600); err != nil {
		t.Fatal(err)
	}

	firstInfo, firstID, err := PathIdentity(file)
	if err != nil {
		t.Fatalf("PathIdentity(file) error = %v", err)
	}
	if firstInfo == nil || !firstInfo.Mode().IsRegular() || firstID == "" {
		t.Fatalf("PathIdentity(file) = %+v, %q; want regular file identity", firstInfo, firstID)
	}
	secondInfo, secondID, err := PathIdentity(file)
	if err != nil {
		t.Fatalf("second PathIdentity(file) error = %v", err)
	}
	if secondID != firstID || !os.SameFile(firstInfo, secondInfo) {
		t.Fatalf("repeated identity = %q/%q; want stable identity", firstID, secondID)
	}

	dir := filepath.Join(root, "directory")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	dirInfo, dirID, err := PathIdentity(dir)
	if err != nil {
		t.Fatalf("PathIdentity(dir) error = %v", err)
	}
	if dirInfo == nil || !dirInfo.IsDir() || dirID == "" {
		t.Fatalf("PathIdentity(dir) = %+v, %q; want directory identity", dirInfo, dirID)
	}

	if _, id, err := PathIdentity(filepath.Join(root, "missing")); err == nil || id != "" {
		t.Fatalf("PathIdentity(missing) = %q, %v; want error and empty identity", id, err)
	}

	link := filepath.Join(root, "link")
	if err := os.Symlink(file, link); err != nil {
		t.Logf("symlinks unavailable: %v", err)
		return
	}
	if _, id, err := PathIdentity(link); err == nil || id != "" || !strings.Contains(err.Error(), "symbolic-link") {
		t.Fatalf("PathIdentity(symlink) = %q, %v; want symbolic-link refusal", id, err)
	}
}
