package rehearsal_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"robot4s/internal/errs"
	"robot4s/internal/rehearsal"
)

var errStage = errors.New("stage failed")

func TestStagesAreTheShowroomScenes(t *testing.T) {
	stages := rehearsal.Stages()
	if len(stages) != 6 {
		t.Fatalf("the rehearsal has %d stages, want 6", len(stages))
	}
	seen := map[string]struct{}{}
	for _, stage := range stages {
		if stage == "" {
			t.Fatal("a stage has no name")
		}
		if _, dup := seen[stage]; dup {
			t.Fatalf("stage %q appears twice", stage)
		}
		seen[stage] = struct{}{}
	}
}

func TestNewRaisesASillyWorkerCount(t *testing.T) {
	for _, workers := range []int{0, -1, -10} {
		runner := rehearsal.New(rehearsal.Config{Workers: workers}, func(context.Context, string) error { return nil })
		if runner.Config().Workers != 1 {
			t.Fatalf("Workers = %d, want 1", runner.Config().Workers)
		}
	}
}

func TestNewKeepsTheConfig(t *testing.T) {
	cfg := rehearsal.Config{Budget: 3 * time.Second, Workers: 4}
	runner := rehearsal.New(cfg, func(context.Context, string) error { return nil })
	if runner.Config() != cfg {
		t.Fatalf("Config() = %+v, want %+v", runner.Config(), cfg)
	}
}

func TestRunWithoutAStageFunction(t *testing.T) {
	runner := rehearsal.New(rehearsal.Config{Workers: 2}, nil)
	if _, err := runner.Run(context.Background(), rehearsal.Stages()); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("Run returned %v, want ErrInvalid", err)
	}
}

func TestRunWithoutStages(t *testing.T) {
	runner := rehearsal.New(rehearsal.Config{Workers: 2}, func(context.Context, string) error { return nil })
	summary, err := runner.Run(context.Background(), nil)
	if err != nil {
		t.Fatalf("Run returned %v", err)
	}
	if summary.Total != 0 || summary.Executed != 0 || summary.Skipped != 0 {
		t.Fatalf("summary = %+v", summary)
	}
	if summary.Aborted {
		t.Fatal("an empty rehearsal should not report itself aborted")
	}
}

func TestRunAcceptsANilContext(t *testing.T) {
	runner := rehearsal.New(rehearsal.Config{Workers: 2}, func(context.Context, string) error { return nil })
	//lint:ignore SA1012 the runner is documented to accept a nil context
	summary, err := runner.Run(nil, []string{"a", "b"})
	if err != nil {
		t.Fatalf("Run returned %v", err)
	}
	if summary.Executed != 2 {
		t.Fatalf("Executed = %d, want 2", summary.Executed)
	}
}

func TestRunReportsFailures(t *testing.T) {
	runner := rehearsal.New(rehearsal.Config{Budget: time.Second, Workers: 2},
		func(_ context.Context, stage string) error {
			if stage == "wok-preheat" {
				return errStage
			}
			return nil
		})
	stages := rehearsal.Stages()
	summary, err := runner.Run(context.Background(), stages)
	if err != nil {
		t.Fatalf("Run returned %v", err)
	}
	if summary.Executed != len(stages) {
		t.Fatalf("Executed = %d, want %d", summary.Executed, len(stages))
	}
	if summary.Failed != 1 {
		t.Fatalf("Failed = %d, want 1", summary.Failed)
	}
	if summary.Succeeded != len(stages)-1 {
		t.Fatalf("Succeeded = %d, want %d", summary.Succeeded, len(stages)-1)
	}
	for _, result := range summary.Results {
		if result.Stage == "wok-preheat" {
			if result.Err == "" {
				t.Fatal("the failing stage reported no error")
			}
			continue
		}
		if result.Err != "" {
			t.Fatalf("stage %q reported %q", result.Stage, result.Err)
		}
	}
}

func TestRunKeepsTheOrderOfTheStages(t *testing.T) {
	runner := rehearsal.New(rehearsal.Config{Budget: time.Second, Workers: 3},
		func(context.Context, string) error { return nil })
	stages := rehearsal.Stages()
	summary, err := runner.Run(context.Background(), stages)
	if err != nil {
		t.Fatalf("Run returned %v", err)
	}
	if len(summary.Results) != len(stages) {
		t.Fatalf("Results holds %d entries, want %d", len(summary.Results), len(stages))
	}
	for i, stage := range stages {
		if summary.Results[i].Stage != stage {
			t.Fatalf("result %d is for %q, want %q", i, summary.Results[i].Stage, stage)
		}
	}
}

func TestRunOnACancelledContext(t *testing.T) {
	var ran int
	runner := rehearsal.New(rehearsal.Config{Budget: time.Second, Workers: 2},
		func(context.Context, string) error {
			ran++
			return nil
		})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	stages := rehearsal.Stages()
	summary, err := runner.Run(ctx, stages)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run returned %v, want context.Canceled", err)
	}
	if !summary.Aborted {
		t.Fatal("Aborted = false, want true")
	}
	if summary.Skipped != len(stages) {
		t.Fatalf("Skipped = %d, want %d", summary.Skipped, len(stages))
	}
	if summary.Executed != 0 {
		t.Fatalf("Executed = %d, want 0", summary.Executed)
	}
	if ran != 0 {
		t.Fatalf("the stage function ran %d times, want 0", ran)
	}
}

func TestRunRunsEveryStageExactlyOnce(t *testing.T) {
	var mu sync.Mutex
	seen := map[string]int{}
	runner := rehearsal.New(rehearsal.Config{Budget: time.Second, Workers: 3},
		func(_ context.Context, stage string) error {
			mu.Lock()
			seen[stage]++
			mu.Unlock()
			return nil
		})

	stages := rehearsal.Stages()
	summary, err := runner.Run(context.Background(), stages)
	if err != nil {
		t.Fatalf("Run returned %v", err)
	}
	if summary.Executed != len(stages) {
		t.Fatalf("Executed = %d, want %d", summary.Executed, len(stages))
	}
	for _, stage := range stages {
		if seen[stage] != 1 {
			t.Fatalf("stage %q ran %d times, want once", stage, seen[stage])
		}
	}
}
