package scanner

import (
	"context"
	"errors"
	"sort"

	"github.com/sungjunlee/aibris/internal/exclude"
	"github.com/sungjunlee/aibris/internal/types"
)

// Same-package helpers extracted from scanner.go: user-exclusion merge,
// protected-content inventory, progress emission, and per-provider size
// totals. Scan orchestration stays in scanner.go.

// applyUserExclusions removes discovered items covered by user exclusion
// patterns (--exclude flags, the per-user ignore file, and repo-local
// .aibris-ignore files under the scan roots). Exclusions affect discovery
// only; they never broaden deletion authority. An unreadable ignore file fails
// the scan rather than silently dropping its exclusions.
func applyUserExclusions(result *types.ScanResult, opts types.ScanOptions) error {
	patterns := make([]exclude.Pattern, 0, len(opts.Excludes))
	for _, raw := range opts.Excludes {
		patterns = append(patterns, exclude.Pattern{Raw: raw, Source: types.ExcludeSourceFlag})
	}
	filePatterns, err := exclude.IgnoreFilePatterns(opts.Roots)
	if err != nil {
		return err
	}
	patterns = append(patterns, filePatterns...)
	if len(patterns) == 0 {
		return nil
	}
	matcher := exclude.New(patterns, opts.Roots)
	kept := result.Worktrees[:0]
	for _, item := range result.Worktrees {
		if matcher.Match(item.Path) {
			result.ExcludedByUser++
			continue
		}
		kept = append(kept, item)
	}
	result.Worktrees = kept
	result.ExcludedScopes = matcher.Scopes()
	result.RejectedExcludes = matcher.Rejected()
	return nil
}

// scanRetention inventories protected-content stores after the debris scan.
// Store-local failures degrade the retention projection to partial without
// affecting debris results or cleanup authorization. Caller cancellation and
// deadline expiry are returned so the scan is not reported as complete.
func scanRetention(
	ctx context.Context,
	opts types.ScanOptions,
	providers []types.RetentionProvider,
) (types.RetentionProjection, error) {
	projection := types.RetentionProjection{
		Buckets:        []types.RetentionBucket{},
		ProviderErrors: []types.RetentionProviderError{},
	}
	seen := make(map[string]bool)
	for _, provider := range providers {
		if err := ctx.Err(); err != nil {
			return types.RetentionProjection{}, err
		}
		providerProjection, err := provider.Scan(ctx, opts)
		if err != nil {
			if isContextError(err) {
				return types.RetentionProjection{}, err
			}
			projection.Partial = true
			projection.ProviderErrors = append(projection.ProviderErrors, types.RetentionProviderError{
				StoreID: provider.Name(),
				Message: "provider failure",
			})
			continue
		}
		// A provider can cancel the caller without returning that error.
		if err := ctx.Err(); err != nil {
			return types.RetentionProjection{}, err
		}
		if providerProjection.Partial || len(providerProjection.ProviderErrors) > 0 {
			projection.Partial = true
		}
		projection.ProviderErrors = append(projection.ProviderErrors, providerProjection.ProviderErrors...)
		for _, bucket := range providerProjection.Buckets {
			key := string(bucket.StoreID) + "\x00" + bucket.BucketID
			if seen[key] {
				projection.Partial = true
				projection.ProviderErrors = append(projection.ProviderErrors, types.RetentionProviderError{
					StoreID: provider.Name(),
					Message: "duplicate retention bucket",
				})
				continue
			}
			seen[key] = true
			projection.Buckets = append(projection.Buckets, bucket)
		}
	}
	sort.Slice(projection.Buckets, func(i, j int) bool {
		if projection.Buckets[i].StoreID == projection.Buckets[j].StoreID {
			return projection.Buckets[i].BucketID < projection.Buckets[j].BucketID
		}
		return projection.Buckets[i].StoreID < projection.Buckets[j].StoreID
	})
	sort.Slice(projection.ProviderErrors, func(i, j int) bool {
		if projection.ProviderErrors[i].StoreID == projection.ProviderErrors[j].StoreID {
			return projection.ProviderErrors[i].Message < projection.ProviderErrors[j].Message
		}
		return projection.ProviderErrors[i].StoreID < projection.ProviderErrors[j].StoreID
	})
	if err := ctx.Err(); err != nil {
		return types.RetentionProjection{}, err
	}
	return projection, nil
}

// isContextError reports caller cancellation and deadline expiry. Those abort
// the scan. Other provider failures stay on the partial-result path.
func isContextError(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// preferContextErr keeps an already observed context error, otherwise the
// caller's current cancellation or deadline.
func preferContextErr(current error, ctx context.Context) error {
	if current != nil {
		return current
	}
	return ctx.Err()
}

func emitProgress(fn func(types.ScanProgressEvent), event types.ScanProgressEvent) {
	if fn != nil {
		fn(event)
	}
}

func totalSize(items []types.DebrisInfo) int64 {
	var size int64
	for _, item := range items {
		size += item.Size
	}
	return size
}
