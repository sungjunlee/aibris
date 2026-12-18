package apfs

import (
	"errors"
	"strings"
	"testing"
)

func TestParseCountIgnoresDiagnosticsAndNonSnapshotLines(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "empty",
			input: "",
			want:  0,
		},
		{
			name:  "header only",
			input: "Snapshots for disk /:\n",
			want:  0,
		},
		{
			name:  "warning on success",
			input: "Snapshots for disk /:\nWarning: could not inspect some snapshot metadata\n2026-08-17-101530\n",
			want:  1,
		},
		{
			name:  "non-timestamp diagnostic mentioning timestamp",
			input: "tmutil: warning: snapshot 2026-08-17-101530 could not be thinned\n",
			want:  0,
		},
		{
			name:  "valid bare timestamps",
			input: "Snapshots for disk /:\n2026-08-17-101530\n2026-08-18-235959\n",
			want:  2,
		},
		{
			name:  "valid Time Machine snapshot ids",
			input: "Snapshots for disk /:\ncom.apple.TimeMachine.2026-08-17-101530.local\ncom.apple.TimeMachine.2026-08-18-000000\n",
			want:  2,
		},
		{
			name: "malformed timestamps ignored",
			input: strings.Join([]string{
				"2026-08-17-10153",
				"2026-08-17-1015300",
				"2026-13-17-101530",
				"2026-08-32-101530",
				"2026-08-17-250000",
				"2026-08-17 101530",
				"not-a-timestamp",
				"com.apple.TimeMachine..local",
				"com.apple.TimeMachine.not-a-timestamp.local",
				"com.apple.TimeMachine.2026-99-17-101530.local",
				"com.apple.os.update-AAA",
				"",
			}, "\n") + "\n",
			want: 0,
		},
		{
			name:  "blank and whitespace lines ignored",
			input: "\n   \n\t\n2026-08-17-101530\n",
			want:  1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseCount([]byte(tt.input)); got != tt.want {
				t.Fatalf("ParseCount(%q) = %d; want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestFormatErrorKeepsDiagnosticsAndSanitizesSnapshots(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		err        error
		out        string
		wantParts  []string
		wantAbsent []string
	}{
		{
			name:       "strips header and snapshot ids",
			args:       []string{"listlocalsnapshots", "/"},
			err:        errors.New("exit status 1"),
			out:        "Snapshots for disk /:\ncom.apple.TimeMachine.2026-08-17-101530.local\ncom.apple.os.update-AAA\n2026-08-17-101530\nfailed to list snapshots\n",
			wantParts:  []string{"tmutil listlocalsnapshots", "exit status 1", "failed to list snapshots"},
			wantAbsent: []string{"Snapshots for", "com.apple.TimeMachine", "com.apple.os.update", "2026-08-17-101530", "/"},
		},
		{
			name:       "strips snapshot-only output",
			args:       []string{"listlocalsnapshots", "/"},
			err:        errors.New("exit status 1"),
			out:        "Snapshots for disk /:\n2026-08-17-101530\n",
			wantParts:  []string{"tmutil listlocalsnapshots", "exit status 1"},
			wantAbsent: []string{"Snapshots for", "2026-08-17-101530", "/"},
		},
		{
			name:       "empty output and no args",
			args:       nil,
			err:        errors.New("boom"),
			out:        "",
			wantParts:  []string{"tmutil: boom"},
			wantAbsent: []string{"\n"},
		},
		{
			name:       "removes thin request arguments from command name",
			args:       []string{"thinlocalsnapshots", "/", "21474836480", "4"},
			err:        errors.New("exit status 1"),
			out:        "operation not permitted\n",
			wantParts:  []string{"tmutil thinlocalsnapshots", "exit status 1", "operation not permitted"},
			wantAbsent: []string{"/", "21474836480", "urgency", " 4"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatError(tt.args, tt.err, []byte(tt.out)).Error()
			for _, want := range tt.wantParts {
				if !strings.Contains(got, want) {
					t.Errorf("FormatError() = %q; want substring %q", got, want)
				}
			}
			for _, absent := range tt.wantAbsent {
				if strings.Contains(got, absent) {
					t.Errorf("FormatError() = %q; must not contain %q", got, absent)
				}
			}
		})
	}
}
