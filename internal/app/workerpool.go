package app

import (
	"log"
	"sync"
)

type stopSignal struct{}

var (
	workerCount     int = 4
	workerCountLock sync.RWMutex
	globalPool      *WorkerPool
	globalPoolOnce  sync.Once
)

func GetWorkerCount() int {
	workerCountLock.RLock()
	defer workerCountLock.RUnlock()
	log.Printf("[WorkerPool] GetWorkerCount: текущее количество воркеров = %d", workerCount)
	return workerCount
}

func SetWorkerCount(count int) {
	workerCountLock.Lock()
	defer workerCountLock.Unlock()
	oldCount := workerCount
	workerCount = count
	log.Printf("[WorkerPool] SetWorkerCount: изменено количество воркеров с %d на %d", oldCount, count)

	if globalPool != nil {
		globalPool.Resize(count)
	}
}

func GetGlobalPool() *WorkerPool {
	globalPoolOnce.Do(func() {
		globalPool = NewWorkerPool(GetWorkerCount())
	})
	return globalPool
}

func ShutdownGlobalPool() {
	if globalPool != nil {
		globalPool.Shutdown()
		globalPool = nil
	}
}

type Task struct {
	Job     func() Result
	ReplyCh chan Result
}

type Result struct {
	Payload any
	Err     error
}

type WorkerPool struct {
	jobs    chan Task
	wg      sync.WaitGroup
	workers int
	mu      sync.RWMutex
}

func NewWorkerPool(workers int) *WorkerPool {
	wp := &WorkerPool{
		jobs:    make(chan Task, workers*2),
		workers: workers,
	}
	wp.start()
	return wp
}

func (wp *WorkerPool) runWorker() {
	defer wp.wg.Done()
	for task := range wp.jobs {
		res := task.Job()
		if _, ok := res.Payload.(stopSignal); ok {
			return
		}
		task.ReplyCh <- res
	}
}

func (wp *WorkerPool) start() {
	workers := wp.workers
	for i := 0; i < workers; i++ {
		wp.wg.Add(1)
		go wp.runWorker()
	}
}

func (wp *WorkerPool) Resize(newWorkerCount int) {
	wp.mu.Lock()
	defer wp.mu.Unlock()

	if newWorkerCount <= 0 {
		return
	}

	if newWorkerCount == wp.workers {
		return
	}

	if newWorkerCount > wp.workers {
		for i := 0; i < newWorkerCount-wp.workers; i++ {
			wp.wg.Add(1)
			go wp.runWorker()
		}
	} else {
		for i := 0; i < wp.workers-newWorkerCount; i++ {
			wp.jobs <- Task{Job: func() Result { return Result{Payload: stopSignal{}} }}
		}
	}

	wp.workers = newWorkerCount
}

func (wp *WorkerPool) Submit(task Task) {
	wp.jobs <- task
}

func (wp *WorkerPool) Shutdown() {
	close(wp.jobs)
	wp.wg.Wait()
}
