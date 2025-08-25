package usecase

import (
	"context"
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

func TestAcceptOrder(t *testing.T) {
	t.Parallel()
	type fields struct {
		storageMock *mock.PVZMock
	}

	type testCase struct {
		name           string
		prepare        func(f *fields)
		inputOrder     *pvzmodel.Order
		expectedResult *pvzmodel.Order
		expectedErr    error
	}

	tests := []testCase{
		{
			name: "successful accept order",
			prepare: func(f *fields) {
				f.storageMock.GetOrderByIDMock.Expect(minimock.AnyContext, 123).Return(nil, nil)
				f.storageMock.WithinTransactionMock.Set(func(ctx context.Context, fn func(ctx context.Context) error) error {
					f.storageMock.SaveOrderMock.Expect(ctx,
						&pvzmodel.Order{ID: 123, UserID: 1, Status: utils.StatusExpects}).Return(nil)
					f.storageMock.InsertOutboxMock.Set(func(txCtx context.Context, event *pvzmodel.Event) error {
						return nil
					})
					return fn(ctx)
				})
			},
			inputOrder:     &pvzmodel.Order{ID: 123, UserID: 1, Status: utils.StatusExpects},
			expectedResult: &pvzmodel.Order{ID: 123, UserID: 1, Status: utils.StatusExpects},
			expectedErr:    nil,
		},
		{
			name: "order already exists",
			prepare: func(f *fields) {
				f.storageMock.GetOrderByIDMock.Expect(minimock.AnyContext,
					123).Return(&pvzmodel.Order{ID: 123, UserID: 1, Status: utils.StatusAccepted}, nil)
			},
			inputOrder:     &pvzmodel.Order{ID: 123, UserID: 1, Status: utils.StatusExpects},
			expectedResult: nil,
			expectedErr:    cstmErr.ErrOrderAlreadyExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := fields{storageMock: mock.NewPVZMock(t)}
			tt.prepare(&f)
			orderCache := mycache.New[string, any](1000, 1*time.Minute)
			useCase := NewOrderUseCase(f.storageMock, orderCache)
			result, err := useCase.AcceptOrder(context.Background(), tt.inputOrder)
			assert.Equal(t, tt.expectedResult, result)
			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
