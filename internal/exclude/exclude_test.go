package exclude

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/sungjunlee/aibris/internal/testutil"
	"github.com/sungjunlee/aibris/internal/types"
)

func evalPath(t *testing.T, path string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}

func TestMatcher_ExcludesPathUnderRoot(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	root := filepath.Join(home, "work")
	if err := os.MkdirAll(filepath.Join(root, "keep"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "secret"), 0755); err != nil {
		t.Fatal(err)
	}

	m := New([]Pattern{{Raw: filepath.Join(root, "secret"), Source: types.ExcludeSourceFlag}}, []string{evalPath(t, root)})

	if !m.Match(filepath.Join(root, "secret")) {
		t.Error("exact excluded path should match")
	}
	if !m.Match(filepath.Join(root, "secret", "nested")) {
		t.Error("descendant of excluded path should match")
	}
	if m.Match(filepath.Join(root, "keep")) {
		t.Error("sibling of excluded path must not match")
	}
	scopes := m.Scopes()
	if len(scopes) != 1 {
		t.Fatalf("scopes = %+v; want one honored scope", scopes)
	}
	if scopes[0].Count != 2 {
		t.Errorf("scope count = %d; want 2", scopes[0].Count)
	}
	if len(m.Rejected()) != 0 {
		t.Errorf("rejected = %+v; want none", m.Rejected())
	}
}

func TestMatcher_NoPatternsMatchesNothing(t *testing.T) {
	m := New(nil, []string{"/does/not/matter"})
	if m.Match("/does/not/matter/item") {
		t.Error("empty matcher must not match")
	}
	if len(m.Scopes()) != 0 || len(m.Rejected()) != 0 {
		t.Errorf("scopes/rejected = %+v/%+v; want empty", m.Scopes(), m.Rejected())
	}
}

func TestMatcher_AbsoluteOutsideRootRejected(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	root := filepath.Join(home, "work")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "target")
	if err := os.MkdirAll(outside, 0755); err != nil {
		t.Fatal(err)
	}

	m := New([]Pattern{
		{Raw: outside, Source: types.ExcludeSourceFlag},
	}, []string{evalPath(t, root)})

	if len(m.Scopes()) != 0 {
		t.Fatalf("scopes = %+v; want outside-root patterns rejected", m.Scopes())
	}
	rejected := m.Rejected()
	if len(rejected) != 1 {
		t.Fatalf("rejected = %+v; want 1", rejected)
	}
	for _, rejected := range rejected {
		if rejected.Reason != "outside scan roots" {
			t.Errorf("reason = %q; want outside scan roots", rejected.Reason)
		}
	}
	if m.Match(filepath.Join(outside, "nested")) {
		t.Error("rejected pattern must not match anything")
	}
}

func TestMatcher_HomePatternRejectedWhenRootIsNarrower(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	root := filepath.Join(home, "work")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}

	m := New([]Pattern{{Raw: "~", Source: types.ExcludeSourceFlag}}, []string{evalPath(t, root)})

	if len(m.Scopes()) != 0 || len(m.Rejected()) != 1 {
		t.Fatalf("scopes/rejected = %+v/%+v; want ~ outside a narrow root rejected", m.Scopes(), m.Rejected())
	}
}

func TestMatcher_PathTraversalCannotEscapeRoot(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	root := filepath.Join(home, "root")
	sibling := filepath.Join(home, "sibling")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(sibling, 0755); err != nil {
		t.Fatal(err)
	}
	traversal := root + string(filepath.Separator) + ".." + string(filepath.Separator) + "sibling"

	m := New([]Pattern{{Raw: traversal, Source: types.ExcludeSourceFlag}}, []string{evalPath(t, root)})

	if len(m.Scopes()) != 0 {
		t.Fatalf("scopes = %+v; want .. traversal outside root rejected", m.Scopes())
	}
	if len(m.Rejected()) != 1 {
		t.Fatalf("rejected = %+v; want 1", m.Rejected())
	}
	if m.Match(filepath.Join(sibling, "file")) {
		t.Error(".. traversal must not exclude sibling content outside the root")
	}
}

func TestMatcher_RelativePatternAnchoredAtRoot(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	root := filepath.Join(home, "work")
	secret := filepath.Join(root, "secret")
	if err := os.MkdirAll(secret, 0755); err != nil {
		t.Fatal(err)
	}

	m := New([]Pattern{{Raw: "secret", Source: types.ExcludeSourceIgnoreFile}}, []string{evalPath(t, root)})

	scopes := m.Scopes()
	if len(scopes) != 1 || scopes[0].Resolved != evalPath(t, secret) {
		t.Fatalf("scopes = %+v; want one scope resolved to %s", scopes, evalPath(t, secret))
	}
	if !m.Match(filepath.Join(secret, "nested")) {
		t.Error("root-anchored relative pattern should cover nested paths")
	}
}

func TestMatcher_MissingPathFallsBackToLexicalCleaning(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	root := filepath.Join(home, "work")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(root, "missing-dir")

	m := New([]Pattern{{Raw: missing, Source: types.ExcludeSourceFlag}}, []string{evalPath(t, root)})

	scopes := m.Scopes()
	// A nonexistent pattern falls back to lexical cleaning, but the deepest
	// existing ancestor is still symlink-resolved (e.g. /var -> /private/var on
	// macOS temp dirs), so the expected form matches canonicalize(missing).
	if len(scopes) != 1 || scopes[0].Resolved != canonicalize(missing) {
		t.Fatalf("scopes = %+v; want nonexistent pattern honored lexically (resolved %q)", scopes, canonicalize(missing))
	}
	if !m.Match(filepath.Join(missing, "deep")) {
		t.Error("nonexistent exclude scope should still cover discovered descendants")
	}
}

func TestMatcher_SymlinkInsideRootIsExcluded(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	root := filepath.Join(home, "root")
	target := filepath.Join(root, "target")
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	m := New([]Pattern{{Raw: link, Source: types.ExcludeSourceFlag}}, []string{evalPath(t, root)})

	scopes := m.Scopes()
	if len(scopes) != 1 || scopes[0].Resolved != evalPath(t, target) {
		t.Fatalf("scopes = %+v; want symlink scope resolved to its in-root target", scopes)
	}
	if !m.Match(target) {
		t.Error("exclude via symlink should cover the resolved target")
	}
	if !m.Match(link) {
		t.Error("exclude via symlink should cover the symlink path itself")
	}
}

func TestMatcher_SymlinkEscapingRootIsRejected(t *testing.T) {
	parent := t.TempDir()
	home := filepath.Join(parent, "home")
	root := filepath.Join(home, "root")
	outside := filepath.Join(parent, "outside", "secret")
	for _, dir := range []string{root, outside} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(root, "escape")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	m := New([]Pattern{
		{Raw: link, Source: types.ExcludeSourceFlag},
	}, []string{evalPath(t, root)})

	if len(m.Scopes()) != 0 {
		t.Fatalf("scopes = %+v; want escaping symlinks rejected", m.Scopes())
	}
	if len(m.Rejected()) != 1 {
		t.Fatalf("rejected = %+v; want 1", m.Rejected())
	}
	if m.Match(outside) || m.Match(filepath.Join(outside, "nested")) {
		t.Error("escaping symlink must not exclude outside-root content")
	}
}

func TestMatcher_ProtectMatchLiteralBracketPath(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	root := filepath.Join(home, "workspace")
	owner := filepath.Join(root, "project[2026]", "node_modules")
	sibling := filepath.Join(root, "sibling", "node_modules")
	for _, dir := range []string{owner, sibling} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	resolvedRoot := evalPath(t, root)

	m := New([]Pattern{{Raw: owner, Source: types.ExcludeSourceFlag}}, []string{resolvedRoot})
	if len(m.Rejected()) != 0 {
		t.Fatalf("rejected = %+v; want the existing bracket path honored", m.Rejected())
	}
	if !m.ProtectMatch(owner) {
		t.Fatal("ProtectMatch(owner) = false; want the literal bracket directory protected")
	}
	if m.ProtectMatch(sibling) {
		t.Fatal("ProtectMatch(sibling) = true; an unrelated sibling must stay unprotected")
	}

	// A character class that does not name an existing path stays a glob.
	for _, name := range []string{"project0", "project1"} {
		if err := os.MkdirAll(filepath.Join(root, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	globbed := New([]Pattern{{
		Raw:    filepath.Join(root, "project[01]"),
		Source: types.ExcludeSourceFlag,
	}}, []string{resolvedRoot})
	if len(globbed.Rejected()) != 0 || len(globbed.Scopes()) != 2 {
		t.Fatalf("scopes = %+v rejected = %+v; want two character-class matches", globbed.Scopes(), globbed.Rejected())
	}
	if !globbed.ProtectMatch(filepath.Join(root, "project0")) || !globbed.ProtectMatch(filepath.Join(root, "project1")) {
		t.Fatal("character-class glob stopped matching existing directories")
	}
	if globbed.ProtectMatch(owner) {
		t.Fatal("character-class glob matched the literal bracket directory")
	}
}

func TestMatcher_GlobPattern(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	root := filepath.Join(home, "work")
	for _, name := range []string{"keep", "tmp-a", "tmp-b"} {
		if err := os.MkdirAll(filepath.Join(root, name), 0755); err != nil {
			t.Fatal(err)
		}
	}

	m := New([]Pattern{{Raw: filepath.Join(root, "tmp-*"), Source: types.ExcludeSourceFlag}}, []string{evalPath(t, root)})

	scopes := m.Scopes()
	if len(scopes) != 2 {
		t.Fatalf("scopes = %+v; want two glob matches", scopes)
	}
	if !m.Match(filepath.Join(root, "tmp-a", "nested")) || !m.Match(filepath.Join(root, "tmp-b")) {
		t.Error("glob scopes should cover matched trees")
	}
	if m.Match(filepath.Join(root, "keep")) {
		t.Error("glob scope must not cover unmatched siblings")
	}
}

func TestIgnoreFilePatterns_UserFileAndRootFile(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	root := filepath.Join(home, "root")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}

	ignoreFile := UserIgnoreFile()
	if err := os.MkdirAll(filepath.Dir(ignoreFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ignoreFile, []byte("# per-user comment\n\n~/private\n  spaced  \n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(RootIgnoreFile(root), []byte("local-keep\n# root comment\n"), 0644); err != nil {
		t.Fatal(err)
	}

	patterns, err := IgnoreFilePatterns([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	var raws []string
	for _, pattern := range patterns {
		if pattern.Source != types.ExcludeSourceIgnoreFile {
			t.Errorf("pattern %q source = %q; want ignore-file", pattern.Raw, pattern.Source)
		}
		raws = append(raws, pattern.Raw)
	}
	want := []string{"~/private", "spaced", "local-keep"}
	if !reflect.DeepEqual(raws, want) {
		t.Errorf("patterns = %v; want %v", raws, want)
	}
}

func TestIgnoreFilePatterns_MissingFilesContributeNothing(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

	patterns, err := IgnoreFilePatterns([]string{home})
	if err != nil {
		t.Fatalf("missing ignore files returned error: %v", err)
	}
	if len(patterns) != 0 {
		t.Errorf("patterns = %+v; want none without ignore files", patterns)
	}
}

func TestIgnoreFilePatterns_UnreadableFileIsAnError(t *testing.T) {
	cases := []struct {
		name string
		path func(home, root string) string
	}{
		{name: "user ignore file", path: func(_, _ string) string { return UserIgnoreFile() }},
		{name: "root ignore file", path: func(_, root string) string { return RootIgnoreFile(root) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			testutil.SetHome(t, home)
			t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
			root := filepath.Join(home, "root")
			if err := os.MkdirAll(root, 0755); err != nil {
				t.Fatal(err)
			}
			// A directory in place of the file fails ReadFile on every platform.
			unreadable := tc.path(home, root)
			if err := os.MkdirAll(unreadable, 0755); err != nil {
				t.Fatal(err)
			}

			patterns, err := IgnoreFilePatterns([]string{root})
			if err == nil {
				t.Fatalf("patterns = %+v, err = nil; want an error for unreadable %s", patterns, unreadable)
			}
			if !strings.Contains(err.Error(), unreadable) {
				t.Errorf("error %q does not name the unreadable file %s", err, unreadable)
			}
			if patterns != nil {
				t.Errorf("patterns = %+v; want none alongside the error", patterns)
			}
		})
	}
}

func TestIgnoreFilePatterns_UnreadableRootFileDoesNotReturnPartialPatterns(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	root := filepath.Join(home, "root")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	userIgnore := UserIgnoreFile()
	if err := os.MkdirAll(filepath.Dir(userIgnore), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(userIgnore, []byte("~/private\n"), 0644); err != nil {
		t.Fatal(err)
	}
	rootIgnore := RootIgnoreFile(root)
	if err := os.MkdirAll(rootIgnore, 0755); err != nil {
		t.Fatal(err)
	}

	patterns, err := IgnoreFilePatterns([]string{root})
	if err == nil {
		t.Fatalf("patterns = %+v, err = nil; want error for unreadable %s", patterns, rootIgnore)
	}
	if !strings.Contains(err.Error(), rootIgnore) {
		t.Errorf("error %q does not name unreadable root ignore file %s", err, rootIgnore)
	}
	if patterns != nil {
		t.Errorf("patterns = %+v; want none alongside error even after reading user ignore file", patterns)
	}
}

func TestIgnoreFilePatterns_PermissionDeniedIsAnError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX file modes do not deny reads on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root bypasses file mode read checks")
	}
	home := t.TempDir()
	testutil.SetHome(t, home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	ignoreFile := UserIgnoreFile()
	if err := os.MkdirAll(filepath.Dir(ignoreFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ignoreFile, []byte("~/private\n"), 0o000); err != nil {
		t.Fatal(err)
	}

	patterns, err := IgnoreFilePatterns(nil)
	if !errors.Is(err, os.ErrPermission) {
		t.Fatalf("patterns = %+v, err = %v; want a permission error", patterns, err)
	}
}

func TestIgnoreFilePatterns_TrimsCRLFLines(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	ignoreFile := UserIgnoreFile()
	if err := os.MkdirAll(filepath.Dir(ignoreFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ignoreFile, []byte("# comment\r\n~/private\r\n\r\nlocal-keep\r\n"), 0644); err != nil {
		t.Fatal(err)
	}

	patterns, err := IgnoreFilePatterns(nil)
	if err != nil {
		t.Fatal(err)
	}
	var raws []string
	for _, pattern := range patterns {
		raws = append(raws, pattern.Raw)
	}
	if want := []string{"~/private", "local-keep"}; !reflect.DeepEqual(raws, want) {
		t.Errorf("patterns = %q; want %q", raws, want)
	}
}

func TestUserIgnoreFile_FallsBackToHomeConfigWithoutXDG(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	t.Setenv("XDG_CONFIG_HOME", "")

	want := filepath.Join(home, ".config", "aibris", "ignore")
	if got := UserIgnoreFile(); got != want {
		t.Errorf("UserIgnoreFile() = %q; want %q", got, want)
	}
}

func TestMatcher_ProtectMatchAncestorAndDescendant(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	root := filepath.Join(home, "work")
	owner := filepath.Join(root, "e89b")
	nested := filepath.Join(owner, "tamgu_note")
	sibling := filepath.Join(root, "other")
	caches := filepath.Join(root, "gradle", "caches")
	daemon := filepath.Join(root, "gradle", "daemon")
	for _, dir := range []string{nested, sibling, caches, daemon} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	resolvedRoot := evalPath(t, root)

	tests := []struct {
		name          string
		protect       string
		item          string
		wantProtect   bool
		wantDiscovery bool
	}{
		{name: "nested checkout protects outer owner", protect: nested, item: owner, wantProtect: true, wantDiscovery: false},
		{name: "protecting the owner path itself", protect: owner, item: owner, wantProtect: true, wantDiscovery: true},
		{name: "item descendant of protect path", protect: owner, item: nested, wantProtect: true, wantDiscovery: true},
		{name: "gradle-like siblings are not auto-protected", protect: daemon, item: caches, wantProtect: false, wantDiscovery: false},
		{name: "unrelated sibling is not protected", protect: nested, item: sibling, wantProtect: false, wantDiscovery: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New([]Pattern{{Raw: tt.protect, Source: types.ExcludeSourceFlag}}, []string{resolvedRoot})
			if got := m.ProtectMatch(tt.item); got != tt.wantProtect {
				t.Errorf("ProtectMatch(%s) = %v; want %v", tt.item, got, tt.wantProtect)
			}
			discovery := New([]Pattern{{Raw: tt.protect, Source: types.ExcludeSourceFlag}}, []string{resolvedRoot})
			if got := discovery.Match(tt.item); got != tt.wantDiscovery {
				t.Errorf("Match(%s) = %v; want %v (discovery-hide must not ancestor-match)", tt.item, got, tt.wantDiscovery)
			}
		})
	}
}

func TestMatcher_ProtectMatchOutsideRootRejected(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	root := filepath.Join(home, "work")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "cwd")
	if err := os.MkdirAll(outside, 0755); err != nil {
		t.Fatal(err)
	}

	m := New([]Pattern{{Raw: outside, Source: types.ExcludeSourceFlag}}, []string{evalPath(t, root)})
	if len(m.Scopes()) != 0 {
		t.Fatalf("scopes = %+v; want outside-root protect-path rejected", m.Scopes())
	}
	if len(m.Rejected()) != 1 || m.Rejected()[0].Reason != "outside scan roots" {
		t.Fatalf("rejected = %+v; want outside scan roots", m.Rejected())
	}
	if m.ProtectMatch(root) || m.ProtectMatch(outside) {
		t.Error("rejected protect-path must not protect anything")
	}
}

func TestMatcher_ProtectMatchDarwinSymlinkMissingLeaf(t *testing.T) {
	tmp := t.TempDir()
	linkParent := filepath.Join(tmp, "private")
	if err := os.MkdirAll(linkParent, 0755); err != nil {
		t.Fatal(err)
	}
	realDir := filepath.Join(linkParent, "real")
	if err := os.MkdirAll(realDir, 0755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(linkParent, "var")
	if err := os.Symlink(realDir, alias); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	aliasRoot := filepath.Join(alias, "work")
	owner := filepath.Join(aliasRoot, "e89b")
	if err := os.MkdirAll(owner, 0755); err != nil {
		t.Fatal(err)
	}
	nestedMissing := filepath.Join(owner, "tamgu_note")
	resRoot, err := filepath.EvalSymlinks(aliasRoot)
	if err != nil {
		t.Fatal(err)
	}

	m := New([]Pattern{{Raw: nestedMissing, Source: types.ExcludeSourceFlag}}, []string{resRoot})
	if !m.ProtectMatch(owner) {
		t.Error("missing nested checkout under a Darwin-style symlink prefix must protect the outer owner")
	}
	if m.Match(owner) {
		t.Error("discovery-hide Match must not ancestor-match the owner from a nested protect path")
	}
	if !m.ProtectMatch(nestedMissing) {
		t.Error("non-existent descendant under a symlinked prefix should still protect-match")
	}
}
