package scanner

import (
	"context"
	"fmt"
	"sort"

	"github.com/sungjunlee/aibris/internal/types"
)

// aggregateProviderResults folds providerScanResult values into the inventory:
// progress, diagnostics, provider errors, ownership, user exclusions, totals,
// size order, and retention. Cancel/deadline errors from a provider, from the
// caller after that provider finishes, or from retention abort the scan.
// A completed inventory is not returned after cancellation. ctx must be the
// caller's context, not the dispatch scanCtx: dispatch pairs scanCtx with a
// cancel that provider goroutines fire on cancel-type errors, and post-loop
// work must run under the caller's lifetime, not the dispatch-internal one.
func (s *Scanner) aggregateProviderResults(
	ctx context.Context,
	opts types.ScanOptions,
	roots []string,
	results <-chan providerScanResult,
) (*types.ScanResult, error) {
	result := &types.ScanResult{
		ByCategory: make(map[types.Category]types.CategorySummary),
		ByTool:     make(map[types.Tool]types.ToolSummary),
	}
	catByTool := make(map[types.Tool]types.Category)
	for _, p := range s.Providers {
		catByTool[p.Name()] = p.Category()
	}

	var cancelErr error
	for providerResult := range results {
		p := providerResult.provider
		worktrees := providerResult.items
		err := providerResult.err
		if err != nil {
			emitProgress(opts.OnProgress, types.ScanProgressEvent{
				State: types.ScanProgressError,
				Tool:  p.Name(),
				Err:   err,
			})
			fmt.Fprintf(s.errw(), "scan:%s:%v\n", p.Name(), err)
			if opts.Diagnostics {
				result.Diagnostics = append(result.Diagnostics, types.ProviderDiagnostic{
					Tool:     p.Name(),
					State:    types.ScanProgressError,
					Duration: providerResult.duration,
					Err:      err.Error(),
				})
			}
			if isContextError(err) {
				cancelErr = err
			} else {
				result.ProviderErrors = append(result.ProviderErrors, types.ScanProviderError{
					Tool:    p.Name(),
					Message: err.Error(),
				})
			}
			cancelErr = preferContextErr(cancelErr, ctx)
			continue
		}
		emitProgress(opts.OnProgress, types.ScanProgressEvent{
			State: types.ScanProgressDone,
			Tool:  p.Name(),
			Count: len(worktrees),
			Size:  totalSize(worktrees),
		})
		if opts.Diagnostics {
			result.Diagnostics = append(result.Diagnostics, types.ProviderDiagnostic{
				Tool:     p.Name(),
				State:    types.ScanProgressDone,
				Count:    len(worktrees),
				Bytes:    totalSize(worktrees),
				Duration: providerResult.duration,
			})
		}
		result.Worktrees = append(result.Worktrees, worktrees...)
		// The done callback runs above and may cancel the caller. That is
		// still a cancelled scan: the provider itself returned success.
		cancelErr = preferContextErr(cancelErr, ctx)
	}
	cancelErr = preferContextErr(cancelErr, ctx)
	if cancelErr != nil {
		return nil, cancelErr
	}
	sort.Slice(result.ProviderErrors, func(i, j int) bool {
		return result.ProviderErrors[i].Tool < result.ProviderErrors[j].Tool
	})
	sort.Slice(result.Diagnostics, func(i, j int) bool {
		return result.Diagnostics[i].Tool < result.Diagnostics[j].Tool
	})

	result.Worktrees = requireTempDirOwnership(ctx, result.Worktrees, roots)
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if err := applyUserExclusions(result, opts); err != nil {
		return nil, err
	}
	fillInventoryTotals(result, catByTool)

	sort.Slice(result.Worktrees, func(i, j int) bool {
		return result.Worktrees[i].Size > result.Worktrees[j].Size
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	retention, err := scanRetention(ctx, opts, s.RetentionProviders)
	if err != nil {
		return nil, err
	}
	result.Retention = retention
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
