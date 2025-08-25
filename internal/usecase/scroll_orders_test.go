package usecase

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/storage/pvz_store/mock"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	mycache "gitlab.ozon.dev/r_lion_martinov/homework/pkg/cache"
)

func TestScrollOrders(t *testing.T) {
	t.Parallel()
	type fields struct {
		storageMock *mock.PVZMock
	}

	type testCase struct {
		name           string
		prepare        func(f *fields)
		userID         int
		expectedResult []pvzmodel.Order
		expectedErr    error
	}

	tests := []testCase{
		{
			name: "successful scroll orders",
			prepare: func(f *fields) {
				userID := 1
				expectedOrders := []pvzmodel.Order{
					{ID: 1, UserID: userID, Status: utils.StatusExpects},
					{ID: 2, UserID: userID, Status: utils.StatusAccepted},
					{ID: 3, UserID: userID, Status: utils.StatusReturned},
				}
				f.storageMock.ScrollOrdersMock.Expect(userID).Return(expectedOrders, nil)
			},
			userID:         1,
			expectedResult: []pvzmodel.Order{{ID: 1, UserID: 1, Status: utils.StatusExpects}, {ID: 2, UserID: 1, Status: utils.StatusAccepted}, {ID: 3, UserID: 1, Status: utils.StatusReturned}},
			expectedErr:    nil,
		},
		{
			name: "empty orders list",
			prepare: func(f *fields) {
				userID := 1
				f.storageMock.ScrollOrdersMock.Expect(userID).Return([]pvzmodel.Order{}, nil)
			},
			userID:         1,
			expectedResult: []pvzmodel.Order{},
			expectedErr:    nil,
		},
		{
			name: "storage error",
			prepare: func(f *fields) {
				userID := 1
				f.storageMock.ScrollOrdersMock.Expect(userID).Return(nil, errors.New("storage error"))
			},
			userID:         1,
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
			result, err := useCase.ScrollOrders(tt.userID)
			assert.Equal(t, tt.expectedResult, result)
			if tt.expectedErr != nil {
				assert.ErrorContains(t, err, tt.expectedErr.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
