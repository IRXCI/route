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

func TestListReturns(t *testing.T) {
	t.Parallel()
	type fields struct {
		storageMock *mock.PVZMock
	}

	type testCase struct {
		name           string
		prepare        func(f *fields)
		pagination     *pvzmodel.Pagination
		expectedResult []pvzmodel.Order
		expectedErr    error
	}

	tests := []testCase{
		{
			name: "successful list returns",
			prepare: func(f *fields) {
				pagination := &pvzmodel.Pagination{Page: 1, CountOnPage: 10}
				expectedReturns := []pvzmodel.Order{
					{ID: 1, UserID: 1, Status: utils.StatusReturned},
					{ID: 2, UserID: 2, Status: utils.StatusReturned},
				}
				f.storageMock.ListReturnsMock.Expect(
					minimock.AnyContext, pagination).Return(expectedReturns, nil)
			},
			pagination: &pvzmodel.Pagination{Page: 1, CountOnPage: 10},
			expectedResult: []pvzmodel.Order{
				{ID: 1, UserID: 1, Status: utils.StatusReturned},
				{ID: 2, UserID: 2, Status: utils.StatusReturned},
			},
			expectedErr: nil,
		},
		{
			name: "empty returns list",
			prepare: func(f *fields) {
				pagination := &pvzmodel.Pagination{Page: 1, CountOnPage: 10}
				f.storageMock.ListReturnsMock.Expect(
					minimock.AnyContext, pagination).Return([]pvzmodel.Order{}, nil)
			},
			pagination:     &pvzmodel.Pagination{Page: 1, CountOnPage: 10},
			expectedResult: []pvzmodel.Order{},
			expectedErr:    nil,
		},
		{
			name: "storage error",
			prepare: func(f *fields) {
				pagination := &pvzmodel.Pagination{Page: 1, CountOnPage: 10}
				f.storageMock.ListReturnsMock.Expect(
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
			result, err := useCase.ListReturns(context.Background(), tt.pagination)
			assert.Equal(t, tt.expectedResult, result)
			if tt.expectedErr != nil {
				assert.ErrorContains(t, err, tt.expectedErr.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
