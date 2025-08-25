package storage

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Logger interface {
	LogQuery(ctx context.Context, sql string, args []interface{}, duration time.Duration, err error)
	LogExec(ctx context.Context, sql string, args []interface{}, duration time.Duration, err error)
	LogTransaction(ctx context.Context, action string, duration time.Duration, err error)

	LogOutboxWorkerStarted(ctx context.Context, workerType string)
	LogOutboxWorkerStopped(ctx context.Context, workerType string)
	LogOutboxFetchError(ctx context.Context, workerType string, err error)
	LogOutboxProcessingStarted(ctx context.Context, workerType string, count int)
	LogOutboxTaskProcessingError(ctx context.Context, err error)
	LogOutboxEventProcessed(ctx context.Context, outboxID string, err error)
	LogOutboxEventSuccess(ctx context.Context, outboxID string)
}

type defaultLogger struct{}

func NewDefaultLogger() Logger {
	return &defaultLogger{}
}

func (l *defaultLogger) LogQuery(ctx context.Context,
	sql string, args []interface{}, duration time.Duration, err error) {
	if err != nil {
		log.Printf("[DB] Query failed: %s\nArgs: %v\nDuration: %v\nError: %v",
			sql, args, duration, err)
		return
	}
}

func (l *defaultLogger) LogExec(ctx context.Context,
	sql string, args []interface{}, duration time.Duration, err error) {
	if err != nil {
		log.Printf("[DB] Exec failed: %s\nArgs: %v\nDuration: %v\nError: %v",
			sql, args, duration, err)
		return
	}
	log.Printf("[DB] Exec executed: %s\nArgs: %v\nDuration: %v",
		sql, args, duration)
}

func (l *defaultLogger) LogTransaction(ctx context.Context,
	action string, duration time.Duration, err error) {
	if err != nil {
		log.Printf("[DB] Transaction %s failed\nDuration: %v\nError: %v",
			action, duration, err)
		return
	}
	log.Printf("[DB] Transaction %s completed\nDuration: %v",
		action, duration)
}

func (l *defaultLogger) LogOutboxWorkerStarted(ctx context.Context, workerType string) {
	log.Printf("[%s] started", workerType)
}

func (l *defaultLogger) LogOutboxWorkerStopped(ctx context.Context, workerType string) {
	log.Printf("[%s] stopped", workerType)
}

func (l *defaultLogger) LogOutboxFetchError(ctx context.Context, workerType string, err error) {
	log.Printf("[%s] failed to fetch outbox: %v", workerType, err)
}

func (l *defaultLogger) LogOutboxProcessingStarted(ctx context.Context, workerType string, count int) {
	log.Printf("[%s] processing %d outbox events", workerType, count)
}

func (l *defaultLogger) LogOutboxTaskProcessingError(ctx context.Context, err error) {
	log.Printf("[OutboxProcessWorker] task processing error: %v", err)
}

func (l *defaultLogger) LogOutboxEventProcessed(ctx context.Context, outboxID string, err error) {
	if err != nil {
		log.Printf("[OutboxProcessWorker] event processing failed: outbox_id=%s error=%v", outboxID, err)
		return
	}
	log.Printf("[OutboxProcessWorker] event processing completed: outbox_id=%s", outboxID)
}

func (l *defaultLogger) LogOutboxEventSuccess(ctx context.Context, outboxID string) {
	log.Printf("[OutboxProcessWorker] event sent to Kafka successfully: outbox_id=%s", outboxID)
}

type LoggingDecorator struct {
	storage Storage
	logger  Logger
}

func NewLoggingDecorator(storage Storage, logger Logger) *LoggingDecorator {
	if logger == nil {
		logger = &defaultLogger{}
	}
	return &LoggingDecorator{
		storage: storage,
		logger:  logger,
	}
}

func (d *LoggingDecorator) Query(ctx context.Context,
	sql string, args ...interface{}) (pgx.Rows, error) {
	start := time.Now()
	rows, err := d.storage.Query(ctx, sql, args...)
	d.logger.LogQuery(ctx, sql, args, time.Since(start), err)
	return rows, err
}

func (d *LoggingDecorator) QueryRow(ctx context.Context,
	sql string, args ...interface{}) pgx.Row {
	start := time.Now()
	row := d.storage.QueryRow(ctx, sql, args...)
	d.logger.LogQuery(ctx, sql, args, time.Since(start), nil)
	return row
}

func (d *LoggingDecorator) Exec(ctx context.Context,
	sql string, args ...interface{}) (pgconn.CommandTag, error) {
	start := time.Now()
	tag, err := d.storage.Exec(ctx, sql, args...)
	d.logger.LogExec(ctx, sql, args, time.Since(start), err)
	return tag, err
}

func (d *LoggingDecorator) Begin(ctx context.Context) (pgx.Tx, error) {
	start := time.Now()
	tx, err := d.storage.Begin(ctx)
	d.logger.LogTransaction(ctx, "begin", time.Since(start), err)
	return tx, err
}

func (d *LoggingDecorator) WithinTransaction(ctx context.Context,
	fn func(ctx context.Context) error) error {
	start := time.Now()
	err := d.storage.WithinTransaction(ctx, fn)
	d.logger.LogTransaction(ctx, "transaction", time.Since(start), err)
	return err
}

func (d *LoggingDecorator) Close(ctx context.Context) error {
	return d.storage.Close(ctx)
}
