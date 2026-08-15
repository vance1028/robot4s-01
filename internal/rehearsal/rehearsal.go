// Package rehearsal walks the showroom through a dry run of a day.
//
// Before the doors open, the floor staff rehearse the day stage by stage: the
// dance squad lines up, the dogs are woken, the wok is heated. Each stage gets
// its own slice of the rehearsal budget, and the whole run can be called off
// from the outside at any moment.
package rehearsal

import (
	"context"
	"fmt"
	"time"

	"robot4s/internal/errs"
)

// Config configures a runner.
type Config struct {
	// Budget bounds how long one stage may take. Zero means no bound.
	Budget time.Duration
	// Workers bounds how many stages run at the same time. Below one becomes one.
	Workers int
}

// StageFunc walks one stage of the rehearsal.
type StageFunc func(ctx context.Context, stage string) error

// Result is the outcome of one stage.
type Result struct {
	Stage string `json:"stage"`
	// Err carries the failure of the stage, empty when it went through.
	Err string `json:"error,omitempty"`
	// Skipped reports that the stage never ran because the run was called off.
	Skipped bool `json:"skipped"`
}

// Summary is the outcome of one whole rehearsal.
type Summary struct {
	Total     int `json:"total"`
	Executed  int `json:"executed"`
	Succeeded int `json:"succeeded"`
	Failed    int `json:"failed"`
	Skipped   int `json:"skipped"`
	// Aborted reports that the run was called off before it finished.
	Aborted bool     `json:"aborted"`
	Results []Result `json:"results"`
}

// Runner walks the stages of a rehearsal.
//
// A Runner has no per-run state: the same Runner serves every rehearsal of the
// process, and two rehearsals never see each other's context or results.
type Runner struct {
	cfg Config
	fn  StageFunc
}

// New builds a runner. A nil stage function is rejected by Run.
func New(cfg Config, fn StageFunc) *Runner {
	if cfg.Workers < 1 {
		cfg.Workers = 1
	}
	return &Runner{cfg: cfg, fn: fn}
}

// Config returns the configuration of the runner.
func (r *Runner) Config() Config { return r.cfg }

// stageContext derives the context of one stage from the context of the run.
//
// The caller owns the returned cancel function and has to call it once the stage
// is done; the context stays usable until then, which is what gives every stage
// its own slice of the budget.
func (r *Runner) stageContext(parent context.Context) (context.Context, context.CancelFunc) {
	if r.cfg.Budget <= 0 {
		return context.WithCancel(parent)
	}
	return context.WithTimeout(parent, r.cfg.Budget)
}

// Run walks every stage of one rehearsal.
//
// The stages run in the order they are given, bounded by the worker count. The
// run stops handing out stages as soon as the caller calls it off, and the
// stages that never ran are reported as skipped.
func (r *Runner) Run(parent context.Context, stages []string) (Summary, error) {
	if r.fn == nil {
		return Summary{}, fmt.Errorf("rehearse: no stage function given: %w", errs.ErrInvalid)
	}
	if parent == nil {
		parent = context.Background()
	}
	summary := Summary{Total: len(stages), Results: make([]Result, 0, len(stages))}
	if len(stages) == 0 {
		return summary, nil
	}
	if err := parent.Err(); err != nil {
		summary.Aborted = true
		summary.Skipped = len(stages)
		for _, stage := range stages {
			summary.Results = append(summary.Results, Result{Stage: stage, Skipped: true})
		}
		return summary, err
	}

	type outcome struct {
		index int
		err   error
		ran   bool
	}

	queue := make(chan int)
	out := make(chan outcome, len(stages))

	go func() {
		defer close(queue)
		for i := range stages {
			select {
			case <-parent.Done():
				return
			case queue <- i:
			}
		}
	}()

	done := make(chan struct{})
	workers := r.cfg.Workers
	if workers > len(stages) {
		workers = len(stages)
	}
	for w := 0; w < workers; w++ {
		go func() {
			defer func() { done <- struct{}{} }()
			for i := range queue {
				ctx, cancel := r.stageContext(parent)
				err := r.fn(ctx, stages[i])
				cancel()
				out <- outcome{index: i, err: err, ran: true}
			}
		}()
	}
	for w := 0; w < workers; w++ {
		<-done
	}
	close(out)

	ran := make(map[int]outcome, len(stages))
	for item := range out {
		ran[item.index] = item
	}

	for i, stage := range stages {
		item, ok := ran[i]
		if !ok || !item.ran {
			summary.Skipped++
			summary.Results = append(summary.Results, Result{Stage: stage, Skipped: true})
			continue
		}
		summary.Executed++
		result := Result{Stage: stage}
		if item.err != nil {
			summary.Failed++
			result.Err = item.err.Error()
		} else {
			summary.Succeeded++
		}
		summary.Results = append(summary.Results, result)
	}

	if err := parent.Err(); err != nil {
		summary.Aborted = true
		return summary, err
	}
	return summary, nil
}

// Stages returns the rehearsal stages of the showroom, in running order.
func Stages() []string {
	return []string{
		"dance-line-up",
		"companion-dogs-wake",
		"wok-preheat",
		"care-ward-check",
		"cobot-cell-home",
		"coding-corner-boot",
	}
}
