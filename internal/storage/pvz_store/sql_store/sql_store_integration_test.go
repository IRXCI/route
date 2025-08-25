package sqlstore

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/storage"
	"gitlab.ozon.dev/r_lion_martinov/homework/tests"
)

var (
	testPool      *storage.Database
	testContainer testcontainers.Container
)

func TestMain(m *testing.M) {
	pool, container := SetupTestPostgres(nil)
	InitTestSchema(nil, pool)
	testPool = storage.NewDatabase(pool)
	testContainer = container
	code := m.Run()
	TeardownTestPostgres(pool, container)
	os.Exit(code)
}

func TestSQLStore_RepositoryMethods(t *testing.T) {
	ctx := context.Background()
	store := New(testPool)

	dbHelper := tests.NewDBHelper(ctx, testPool)
	dbHelper.PrepareTestDB(t)

	order := &pvzmodel.Order{
		ID:        1,
		UserID:    42,
		Status:    utils.StatusExpects,
		Package:   utils.BoxPackage,
		Weight:    5,
		Price:     5,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		ExpiresAt: time.Now(),
	}
	require.NoError(t, store.SaveOrder(ctx, order))

	orders := []pvzmodel.Order{
		{
			ID:        2,
			UserID:    100,
			Status:    utils.StatusExpects,
			Package:   utils.BoxPackage,
			Weight:    5,
			Price:     5,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			ExpiresAt: time.Now(),
		},
		{
			ID:        3,
			UserID:    101,
			Status:    utils.StatusExpects,
			Package:   utils.BoxPackage,
			Weight:    5,
			Price:     5,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			ExpiresAt: time.Now(),
		},
	}

	t.Run("GetOrderByID", func(t *testing.T) {
		t.Parallel()
		got, err := store.GetOrderByID(ctx, 1)
		require.NoError(t, err)
		require.NotNil(t, got)
		require.Equal(t, order.UserID, got.UserID)
		require.Equal(t, order.Status, got.Status)
	})

	t.Run("ImportOrders", func(t *testing.T) {
		t.Parallel()
		count, err := store.ImportOrders(ctx, orders)
		require.NoError(t, err)
		require.Equal(t, 2, count)
		got, err := store.GetOrderByID(ctx, 2)
		require.NoError(t, err)
		require.NotNil(t, got)
	})

	t.Run("UpdateOrder", func(t *testing.T) {
		t.Parallel()
		order := &pvzmodel.Order{ID: 4,
			UserID:    200,
			Status:    utils.StatusExpects,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			ExpiresAt: time.Now(),
		}
		require.NoError(t, store.SaveOrder(ctx, order))
		order.Status = utils.StatusAccepted
		require.NoError(t, store.UpdateOrder(ctx, *order))
		got, err := store.GetOrderByID(ctx, 4)
		require.NoError(t, err)
		require.Equal(t, utils.StatusAccepted, got.Status)
	})

	t.Run("ReturnOrder", func(t *testing.T) {
		t.Parallel()
		order := &pvzmodel.Order{ID: 5,
			UserID:    300,
			Status:    utils.StatusExpects,
			Package:   utils.BoxPackage,
			Weight:    5,
			Price:     5,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			ExpiresAt: time.Now(),
		}
		require.NoError(t, store.SaveOrder(ctx, order))
		require.NoError(t, store.ReturnOrder(ctx, 5, 300))
		got, err := store.GetOrderByID(ctx, 5)
		require.NoError(t, err)
		require.Equal(t, utils.StatusDeleted, got.Status)
	})

	t.Run("ListOrders", func(t *testing.T) {
		t.Parallel()
		for i := 0; i < 5; i++ {
			order := &pvzmodel.Order{
				ID:        100 + i,
				UserID:    400,
				Status:    utils.StatusExpects,
				Package:   utils.BoxPackage,
				Weight:    5,
				Price:     5,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				ExpiresAt: time.Now(),
			}
			require.NoError(t, store.SaveOrder(ctx, order))
		}
		status := utils.StatusExpects
		pagination := &pvzmodel.Pagination{Page: 1, CountOnPage: 2}
		orders, total, err := store.ListOrders(ctx, 400, &status, nil, pagination)
		require.NoError(t, err)
		require.Equal(t, int32(5), total)
		require.Len(t, orders, 2)
	})

	t.Run("ListReturns", func(t *testing.T) {
		t.Parallel()
		for i := 0; i < 3; i++ {
			order := &pvzmodel.Order{
				ID:         200 + i,
				UserID:     500,
				Status:     utils.StatusDeleted,
				Package:    utils.BoxPackage,
				Weight:     5,
				Price:      5,
				CreatedAt:  time.Now(),
				UpdatedAt:  time.Now(),
				ExpiresAt:  time.Now(),
				ReturnedAt: lo.ToPtr(time.Now()),
			}
			require.NoError(t, store.SaveOrder(ctx, order))
		}
		pagination := &pvzmodel.Pagination{Page: 1, CountOnPage: 2}
		orders, err := store.ListReturns(ctx, pagination)
		require.NoError(t, err)
		require.Len(t, orders, 2)
	})

	t.Run("GetOrderHistory", func(t *testing.T) {
		t.Parallel()
		pagination := &pvzmodel.Pagination{Page: 1, CountOnPage: 10}
		history, err := store.GetOrderHistory(ctx, pagination)
		require.NoError(t, err)
		require.NotEmpty(t, history)
	})

	t.Run("OrderStatusHistory", func(t *testing.T) {
		t.Parallel()
		order := &pvzmodel.Order{
			ID:        400,
			UserID:    700,
			Status:    utils.StatusExpects,
			Package:   utils.BoxPackage,
			Weight:    5,
			Price:     5,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			ExpiresAt: time.Now(),
		}
		require.NoError(t, store.SaveOrder(ctx, order))
		order.Status = utils.StatusAccepted
		require.NoError(t, store.UpdateOrder(ctx, *order))
		history, err := store.OrderStatusHistory(ctx, 400)
		require.NoError(t, err)
		require.NotEmpty(t, history)
	})
}
