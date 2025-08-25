package service

import (
	"context"
	"fmt"
	"time"

	"github.com/IBM/sarama"
	"github.com/samber/lo"
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	pvzstore "gitlab.ozon.dev/r_lion_martinov/homework/internal/storage/pvz_store"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/storage"
)

type TaskProcessor interface {
	Submit(task Task)
}

type Task struct {
	Job     func() Result
	ReplyCh chan Result
}

type Result struct {
	Payload any
	Err     error
}

type OutboxWorker struct {
	lockWorker    *OutboxLockWorker
	processWorker *OutboxProcessWorker
	logger        storage.Logger
}

type OutboxLockWorker struct {
	store  pvzstore.PVZ
	config *OutboxConfig
	logger storage.Logger
}

type OutboxProcessWorker struct {
	store      pvzstore.PVZ
	kafkaTopic string
	producer   sarama.SyncProducer
	config     *OutboxConfig
	workerPool TaskProcessor
	logger     storage.Logger
}

func NewOutboxWorker(store pvzstore.PVZ,
	kafkaBrokers []string, kafkaTopic string,
	config *OutboxConfig, workerPool TaskProcessor,
	logger storage.Logger) (*OutboxWorker, error) {
	kafkaConfig := sarama.NewConfig()
	kafkaConfig.Producer.Return.Successes = true
	producer, err := sarama.NewSyncProducer(kafkaBrokers, kafkaConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create kafka producer: %w", err)
	}

	if logger == nil {
		logger = storage.NewDefaultLogger()
	}

	if config == nil {
		config = DefaultOutboxConfig()
	}

	lockWorker := &OutboxLockWorker{
		store:  store,
		config: config,
		logger: logger,
	}

	processWorker := &OutboxProcessWorker{
		store:      store,
		kafkaTopic: kafkaTopic,
		producer:   producer,
		config:     config,
		workerPool: workerPool,
		logger:     logger,
	}

	return &OutboxWorker{
		lockWorker:    lockWorker,
		processWorker: processWorker,
		logger:        logger,
	}, nil
}

func (w *OutboxWorker) Run(ctx context.Context) {
	go w.lockWorker.Run(ctx)
	go w.processWorker.Run(ctx)

	<-ctx.Done()
	w.logger.LogOutboxWorkerStopped(ctx, utils.WorkerOutbox)
}

func (w *OutboxLockWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.config.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.LogOutboxWorkerStopped(ctx, utils.WorkerOutboxLock)
			return
		case <-ticker.C:
			w.LockCreatedTasks(ctx)
		}
	}
}

func (w *OutboxLockWorker) LockCreatedTasks(ctx context.Context) {
	var outboxes []pvzmodel.Outbox
	err := w.store.WithinTransaction(ctx, func(txCtx context.Context) error {
		var err error
		outboxes, err = w.store.LockCreatedOutboxEvents(txCtx, w.config.BatchSize)
		return err
	})

	if err != nil {
		w.logger.LogOutboxFetchError(ctx, utils.WorkerOutboxLock, err)
		return
	}

	w.logger.LogOutboxProcessingStarted(ctx, utils.WorkerOutboxLock, len(outboxes))
}

func (w *OutboxProcessWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.config.PollInterval)
	defer ticker.Stop()
	defer w.producer.Close()

	for {
		select {
		case <-ctx.Done():
			w.logger.LogOutboxWorkerStopped(ctx, utils.WorkerOutboxProcess)
			return
		case <-ticker.C:
			w.ProcessProcessingTasks(ctx)
		}
	}
}

func (w *OutboxProcessWorker) ProcessProcessingTasks(ctx context.Context) {
	var outboxes []pvzmodel.Outbox
	err := w.store.WithinTransaction(ctx, func(txCtx context.Context) error {
		var err error
		outboxes, err = w.store.LockProcessingOutboxEvents(txCtx, w.config.BatchSize)
		return err
	})

	if err != nil {
		w.logger.LogOutboxFetchError(ctx, utils.WorkerOutboxProcess, err)
		return
	}

	w.logger.LogOutboxProcessingStarted(ctx, utils.WorkerOutboxProcess, len(outboxes))
	for _, outbox := range outboxes {
		w.submitProcessingTask(ctx, outbox)
	}
}

func (w *OutboxProcessWorker) submitProcessingTask(ctx context.Context,
	outbox pvzmodel.Outbox) {
	task := Task{
		Job: func() Result {
			return w.processOutboxEvent(ctx, outbox)
		},
		ReplyCh: make(chan Result, 1),
	}

	w.workerPool.Submit(task)

	go func() {
		result := <-task.ReplyCh
		if result.Err != nil {
			w.logger.LogOutboxTaskProcessingError(ctx, result.Err)
		}
		w.logger.LogOutboxEventProcessed(ctx, outbox.ID.String(), result.Err)
	}()
}

func (w *OutboxProcessWorker) processOutboxEvent(ctx context.Context,
	outbox pvzmodel.Outbox) Result {
	if outbox.Attempts >= w.config.MaxAttempts {
		errMsg := "NO_ATTEMPTS_LEFT"
		if err := w.store.UpdateOutboxStatus(ctx,
			outbox.ID, utils.OutboxStatusFailed, &errMsg); err != nil {
			return Result{Payload: nil, Err: fmt.Errorf("failed to update outbox status to failed: %w", err)}
		}
		return Result{Payload: nil, Err: fmt.Errorf("no attempts left")}
	}

	if len(outbox.Payload) == 0 {
		errMsg := "empty payload"
		if err := w.store.UpdateOutboxStatus(ctx,
			outbox.ID, utils.OutboxStatusFailed, &errMsg); err != nil {
			return Result{Payload: nil, Err: fmt.Errorf("failed to update outbox status to failed: %w", err)}
		}
		return Result{Payload: nil, Err: fmt.Errorf("empty payload")}
	}

	msg := &sarama.ProducerMessage{
		Topic: w.kafkaTopic,
		Key:   sarama.StringEncoder(outbox.ID.String()),
		Value: sarama.ByteEncoder(outbox.Payload),
	}

	_, _, err := w.producer.SendMessage(msg)
	if err != nil {
		if incErr := w.store.IncrementOutboxAttempts(ctx,
			outbox.ID, lo.ToPtr(err.Error())); incErr != nil {
			return Result{Payload: nil, Err: fmt.Errorf("failed to increment outbox attempts: %w", incErr)}
		}
		if outbox.Attempts+1 >= w.config.MaxAttempts {
			errMsg := "NO_ATTEMPTS_LEFT"
			if updateErr := w.store.UpdateOutboxStatus(ctx,
				outbox.ID, utils.OutboxStatusFailed, &errMsg); updateErr != nil {
				return Result{Payload: nil, Err: fmt.Errorf("failed to update outbox status to failed: %w", updateErr)}
			}
		}
		return Result{Payload: nil, Err: err}
	}

	if err := w.store.UpdateOutboxStatus(ctx, outbox.ID, utils.OutboxStatusCompleted, nil); err != nil {
		return Result{Payload: nil, Err: fmt.Errorf("failed to update outbox status to completed: %w", err)}
	}
	w.logger.LogOutboxEventSuccess(ctx, outbox.ID.String())

	return Result{Payload: outbox.Payload, Err: nil}
}

func NewTestOutboxProcessWorker(store pvzstore.PVZ,
	kafkaTopic string, producer sarama.SyncProducer,
	config *OutboxConfig, workerPool TaskProcessor,
	logger storage.Logger) *OutboxProcessWorker {
	if logger == nil {
		logger = storage.NewDefaultLogger()
	}
	if config == nil {
		config = DefaultOutboxConfig()
	}
	return &OutboxProcessWorker{
		store:      store,
		kafkaTopic: kafkaTopic,
		producer:   producer,
		config:     config,
		workerPool: workerPool,
		logger:     logger,
	}
}

func NewTestOutboxLockWorker(store pvzstore.PVZ,
	config *OutboxConfig, logger storage.Logger) *OutboxLockWorker {
	if logger == nil {
		logger = storage.NewDefaultLogger()
	}
	if config == nil {
		config = DefaultOutboxConfig()
	}
	return &OutboxLockWorker{
		store:  store,
		config: config,
		logger: logger,
	}
}
