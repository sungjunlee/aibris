package cmd

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sungjunlee/aibris/internal/types"
)

func TestBuildGuidedCleanStateFailsClosedOnGetwdError(t *testing.T) {
	sentinel := errors.New("getwd failed")
	state, err := buildGuidedCleanStateWithGetwd(
		context.Background(),
		&types.ScanResult{},
		scanSource{},
		3*24*time.Hour,
		"",
		func() (string, error) { return "", sentinel },
	)
	if !errors.Is(err, sentinel) {
		t.Fatalf("err = %v; want %v", err, sentinel)
	}
	if len(state.Rows) != 0 || len(state.Units) != 0 {
		t.Fatalf("Getwd error produced guided state: %+v", state)
	}
}
