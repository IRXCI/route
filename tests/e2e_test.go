package tests

import (
	"context"
	"log"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/ulule/limiter/v3"
	"github.com/ulule/limiter/v3/drivers/store/memory"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"

	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
	grpchandlers "gitlab.ozon.dev/r_lion_martinov/homework/internal/handlers/grpc_handlers"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/mw"
	sqlstore "gitlab.ozon.dev/r_lion_martinov/homework/internal/storage/pvz_store/sql_store"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/usecase"
	mycache "gitlab.ozon.dev/r_lion_martinov/homework/pkg/cache"
	desc "gitlab.ozon.dev/r_lion_martinov/homework/pkg/pvz"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/storage"
)

type E2ETestConfig struct {
	PostgresImage   string
	PostgresUser    string
	PostgresPass    string
	PostgresDB      string
	PostgresPort    string
	RateLimitPeriod time.Duration
	RateLimitCount  int64
	GRPCListenAddr  string
}

func DefaultE2ETestConfig() E2ETestConfig {
	return E2ETestConfig{
		PostgresImage:   "postgres:17.5",
		PostgresUser:    "user",
		PostgresPass:    "password",
		PostgresDB:      "testdb",
		PostgresPort:    "5432/tcp",
		RateLimitPeriod: 5 * time.Second,
		RateLimitCount:  100,
		GRPCListenAddr:  ":0",
	}
}

type E2ETestSuite struct {
	suite.Suite
	ctx        context.Context
	container  testcontainers.Container
	pool       *pgxpool.Pool
	grpcServer *grpc.Server
	conn       *grpc.ClientConn
	wg         sync.WaitGroup
	Addr       string
	Client     desc.OrdersServiceClient
	config     E2ETestConfig
}

func (suite *E2ETestSuite) SetupSuite() {
	suite.config = DefaultE2ETestConfig()
	suite.ctx = context.Background()

	pool, container := sqlstore.SetupTestEnvironment(suite.T())
	suite.pool = pool
	suite.container = container

	db := storage.NewDatabase(pool)
	store := sqlstore.New(db)
	cacheCfg := app.DefaultCacheConfig()
	orderCache := mycache.New[string, any](cacheCfg.Size, cacheCfg.TTL)
	orderUC := usecase.NewOrderUseCase(store, orderCache)
	service := grpchandlers.New(orderUC)

	listener, err := net.Listen("tcp", suite.config.GRPCListenAddr)
	suite.Require().NoError(err)
	suite.Addr = listener.Addr().String()
	suite.grpcServer = grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			mw.ValidateInterceptor,
			mw.RateLimiterInterceptor(limiter.New(memory.NewStore(),
				limiter.Rate{Period: suite.config.RateLimitPeriod, Limit: suite.config.RateLimitCount})),
		),
	)
	desc.RegisterOrdersServiceServer(suite.grpcServer, service)
	suite.wg.Add(1)
	go func() {
		defer suite.wg.Done()
		if err := suite.grpcServer.Serve(listener); err != nil {
			log.Printf("gRPC server stopped: %v", err)
		}
	}()

	conn, err := grpc.DialContext(suite.ctx, suite.Addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	suite.Require().NoError(err)
	suite.conn = conn
	suite.Client = desc.NewOrdersServiceClient(conn)
}

func (suite *E2ETestSuite) TearDownSuite() {
	if suite.grpcServer != nil {
		suite.grpcServer.GracefulStop()
	}
	suite.wg.Wait()
	if suite.conn != nil {
		_ = suite.conn.Close()
	}
	if suite.pool != nil {
		suite.pool.Close()
	}
	if suite.container != nil {
		_ = suite.container.Terminate(suite.ctx)
	}
}

func (suite *E2ETestSuite) TestAcceptProcessHistory() {
	ctx := context.Background()

	expires := timestamppb.New(time.Now().Add(24 * time.Hour))
	boxType := desc.PackageType_PACKAGE_TYPE_BOX
	orderReq := &desc.AcceptOrderRequest{
		OrderId:   1001,
		UserId:    501,
		ExpiresAt: expires,
		Package:   &boxType,
		Weight:    2.5,
		Price:     100,
	}
	orderResp, err := suite.Client.AcceptOrder(ctx, orderReq)
	suite.Require().NoError(err)
	suite.Equal(orderReq.OrderId, orderResp.OrderId)

	listResp, err := suite.Client.ListOrders(ctx, &desc.ListOrdersRequest{UserId: 501, InPvz: true})
	suite.Require().NoError(err)
	found := false
	for _, o := range listResp.Orders {
		if o.OrderId == orderReq.OrderId {
			found = true
		}
	}
	suite.True(found, "order should be in list")

	procResp, err := suite.Client.ProcessOrders(ctx, &desc.ProcessOrdersRequest{
		UserId:   501,
		Action:   desc.ActionType_ACTION_TYPE_ISSUE,
		OrderIds: []uint64{orderReq.OrderId},
	})
	suite.Require().NoError(err)
	suite.Contains(procResp.Processed, orderReq.OrderId)

	histResp, err := suite.Client.GetOrderHistory(ctx, &desc.OrderHistoryRequest{OrderId: orderReq.OrderId})
	suite.Require().NoError(err)
	suite.NotEmpty(histResp.History)
}

func (suite *E2ETestSuite) TestImportReturnListReturns() {
	ctx := context.Background()

	expires := timestamppb.New(time.Now().Add(24 * time.Hour))
	bagType := desc.PackageType_PACKAGE_TYPE_BAG
	importReq := &desc.ImportOrdersRequest{
		Orders: []*desc.AcceptOrderRequest{{
			OrderId:   2002,
			UserId:    601,
			ExpiresAt: expires,
			Package:   &bagType,
			Weight:    1.2,
			Price:     50,
		}},
	}
	importResp, err := suite.Client.ImportOrders(ctx, importReq)
	suite.Require().NoError(err)
	suite.Equal(int32(1), importResp.Imported)

	listResp, err := suite.Client.ListOrders(ctx, &desc.ListOrdersRequest{UserId: 601, InPvz: true})
	suite.Require().NoError(err)
	found := false
	for _, o := range listResp.Orders {
		if o.OrderId == 2002 {
			found = true
		}
	}
	suite.True(found, "imported order should be in list")

	retResp, err := suite.Client.ReturnOrder(ctx, &desc.OrderIdRequest{OrderId: 2002})
	suite.Require().NoError(err)
	suite.Equal(uint64(2002), retResp.OrderId)

	returnsResp, err := suite.Client.ListReturns(ctx, &desc.ListReturnsRequest{
		Pagination: &desc.Pagination{Page: 1, CountOnPage: 10},
	})
	suite.Require().NoError(err)
	found = false
	for _, o := range returnsResp.Returns {
		if o.OrderId == 2002 {
			found = true
		}
	}
	suite.True(found, "returned order should be in returns list")
}

func TestE2ESuite(t *testing.T) {
	suite.Run(t, new(E2ETestSuite))
}
