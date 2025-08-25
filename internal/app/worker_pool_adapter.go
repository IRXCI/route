package app

import (
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/service"
)

type OutboxWorkerPoolAdapter struct {
	pool *WorkerPool
}

func NewOutboxWorkerPoolAdapter(pool *WorkerPool) *OutboxWorkerPoolAdapter {
	return &OutboxWorkerPoolAdapter{
		pool: pool,
	}
}

func (a *OutboxWorkerPoolAdapter) Submit(task service.Task) {
	appTask := Task{
		Job: func() Result {
			result := task.Job()
			return Result{
				Payload: result.Payload,
				Err:     result.Err,
			}
		},
		ReplyCh: make(chan Result, 1),
	}

	a.pool.Submit(appTask)

	go func() {
		appResult := <-appTask.ReplyCh
		task.ReplyCh <- service.Result{
			Payload: appResult.Payload,
			Err:     appResult.Err,
		}
	}()
}
