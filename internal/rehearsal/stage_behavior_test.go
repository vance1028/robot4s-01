package rehearsal_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"robot4s/internal/rehearsal"
)

// record is what one stage saw while it ran.
type record struct {
	stage string
	// ctxErr is the state of the context the stage was handed.
	ctxErr error
	// deadline is the deadline the stage was handed, if any.
	deadline time.Time
	hasDue   bool
}

// runnerRecording builds a runner whose stage function writes down what it saw.
func runnerRecording(cfg rehearsal.Config) (*rehearsal.Runner, func() []record) {
	var mu sync.Mutex
	var seen []record

	runner := rehearsal.New(cfg, func(ctx context.Context, stage string) error {
		due, ok := ctx.Deadline()
		mu.Lock()
		seen = append(seen, record{stage: stage, ctxErr: ctx.Err(), deadline: due, hasDue: ok})
		mu.Unlock()
		return ctx.Err()
	})

	return runner, func() []record {
		mu.Lock()
		defer mu.Unlock()
		out := make([]record, len(seen))
		copy(out, seen)
		return out
	}
}

func TestRehearsalStagesGetALiveContext(t *testing.T) {
	runner, records := runnerRecording(rehearsal.Config{Budget: 2 * time.Second, Workers: 2})
	stages := rehearsal.Stages()

	summary, err := runner.Run(context.Background(), stages)
	if err != nil {
		t.Fatalf("Run returned %v", err)
	}
	if summary.Executed != len(stages) {
		t.Fatalf("Executed = %d, want %d", summary.Executed, len(stages))
	}
	if summary.Succeeded != len(stages) {
		t.Fatalf("Succeeded = %d, want %d", summary.Succeeded, len(stages))
	}
	if summary.Failed != 0 {
		t.Fatalf("Failed = %d, want 0", summary.Failed)
	}

	seen := records()
	if len(seen) != len(stages) {
		t.Fatalf("%d stages ran, want %d", len(seen), len(stages))
	}
	for _, item := range seen {
		if item.ctxErr != nil {
			t.Errorf("stage %q was handed a context that is already done: %v", item.stage, item.ctxErr)
		}
	}
}

func TestRehearsalStagesGetTheirOwnDeadline(t *testing.T) {
	const budget = 2 * time.Second
	runner, records := runnerRecording(rehearsal.Config{Budget: budget, Workers: 1})

	before := time.Now()
	if _, err := runner.Run(context.Background(), rehearsal.Stages()); err != nil {
		t.Fatalf("Run returned %v", err)
	}

	for _, item := range records() {
		if !item.hasDue {
			t.Errorf("stage %q was handed a context without a deadline", item.stage)
			continue
		}
		if !item.deadline.After(before) {
			t.Errorf("stage %q was handed a deadline of %v, which is not in the future", item.stage, item.deadline)
		}
		if item.deadline.After(before.Add(budget + time.Second)) {
			t.Errorf("stage %q was handed a deadline of %v, far beyond the budget", item.stage, item.deadline)
		}
	}
}

func TestRehearsalStagesRunWithoutABudget(t *testing.T) {
	runner, records := runnerRecording(rehearsal.Config{Workers: 2})
	stages := rehearsal.Stages()

	summary, err := runner.Run(context.Background(), stages)
	if err != nil {
		t.Fatalf("Run returned %v", err)
	}
	if summary.Executed != len(stages) || summary.Succeeded != len(stages) {
		t.Fatalf("summary = %+v", summary)
	}
	for _, item := range records() {
		if item.ctxErr != nil {
			t.Errorf("stage %q was handed a context that is already done: %v", item.stage, item.ctxErr)
		}
		if item.hasDue {
			t.Errorf("stage %q was handed a deadline even though there is no budget", item.stage)
		}
	}
}

func TestRehearsalStagesRunOnTheFirstCall(t *testing.T) {
	runner, _ := runnerRecording(rehearsal.Config{Budget: 2 * time.Second, Workers: 2})
	stages := rehearsal.Stages()

	summary, err := runner.Run(context.Background(), stages)
	if err != nil {
		t.Fatalf("the first rehearsal returned %v", err)
	}
	if summary.Aborted {
		t.Error("the first rehearsal reported itself aborted")
	}
	if summary.Skipped != 0 {
		t.Errorf("Skipped = %d, want 0", summary.Skipped)
	}
	if summary.Executed != len(stages) {
		t.Errorf("Executed = %d, want %d", summary.Executed, len(stages))
	}
}

func TestRehearsalStagesRunOnEveryCall(t *testing.T) {
	runner, _ := runnerRecording(rehearsal.Config{Budget: 2 * time.Second, Workers: 2})
	stages := rehearsal.Stages()

	for round := 1; round <= 4; round++ {
		summary, err := runner.Run(context.Background(), stages)
		if err != nil {
			t.Fatalf("rehearsal %d returned %v", round, err)
		}
		if summary.Executed != len(stages) {
			t.Errorf("rehearsal %d executed %d stages, want %d", round, summary.Executed, len(stages))
		}
		if summary.Skipped != 0 {
			t.Errorf("rehearsal %d skipped %d stages, want 0", round, summary.Skipped)
		}
		if summary.Aborted {
			t.Errorf("rehearsal %d reported itself aborted", round)
		}
	}
}

func TestRehearsalStagesRunWithASingleStage(t *testing.T) {
	runner, records := runnerRecording(rehearsal.Config{Budget: 2 * time.Second, Workers: 2})

	summary, err := runner.Run(context.Background(), []string{"wok-preheat"})
	if err != nil {
		t.Fatalf("Run returned %v", err)
	}
	if summary.Executed != 1 || summary.Succeeded != 1 {
		t.Fatalf("summary = %+v", summary)
	}
	seen := records()
	if len(seen) != 1 {
		t.Fatalf("%d stages ran, want 1", len(seen))
	}
	if seen[0].ctxErr != nil {
		t.Fatalf("the only stage was handed a context that is already done: %v", seen[0].ctxErr)
	}
}

func TestRehearsalStagesRunWithDifferentBudgets(t *testing.T) {
	budgets := []time.Duration{0, time.Millisecond * 500, time.Second, 5 * time.Second, time.Minute}
	for _, budget := range budgets {
		runner, records := runnerRecording(rehearsal.Config{Budget: budget, Workers: 2})
		stages := rehearsal.Stages()

		summary, err := runner.Run(context.Background(), stages)
		if err != nil {
			t.Errorf("budget %v: Run returned %v", budget, err)
			continue
		}
		if summary.Executed != len(stages) {
			t.Errorf("budget %v: Executed = %d, want %d", budget, summary.Executed, len(stages))
		}
		for _, item := range records() {
			if item.ctxErr != nil {
				t.Errorf("budget %v: stage %q was handed a done context: %v", budget, item.stage, item.ctxErr)
			}
		}
	}
}

func TestRehearsalStagesRunWithASingleWorker(t *testing.T) {
	runner, records := runnerRecording(rehearsal.Config{Budget: 2 * time.Second, Workers: 1})
	stages := rehearsal.Stages()

	summary, err := runner.Run(context.Background(), stages)
	if err != nil {
		t.Fatalf("Run returned %v", err)
	}
	if summary.Executed != len(stages) {
		t.Fatalf("Executed = %d, want %d", summary.Executed, len(stages))
	}
	if len(records()) != len(stages) {
		t.Fatalf("%d stages ran, want %d", len(records()), len(stages))
	}
}

func TestRehearsalStagesStillHonourAnOutsideCancel(t *testing.T) {
	var ran int
	var mu sync.Mutex
	runner := rehearsal.New(rehearsal.Config{Budget: 2 * time.Second, Workers: 2},
		func(context.Context, string) error {
			mu.Lock()
			ran++
			mu.Unlock()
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
		t.Error("Aborted = false, want true")
	}
	if summary.Executed != 0 {
		t.Errorf("Executed = %d, want 0", summary.Executed)
	}
	mu.Lock()
	got := ran
	mu.Unlock()
	if got != 0 {
		t.Errorf("the stage function ran %d times, want 0", got)
	}
}

func TestRehearsalStagesReportEveryStageAsRun(t *testing.T) {
	runner, _ := runnerRecording(rehearsal.Config{Budget: 2 * time.Second, Workers: 2})
	stages := rehearsal.Stages()

	summary, err := runner.Run(context.Background(), stages)
	if err != nil {
		t.Fatalf("Run returned %v", err)
	}
	if len(summary.Results) != len(stages) {
		t.Fatalf("Results holds %d entries, want %d", len(summary.Results), len(stages))
	}
	for i, result := range summary.Results {
		if result.Stage != stages[i] {
			t.Errorf("result %d is for %q, want %q", i, result.Stage, stages[i])
		}
		if result.Skipped {
			t.Errorf("stage %q was skipped", result.Stage)
		}
		if result.Err != "" {
			t.Errorf("stage %q reported %q", result.Stage, result.Err)
		}
	}
	if summary.Executed+summary.Skipped != summary.Total {
		t.Errorf("executed %d plus skipped %d does not add up to %d",
			summary.Executed, summary.Skipped, summary.Total)
	}
	if summary.Succeeded+summary.Failed != summary.Executed {
		t.Errorf("succeeded %d plus failed %d does not add up to the %d executed",
			summary.Succeeded, summary.Failed, summary.Executed)
	}
}
