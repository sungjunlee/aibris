package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/sungjunlee/aibris/internal/types"
	"github.com/sungjunlee/aibris/internal/worktree"
)

type (
	WorktreeCleanupUnit      = worktree.WorktreeCleanupUnit
	GitWorktreeMember        = worktree.GitWorktreeMember
	GitEvidenceReason        = worktree.GitEvidenceReason
	GitEvidenceReasonCode    = worktree.GitEvidenceReasonCode
	GitUpstreamState         = worktree.GitUpstreamState
	GitUpstreamMetadata      = worktree.GitUpstreamMetadata
	CleanupPolicy            = worktree.CleanupPolicy
	DecisionClass            = worktree.DecisionClass
	DecisionReasonCode       = worktree.DecisionReasonCode
	DecisionReason           = worktree.DecisionReason
	WorktreeCleanupDecision  = worktree.WorktreeCleanupDecision
	CleanupPlan              = worktree.CleanupPlan
	WorktreeActivitySource   = worktree.WorktreeActivitySource
	WorktreeActivityEvidence = worktree.WorktreeActivityEvidence
	DefaultBranchUniqueness  = worktree.DefaultBranchUniqueness

	guidedCleanRow         = worktree.GuidedCleanRow
	guidedCleanState       = worktree.GuidedCleanState
	guidedCodexWorktreeRow = worktree.GuidedCodexWorktreeRow
	stripSubtreeOutcome    = worktree.StripSubtreeOutcome
	stripUnitOutcome       = worktree.StripUnitOutcome
)

const (
	GitReasonEvidenceUnavailable      = worktree.GitReasonEvidenceUnavailable
	GitReasonDirtyWorktree            = worktree.GitReasonDirtyWorktree
	GitReasonAttachedBranch           = worktree.GitReasonAttachedBranch
	GitReasonDetachedHeadReachable    = worktree.GitReasonDetachedHeadReachable
	GitReasonDetachedHeadUnreferenced = worktree.GitReasonDetachedHeadUnreferenced

	GitUpstreamNotApplicable = worktree.GitUpstreamNotApplicable
	GitUpstreamNone          = worktree.GitUpstreamNone
	GitUpstreamPresent       = worktree.GitUpstreamPresent
	GitUpstreamGone          = worktree.GitUpstreamGone
	GitUpstreamUnavailable   = worktree.GitUpstreamUnavailable

	DefaultRecentActivityWindow = worktree.DefaultRecentActivityWindow
	DefaultKeepPerRepository    = worktree.DefaultKeepPerRepository
	DefaultMinIdleAge           = worktree.DefaultMinIdleAge
	DefaultCleanupMinSize       = worktree.DefaultCleanupMinSize

	DecisionLocked      = worktree.DecisionLocked
	DecisionReviewable  = worktree.DecisionReviewable
	DecisionRecommended = worktree.DecisionRecommended

	DecisionReasonCurrentWorkingDirectory = worktree.DecisionReasonCurrentWorkingDirectory
	DecisionReasonDirtyWorktree           = worktree.DecisionReasonDirtyWorktree
	DecisionReasonGitEvidenceUnavailable  = worktree.DecisionReasonGitEvidenceUnavailable
	DecisionReasonDetachedUnreferenced    = worktree.DecisionReasonDetachedUnreferenced
	DecisionReasonActivityUnavailable     = worktree.DecisionReasonActivityUnavailable
	DecisionReasonRecentActivity          = worktree.DecisionReasonRecentActivity
	DecisionReasonActivityNotRegistered   = worktree.DecisionReasonActivityNotRegistered
	DecisionReasonRepositoryRetention     = worktree.DecisionReasonRepositoryRetention
	DecisionReasonMinimumIdleAge          = worktree.DecisionReasonMinimumIdleAge
	DecisionReasonMinimumSize             = worktree.DecisionReasonMinimumSize
	DecisionReasonEligible                = worktree.DecisionReasonEligible
	DecisionReasonUniqueCommits           = worktree.DecisionReasonUniqueCommits
	DecisionReasonMergeEvidenceUnknown    = worktree.DecisionReasonMergeEvidenceUnknown

	UniquenessMerged    = worktree.UniquenessMerged
	UniquenessNotMerged = worktree.UniquenessNotMerged
	UniquenessUnknown   = worktree.UniquenessUnknown

	WorktreeActivityCodexSession = worktree.WorktreeActivityCodexSession
	WorktreeActivityHeadReflog   = worktree.WorktreeActivityHeadReflog
	WorktreeActivityFallback     = worktree.WorktreeActivityFallback
)

type guidedCleanPolicy = DecisionClass

const (
	guidedCleanPolicyRecommended guidedCleanPolicy = DecisionRecommended
	guidedCleanPolicyReviewable  guidedCleanPolicy = DecisionReviewable
	guidedCleanPolicyLocked      guidedCleanPolicy = DecisionLocked
)

func DefaultCleanupPolicy(now time.Time) CleanupPolicy {
	return worktree.DefaultCleanupPolicy(now)
}

func PlanWorktreeCleanup(units []WorktreeCleanupUnit, policy CleanupPolicy) CleanupPlan {
	return worktree.PlanWorktreeCleanup(units, policy)
}

func BuildWorktreeCleanupUnits(items []types.DebrisInfo) ([]WorktreeCleanupUnit, error) {
	return worktree.BuildWorktreeCleanupUnits(context.Background(), items)
}

func InspectCleanupUnitsUniqueness(ctx context.Context, units []WorktreeCleanupUnit) {
	worktree.InspectCleanupUnitsUniqueness(ctx, units)
}

func InspectRecommendedCandidateUniqueness(ctx context.Context, units []WorktreeCleanupUnit, policy CleanupPolicy) {
	worktree.InspectRecommendedCandidateUniqueness(ctx, units, policy)
}

func fillCleanupPolicy(policy CleanupPolicy) CleanupPolicy {
	return worktree.FillCleanupPolicy(policy)
}

func cleanupUnitStableKey(unit WorktreeCleanupUnit) string {
	return worktree.CleanupUnitStableKey(unit)
}

func gitWorktreeRemoveArgs(repositoryID, worktreePath string) []string {
	return worktree.GitWorktreeRemoveArgs(repositoryID, worktreePath)
}

func decisionReasonDescription(code DecisionReasonCode) string {
	return worktree.DecisionReasonDescription(code)
}

func buildGuidedCleanState(ctx context.Context, result *types.ScanResult, source scanSource, minIdleAge time.Duration, reason string) (guidedCleanState, error) {
	return buildGuidedCleanStateWithGetwd(ctx, result, source, minIdleAge, reason, os.Getwd)
}

func buildGuidedCleanStateWithGetwd(
	ctx context.Context,
	result *types.ScanResult,
	source scanSource,
	minIdleAge time.Duration,
	reason string,
	getwd func() (string, error),
) (guidedCleanState, error) {
	cwd, err := getwd()
	if err != nil {
		return guidedCleanState{}, fmt.Errorf("getting current working directory: %w", err)
	}
	activity := loadCodexActivityIndex(ctx)
	opts := worktree.BuildGuidedCleanStateOptions{
		CurrentWorkingDirectory: cwd,
		Activity:                &activity,
		ProtectMatcher:          newProtectPathMatcher(currentProtectScanRoots()),
	}
	return worktree.BuildGuidedCleanState(ctx, result, source, minIdleAge, reason, opts)
}

func toggleGuidedCleanRow(state *guidedCleanState, number int) bool {
	return worktree.ToggleGuidedCleanRow(state, number)
}

func applyGuidedCleanCommand(state guidedCleanState, line string) (guidedCleanState, string, bool) {
	return worktree.ApplyGuidedCleanCommand(context.Background(), state, line, parseAge)
}

func selectedGuidedCleanTargets(state guidedCleanState) []types.DebrisInfo {
	return worktree.SelectedGuidedCleanTargets(state)
}

func applyGuidedPolicyReasons(
	inputs []cleanupOverlapLogicalInput,
	state guidedCleanState,
) []cleanupOverlapLogicalInput {
	return worktree.ApplyGuidedPolicyReasons(inputs, state)
}

func guidedAgeString(age time.Duration) string {
	return worktree.GuidedAgeString(age)
}

func guidedCleanupUnitItem(unit WorktreeCleanupUnit, items []types.DebrisInfo) types.DebrisInfo {
	return worktree.GuidedCleanupUnitItem(unit, items)
}

func newGuidedCleanStateFromCleanupPlan(
	source scanSource,
	reason string,
	activity codexActivityIndex,
	policy CleanupPolicy,
	units []WorktreeCleanupUnit,
	items []types.DebrisInfo,
	plan CleanupPlan,
) guidedCleanState {
	return worktree.NewGuidedCleanStateFromCleanupPlan(source, reason, activity, policy, units, items, plan)
}
