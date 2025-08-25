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

func TestGetOrderHistory(t *testing.T) {
	t.Parallel()
	type fields struct {
		storageMock *mock.PVZMock
	}

	type testCase struct {
		name           string
		prepare        func(f *fields)
		pagination     *pvzmodel.Pagination
		expectedResult []pvzmodel.OrderHistory
		expectedErr    error
	}

	tests := []testCase{
		{
			name: "successful get order history",
			prepare: func(f *fields) {
				pagination := &pvzmodel.Pagination{Page: 1, CountOnPage: 10}
				expectedHistory := []pvzmodel.OrderHistory{
					{
						ID:        1,
						OrderID:   1,
						Status:    utils.StatusExpects,
						Timestamp: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
					},
					{
						ID:        2,
						OrderID:   2,
						Status:    utils.StatusAccepted,
						Timestamp: time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC),
					},
				}
				f.storageMock.GetOrderHistoryMock.Expect(
					minimock.AnyContext, pagination).Return(expectedHistory, nil)
			},
			pagination: &pvzmodel.Pagination{Page: 1, CountOnPage: 10},
			expectedResult: []pvzmodel.OrderHistory{
				{
					ID:        1,
					OrderID:   1,
					Status:    utils.StatusExpects,
					Timestamp: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
				},
				{
					ID:        2,
					OrderID:   2,
					Status:    utils.StatusAccepted,
					Timestamp: time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC),
				},
			},
			expectedErr: nil,
		},
		{
			name: "empty history",
			prepare: func(f *fields) {
				pagination := &pvzmodel.Pagination{Page: 1, CountOnPage: 10}
				f.storageMock.GetOrderHistoryMock.Expect(
					minimock.AnyContext, pagination).Return([]pvzmodel.OrderHistory{}, nil)
			},
			pagination:     &pvzmodel.Pagination{Page: 1, CountOnPage: 10},
			expectedResult: []pvzmodel.OrderHistory{},
			expectedErr:    nil,
		},
		{
			name: "storage error",
			prepare: func(f *fields) {
				pagination := &pvzmodel.Pagination{Page: 1, CountOnPage: 10}
				f.storageMock.GetOrderHistoryMock.Expect(
					minimock.AnyContext, pagination).Return(nil, errors.New("storage error"))
			},
			pagination:     &pvzmodel.Pagination{Page: 1, CountOnPage: 10},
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
			result, err := useCase.GetOrderHistory(context.Background(), tt.pagination)
			assert.Equal(t, tt.expectedResult, result)
			if tt.expectedErr != nil {
				assert.ErrorContains(t, err, tt.expectedErr.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
