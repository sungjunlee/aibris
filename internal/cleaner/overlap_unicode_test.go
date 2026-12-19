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
	if got := NewPathComparisons().EqualOrContains(parent, alias); got != want {
		t.Errorf("inclusive missing alias = %v, want %v", got, want)
	}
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
			paths := NewPathComparisons()
			if paths.EqualOrContains(first, second) != alias || paths.EqualOrContains(first, child) != alias {
				t.Fatalf("inclusive containment disagrees with SameFile = %v", alias)
			}
			checkAliasTargets(t, first, second, alias)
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

func checkAliasTargets(t *testing.T, first, second string, alias bool) {
	t.Helper()
	owner := types.DebrisInfo{Path: first, Category: types.CategoryWorktree, Status: types.WorktreeOrphaned, Size: 10}
	other := types.DebrisInfo{Path: second, Category: types.CategoryWorktree, Status: types.WorktreeActive, Size: 20}
	wantCount := 2
	wantReason := CleanReasonMissingPath
	if alias {
		wantCount = 1
		wantReason = CleanReasonDuplicatePath
	}
	for _, items := range [][]types.DebrisInfo{{owner, other}, {other, owner}} {
		got := NormalizeTargets(items)
		if len(got) != wantCount || alias && got[0].Status != types.WorktreeActive {
			t.Fatalf("normalized targets = %+v, alias = %v", got, alias)
		}
		filtered, _ := ApplyPhysicalOwnerSafety(items, []types.DebrisInfo{owner}, false)
		if (len(filtered) == 0) != alias {
			t.Errorf("active worktree protection disagrees with alias = %v", alias)
		}
	}
	if got := NewAuditTargetSet([]types.DebrisInfo{owner}).ExclusionReason(other); got != wantReason {
		t.Errorf("audit reason = %q, want %q", got, wantReason)
	}
	plan, err := BuildUnifiedCleanupPlan(t.Context(), []CleanupPlanCandidate{
		{Item: owner, Selection: CleanupPlanSelected},
		{Item: other, Selection: CleanupPlanLocked},
	}, CleanupPlanEvidence{})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Targets) != wantCount || len(plan.Components) != wantCount || len(plan.SelectedPhysicalTargets()) != wantCount-1 {
		t.Fatalf("unexpected physical grouping for alias = %v: %+v", alias, plan.Components)
	}
	if alias && plan.Rows[0].Relation != CleanupPlanRelationExact && plan.Rows[1].Relation != CleanupPlanRelationExact {
		t.Error("expected an exact alias row")
	}
}

func TestOverlapHardLinkedFileTargets(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	first := filepath.Join(home, "café.log")
	if err := os.WriteFile(first, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"other.log", "CAFÉ.log", "cafe\u0301.log"} {
		t.Run(name, func(t *testing.T) {
			second := filepath.Join(home, name)
			err := os.Link(first, second)
			// A filesystem that resolves this spelling to the original
			// entry refuses to create a second link at that name.
			alias := os.IsExist(err)
			if err != nil && !alias {
				t.Fatal(err)
			}
			items := []types.DebrisInfo{{Path: first}, {Path: second}}
			want := 2
			if alias {
				want = 1
			}
			got := NormalizeTargets(items)
			if len(got) != want || !alias && (got[0].Path != first || got[1].Path != second) {
				t.Fatalf("normalized targets = %+v, want %d entries", got, want)
			}
			checkOverlapRefusal(t, first, second, true, OverlapSafetyProtectedExact)
			if _, ok := CleanupLogicalRelation(first, second); ok != alias {
				t.Errorf("logical exact relation = %v, want %v", ok, alias)
			}
			checkHardLinkAuditRows(t, got, first, second)
		})
	}
}

// Evidence rows stay with their own directory entry, while a hard-linked
// protecting entry still explains the owner's refusal.
func checkHardLinkAuditRows(t *testing.T, targets []types.DebrisInfo, first, second string) {
	t.Helper()
	plan := buildOverlapTestPlan(t, nil, targets, nil)
	for _, component := range BuildCleanupOverlapComponents(plan, defaultCleanupOverlapLogicalInputs(targets, nil)) {
		if len(component.LogicalRows) != 1 || component.LogicalRows[0].Item.Path != component.Owner.Path {
			t.Errorf("component %q rows = %+v, want only its owner", component.Owner.Path, component.LogicalRows)
		}
	}

	state := overlapAgentStateItem(second, types.EntryClassLive)
	owner := []types.DebrisInfo{{Path: first}}
	plan = buildOverlapTestPlan(t, []types.DebrisInfo{state}, owner, nil)
	components := BuildCleanupOverlapComponents(plan, defaultCleanupOverlapLogicalInputs(owner, []types.DebrisInfo{state}))
	if len(components) != 1 || len(components[0].LogicalRows) != 2 {
		t.Fatalf("refused hard-link component = %+v, want owner and protecting rows", components)
	}
}

func TestOverlapDifferentDepthAlias(t *testing.T) {
	home := t.TempDir()
	testutil.SetHome(t, home)
	owner := makeOverlapTestDir(t, filepath.Join(home, "outer", "deep", "owner"))
	link := filepath.Join(home, "short")
	if err := os.Symlink(owner, link); err != nil {
		t.Skip(err)
	}
	if !NewPathComparisons().StrictlyContains(owner, filepath.Join(link, "missing")) {
		t.Fatal("missed alias above the owner's lexical depth")
	}
}

func BenchmarkOverlapComparisons(b *testing.B) {
	home := b.TempDir()
	testutil.SetHome(b, home)
	a := filepath.Join(home, "a", "b", "c", "d", "owner")
	z := filepath.Join(home, "a", "b", "c", "d", "other")
	for _, path := range []string{a, z} {
		if err := os.MkdirAll(path, 0700); err != nil {
			b.Fatal(err)
		}
	}
	b.Run("logical", func(b *testing.B) {
		paths := NewPathComparisons()
		b.ReportAllocs()
		for b.Loop() {
			paths.LogicalRelation(a, z)
		}
	})
	b.Run("strict", func(b *testing.B) {
		paths := NewPathComparisons()
		b.ReportAllocs()
		for b.Loop() {
			paths.StrictlyContains(a, z)
		}
	})
}
