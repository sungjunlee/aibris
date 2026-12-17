package scanreport

import (
	"testing"
	"time"

	"github.com/sungjunlee/aibris/internal/types"
)

func TestItemDisplayHelpersDeriveRiskReasonNameProjectAndKind(t *testing.T) {
	reasons := []struct {
		name       string
		item       types.DebrisInfo
		wantRisk   string
		wantReason string
	}{
		{
			name:       "explicit reason wins",
			item:       types.DebrisInfo{Category: types.Category("unknown"), Reason: "operator supplied"},
			wantRisk:   "high",
			wantReason: "operator supplied",
		},
		{
			name:       "active worktree",
			item:       types.DebrisInfo{Category: types.CategoryWorktree, Status: types.WorktreeActive},
			wantRisk:   "low",
			wantReason: "active worktree; protected from cleanup by default",
		},
		{
			name:       "orphaned worktree",
			item:       types.DebrisInfo{Category: types.CategoryWorktree, Status: types.WorktreeOrphaned},
			wantRisk:   "low",
			wantReason: "orphaned worktree; parent repo metadata missing",
		},
		{
			name:       "plain worktree",
			item:       types.DebrisInfo{Category: types.CategoryWorktree, Status: types.WorktreePlain},
			wantRisk:   "low",
			wantReason: "worktree debris",
		},
		{
			name:       "node modules",
			item:       types.DebrisInfo{Category: types.CategoryNodeModules},
			wantRisk:   "medium",
			wantReason: "dependency directory; can be reinstalled",
		},
		{
			name:       "build cache",
			item:       types.DebrisInfo{Category: types.CategoryBuildCache},
			wantRisk:   "medium",
			wantReason: "build cache; can be regenerated",
		},
		{
			name:       "other cache",
			item:       types.DebrisInfo{Category: types.CategoryOtherCache},
			wantRisk:   "low",
			wantReason: "package cache; can be regenerated",
		},
		{
			name:       "live agent state",
			item:       types.DebrisInfo{Category: types.CategoryAgentState, Classification: types.EntryClassLive},
			wantRisk:   "low",
			wantReason: "recorded cwd exists",
		},
		{
			name:       "orphaned agent state",
			item:       types.DebrisInfo{Category: types.CategoryAgentState, Classification: types.EntryClassOrphaned},
			wantRisk:   "low",
			wantReason: "recorded cwd does not exist",
		},
		{
			name:       "undetermined agent state",
			item:       types.DebrisInfo{Category: types.CategoryAgentState},
			wantRisk:   "low",
			wantReason: "recorded cwd could not be determined",
		},
		{
			name:       "ai logs",
			item:       types.DebrisInfo{Category: types.CategoryAILogs},
			wantRisk:   "high",
			wantReason: "AI tool logs; requires --risky to clean",
		},
		{
			name:       "unknown category",
			item:       types.DebrisInfo{Category: types.Category("custom")},
			wantRisk:   "high",
			wantReason: "unknown category; requires explicit review",
		},
	}
	for _, tt := range reasons {
		t.Run(tt.name, func(t *testing.T) {
			if got := ItemRisk(tt.item); got != tt.wantRisk {
				t.Errorf("ItemRisk = %q; want %q", got, tt.wantRisk)
			}
			if got := ItemReason(tt.item); got != tt.wantReason {
				t.Errorf("ItemReason = %q; want %q", got, tt.wantReason)
			}
		})
	}

	if got := ItemCleanupKind(types.DebrisInfo{}); got != types.CleanupRemovePath {
		t.Errorf("default cleanup kind = %q; want %q", got, types.CleanupRemovePath)
	}
	if got := ItemCleanupKind(types.DebrisInfo{CleanupKind: types.CleanupCommand}); got != types.CleanupCommand {
		t.Errorf("explicit cleanup kind = %q; want %q", got, types.CleanupCommand)
	}

	names := []struct {
		item types.DebrisInfo
		want string
	}{
		{item: types.DebrisInfo{Category: types.CategoryWorktree, Tool: types.ToolUnknown, Source: "orca", ID: "wt"}, want: "orca/wt"},
		{item: types.DebrisInfo{Category: types.CategoryWorktree, Tool: types.ToolCodex, Source: "orca", ID: "wt"}, want: "wt"},
		{item: types.DebrisInfo{Tool: types.ToolClaude}, want: "claude"},
	}
	for _, tt := range names {
		if got := ItemName(tt.item); got != tt.want {
			t.Errorf("ItemName(%+v) = %q; want %q", tt.item, got, tt.want)
		}
	}

	projects := []struct {
		item types.DebrisInfo
		want string
	}{
		{item: types.DebrisInfo{Category: types.CategoryBuildCache, Project: "explicit"}, want: "explicit"},
		{item: types.DebrisInfo{Category: types.CategoryBuildCache}, want: "global"},
		{item: types.DebrisInfo{Category: types.CategoryOtherCache}, want: "global"},
		{item: types.DebrisInfo{Category: types.CategoryAILogs}, want: "global"},
		{item: types.DebrisInfo{Category: types.CategoryWorktree}, want: "-"},
		{item: types.DebrisInfo{Category: types.CategoryNodeModules}, want: "-"},
	}
	for _, tt := range projects {
		if got := ItemProject(tt.item); got != tt.want {
			t.Errorf("ItemProject(%+v) = %q; want %q", tt.item, got, tt.want)
		}
	}

	ages := []struct {
		d    time.Duration
		want string
	}{
		{d: 0, want: "today"},
		{d: 23*time.Hour + 59*time.Minute, want: "today"},
		{d: 24 * time.Hour, want: "1d"},
		{d: 47 * time.Hour, want: "1d"},
		{d: 48 * time.Hour, want: "2d"},
	}
	for _, tt := range ages {
		if got := AgeString(tt.d); got != tt.want {
			t.Errorf("AgeString(%v) = %q; want %q", tt.d, got, tt.want)
		}
	}
	if got := CleanAgeDisplay(48 * time.Hour); got != "2d" {
		t.Errorf("CleanAgeDisplay(48h) = %q; want 2d", got)
	}
}
