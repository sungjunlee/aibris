// Package scanreport is the cobra-free scan report: one in-memory View,
// with JSON and human renderers. jsonOutput and friends are encode-only
// projections of View, not a second domain graph.
package scanreport

import (
	"time"

	"github.com/sungjunlee/aibris/internal/cleaner"
	"github.com/sungjunlee/aibris/internal/types"
	"github.com/sungjunlee/aibris/internal/volume"
)

const (
	labelDefaultDelete = "default delete"
	labelStrip         = "strip (keep trees)"
	labelPressure      = "pressure caches"
)

// View is the only in-memory scan report model. JSON and human printers
// render from this type. Tests should assert this model rather than cobra
// output snapshots.
type View struct {
	Partial              bool
	ProviderErrors       []types.ScanProviderError
	Items                []Item
	TotalCount           int
	TotalSize            int64
	PhysicalUnitCount    int
	PhysicalTotalBytes   int64
	TotalStrippableBytes int64
	ByCategory           map[types.Category]types.CategorySummary
	ByTool               map[types.Tool]types.ToolSummary
	Retention            types.RetentionProjection
	Diagnostics          []types.ProviderDiagnostic
	ExcludedByUser       int
	ExcludedScopes       []types.ExcludedScope
	RejectedExcludes     []types.RejectedExclude
	Policy               types.PruneOptions
	CodexActivity        *CodexActivityNotice

	ReclaimPaths     []ReclaimPath
	DefaultCleanSize int64
	DefaultClean     CleanupProjection
	StripEstimate    int64
	PressureEstimate int64
	Volume           *volume.Report
	// LocalAPFSSnapshots is non-zero only when a pressured Darwin home volume
	// has local snapshots that can hold blocks freed by cleanup.
	LocalAPFSSnapshots int
	ReviewOnly         ReviewOnly

	debris []types.DebrisInfo
}

// Item is one scan-report row with derived presentation fields. JSON encoding
// projects this onto the public schema; it is not a second debris graph.
type Item struct {
	Tool             types.Tool
	Category         types.Category
	ID               string
	Project          string
	Source           string
	Path             string
	Size             int64
	ModTime          time.Time
	Status           types.WorktreeStatus
	Classification   types.EntryClass
	Risk             string
	Reason           string
	CleanupKind      types.CleanupKind
	CleanupCommand   []string
	PhysicalTargetID string
	StrippableBytes  int64
	StrippablePaths  []string
	ReviewOnly       bool
}

// CodexActivityNotice is the optional human-only Codex activity line. JSON
// does not serialize it. cmd fills it from the session index.
type CodexActivityNotice struct {
	ProtectedCount int
}

// ReclaimPath is one operator-facing reclaim command and its estimated size.
type ReclaimPath struct {
	Label   string
	Size    int64
	Command string
}

// ReviewOnly is the review-only worktree count and size. Those units are
// never cleanup or --strip targets.
type ReviewOnly struct {
	Count int
	Size  int64
}

// New projects items through the default-clean policy into the scan view-model.
func New(items []types.DebrisInfo, policy types.PruneOptions) (View, error) {
	cleanup := SummarizeCleanup(items, policy)
	reclaimPaths, err := ReclaimPaths(items, policy)
	if err != nil {
		return View{}, err
	}
	stripEstimate, err := StripEstimate(items, policy)
	if err != nil {
		return View{}, err
	}
	return View{
		Items:            projectItems(items),
		Policy:           policy,
		ReclaimPaths:     reclaimPaths,
		DefaultCleanSize: cleanup.EligibleSize,
		DefaultClean:     cleanup,
		StripEstimate:    stripEstimate,
		PressureEstimate: PressureEstimate(items, policy),
		Volume:           HomeVolumeReport(items),
		ReviewOnly:       ReviewOnlyStats(items),
		debris:           items,
	}, nil
}

// FromResult projects a ScanResult plus default-clean policy into the single
// in-memory scan report, including the cleanup/reclaim projections the human
// report prints. The JSON encode path uses FromResultJSON instead.
func FromResult(r *types.ScanResult, policy types.PruneOptions) (View, error) {
	if r == nil {
		r = &types.ScanResult{}
	}
	view, err := New(r.Worktrees, policy)
	if err != nil {
		return View{}, err
	}
	view.Partial = r.Partial()
	view.ProviderErrors = r.ProviderErrors
	view.TotalCount = r.TotalCount
	view.TotalSize = r.TotalSize
	view.PhysicalUnitCount = r.PhysicalUnitCount
	view.PhysicalTotalBytes = r.PhysicalTotalBytes
	view.TotalStrippableBytes = r.TotalStrippableBytes
	view.ByCategory = r.ByCategory
	view.ByTool = r.ByTool
	view.Retention = r.Retention
	view.Diagnostics = r.Diagnostics
	view.ExcludedByUser = r.ExcludedByUser
	view.ExcludedScopes = r.ExcludedScopes
	view.RejectedExcludes = r.RejectedExcludes
	return view, nil
}

// FromResultJSON projects a ScanResult into the scan view-model for the JSON
// encode path only. It fills exactly the fields EncodeJSON consumes and skips
// the cleanup/reclaim/strip/pressure projections FromResult computes for the
// human report, so scan --json pays only the HomeVolumeReport inspect.
func FromResultJSON(r *types.ScanResult) View {
	if r == nil {
		r = &types.ScanResult{}
	}
	return View{
		Items:                projectItems(r.Worktrees),
		Partial:              r.Partial(),
		ProviderErrors:       r.ProviderErrors,
		TotalCount:           r.TotalCount,
		TotalSize:            r.TotalSize,
		PhysicalUnitCount:    r.PhysicalUnitCount,
		PhysicalTotalBytes:   r.PhysicalTotalBytes,
		TotalStrippableBytes: r.TotalStrippableBytes,
		ByCategory:           r.ByCategory,
		ByTool:               r.ByTool,
		Retention:            r.Retention,
		Diagnostics:          r.Diagnostics,
		ExcludedByUser:       r.ExcludedByUser,
		ExcludedScopes:       r.ExcludedScopes,
		RejectedExcludes:     r.RejectedExcludes,
		Volume:               HomeVolumeReport(r.Worktrees),
		debris:               r.Worktrees,
	}
}

// LargestNonDefault is the biggest reclaim path that beats default delete.
func LargestNonDefault(paths []ReclaimPath) (ReclaimPath, bool) {
	def := SizeByLabel(paths, labelDefaultDelete)
	var best ReclaimPath
	found := false
	for _, path := range paths {
		if !beatsDefaultReclaim(path, def) {
			continue
		}
		if !found || path.Size > best.Size {
			best = path
			found = true
		}
	}
	return best, found
}

// Flag is the operator-facing clean flag for this reclaim path.
func (p ReclaimPath) Flag() string {
	switch p.Label {
	case labelPressure:
		return "--pressure"
	case labelStrip:
		return "--strip"
	default:
		return "default"
	}
}

func isReviewOnlyWorktree(item types.DebrisInfo) bool {
	return cleaner.IsReviewOnlyWorktree(item)
}

// ReviewOnlyStats counts worktree units that are not cleanup or --strip targets.
func ReviewOnlyStats(items []types.DebrisInfo) ReviewOnly {
	count, size := cleaner.ReviewOnlyWorktreeStats(items)
	return ReviewOnly{Count: count, Size: size}
}
