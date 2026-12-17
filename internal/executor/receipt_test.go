package executor_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/sungjunlee/aibris/internal/cleaner"
	"github.com/sungjunlee/aibris/internal/executor"
	"github.com/sungjunlee/aibris/internal/types"
	"github.com/sungjunlee/aibris/internal/worktree"
)

func TestPreparedReceiptObligationsAndFailures(t *testing.T) {
	item := types.DebrisInfo{Path: "/aibris-test-home/.claude/projects/one", Category: types.CategoryAgentState, Tool: types.ToolClaude}
	component := &cleaner.CleanupOverlapComponent{
		CanonicalPath: item.Path,
		Owner:         item,
		Obligations: []cleaner.AgentStateObligation{{
			Tool:       types.ToolClaude,
			EntryPath:  item.Path,
			ProviderID: "claude",
		}},
	}
	target := executor.PreparedExecutionTarget{Item: item, ReceiptTargetKey: "target-key", Component: component}

	receipt := executor.NewCleanUnitExecutionReceipt(target)
	if receipt.State != executor.ExecutionFailed {
		t.Fatalf("initial state = %q; want failed before execution", receipt.State)
	}
	if !reflect.DeepEqual(receipt.Target, item) || receipt.ReceiptTargetKey != "target-key" || receipt.Component != component {
		t.Fatalf("receipt did not carry prepared target identity: %+v", receipt)
	}
	if len(receipt.Obligations) != 1 {
		t.Fatalf("obligations = %+v; want one from component", receipt.Obligations)
	}
	got := receipt.Obligations[0]
	if got.Tool != types.ToolClaude || got.EntryPath != item.Path || got.ProviderID != "claude" || got.State != cleaner.AgentStateRevalidationNotAttempted {
		t.Fatalf("obligation = %+v; want not-attempted claude lineage", got)
	}

	safety := &cleaner.CleanupMutationSafety{Component: cleaner.OverlapSafetyComponent{
		Target: item,
		Obligations: []cleaner.AgentStateObligation{{
			Tool:       types.ToolCursor,
			EntryPath:  "/aibris-test-home/.cursor/projects/one",
			ProviderID: "cursor",
		}},
	}}
	safetyTarget := executor.PreparedExecutionTarget{Item: item, ReceiptTargetKey: "safety-key", MutationSafety: safety}
	safetyReceipt := executor.NewCleanUnitExecutionReceipt(safetyTarget)
	if len(safetyReceipt.Obligations) != 1 {
		t.Fatalf("safety obligations = %+v; want one from mutation safety", safetyReceipt.Obligations)
	}
	if got := safetyReceipt.Obligations[0]; got.Tool != types.ToolCursor || got.State != cleaner.AgentStateRevalidationNotAttempted {
		t.Fatalf("safety obligation = %+v; want not-attempted cursor lineage", got)
	}

	emptyReceipt := executor.NewCleanUnitExecutionReceipt(executor.PreparedExecutionTarget{Item: item, ReceiptTargetKey: "empty-key"})
	if len(emptyReceipt.Obligations) != 0 {
		t.Fatalf("obligations without component or safety = %+v; want none", emptyReceipt.Obligations)
	}

	item = types.DebrisInfo{Path: "/aibris-test-home/.claude/projects/two", Category: types.CategoryAgentState, Tool: types.ToolClaude}
	component = &cleaner.CleanupOverlapComponent{
		CanonicalPath: item.Path,
		Owner:         item,
		Obligations: []cleaner.AgentStateObligation{{
			Tool:       types.ToolClaude,
			EntryPath:  item.Path,
			ProviderID: "claude",
		}},
	}
	target = executor.PreparedExecutionTarget{Item: item, ReceiptTargetKey: "target-key", Component: component}
	cause := errors.New("revalidation failed")

	failed := executor.FailedPreparedCleanUnitReceipt(target, cause)
	if failed.State != executor.ExecutionFailed {
		t.Fatalf("failed state = %q; want failed", failed.State)
	}
	if failed.BlockingPath != item.Path || failed.BlockingReason != cause.Error() || failed.Error != cause.Error() {
		t.Fatalf("failed blocker = %q/%q error %q; want %q", failed.BlockingPath, failed.BlockingReason, failed.Error, item.Path)
	}
	if !errors.Is(failed.FailureCause, cause) {
		t.Fatalf("failure cause = %v; want original error chain", failed.FailureCause)
	}
	if len(failed.Obligations) != 1 || failed.Obligations[0].State != cleaner.AgentStateRevalidationNotAttempted {
		t.Fatalf("failed obligations = %+v; want not-attempted component obligation", failed.Obligations)
	}

	cancelled := executor.CancelledPreparedCleanUnitReceipt(target, cause)
	if cancelled.State != executor.ExecutionCancelled {
		t.Fatalf("cancelled state = %q; want cancelled", cancelled.State)
	}
	if !errors.Is(cancelled.FailureCause, cause) || cancelled.Error != cause.Error() || len(cancelled.Obligations) != 1 {
		t.Fatalf("cancelled receipt = %+v; want failed receipt evidence with cancelled state", cancelled)
	}
}

func TestOverlapValidationReceiptAndMutationState(t *testing.T) {
	receipt := executor.UnitExecutionReceipt{
		Obligations: []cleaner.AgentStateRevalidationOutcome{
			{Tool: types.ToolClaude, EntryPath: "/old/one", State: cleaner.AgentStateRevalidationPassed},
			{Tool: types.ToolCursor, EntryPath: "/old/two", State: cleaner.AgentStateRevalidationPassed},
		},
		BlockingPath:   "/old/blocking",
		BlockingReason: "old refusal",
	}
	validation := cleaner.OverlapSafetyValidation{
		Obligations: []cleaner.AgentStateRevalidationOutcome{{
			Tool:       types.ToolGrok,
			EntryPath:  "/new/one",
			ProviderID: "grok",
			State:      cleaner.AgentStateRevalidationBlocked,
			Reason:     "owner changed",
		}},
	}
	executor.ApplyOverlapValidationReceipt(&receipt, validation)
	if len(receipt.Obligations) != 1 || receipt.Obligations[0].Tool != types.ToolGrok || receipt.Obligations[0].State != cleaner.AgentStateRevalidationBlocked {
		t.Fatalf("obligations = %+v; want validation obligations replacing old evidence", receipt.Obligations)
	}
	if receipt.BlockingPath != "" || receipt.BlockingReason != "" {
		t.Fatalf("blocker = %q/%q; want cleared by empty validation result", receipt.BlockingPath, receipt.BlockingReason)
	}

	executor.ApplyOverlapValidationReceipt(&receipt, cleaner.OverlapSafetyValidation{
		BlockingPath:   "/new/blocking",
		BlockingReason: "new refusal",
	})
	if len(receipt.Obligations) != 0 || receipt.BlockingPath != "/new/blocking" || receipt.BlockingReason != "new refusal" {
		t.Fatalf("receipt = %+v; want empty obligations and new blocker", receipt)
	}

	tests := []struct {
		name    string
		receipt executor.UnitExecutionReceipt
		want    bool
	}{
		{name: "no mutation", receipt: executor.UnitExecutionReceipt{State: executor.ExecutionFailed}},
		{name: "physical owner removed", receipt: executor.UnitExecutionReceipt{PhysicalRemoved: true}, want: true},
		{name: "member removed", receipt: executor.UnitExecutionReceipt{Members: []executor.MemberExecutionReceipt{{WorktreePath: "/aibris-test-home/w", Removed: true}}}, want: true},
		{name: "member failed only", receipt: executor.UnitExecutionReceipt{Members: []executor.MemberExecutionReceipt{{WorktreePath: "/aibris-test-home/w", Error: "refused"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := executor.CleanUnitHasMutation(tt.receipt); got != tt.want {
				t.Fatalf("CleanUnitHasMutation() = %v; want %v", got, tt.want)
			}
		})
	}
}

func TestPreparedActiveWorktreeReceiptHelpersPreserveEvidence(t *testing.T) {
	receipt := executor.UnitExecutionReceipt{
		MutationAttempted: true,
		Members:           []executor.MemberExecutionReceipt{{WorktreePath: "/old/member"}},
		BlockingPath:      "/old/blocking",
		BlockingReason:    "old reason",
	}
	executor.ApplyPreparedActiveWorktreeExecutionResult(&receipt, worktree.ActiveWorktreeExecutionResult{
		MutationAttempted: false,
		PhysicalRemoved:   true,
		Members: []worktree.MemberExecution{{
			WorktreePath: "/aibris-test-home/worktree/member",
			Removed:      true,
		}},
	})
	if !receipt.MutationAttempted || !receipt.PhysicalRemoved {
		t.Fatalf("receipt mutation flags = %v/%v; want attempted and physically removed", receipt.MutationAttempted, receipt.PhysicalRemoved)
	}
	if receipt.BlockingPath != "/old/blocking" || receipt.BlockingReason != "old reason" {
		t.Fatalf("blocking evidence = %q/%q; want preserved when result carries none", receipt.BlockingPath, receipt.BlockingReason)
	}
	if len(receipt.Members) != 1 || receipt.Members[0].WorktreePath != "/aibris-test-home/worktree/member" || !receipt.Members[0].Removed {
		t.Fatalf("members = %+v; want applied member result", receipt.Members)
	}

	executor.ApplyPreparedActiveWorktreeExecutionResult(&receipt, worktree.ActiveWorktreeExecutionResult{
		BlockingPath:   "/new/blocking",
		BlockingReason: "new reason",
	})
	if len(receipt.Members) != 1 || receipt.Members[0].WorktreePath != "/aibris-test-home/worktree/member" {
		t.Fatalf("members = %+v; want preserved when result has none", receipt.Members)
	}
	if receipt.BlockingPath != "/new/blocking" || receipt.BlockingReason != "new reason" {
		t.Fatalf("blocking evidence = %q/%q; want updated by result", receipt.BlockingPath, receipt.BlockingReason)
	}

	missing := filepath.Join(t.TempDir(), "gone")
	existing := t.TempDir()
	tests := []struct {
		name         string
		targetPath   string
		receipt      executor.UnitExecutionReceipt
		wantPhysical bool
		wantFreed    int64
		wantState    executor.ExecutionState
	}{
		{
			name:         "removed after attempted mutation credits size",
			targetPath:   missing,
			receipt:      executor.UnitExecutionReceipt{MutationAttempted: true},
			wantPhysical: true,
			wantFreed:    1234,
			wantState:    executor.ExecutionPartial,
		},
		{
			name:         "gone without mutation does not credit size",
			targetPath:   missing,
			receipt:      executor.UnitExecutionReceipt{},
			wantPhysical: true,
			wantFreed:    0,
			wantState:    executor.ExecutionFailed,
		},
		{
			name:       "removed member with surviving owner is partial",
			targetPath: existing,
			receipt: executor.UnitExecutionReceipt{
				MutationAttempted: true,
				Members:           []executor.MemberExecutionReceipt{{WorktreePath: "/aibris-test-home/w", Removed: true}},
			},
			wantPhysical: false,
			wantFreed:    0,
			wantState:    executor.ExecutionPartial,
		},
		{
			name:         "surviving owner without removed member fails",
			targetPath:   existing,
			receipt:      executor.UnitExecutionReceipt{MutationAttempted: true},
			wantPhysical: false,
			wantFreed:    0,
			wantState:    executor.ExecutionFailed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			selected := worktree.WorktreeCleanupUnit{TargetPath: tt.targetPath, Size: 1234}
			executor.SetActiveReceiptPhysicalState(&tt.receipt, selected)
			if tt.receipt.PhysicalRemoved != tt.wantPhysical {
				t.Errorf("PhysicalRemoved = %v; want %v", tt.receipt.PhysicalRemoved, tt.wantPhysical)
			}
			if tt.receipt.FreedBytes != tt.wantFreed {
				t.Errorf("FreedBytes = %d; want %d", tt.receipt.FreedBytes, tt.wantFreed)
			}
			if tt.receipt.State != tt.wantState {
				t.Errorf("State = %q; want %q", tt.receipt.State, tt.wantState)
			}
		})
	}
}

func TestPreparedTargetIdentityInvariants(t *testing.T) {
	tests := []struct {
		name string
		keys []string
	}{
		{name: "missing key", keys: []string{""}},
		{name: "duplicate key", keys: []string{"same-key", "same-key"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			targets := make([]executor.PreparedExecutionTarget, 0, len(tt.keys))
			paths := make([]string, 0, len(tt.keys))
			for i, key := range tt.keys {
				path := filepath.Join(root, "target-"+strconv.Itoa(i), "node_modules")
				if err := os.MkdirAll(path, 0o700); err != nil {
					t.Fatal(err)
				}
				paths = append(paths, path)
				targets = append(targets, executor.PreparedExecutionTarget{
					Item:             types.DebrisInfo{Path: path, Category: types.CategoryNodeModules, Tool: types.ToolNodeModules},
					ReceiptTargetKey: key,
				})
			}

			receipt, err := executor.ExecutePreparedTargets(context.Background(), targets, executor.ExecutionOptions{}, nil)
			if err == nil || !strings.Contains(err.Error(), "missing or duplicate prepared target identity") {
				t.Fatalf("error = %v; want receipt identity invariant error", err)
			}
			if len(receipt.Units) != 0 || receipt.FreedBytes != 0 {
				t.Fatalf("receipt = %+v; want no partial execution before identity check", receipt)
			}
			for _, path := range paths {
				if _, statErr := os.Stat(path); statErr != nil {
					t.Fatalf("identity rejection mutated %q: %v", path, statErr)
				}
			}
		})
	}

	existing := t.TempDir()
	canonical, err := filepath.EvalSymlinks(existing)
	if err != nil {
		t.Fatal(err)
	}
	item := types.DebrisInfo{
		Category: types.CategoryNodeModules,
		Tool:     types.ToolNodeModules,
		ID:       "target-id",
		Path:     existing,
	}
	want := strings.Join([]string{
		string(item.Category),
		string(item.Tool),
		item.ID,
		canonical,
	}, "\x00")
	if got := executor.TargetIdentityKey(item); got != want {
		t.Fatalf("TargetIdentityKey() = %q; want canonical key %q", got, want)
	}

	emptyPath := item
	emptyPath.Path = "  "
	wantEmpty := strings.Join([]string{
		string(emptyPath.Category),
		string(emptyPath.Tool),
		emptyPath.ID,
		"<empty-path>",
	}, "\x00")
	if got := executor.TargetIdentityKey(emptyPath); got != wantEmpty {
		t.Fatalf("empty-path key = %q; want %q", got, wantEmpty)
	}

	root := t.TempDir()
	uncleaned := root + string(os.PathSeparator) + "a" + string(os.PathSeparator) + ".." + string(os.PathSeparator) + "missing"
	uncleanedItem := item
	uncleanedItem.Path = uncleaned
	wantCleaned := strings.Join([]string{
		string(uncleanedItem.Category),
		string(uncleanedItem.Tool),
		uncleanedItem.ID,
		filepath.Join(root, "missing"),
	}, "\x00")
	if got := executor.TargetIdentityKey(uncleanedItem); got != wantCleaned {
		t.Fatalf("missing-path key = %q; want cleaned key %q", got, wantCleaned)
	}

	differentCategory := item
	differentCategory.Category = types.CategoryBuildCache
	if executor.TargetIdentityKey(differentCategory) == executor.TargetIdentityKey(item) {
		t.Fatal("logical category difference collapsed to the same target identity")
	}
}

func TestGuidedCleanupPlanCandidatesMapsReasonsAndPolicies(t *testing.T) {
	state := worktree.GuidedCleanState{Rows: []worktree.GuidedCleanRow{
		{
			Key:         "two-reasons",
			Policy:      worktree.DecisionRecommended,
			Selected:    true,
			ReasonCodes: []worktree.DecisionReasonCode{"first-code", "second-code"},
			Row: worktree.GuidedCodexWorktreeRow{
				Item:   types.DebrisInfo{Path: "/aibris-test-home/.codex/worktrees/one"},
				Reason: "aggregated human reason",
			},
		},
		{
			Key:      "fallback-reason",
			Policy:   worktree.DecisionReviewable,
			Selected: false,
			Row: worktree.GuidedCodexWorktreeRow{
				Item:   types.DebrisInfo{Path: "/aibris-test-home/.codex/worktrees/two"},
				Reason: "retained per repository",
			},
		},
		{
			Key:         "locked-wins",
			Policy:      worktree.DecisionLocked,
			Selected:    true,
			ReasonCodes: []worktree.DecisionReasonCode{"dirty"},
			Row: worktree.GuidedCodexWorktreeRow{
				Item:   types.DebrisInfo{Path: "/aibris-test-home/.codex/worktrees/three"},
				Reason: "dirty worktree",
			},
		},
		{
			Key:         "unknown-policy",
			Policy:      worktree.DecisionClass("unknown"),
			Selected:    false,
			ReasonCodes: []worktree.DecisionReasonCode{"custom"},
			Row: worktree.GuidedCodexWorktreeRow{
				Item:   types.DebrisInfo{Path: "/aibris-test-home/.codex/worktrees/four"},
				Reason: "custom reason",
			},
		},
	}}

	candidates := executor.GuidedCleanupPlanCandidates(state)
	if len(candidates) != len(state.Rows) {
		t.Fatalf("candidates = %d; want %d", len(candidates), len(state.Rows))
	}
	byKey := make(map[string]cleaner.CleanupPlanCandidate, len(candidates))
	for _, candidate := range candidates {
		byKey[candidate.RowKey] = candidate
	}

	two := byKey["guided:two-reasons"]
	if two.PolicyDecision != cleaner.CleanupPlanPolicyRecommended || two.Selection != cleaner.CleanupPlanSelected {
		t.Fatalf("two-reasons policy/selection = %q/%q; want recommended/selected", two.PolicyDecision, two.Selection)
	}
	if len(two.Reasons) != 2 ||
		two.Reasons[0].Code != cleaner.CleanupPlanReasonCode("first-code") ||
		two.Reasons[0].Description != "aggregated human reason" ||
		two.Reasons[1].Code != cleaner.CleanupPlanReasonCode("second-code") ||
		two.Reasons[1].Description != "" {
		t.Fatalf("two-reasons reasons = %+v; want first description attached once", two.Reasons)
	}

	fallback := byKey["guided:fallback-reason"]
	if fallback.PolicyDecision != cleaner.CleanupPlanPolicyReviewable || fallback.Selection != cleaner.CleanupPlanUnselected {
		t.Fatalf("fallback policy/selection = %q/%q; want reviewable/unselected", fallback.PolicyDecision, fallback.Selection)
	}
	if len(fallback.Reasons) != 1 ||
		fallback.Reasons[0].Code != cleaner.CleanupPlanReasonWorktreePolicyDecision ||
		fallback.Reasons[0].Description != "retained per repository" {
		t.Fatalf("fallback reasons = %+v; want worktree policy fallback", fallback.Reasons)
	}

	locked := byKey["guided:locked-wins"]
	if locked.PolicyDecision != cleaner.CleanupPlanPolicyProtected || locked.Selection != cleaner.CleanupPlanLocked {
		t.Fatalf("locked policy/selection = %q/%q; want protected/locked", locked.PolicyDecision, locked.Selection)
	}

	unknown := byKey["guided:unknown-policy"]
	if unknown.PolicyDecision != cleaner.CleanupPlanPolicySkipped || unknown.Selection != cleaner.CleanupPlanUnselected {
		t.Fatalf("unknown policy/selection = %q/%q; want skipped/unselected", unknown.PolicyDecision, unknown.Selection)
	}
	if len(unknown.Reasons) != 1 || unknown.Reasons[0].Description != "custom reason" {
		t.Fatalf("unknown reasons = %+v; want custom reason description", unknown.Reasons)
	}
}

func TestExecuteUnifiedPreparedCleanTargetsRoutesValidationOutcome(t *testing.T) {
	items := []types.DebrisInfo{
		{Path: "/aibris-test-home/one/node_modules", Category: types.CategoryNodeModules},
		{Path: "/aibris-test-home/two/node_modules", Category: types.CategoryNodeModules},
	}
	targets := []executor.PreparedExecutionTarget{
		{Item: items[0], ReceiptTargetKey: "key-one"},
		{Item: items[1], ReceiptTargetKey: "key-two"},
	}

	t.Run("validation failure returns failed receipt for every target", func(t *testing.T) {
		validateErr := errors.New("stale plan evidence")
		executeCalled := false
		receipt, err := executor.ExecuteUnifiedPreparedCleanTargets(
			context.Background(),
			cleaner.UnifiedCleanupPlan{},
			targets,
			func(context.Context, cleaner.UnifiedCleanupPlan) error { return validateErr },
			func(context.Context, []executor.PreparedExecutionTarget) (executor.ExecutionReceipt, error) {
				executeCalled = true
				return executor.ExecutionReceipt{}, nil
			},
			func(target executor.PreparedExecutionTarget, err error) executor.UnitExecutionReceipt {
				return executor.UnitExecutionReceipt{
					Target:           target.Item,
					ReceiptTargetKey: target.ReceiptTargetKey,
					State:            executor.ExecutionFailed,
					Error:            err.Error(),
				}
			},
		)
		if !errors.Is(err, validateErr) {
			t.Fatalf("error = %v; want validation error", err)
		}
		if executeCalled {
			t.Fatal("execution ran despite validation failure")
		}
		if len(receipt.Units) != len(targets) {
			t.Fatalf("failed units = %d; want %d", len(receipt.Units), len(targets))
		}
		for i, unit := range receipt.Units {
			if !reflect.DeepEqual(unit.Target, items[i]) || unit.ReceiptTargetKey != targets[i].ReceiptTargetKey ||
				unit.State != executor.ExecutionFailed || unit.Error != validateErr.Error() {
				t.Fatalf("unit %d = %+v; want failed receipt for target %q", i, unit, targets[i].ReceiptTargetKey)
			}
		}
	})

	t.Run("successful validation executes once", func(t *testing.T) {
		validateCalls := 0
		executeCalls := 0
		want := executor.ExecutionReceipt{
			Units:      []executor.UnitExecutionReceipt{{State: executor.ExecutionRemoved}},
			FreedBytes: 42,
		}
		receipt, err := executor.ExecuteUnifiedPreparedCleanTargets(
			context.Background(),
			cleaner.UnifiedCleanupPlan{},
			targets,
			func(context.Context, cleaner.UnifiedCleanupPlan) error {
				validateCalls++
				return nil
			},
			func(context.Context, []executor.PreparedExecutionTarget) (executor.ExecutionReceipt, error) {
				executeCalls++
				return want, nil
			},
			func(executor.PreparedExecutionTarget, error) executor.UnitExecutionReceipt {
				t.Fatal("failed receipt builder called after validation success")
				return executor.UnitExecutionReceipt{}
			},
		)
		if err != nil {
			t.Fatalf("error = %v; want none", err)
		}
		if validateCalls != 1 || executeCalls != 1 {
			t.Fatalf("calls = validate %d execute %d; want one each", validateCalls, executeCalls)
		}
		if len(receipt.Units) != len(want.Units) || receipt.FreedBytes != want.FreedBytes {
			t.Fatalf("receipt = %+v; want %+v", receipt, want)
		}
	})
}
