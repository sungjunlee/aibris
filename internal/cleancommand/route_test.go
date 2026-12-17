package cleancommand

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestCleanCommandRouteSelectionAndSelectors(t *testing.T) {
	tests := []struct {
		name     string
		strip    bool
		pressure bool
		want     string
	}{
		{name: "default delete", strip: false, pressure: false, want: "delete"},
		{name: "pressure", strip: false, pressure: true, want: "pressure"},
		{name: "strip wins over pressure", strip: true, pressure: true, want: "strip"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ScanSelector(tt.strip, tt.pressure); got != tt.want {
				t.Fatalf("ScanSelector(%v, %v) = %q; want %q", tt.strip, tt.pressure, got, tt.want)
			}
		})
	}

	t.Run("include-paths allowed with json dry-run", func(t *testing.T) {
		route, errMsg := SelectRoute(RouteInput{
			IncludePaths: true,
			JSON:         true,
			DryRun:       true,
		}, nil, nil)
		if errMsg != "" || route != RouteJSON {
			t.Fatalf("route = %q, err = %q; want json route", route, errMsg)
		}
	})

	t.Run("apfs conflict callback error is returned", func(t *testing.T) {
		cmd := &cobra.Command{}
		calls := 0
		route, errMsg := SelectRoute(RouteInput{APFSSnapshots: true}, func(got *cobra.Command) string {
			calls++
			if got != cmd {
				t.Errorf("conflict callback command = %p; want %p", got, cmd)
			}
			return "error: conflicting flag"
		}, cmd)
		if route != "" || errMsg != "error: conflicting flag" {
			t.Fatalf("route = %q, err = %q; want conflict error", route, errMsg)
		}
		if calls != 1 {
			t.Fatalf("conflict callback calls = %d; want 1", calls)
		}
	})

	t.Run("apfs conflict callback success selects apfs route", func(t *testing.T) {
		cmd := &cobra.Command{}
		calls := 0
		route, errMsg := SelectRoute(RouteInput{APFSSnapshots: true}, func(got *cobra.Command) string {
			calls++
			if got != cmd {
				t.Errorf("conflict callback command = %p; want %p", got, cmd)
			}
			return ""
		}, cmd)
		if errMsg != "" || route != RouteAPFS {
			t.Fatalf("route = %q, err = %q; want apfs route", route, errMsg)
		}
		if calls != 1 {
			t.Fatalf("conflict callback calls = %d; want 1", calls)
		}
	})

	stripConflict := "error: --strip cannot be combined with --json, --interactive, --guide, or --receipt-file"
	stripTests := []struct {
		name  string
		input RouteInput
	}{
		{name: "strip with interactive", input: RouteInput{Strip: true, Interactive: true}},
		{name: "strip with guide", input: RouteInput{Strip: true, Guide: true}},
		{name: "strip with receipt-file", input: RouteInput{Strip: true, ReceiptFile: "receipt.json"}},
	}
	for _, tt := range stripTests {
		t.Run(tt.name, func(t *testing.T) {
			route, errMsg := SelectRoute(tt.input, nil, nil)
			if route != "" || errMsg != stripConflict {
				t.Fatalf("route = %q, err = %q; want strip conflict", route, errMsg)
			}
		})
	}
}
