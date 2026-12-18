package cleanjson

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sungjunlee/aibris/internal/cleaner"
	"github.com/sungjunlee/aibris/internal/confirminput"
	"github.com/sungjunlee/aibris/internal/testutil"
	"github.com/sungjunlee/aibris/internal/types"
)

func TestJSONConfirmationInput(t *testing.T) {
	for _, input := range []string{"y\n", "n\n", "", "invalid\n"} {
		approved, cancelled, err := readConfirmation(t.Context(), confirminput.NewReader(strings.NewReader(input)))
		if err != nil {
			t.Fatalf("input %q error: %v", input, err)
		}
		if approved != (input == "y\n") || cancelled != (input == "") {
			t.Fatalf("input %q = approved %t, cancelled %t", input, approved, cancelled)
		}
	}
}

func TestJSONConfirmationCancellation(t *testing.T) {
	input, writer := io.Pipe()
	defer input.Close()
	defer writer.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	started := make(chan struct{})
	done := make(chan bool, 1)
	go func() {
		approved, cancelled, err := readConfirmation(ctx, confirminput.NewReader(&jsonConfirmationBarrier{Reader: input, started: started}))
		done <- err == nil && !approved && cancelled
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("confirmation did not read")
	}
	cancel()
	select {
	case ok := <-done:
		if !ok {
			t.Fatal("JSON confirmation accepted cancelled input")
		}
	case <-time.After(time.Second):
		t.Fatal("JSON confirmation ignored cancellation")
	}
}

type jsonConfirmationBarrier struct {
	io.Reader
	started chan struct{}
}

func (r *jsonConfirmationBarrier) Read(p []byte) (int, error) {
	close(r.started)
	return r.Reader.Read(p)
}

type jsonConfirmationCancellingReader struct{ cancel context.CancelFunc }

func (r jsonConfirmationCancellingReader) Read(p []byte) (int, error) {
	r.cancel()
	return copy(p, "y\n"), io.EOF
}

func TestJSONConfirmationCancellationWinsInput(t *testing.T) {
	for i := 0; i < 100; i++ {
		ctx, cancel := context.WithCancel(t.Context())
		approved, cancelled, err := readConfirmation(ctx, confirminput.NewReader(jsonConfirmationCancellingReader{cancel}))
		cancel()
		if err != nil || approved || !cancelled {
			t.Fatalf("input during cancellation = approved %t, cancelled %t, err %v", approved, cancelled, err)
		}
	}
}

type jsonConfirmationErrorReader struct{}

func (jsonConfirmationErrorReader) Read([]byte) (int, error) {
	return 0, io.ErrUnexpectedEOF
}

func TestJSONConfirmationReadErrorSurfaced(t *testing.T) {
	for _, interactive := range []bool{false, true} {
		name := "batch"
		if interactive {
			name = "interactive"
		}
		t.Run(name, func(t *testing.T) {
			receipt, err := executeReceiptWithInput(t, t.Context(), jsonConfirmationErrorReader{}, interactive)
			if !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("confirmation read error = %v; want io.ErrUnexpectedEOF", err)
			}
			if receipt.Status != ReceiptStatusFailed {
				t.Fatalf("receipt status = %q; want failed", receipt.Status)
			}
			if len(receipt.PhysicalTargets) != 1 {
				t.Fatalf("receipt targets = %+v; want one", receipt.PhysicalTargets)
			}
			target := receipt.PhysicalTargets[0]
			if target.State != ReceiptStatusFailed || !target.Requested ||
				!slices.Contains(target.ReasonCodes, "confirmation_failed") ||
				slices.Contains(target.ReasonCodes, "confirmation_cancelled") ||
				slices.Contains(target.ReasonCodes, "cancelled_during_confirmation") {
				t.Fatalf("read error target = %+v; want failed confirmation_failed", target)
			}
		})
	}
}

func TestJSONConfirmationContextCancellationPreserved(t *testing.T) {
	for _, interactive := range []bool{false, true} {
		name := "batch"
		if interactive {
			name = "interactive"
		}
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			receipt, err := executeReceiptWithInput(t, ctx, strings.NewReader("y\n"), interactive)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("cancelled confirmation error = %v; want context.Canceled", err)
			}
			if receipt.Status != ReceiptStatusCancelled {
				t.Fatalf("receipt status = %q; want cancelled", receipt.Status)
			}
			if len(receipt.PhysicalTargets) != 1 {
				t.Fatalf("receipt targets = %+v; want one", receipt.PhysicalTargets)
			}
			target := receipt.PhysicalTargets[0]
			if target.State != ReceiptStatusCancelled || !target.Requested ||
				slices.Contains(target.ReasonCodes, "confirmation_failed") {
				t.Fatalf("cancelled target = %+v; want cancelled without confirmation_failed", target)
			}
		})
	}
}

func executeReceiptWithInput(t *testing.T, ctx context.Context, reader io.Reader, interactive bool) (Receipt, error) {
	t.Helper()
	home := t.TempDir()
	testutil.SetHome(t, home)
	item := types.DebrisInfo{
		Path:     filepath.Join(home, "cache"),
		ID:       "cache",
		Category: types.CategoryNodeModules,
		Tool:     types.ToolNodeModules,
		Size:     8,
	}
	key, ok := cleaner.TargetPathKey(item.Path)
	if !ok {
		t.Fatal("fixture path has no identity")
	}
	document := Plan{PhysicalTargets: []PhysicalTarget{{
		ID:       "target-1",
		Decision: DecisionSelected,
		Bytes:    item.Size,
	}}}
	components := []SnapshotComponent{{Key: key, Owner: item}}
	prepared := []PreparedTarget{{Item: item, ReceiptTargetKey: RowIdentityKey(item)}}
	return ExecuteReceipt(
		ctx,
		confirminput.NewReader(reader),
		document,
		components,
		func() []types.DebrisInfo { return []types.DebrisInfo{item} },
		prepared,
		false,
		false,
		interactive,
		func(context.Context, time.Time) error {
			t.Fatal("plan validation ran after confirmation input failure")
			return nil
		},
		func(context.Context, []PreparedTarget) (ExecutionReceipt, error) {
			t.Fatal("execution ran after confirmation input failure")
			return ExecutionReceipt{}, nil
		},
		func() (int, error) { return 0, nil },
		func(error) bool { return false },
	)
}
