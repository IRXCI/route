package service_test

import (
	"context"
	"errors"
	"testing"

	mm_sarama "github.com/IBM/sarama"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/service"
	mock "gitlab.ozon.dev/r_lion_martinov/homework/internal/service/mock"
	mock_pvz "gitlab.ozon.dev/r_lion_martinov/homework/internal/storage/pvz_store/mock"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
)

type kafkaWorkerFields struct {
	pvzMock       *mock_pvz.PVZMock
	producer      *mock.SyncProducerMock
	taskProcessor *mock.TaskProcessorMock
}

type kafkaWorkerTestCase struct {
	name        string
	prepare     func(f *kafkaWorkerFields)
	processFunc func(w *service.OutboxProcessWorker, ctx context.Context) error
	expectedErr error
}

func TestOutboxProcessWorker_Table(t *testing.T) {
	t.Parallel()

	testCases := []kafkaWorkerTestCase{
		{
			name: "success send",
			prepare: func(f *kafkaWorkerFields) {
				outbox := pvzmodel.Outbox{
					ID: uuid.New(),
					Payload: []byte(
						`{"event_id":"1",
						"event_type":"order_accepted",
						"timestamp":"2025-04-22T15:03:05Z",
						"actor":{"type":"courier","id":1},
						"order":{"id":1,"user_id":"1","status":"accepted"},
						"source":"pvz-api"}`),
					Attempts: 0,
				}
				ctx := context.Background()
				f.pvzMock.LockProcessingOutboxEventsMock.Expect(
					ctx, 10).Return([]pvzmodel.Outbox{outbox}, nil)
				f.producer.SendMessageMock.Set(
					func(msg *mm_sarama.ProducerMessage) (int32, int64, error) {
						return 0, 0, nil
					})
				f.pvzMock.UpdateOutboxStatusMock.Optional().Set(
					func(ctx context.Context, id uuid.UUID, status string, errMsg *string) error {
						if id != outbox.ID || status != utils.OutboxStatusCompleted || errMsg != nil {
							t.Errorf("unexpected call to UpdateOutboxStatus: id=%v status=%v errMsg=%v", id, status, errMsg)
						}
						return nil
					})
				f.taskProcessor.SubmitMock.Set(func(task service.Task) {
					result := task.Job()
					task.ReplyCh <- result
				})
			},
			processFunc: func(w *service.OutboxProcessWorker, ctx context.Context) error {
				w.ProcessProcessingTasks(ctx)
				return nil
			},
			expectedErr: nil,
		},
		{
			name: "fail and retry",
			prepare: func(f *kafkaWorkerFields) {
				outbox := pvzmodel.Outbox{
					ID: uuid.New(),
					Payload: []byte(`
					{"event_id":"1",
					"event_type":"order_accepted",
					"timestamp":"2025-04-22T15:03:05Z",
					"actor":{"type":"courier","id":1},
					"order":{"id":1,"user_id":"1","status":"accepted"},
					"source":"pvz-api"}`),
					Attempts: 1,
				}
				ctx := context.Background()
				errMsgStr := "kafka error"
				f.pvzMock.LockProcessingOutboxEventsMock.Expect(
					ctx, 10).Return([]pvzmodel.Outbox{outbox}, nil)
				f.producer.SendMessageMock.Set(
					func(msg *mm_sarama.ProducerMessage) (int32, int64, error) {
						return 0, 0, errors.New(errMsgStr)
					})
				f.pvzMock.IncrementOutboxAttemptsMock.Expect(ctx, outbox.ID, &errMsgStr).Return(nil)
				f.pvzMock.UpdateOutboxStatusMock.Optional().Set(
					func(ctx context.Context, id uuid.UUID, status string, errMsg *string) error {
						if id != outbox.ID || status != utils.OutboxStatusFailed || errMsg == nil || *errMsg != errMsgStr {
							t.Errorf("unexpected call to UpdateOutboxStatus: id=%v status=%v errMsg=%v", id, status, errMsg)
						}
						return nil
					})
				f.taskProcessor.SubmitMock.Set(func(task service.Task) {
					result := task.Job()
					task.ReplyCh <- result
				})
			},
			processFunc: func(w *service.OutboxProcessWorker, ctx context.Context) error {
				w.ProcessProcessingTasks(ctx)
				return nil
			},
			expectedErr: nil,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := kafkaWorkerFields{
				pvzMock:       mock_pvz.NewPVZMock(t),
				producer:      mock.NewSyncProducerMock(t),
				taskProcessor: mock.NewTaskProcessorMock(t),
			}
			f.pvzMock.WithinTransactionMock.Set(func(ctx context.Context, fn func(ctx context.Context) error) error {
				return fn(ctx)
			})
			if tt.prepare != nil {
				tt.prepare(&f)
			}
			worker := service.NewTestOutboxProcessWorker(
				f.pvzMock,
				"pvz.events-log",
				f.producer,
				service.DefaultOutboxConfig(),
				f.taskProcessor,
				nil,
			)
			ctx := context.Background()
			err := tt.processFunc(worker, ctx)

			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

type lockWorkerTestCase struct {
	name        string
	prepare     func(f *kafkaWorkerFields)
	processFunc func(w *service.OutboxLockWorker, ctx context.Context) error
	expectedErr error
}

func TestOutboxLockWorker_Table(t *testing.T) {
	t.Parallel()

	testCases := []lockWorkerTestCase{
		{
			name: "lock created tasks",
			prepare: func(f *kafkaWorkerFields) {
				outbox := pvzmodel.Outbox{
					ID:       uuid.New(),
					Attempts: 0,
				}
				ctx := context.Background()
				f.pvzMock.LockCreatedOutboxEventsMock.Expect(
					ctx, 10).Return([]pvzmodel.Outbox{outbox}, nil)
			},
			processFunc: func(w *service.OutboxLockWorker, ctx context.Context) error {
				w.LockCreatedTasks(ctx)
				return nil
			},
			expectedErr: nil,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := kafkaWorkerFields{
				pvzMock:  mock_pvz.NewPVZMock(t),
				producer: mock.NewSyncProducerMock(t),
			}
			f.pvzMock.WithinTransactionMock.Set(func(ctx context.Context, fn func(ctx context.Context) error) error {
				return fn(ctx)
			})
			if tt.prepare != nil {
				tt.prepare(&f)
			}
			worker := service.NewTestOutboxLockWorker(f.pvzMock, service.DefaultOutboxConfig(), nil)
			ctx := context.Background()
			err := tt.processFunc(worker, ctx)

			assert.Equal(t, tt.expectedErr, err)
		})
	}
}
