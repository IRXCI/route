package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/cors"
	httpSwagger "github.com/swaggo/http-swagger"
	"github.com/ulule/limiter/v3"
	"github.com/ulule/limiter/v3/drivers/store/memory"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
	grpchandlers "gitlab.ozon.dev/r_lion_martinov/homework/internal/handlers/grpc_handlers"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/mw"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/service"
	sqlstore "gitlab.ozon.dev/r_lion_martinov/homework/internal/storage/pvz_store/sql_store"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/usecase"
	mycache "gitlab.ozon.dev/r_lion_martinov/homework/pkg/cache"
	desc "gitlab.ozon.dev/r_lion_martinov/homework/pkg/pvz"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/storage"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/tracing"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

func runGRPCServer(ctx context.Context, wg *sync.WaitGroup, grpcAddress string, db *storage.Manager) {
	defer wg.Done()

	lis, err := net.Listen("tcp", grpcAddress)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			mw.ValidateInterceptor,
			mw.RateLimiterInterceptor(
				limiter.New(
					memory.NewStore(),
					limiter.Rate{Period: 5 * time.Second, Limit: 5},
				),
			),
		),
	)

	store := sqlstore.New(db.Write())
	cacheCfg := app.DefaultCacheConfig()
	orderCache := mycache.New[string, any](cacheCfg.Size, cacheCfg.TTL)
	orderUC := usecase.NewOrderUseCase(store, orderCache)

	reflection.Register(grpcServer)
	desc.RegisterOrdersServiceServer(grpcServer, grpchandlers.New(orderUC))

	go func() {
		<-ctx.Done()
		log.Println("Shutting down gRPC server...")
		grpcServer.GracefulStop()
	}()

	log.Printf("Listening gRPC on %v", lis.Addr())
	if err := grpcServer.Serve(lis); err != nil {
		log.Printf("gRPC server error: %v", err)
	}
	log.Println("gRPC server stopped")
}

func runHTTPServer(ctx context.Context, wg *sync.WaitGroup, grpcAddress, httpAddress string) {
	defer wg.Done()

	mux := runtime.NewServeMux()
	err := desc.RegisterOrdersServiceHandlerFromEndpoint(ctx, mux, grpcAddress, []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	})
	if err != nil {
		log.Fatalf("failed to register HTTP gateway: %v", err)
	}

	httpMux := http.NewServeMux()

	httpMux.Handle("/metrics", promhttp.Handler())

	apiHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type", "Content-Length", "Authorization"},
		AllowCredentials: true,
		Debug:            true,
	}).Handler(mux)

	httpMux.Handle("/", mw.MetricsMiddleware("gateway", apiHandler))

	server := &http.Server{
		Addr:    httpAddress,
		Handler: httpMux,
	}

	go func() {
		<-ctx.Done()
		log.Println("Shutting down HTTP server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("HTTP server shutdown error: %v", err)
		}
	}()

	log.Printf("HTTP server running on %v", httpAddress)
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Printf("HTTP server error: %v", err)
	}
	log.Println("HTTP server stopped")
}

func runSwaggerServer(ctx context.Context, wg *sync.WaitGroup, swaggerAddress string) {
	defer wg.Done()

	mux := chi.NewMux()

	mux.HandleFunc("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		b, err := os.ReadFile("./pkg/pvz/pvz.swagger.json")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			log.Printf("failed to read swagger.json: %v", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	})

	mux.HandleFunc("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	server := &http.Server{
		Addr:    swaggerAddress,
		Handler: mux,
	}

	go func() {
		<-ctx.Done()
		log.Println("Shutting down Swagger server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("Swagger server shutdown error: %v", err)
		}
	}()

	log.Printf("Swagger running on %s", swaggerAddress)
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Printf("Swagger server error: %v", err)
	}
	log.Println("Swagger server stopped")
}

func runOutboxWorker(ctx context.Context, wg *sync.WaitGroup, store *sqlstore.SQLStore, brokers []string, topic string, logger storage.Logger) {
	defer wg.Done()

	workerPool := app.GetGlobalPool()
	adapter := app.NewOutboxWorkerPoolAdapter(workerPool)

	config := service.DefaultOutboxConfig()
	worker, err := service.NewOutboxWorker(store, brokers, topic, config, adapter, logger)
	if err != nil {
		log.Fatalf("Failed to start OutboxWorker: %v", err)
	}
	worker.Run(ctx)
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	jaegerEndpoint := os.Getenv("JAEGER_ENDPOINT")
	if jaegerEndpoint == "" {
		log.Fatal("JAEGER_ENDPOINT is not set in .env")
	}

	shutdownTracer := tracing.InitTracer("pvz_server", jaegerEndpoint)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownTracer(ctx); err != nil {
			log.Printf("failed to shutdown tracer: %v", err)
		}
	}()

	dbPool, err := storage.Init(context.Background())
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer dbPool.Close(context.Background())

	grpcAddress := os.Getenv("GRPC_ADDRESS")
	if grpcAddress == "" {
		log.Fatal("GRPC_ADDRESS is not set in .env")
	}

	httpAddress := os.Getenv("HTTP_ADDRESS")
	if httpAddress == "" {
		log.Fatal("HTTP_ADDRESS is not set in .env")
	}

	swaggerAddress := os.Getenv("SWAGGER_ADDRESS")
	if swaggerAddress == "" {
		log.Fatal("SWAGGER_ADDRESS is not set in .env")
	}

	kafkaBrokers := os.Getenv("KAFKA_BROKERS")
	kafkaTopic := os.Getenv("KAFKA_TOPIC")
	if kafkaBrokers == "" || kafkaTopic == "" {
		log.Fatal("KAFKA_BROKERS or KAFKA_TOPIC is not set in .env")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-signalChan
		log.Printf("Received signal: %v", sig)
		cancel()
	}()

	var wg sync.WaitGroup
	wg.Add(4)

	go runGRPCServer(ctx, &wg, grpcAddress, dbPool)
	go runHTTPServer(ctx, &wg, grpcAddress, httpAddress)
	go runSwaggerServer(ctx, &wg, swaggerAddress)
	store := sqlstore.New(dbPool.Write())
	logger := storage.NewDefaultLogger()
	go runOutboxWorker(ctx, &wg, store, []string{kafkaBrokers}, kafkaTopic, logger)

	wg.Wait()
	app.ShutdownGlobalPool()
	log.Println("All servers stopped gracefully")
}
