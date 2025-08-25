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

func TestListOrders(t *testing.T) {
	t.Parallel()
	type fields struct {
		storageMock *mock.PVZMock
	}

	type testCase struct {
		name           string
		prepare        func(f *fields)
		userID         int
		inPVZ          bool
		lastN          *int
		pagination     *pvzmodel.Pagination
		expectedResult []pvzmodel.Order
		expectedTotal  int32
		expectedErr    error
	}

	tests := []testCase{
		{
			name: "successful list orders",
			prepare: func(f *fields) {
				userID := 1
				lastN := 10
				pagination := &pvzmodel.Pagination{Page: 1, CountOnPage: 10}
				expectedOrders := []pvzmodel.Order{
					{ID: 1, UserID: userID, Status: utils.StatusExpects},
					{ID: 2, UserID: userID, Status: utils.StatusAccepted},
				}
				expectedTotal := int32(2)
				f.storageMock.ListOrdersMock.Expect(minimock.AnyContext,
					userID, nil, &lastN, pagination).Return(expectedOrders, expectedTotal, nil)
			},
			userID:     1,
			inPVZ:      false,
			lastN:      func() *int { i := 10; return &i }(),
			pagination: &pvzmodel.Pagination{Page: 1, CountOnPage: 10},
			expectedResult: []pvzmodel.Order{
				{ID: 1, UserID: 1, Status: utils.StatusExpects},
				{ID: 2, UserID: 1, Status: utils.StatusAccepted},
			},
			expectedTotal: 2,
			expectedErr:   nil,
		},
		{
			name: "list orders in PVZ",
			prepare: func(f *fields) {
				userID := 1
				lastN := 10
				pagination := &pvzmodel.Pagination{Page: 1, CountOnPage: 10}
				statusFilter := utils.StatusExpects
				expectedOrders := []pvzmodel.Order{
					{ID: 1, UserID: userID, Status: utils.StatusExpects},
				}
				expectedTotal := int32(1)
				f.storageMock.ListOrdersMock.Expect(minimock.AnyContext,
					userID, &statusFilter, &lastN, pagination).Return(expectedOrders, expectedTotal, nil)
			},
			userID:         1,
			inPVZ:          true,
			lastN:          func() *int { i := 10; return &i }(),
			pagination:     &pvzmodel.Pagination{Page: 1, CountOnPage: 10},
			expectedResult: []pvzmodel.Order{{ID: 1, UserID: 1, Status: utils.StatusExpects}},
			expectedTotal:  1,
			expectedErr:    nil,
		},
		{
			name: "storage error",
			prepare: func(f *fields) {
				userID := 1
				lastN := 10
				pagination := &pvzmodel.Pagination{Page: 1, CountOnPage: 10}
				f.storageMock.ListOrdersMock.Expect(minimock.AnyContext,
					userID, nil, &lastN, pagination).Return(nil, int32(0), errors.New("storage error"))
			},
			userID:         1,
			inPVZ:          false,
			lastN:          func() *int { i := 10; return &i }(),
			pagination:     &pvzmodel.Pagination{Page: 1, CountOnPage: 10},
			expectedResult: nil,
			expectedTotal:  0,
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
			result, total, err := useCase.ListOrders(
				context.Background(), tt.userID, tt.inPVZ, tt.lastN, tt.pagination)
			assert.Equal(t, tt.expectedResult, result)
			assert.Equal(t, tt.expectedTotal, total)
			if tt.expectedErr != nil {
				assert.ErrorContains(t, err, tt.expectedErr.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
