//go:build windows

package test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestWindowsClaudeAgentStateFixture reproduces Claude agent-state discovery
// with Windows paths in recorded-cwd. Does NOT exercise end-to-end cleanup or
// real Claude installation layouts.
func TestWindowsClaudeAgentStateFixture(t *testing.T) {
	home := filepath.Join(t.TempDir(), "profile")
	claudeProjectsBase := filepath.Join(home, ".claude", "projects")

	// Live agent-state: recorded cwd exists
	liveCWD := filepath.Join(home, "workspace", "active-project")
	if err := os.MkdirAll(liveCWD, 0755); err != nil {
		t.Fatal(err)
	}
	liveSessionDir := filepath.Join(claudeProjectsBase, "live-entry")
	if err := os.MkdirAll(liveSessionDir, 0755); err != nil {
		t.Fatal(err)
	}
	// Synthetic session.jsonl with Windows absolute path
	liveSessionPath := filepath.Join(liveSessionDir, "session.jsonl")
	liveSessionLine := map[string]interface{}{
		"type":    "session",
		"message": "private transcript content must not be parsed",
		"cwd":     liveCWD,
	}
	liveSessionBytes, err := json.Marshal(liveSessionLine)
	if err != nil {
		t.Fatal(err)
	}
	liveSessionContent := string(liveSessionBytes) + "\n"
	if err := os.WriteFile(liveSessionPath, []byte(liveSessionContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Orphaned agent-state: recorded cwd does not exist
	orphanedCWD := filepath.Join(home, "workspace", "removed-project")
	orphanedSessionDir := filepath.Join(claudeProjectsBase, "orphaned-entry")
	if err := os.MkdirAll(orphanedSessionDir, 0755); err != nil {
		t.Fatal(err)
	}
	orphanedSessionPath := filepath.Join(orphanedSessionDir, "session.jsonl")
	orphanedSessionLine := map[string]interface{}{
		"type":    "session",
		"message": "private transcript content must not be parsed",
		"cwd":     orphanedCWD,
	}
	orphanedSessionBytes, err := json.Marshal(orphanedSessionLine)
	if err != nil {
		t.Fatal(err)
	}
	orphanedSessionContent := string(orphanedSessionBytes) + "\n"
	if err := os.WriteFile(orphanedSessionPath, []byte(orphanedSessionContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Undetermined agent-state: no valid recorded-cwd
	undeterminedSessionDir := filepath.Join(claudeProjectsBase, "undetermined-entry")
	if err := os.MkdirAll(undeterminedSessionDir, 0755); err != nil {
		t.Fatal(err)
	}
	undeterminedSessionPath := filepath.Join(undeterminedSessionDir, "session.jsonl")
	undeterminedSessionContent := `{"message":"no cwd metadata"}` + "\n"
	if err := os.WriteFile(undeterminedSessionPath, []byte(undeterminedSessionContent), 0644); err != nil {
		t.Fatal(err)
	}

	result := runCLIContract(t, home, nil, "scan", "--json")
	if result.ExitCode != 0 {
		t.Fatalf("scan with Windows Claude fixtures exit = %d\nstdout:\n%s\nstderr:\n%s",
			result.ExitCode, result.Stdout, result.Stderr)
	}

	var scan struct {
		Items []struct {
			ID             string `json:"id"`
			Tool           string `json:"tool"`
			Category       string `json:"category"`
			Classification string `json:"classification"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &scan); err != nil {
		t.Fatalf("decode scan JSON: %v\nstdout:\n%s", err, result.Stdout)
	}

	if len(scan.Items) == 0 {
		t.Fatalf("scan did not discover Claude agent-state fixtures:\n%s", result.Stdout)
	}

	byID := make(map[string]string)
	for _, entry := range scan.Items {
		if entry.Tool != "claude" {
			continue
		}
		byID[entry.ID] = entry.Classification
	}

	if classification, ok := byID["live-entry"]; !ok {
		t.Errorf("scan did not report live-entry Claude fixture")
	} else if classification != "live" {
		t.Errorf("live-entry classification = %q; want 'live'", classification)
	}

	if classification, ok := byID["orphaned-entry"]; !ok {
		t.Errorf("scan did not report orphaned-entry Claude fixture")
	} else if classification != "orphaned" {
		t.Errorf("orphaned-entry classification = %q; want 'orphaned'", classification)
	}

	if classification, ok := byID["undetermined-entry"]; !ok {
		t.Errorf("scan did not report undetermined-entry Claude fixture")
	} else if classification != "undetermined" {
		t.Errorf("undetermined-entry classification = %q; want 'undetermined'", classification)
	}
}

// TestWindowsCursorAgentStateFixture reproduces Cursor agent-state discovery
// with Windows paths in worker.log. Does NOT exercise end-to-end cleanup or
// real Cursor installation layouts.
func TestWindowsCursorAgentStateFixture(t *testing.T) {
	home := filepath.Join(t.TempDir(), "profile")
	cursorProjectsBase := filepath.Join(home, ".cursor", "projects")

	// Live agent-state: recorded cwd exists
	liveCWD := filepath.Join(home, "workspace", "cursor-active")
	if err := os.MkdirAll(liveCWD, 0755); err != nil {
		t.Fatal(err)
	}
	liveProjectDir := filepath.Join(cursorProjectsBase, "live-cursor-entry")
	if err := os.MkdirAll(liveProjectDir, 0755); err != nil {
		t.Fatal(err)
	}
	// Synthetic worker.log with Windows workspacePath
	liveWorkerLogPath := filepath.Join(liveProjectDir, "worker.log")
	liveWorkerLogContent := "[info] workspacePath=" + liveCWD + "\n"
	if err := os.WriteFile(liveWorkerLogPath, []byte(liveWorkerLogContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Orphaned agent-state: recorded cwd does not exist
	orphanedCWD := filepath.Join(home, "workspace", "cursor-removed")
	orphanedProjectDir := filepath.Join(cursorProjectsBase, "orphaned-cursor-entry")
	if err := os.MkdirAll(orphanedProjectDir, 0755); err != nil {
		t.Fatal(err)
	}
	orphanedWorkerLogPath := filepath.Join(orphanedProjectDir, "worker.log")
	orphanedWorkerLogContent := "[info] workspacePath=" + orphanedCWD + "\n"
	if err := os.WriteFile(orphanedWorkerLogPath, []byte(orphanedWorkerLogContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Undetermined agent-state: no worker.log
	undeterminedProjectDir := filepath.Join(cursorProjectsBase, "undetermined-cursor-entry")
	if err := os.MkdirAll(undeterminedProjectDir, 0755); err != nil {
		t.Fatal(err)
	}

	result := runCLIContract(t, home, nil, "scan", "--json")
	if result.ExitCode != 0 {
		t.Fatalf("scan with Windows Cursor fixtures exit = %d\nstdout:\n%s\nstderr:\n%s",
			result.ExitCode, result.Stdout, result.Stderr)
	}

	var scan struct {
		Items []struct {
			ID             string `json:"id"`
			Tool           string `json:"tool"`
			Classification string `json:"classification"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &scan); err != nil {
		t.Fatalf("decode scan JSON: %v\nstdout:\n%s", err, result.Stdout)
	}

	byID := make(map[string]string)
	for _, entry := range scan.Items {
		if entry.Tool != "cursor" {
			continue
		}
		byID[entry.ID] = entry.Classification
	}

	if classification, ok := byID["live-cursor-entry"]; !ok {
		t.Errorf("scan did not report live-cursor-entry Cursor fixture")
	} else if classification != "live" {
		t.Errorf("live-cursor-entry classification = %q; want 'live'", classification)
	}

	if classification, ok := byID["orphaned-cursor-entry"]; !ok {
		t.Errorf("scan did not report orphaned-cursor-entry Cursor fixture")
	} else if classification != "orphaned" {
		t.Errorf("orphaned-cursor-entry classification = %q; want 'orphaned'", classification)
	}

	if classification, ok := byID["undetermined-cursor-entry"]; !ok {
		t.Errorf("scan did not report undetermined-cursor-entry Cursor fixture")
	} else if classification != "undetermined" {
		t.Errorf("undetermined-cursor-entry classification = %q; want 'undetermined'", classification)
	}
}

// TestWindowsAgentStateCleanupEndToEndUnaudited exercises the Windows
// agent-state cleanup mutation route end to end: an orphaned Claude store is
// classified, selected by a dry-run plan, and removed by clean --force. The
// name is kept because CI selects this test by name.
func TestWindowsAgentStateCleanupEndToEndUnaudited(t *testing.T) {
	home := filepath.Join(t.TempDir(), "profile")
	claudeProjectsBase := filepath.Join(home, ".claude", "projects")

	orphanedCWD := filepath.Join(home, "workspace", "cleanup-target")
	orphanedSessionDir := filepath.Join(claudeProjectsBase, "cleanup-entry")
	writeWindowsClaudeSession(t, orphanedSessionDir, orphanedCWD)

	if got := windowsAgentStateClassification(t, home, "cleanup-entry"); got != "orphaned" {
		t.Fatalf("cleanup-entry classification = %q; want 'orphaned'", got)
	}

	plan := runCLIContract(t, home, nil, windowsAgentStateCleanArgs("--dry-run", "--json", "--include-paths")...)
	if plan.ExitCode != 0 {
		t.Fatalf("clean dry-run exit = %d\nstdout:\n%s\nstderr:\n%s", plan.ExitCode, plan.Stdout, plan.Stderr)
	}
	var planOutput struct {
		Rows []struct {
			Decision    string   `json:"decision"`
			Path        *string  `json:"path"`
			ReasonCodes []string `json:"reason_codes"`
		} `json:"rows"`
	}
	if err := json.Unmarshal([]byte(plan.Stdout), &planOutput); err != nil {
		t.Fatalf("decode clean plan JSON: %v\nstdout:\n%s", err, plan.Stdout)
	}
	selected := false
	for _, row := range planOutput.Rows {
		if row.Path != nil && strings.EqualFold(filepath.Clean(*row.Path), filepath.Clean(orphanedSessionDir)) {
			selected = row.Decision == "selected" && slices.Contains(row.ReasonCodes, "agent_state_orphaned")
			if !selected {
				t.Fatalf("dry-run row for orphaned store = %+v; want selected agent_state_orphaned", row)
			}
		}
	}
	if !selected {
		t.Fatalf("dry-run plan has no row for %s\nstdout:\n%s", orphanedSessionDir, plan.Stdout)
	}
	if _, err := os.Stat(orphanedSessionDir); err != nil {
		t.Fatalf("dry-run mutated the orphaned store: %v", err)
	}

	clean := runCLIContract(t, home, nil, windowsAgentStateCleanArgs("--force")...)
	if clean.ExitCode != 0 {
		t.Fatalf("clean --force exit = %d\nstdout:\n%s\nstderr:\n%s", clean.ExitCode, clean.Stdout, clean.Stderr)
	}
	if _, err := os.Lstat(orphanedSessionDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("orphaned store still present after clean --force (lstat err = %v)\nstdout:\n%s\nstderr:\n%s",
			err, clean.Stdout, clean.Stderr)
	}
	if _, err := os.Stat(claudeProjectsBase); err != nil {
		t.Fatalf("clean removed the Claude projects container: %v", err)
	}
}

// TestWindowsRecordedCWDVolumeAmbiguity confirms that agent-state entries with
// unverifiable Windows volume IDs stay undetermined and are never cleaned.
func TestWindowsRecordedCWDVolumeAmbiguity(t *testing.T) {
	home := filepath.Join(t.TempDir(), "profile")
	claudeProjectsBase := filepath.Join(home, ".claude", "projects")

	// A network-share cwd cannot be proven absent on a local volume.
	ambiguousCWD := `\\network-share\workspace\project`
	ambiguousSessionDir := filepath.Join(claudeProjectsBase, "ambiguous-entry")
	writeWindowsClaudeSession(t, ambiguousSessionDir, ambiguousCWD)

	if got := windowsAgentStateClassification(t, home, "ambiguous-entry"); got != "undetermined" {
		t.Fatalf("ambiguous-entry classification = %q; want 'undetermined' for unverifiable volume", got)
	}

	clean := runCLIContract(t, home, nil, windowsAgentStateCleanArgs("--force")...)
	if clean.ExitCode != 0 {
		t.Fatalf("clean --force exit = %d\nstdout:\n%s\nstderr:\n%s", clean.ExitCode, clean.Stdout, clean.Stderr)
	}
	if _, err := os.Stat(filepath.Join(ambiguousSessionDir, "session.jsonl")); err != nil {
		t.Fatalf("clean --force removed the undetermined store: %v\nstdout:\n%s\nstderr:\n%s",
			err, clean.Stdout, clean.Stderr)
	}
}

func writeWindowsClaudeSession(t *testing.T, sessionDir, cwd string) {
	t.Helper()
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		t.Fatal(err)
	}
	line, err := json.Marshal(map[string]interface{}{
		"type":    "session",
		"message": "private transcript content must not be parsed",
		"cwd":     cwd,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sessionDir, "session.jsonl"), append(line, '\n'), 0644); err != nil {
		t.Fatal(err)
	}
}

func windowsAgentStateClassification(t *testing.T, home, id string) string {
	t.Helper()
	result := runCLIContract(t, home, nil, "scan", "--json")
	if result.ExitCode != 0 {
		t.Fatalf("scan exit = %d\nstdout:\n%s\nstderr:\n%s", result.ExitCode, result.Stdout, result.Stderr)
	}
	var scan struct {
		Items []struct {
			ID             string `json:"id"`
			Tool           string `json:"tool"`
			Classification string `json:"classification"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &scan); err != nil {
		t.Fatalf("decode scan JSON: %v\nstdout:\n%s", err, result.Stdout)
	}
	for _, item := range scan.Items {
		if item.Tool == "claude" && item.ID == id {
			return item.Classification
		}
	}
	t.Fatalf("scan did not discover Claude fixture %q:\n%s", id, result.Stdout)
	return ""
}

// --age=0s is rejected by the positive-age contract; grace 0s makes an
// orphaned store eligible immediately.
func windowsAgentStateCleanArgs(extra ...string) []string {
	args := []string{"clean", "--no-guide", "--age=1ns", "--agent-state-grace=0s", "--category=agent-state"}
	return append(args, extra...)
}
