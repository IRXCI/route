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
)

func TestReturnOrder(t *testing.T) {
	t.Parallel()
	type fields struct {
		storageMock *mock.PVZMock
	}

	type testCase struct {
		name        string
		prepare     func(f *fields)
		orderID     int
		expectedErr error
	}

	tests := []testCase{
		{
			name: "successful return order",
			prepare: func(f *fields) {
				orderID := 123
				expiresAt := time.Now().Add(24 * time.Hour)
				order := &pvzmodel.Order{
					ID:        orderID,
					UserID:    1,
					Status:    utils.StatusExpects,
					ExpiresAt: expiresAt,
				}
				f.storageMock.GetOrderByIDMock.Expect(
					minimock.AnyContext, orderID).Return(order, nil)
				f.storageMock.WithinTransactionMock.Set(func(ctx context.Context, fn func(ctx context.Context) error) error {
					f.storageMock.ReturnOrderMock.Expect(ctx, orderID, order.UserID).Return(nil)
					f.storageMock.InsertOutboxMock.Set(func(txCtx context.Context, event *pvzmodel.Event) error {
						return nil
					})
					return fn(ctx)
				})
			},
			orderID:     123,
			expectedErr: nil,
		},
		{
			name: "order not found",
			prepare: func(f *fields) {
				orderID := 123
				f.storageMock.GetOrderByIDMock.Expect(
					minimock.AnyContext, orderID).Return(nil, errors.New("order not found"))
			},
			orderID:     123,
			expectedErr: errors.New("order not found"),
		},
		{
			name: "return order storage error",
			prepare: func(f *fields) {
				orderID := 123
				expiresAt := time.Now().Add(24 * time.Hour)
				order := &pvzmodel.Order{
					ID:        orderID,
					UserID:    1,
					Status:    utils.StatusExpects,
					ExpiresAt: expiresAt,
				}
				f.storageMock.GetOrderByIDMock.Expect(
					minimock.AnyContext, orderID).Return(order, nil)
				f.storageMock.WithinTransactionMock.Set(func(ctx context.Context, fn func(ctx context.Context) error) error {
					f.storageMock.ReturnOrderMock.Expect(ctx, orderID, order.UserID).Return(errors.New("storage error"))
					return fn(ctx)
				})
			},
			orderID:     123,
			expectedErr: errors.New("storage error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := fields{storageMock: mock.NewPVZMock(t)}
			tt.prepare(&f)
			orderCache := mycache.New[string, any](1000, 1*time.Minute)
			useCase := NewOrderUseCase(f.storageMock, orderCache)
			err := useCase.ReturnOrder(context.Background(), tt.orderID)
			if tt.expectedErr != nil {
				assert.ErrorContains(t, err, tt.expectedErr.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
