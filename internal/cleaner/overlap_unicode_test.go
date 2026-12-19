package cleaner

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/sungjunlee/aibris/internal/testutil"
	"github.com/sungjunlee/aibris/internal/types"
)

func TestOverlapSpellingsEqual(t *testing.T) {
	for _, pair := range [][2]string{
		{"Library", "library"},
		{"café", "cafe\u0301"},
		{"한글", "\u1112\u1161\u11ab\u1100\u1173\u11af"},
		{"Å\u0323", "a\u0323\u030a"},
		{"Σ", "ς"},
	} {
		for _, platform := range []string{"darwin", "windows", "linux"} {
			if got := overlapSpellingsEqual(pair[0], pair[1], platform); got != (platform != "linux") {
				t.Errorf("%s: %q vs %q: equal = %v", platform, pair[0], pair[1], got)
			}
		}
	}
	for _, other := range []string{"cafe", "cafés", "ｃafé"} {
		if overlapSpellingsEqual("café", other, "darwin") {
			t.Errorf("unexpected alias %q", other)
		}
	}
}

func TestOverlapMissingPaths(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	parent := filepath.Join(home, "Library", "café")
	alias := filepath.Join(home, "library", "cafe\u0301")
	want := runtime.GOOS == "darwin" || runtime.GOOS == "windows"
	if PathContains(parent, alias) || PathContains(parent, filepath.Join(alias, "child")) != want {
		t.Errorf("missing path alias containment should be %v, excluding equality", want)
	}
	if PathContains(parent, parent+"s") {
		t.Error("sibling prefix treated as containment")
	}
}

func TestOverlapUnicodeIdentity(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	for _, tc := range []struct{ name, first, second string }{
		{"case", "Library", "library"},
		{"accent", "café", "cafe\u0301"},
		{"hangul", "한글", "\u1112\u1161\u11ab\u1100\u1173\u11af"},
		{"symlink", "real", "alias"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first := makeOverlapTestDir(t, filepath.Join(home, tc.first))
			second := filepath.Join(home, tc.second)
			if tc.name == "symlink" {
				if err := os.Symlink(first, second); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
			} else {
				makeOverlapTestDir(t, second)
			}
			a, err := os.Stat(first)
			if err != nil {
				t.Fatal(err)
			}
			b, err := os.Stat(second)
			if err != nil {
				t.Fatal(err)
			}
			alias := os.SameFile(a, b)
			child := makeOverlapTestDir(t, filepath.Join(second, "deep", "child"))
			if PathContains(first, second) || PathContains(first, child) != alias {
				t.Fatalf("strict containment disagrees with SameFile = %v", alias)
			}
			for _, check := range []struct {
				target, state string
				relation      OverlapSafetyRelation
				logical       CleanupOverlapRelation
				reason        OverlapSafetyReason
			}{
				{first, second, OverlapRelationExact, CleanupOverlapExact, OverlapSafetyProtectedExact},
				{first, child, OverlapRelationAgentStateDescendant, CleanupOverlapDescendant, OverlapSafetyProtectedDescendant},
				{child, first, OverlapRelationAgentStateAncestor, CleanupOverlapAncestor, OverlapSafetyProtectedAncestor},
			} {
				if got, ok := canonicalOverlapRelation(check.target, check.state); ok != alias || ok && got != check.relation {
					t.Errorf("%s: relation = %q, %v; alias = %v", check.relation, got, ok, alias)
				}
				if got, ok := CleanupLogicalRelation(check.target, check.state); ok != alias || ok && got != check.logical {
					t.Errorf("%s: logical = %q, %v; alias = %v", check.logical, got, ok, alias)
				}
				checkOverlapRefusal(t, check.target, check.state, alias, check.reason)
			}
			checkOverlapRefusal(t, first, filepath.Join(second, "missing"), alias, OverlapSafetyAmbiguousIdentity)
		})
	}
}

func checkOverlapRefusal(t *testing.T, target, state string, alias bool, reason OverlapSafetyReason) {
	t.Helper()
	plan := buildOverlapTestPlan(t, []types.DebrisInfo{overlapAgentStateItem(state, types.EntryClassLive)},
		[]types.DebrisInfo{{Path: target}}, nil)
	refusal := singleOverlapComponent(t, plan).Refusal
	if (refusal != nil) != alias || refusal != nil && refusal.Reason != reason {
		t.Errorf("%s: refusal = %v; alias = %v", reason, refusal, alias)
	}
}
