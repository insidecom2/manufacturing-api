package workers

import (
	"context"
	"log/slog"
	"sync"
	"time"

	repo "manufacturing-api/internal/platform/repositories"
	"manufacturing-api/internal/types"
)

const workerPollInterval = 500 * time.Millisecond

type WorkerPool struct {
	repository  repo.WorkerRepository
	workerCount int
	unitDelay   time.Duration
	logger      *slog.Logger
	startOnce   sync.Once
	waitGroup   sync.WaitGroup
}

func NewWorkerPool(repository repo.WorkerRepository, workerCount int, unitDelay time.Duration, logger *slog.Logger) *WorkerPool {
	if workerCount < 1 {
		workerCount = 1
	}
	if unitDelay <= 0 {
		unitDelay = time.Second
	}
	if logger == nil {
		logger = slog.Default()
	}

	return &WorkerPool{
		repository:  repository,
		workerCount: workerCount,
		unitDelay:   unitDelay,
		logger:      logger,
	}
}

func (p *WorkerPool) Start(ctx context.Context) {
	p.startOnce.Do(func() {
		p.logger.Info("starting workflow worker pool", "workers", p.workerCount, "unit_delay", p.unitDelay)
		for workerID := 1; workerID <= p.workerCount; workerID++ {
			p.waitGroup.Add(1)
			go p.run(ctx, workerID)
		}
	})
}

func (p *WorkerPool) Wait() {
	p.waitGroup.Wait()
}

func (p *WorkerPool) run(ctx context.Context, workerID int) {
	defer p.waitGroup.Done()
	p.logger.Info("workflow worker started", "worker_id", workerID)
	defer p.logger.Info("workflow worker stopped", "worker_id", workerID)

	for ctx.Err() == nil {
		step, err := p.repository.GetProcessingWorkflowStep()
		if err != nil {
			p.logger.Error("cannot load workflow step", "worker_id", workerID, "error", err)
			if !waitFor(ctx, workerPollInterval) {
				return
			}
			continue
		}
		if step == nil {
			if !waitFor(ctx, workerPollInterval) {
				return
			}
			continue
		}

		if step.Status == types.WorkflowReady {
			if err := p.repository.UpdateStatusWorkflowStep(step.ID, types.WorkflowInProgress); err != nil {
				p.logger.Error("cannot mark workflow step in progress", "worker_id", workerID, "workflow_step_id", step.ID, "error", err)
				if !waitFor(ctx, workerPollInterval) {
					return
				}
				continue
			}
		}

		if !waitFor(ctx, p.unitDelay) {
			return
		}
		if err := p.repository.UpdateCompleteWorkflowStep(step.ID); err != nil {
			p.logger.Error("cannot complete workflow unit", "worker_id", workerID, "workflow_step_id", step.ID, "error", err)
		}
	}
}

func waitFor(ctx context.Context, duration time.Duration) bool {
	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
