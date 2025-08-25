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
	mycache "gitlab.ozon.dev/r_lion_martinov/homework/pkg/cache"
)

func TestGetOrderStatusHistory(t *testing.T) {
	t.Parallel()
	type fields struct {
		storageMock *mock.PVZMock
	}

	type testCase struct {
		name           string
		prepare        func(f *fields)
		orderID        int
		expectedResult []pvzmodel.OrderHistory
		expectedErr    error
	}

	tests := []testCase{
		{
			name: "successful get order status history",
			prepare: func(f *fields) {
				orderID := 123
				expectedHistory := []pvzmodel.OrderHistory{
					{ID: 1, OrderID: orderID, Status: "expected", Timestamp: time.Time{}},
					{ID: 2, OrderID: orderID, Status: "accepted", Timestamp: time.Time{}},
				}
				f.storageMock.OrderStatusHistoryMock.Expect(
					minimock.AnyContext, orderID).Return(expectedHistory, nil)
			},
			orderID:        123,
			expectedResult: []pvzmodel.OrderHistory{{ID: 1, OrderID: 123, Status: "expected", Timestamp: time.Time{}}, {ID: 2, OrderID: 123, Status: "accepted", Timestamp: time.Time{}}},
			expectedErr:    nil,
		},
		{
			name: "empty status history",
			prepare: func(f *fields) {
				orderID := 123
				f.storageMock.OrderStatusHistoryMock.Expect(
					minimock.AnyContext, orderID).Return([]pvzmodel.OrderHistory{}, nil)
			},
			orderID:        123,
			expectedResult: []pvzmodel.OrderHistory{},
			expectedErr:    nil,
		},
		{
			name: "storage error",
			prepare: func(f *fields) {
				orderID := 123
				f.storageMock.OrderStatusHistoryMock.Expect(
					minimock.AnyContext, orderID).Return(nil, errors.New("storage error"))
			},
			orderID:        123,
			expectedResult: nil,
			expectedErr:    errors.New("storage error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := fields{storageMock: mock.NewPVZMock(t)}
			tt.prepare(&f)
			orderCache := mycache.New[string, any](1000, 1*time.Minute)
			useCase := NewOrderUseCase(f.storageMock, orderCache)
			result, err := useCase.GetOrderStatusHistory(context.Background(), tt.orderID)
			assert.Equal(t, tt.expectedResult, result)
			if tt.expectedErr != nil {
				assert.ErrorContains(t, err, tt.expectedErr.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
