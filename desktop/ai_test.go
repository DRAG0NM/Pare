package main

import (
	"context"
	"testing"
	"time"
)

func TestResetAIStateClearsSessionAndCancelsRun(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	a := &App{ai: investigation{cancel: cancel, runs: 3, visited: []string{"a"}, totalSteps: 9, totalTokens: 42, totalElapsed: time.Second}}
	a.resetAIState()
	if ctx.Err() != context.Canceled {
		t.Fatalf("active investigation not cancelled: %v", ctx.Err())
	}
	if a.ai.runs != 0 || len(a.ai.visited) != 0 || a.ai.totalSteps != 0 || a.ai.totalTokens != 0 || a.ai.totalElapsed != 0 {
		t.Fatalf("AI session was not reset: runs=%d visited=%v steps=%d tokens=%d elapsed=%s", a.ai.runs, a.ai.visited, a.ai.totalSteps, a.ai.totalTokens, a.ai.totalElapsed)
	}
}

func TestMergePathsDeduplicatesAcrossRuns(t *testing.T) {
	got := mergePaths([]string{"a", "b"}, []string{"b", "c", ""})
	if len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "c" {
		t.Fatalf("mergePaths = %v", got)
	}
}
