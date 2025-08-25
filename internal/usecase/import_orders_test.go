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

func TestImportOrders(t *testing.T) {
	t.Parallel()
	type fields struct {
		storageMock *mock.PVZMock
	}

	type testCase struct {
		name           string
		prepare        func(f *fields)
		inputOrders    []pvzmodel.Order
		expectedResult int
		expectedErr    error
	}

	tests := []testCase{
		{
			name: "successful import orders",
			prepare: func(f *fields) {
				orders := []pvzmodel.Order{
					{ID: 1, UserID: 1, Status: utils.StatusExpects},
					{ID: 2, UserID: 2, Status: utils.StatusExpects},
				}
				f.storageMock.ImportOrdersMock.Expect(minimock.AnyContext, orders).Return(2, nil)
			},
			inputOrders: []pvzmodel.Order{
				{ID: 1, UserID: 1, Status: utils.StatusExpects},
				{ID: 2, UserID: 2, Status: utils.StatusExpects},
			},
			expectedResult: 2,
			expectedErr:    nil,
		},
		{
			name:           "empty orders list",
			prepare:        func(f *fields) {},
			inputOrders:    []pvzmodel.Order{},
			expectedResult: 0,
			expectedErr:    nil,
		},
		{
			name: "storage error",
			prepare: func(f *fields) {
				orders := []pvzmodel.Order{{ID: 1, UserID: 1, Status: utils.StatusExpects}}
				f.storageMock.ImportOrdersMock.Expect(
					minimock.AnyContext, orders).Return(0, errors.New("storage error"))
			},
			inputOrders:    []pvzmodel.Order{{ID: 1, UserID: 1, Status: utils.StatusExpects}},
			expectedResult: 0,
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
			result, err := useCase.ImportOrders(context.Background(), tt.inputOrders)
			assert.Equal(t, tt.expectedResult, result)
			if tt.expectedErr != nil {
				assert.ErrorContains(t, err, tt.expectedErr.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
