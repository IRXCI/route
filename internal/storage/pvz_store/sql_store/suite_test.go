package sqlstore

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/storage"
	"gitlab.ozon.dev/r_lion_martinov/homework/tests"
)

type RepositorySuite struct {
	suite.Suite
	pool      *storage.Database
	store     *SQLStore
	ctx       context.Context
	container testcontainers.Container
	dbHelper  *tests.DBHelper
}

func (s *RepositorySuite) SetupSuite() {
	s.ctx = context.Background()
	pgpool, container := SetupTestPostgres(s.T())
	InitTestSchema(s.T(), pgpool)
	s.pool = storage.NewDatabase(pgpool)
	s.store = New(s.pool)
	s.container = container
	s.dbHelper = tests.NewDBHelper(s.ctx, s.pool)
}

func (s *RepositorySuite) TearDownSuite() {
	TeardownTestPostgres(s.pool.Pool(), s.container)
}

func (s *RepositorySuite) SetupTest() {
	s.dbHelper.PrepareTestDB(s.T())
}

func (s *RepositorySuite) TestGetOrderByID() {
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
	s.NoError(s.store.SaveOrder(s.ctx, order))

	got, err := s.store.GetOrderByID(s.ctx, 1)
	s.NoError(err)
	s.NotNil(got)
	s.Equal(order.UserID, got.UserID)
	s.Equal(order.Status, got.Status)
}

func (s *RepositorySuite) TestImportOrders() {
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

	count, err := s.store.ImportOrders(s.ctx, orders)
	s.NoError(err)
	s.Equal(2, count)

	got, err := s.store.GetOrderByID(s.ctx, 2)
	s.NoError(err)
	s.NotNil(got)
}

func (s *RepositorySuite) TestUpdateOrder() {
	order := &pvzmodel.Order{
		ID:        4,
		UserID:    200,
		Status:    utils.StatusExpects,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		ExpiresAt: time.Now(),
	}
	s.NoError(s.store.SaveOrder(s.ctx, order))

	order.Status = utils.StatusAccepted
	s.NoError(s.store.UpdateOrder(s.ctx, *order))

	got, err := s.store.GetOrderByID(s.ctx, 4)
	s.NoError(err)
	s.Equal(utils.StatusAccepted, got.Status)
}

func (s *RepositorySuite) TestReturnOrder() {
	order := &pvzmodel.Order{
		ID:        5,
		UserID:    300,
		Status:    utils.StatusExpects,
		Package:   utils.BoxPackage,
		Weight:    5,
		Price:     5,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		ExpiresAt: time.Now(),
	}
	s.NoError(s.store.SaveOrder(s.ctx, order))

	s.NoError(s.store.ReturnOrder(s.ctx, 5, 300))

	got, err := s.store.GetOrderByID(s.ctx, 5)
	s.NoError(err)
	s.Equal(utils.StatusDeleted, got.Status)
}

func (s *RepositorySuite) TestListOrders() {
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
		s.NoError(s.store.SaveOrder(s.ctx, order))
	}

	status := utils.StatusExpects
	pagination := &pvzmodel.Pagination{Page: 1, CountOnPage: 2}
	orders, total, err := s.store.ListOrders(s.ctx, 400, &status, nil, pagination)
	s.NoError(err)
	s.Equal(int32(5), total)
	s.Len(orders, 2)
}

func (s *RepositorySuite) TestListReturns() {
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
		s.NoError(s.store.SaveOrder(s.ctx, order))
	}

	pagination := &pvzmodel.Pagination{Page: 1, CountOnPage: 2}
	orders, err := s.store.ListReturns(s.ctx, pagination)
	s.NoError(err)
	s.Len(orders, 2)
}

func (s *RepositorySuite) TestGetOrderHistory() {
	for i := 0; i < 3; i++ {
		order := &pvzmodel.Order{
			ID:        500 + i,
			UserID:    800,
			Status:    utils.StatusExpects,
			Package:   utils.BoxPackage,
			Weight:    5,
			Price:     5,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			ExpiresAt: time.Now(),
		}
		s.NoError(s.store.SaveOrder(s.ctx, order))
	}

	pagination := &pvzmodel.Pagination{Page: 1, CountOnPage: 10}
	history, err := s.store.GetOrderHistory(s.ctx, pagination)
	s.NoError(err)
	s.NotEmpty(history)
}

func (s *RepositorySuite) TestOrderStatusHistory() {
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
	s.NoError(s.store.SaveOrder(s.ctx, order))

	order.Status = utils.StatusAccepted
	s.NoError(s.store.UpdateOrder(s.ctx, *order))

	history, err := s.store.OrderStatusHistory(s.ctx, order.ID)
	s.NoError(err)
	s.NotEmpty(history)
}

func TestRepositorySuite(t *testing.T) {
	suite.Run(t, new(RepositorySuite))
}
