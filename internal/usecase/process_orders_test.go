package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/storage/pvz_store/mock"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	mycache "gitlab.ozon.dev/r_lion_martinov/homework/pkg/cache"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func TestProcessOrders(t *testing.T) {
	t.Parallel()
	type fields struct {
		storageMock *mock.PVZMock
	}
	type testCase struct {
		name            string
		prepare         func(f *fields)
		userID          int
		action          string
		orderIDs        []int
		expectedSuccess []int
		expectedFailed  []int
		expectedErr     error
	}

	now := time.Now()
	expiresAt := now.Add(24 * time.Hour)

	tests := []testCase{
		{
			name:            "invalid action",
			prepare:         func(f *fields) {},
			userID:          1,
			action:          "invalid",
			orderIDs:        []int{1, 2},
			expectedSuccess: []int{},
			expectedFailed:  []int{},
			expectedErr:     cstmErr.ErrValidationFailed,
		},
		{
			name: "successful issue orders",
			prepare: func(f *fields) {
				userID := 1
				f.storageMock.GetOrderByIDMock.When(minimock.AnyContext, 1).Then(
					&pvzmodel.Order{ID: 1, UserID: userID, Status: utils.StatusExpects, ExpiresAt: expiresAt}, nil)
				f.storageMock.GetOrderByIDMock.When(minimock.AnyContext, 2).Then(
					&pvzmodel.Order{ID: 2, UserID: userID, Status: utils.StatusExpects, ExpiresAt: expiresAt}, nil)
				f.storageMock.UpdateOrderMock.Set(func(ctx context.Context, order pvzmodel.Order) error {
					return nil
				})
				f.storageMock.InsertOutboxMock.Set(func(ctx context.Context, event *pvzmodel.Event) error {
					return nil
				})
				f.storageMock.WithinTransactionMock.Set(func(ctx context.Context, fn func(ctx context.Context) error) error {
					return fn(ctx)
				})
			},
			userID:          1,
			action:          "issue",
			orderIDs:        []int{1, 2},
			expectedSuccess: []int{1, 2},
			expectedFailed:  []int{},
			expectedErr:     nil,
		},
		{
			name: "successful return orders",
			prepare: func(f *fields) {
				userID := 1
				issuedAt := time.Now()
				f.storageMock.GetOrderByIDMock.When(minimock.AnyContext, 1).Then(
					&pvzmodel.Order{ID: 1, UserID: userID, Status: utils.StatusAccepted, IssuedAt: &issuedAt, ExpiresAt: expiresAt}, nil)
				f.storageMock.GetOrderByIDMock.When(minimock.AnyContext, 2).Then(
					&pvzmodel.Order{ID: 2, UserID: userID, Status: utils.StatusAccepted, IssuedAt: &issuedAt, ExpiresAt: expiresAt}, nil)
				f.storageMock.UpdateOrderMock.Set(func(ctx context.Context, order pvzmodel.Order) error {
					return nil
				})
				f.storageMock.InsertOutboxMock.Set(func(ctx context.Context, event *pvzmodel.Event) error {
					return nil
				})
				f.storageMock.WithinTransactionMock.Set(func(ctx context.Context, fn func(ctx context.Context) error) error {
					return fn(ctx)
				})
			},
			userID:          1,
			action:          "return",
			orderIDs:        []int{1, 2},
			expectedSuccess: []int{1, 2},
			expectedFailed:  []int{},
			expectedErr:     nil,
		},
		{
			name: "partial failure",
			prepare: func(f *fields) {
				userID := 1
				f.storageMock.GetOrderByIDMock.When(minimock.AnyContext, 1).Then(
					&pvzmodel.Order{ID: 1, UserID: userID, Status: utils.StatusExpects, ExpiresAt: expiresAt}, nil)
				f.storageMock.UpdateOrderMock.Set(func(ctx context.Context, order pvzmodel.Order) error {
					return nil
				})
				f.storageMock.InsertOutboxMock.Set(func(ctx context.Context, event *pvzmodel.Event) error {
					return nil
				})
				f.storageMock.WithinTransactionMock.Set(func(ctx context.Context, fn func(ctx context.Context) error) error {
					return fn(ctx)
				})
				f.storageMock.GetOrderByIDMock.When(minimock.AnyContext, 2).Then(nil, errors.New("order not found"))
			},
			userID:          1,
			action:          "issue",
			orderIDs:        []int{1, 2},
			expectedSuccess: []int{1},
			expectedFailed:  []int{2},
			expectedErr:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := fields{storageMock: mock.NewPVZMock(t)}
			tt.prepare(&f)
			orderCache := mycache.New[string, any](1000, 1*time.Minute)
			useCase := NewOrderUseCase(f.storageMock, orderCache)
			success, failed, err := useCase.ProcessOrders(context.Background(), tt.userID, tt.action, tt.orderIDs)
			assert.ElementsMatch(t, tt.expectedSuccess, success)
			assert.ElementsMatch(t, tt.expectedFailed, failed)
			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
