package sqlstore

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func SetupTestPostgres(t *testing.T) (*pgxpool.Pool, testcontainers.Container) {
	ctx := context.Background()
	req := testcontainers.ContainerRequest{
		Image:        "postgres:17.5",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "user",
			"POSTGRES_PASSWORD": "password",
			"POSTGRES_DB":       "testdb",
		},
		WaitingFor: wait.ForListeningPort("5432/tcp"),
	}
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})

	if t != nil {
		require.NoError(t, err)
	} else if err != nil {
		panic(err)
	}

	host, err := container.Host(ctx)
	if t != nil {
		require.NoError(t, err)
	} else if err != nil {
		panic(err)
	}
	port, err := container.MappedPort(ctx, "5432")
	if t != nil {
		require.NoError(t, err)
	} else if err != nil {
		panic(err)
	}

	dsn := fmt.Sprintf("postgres://user:password@%s:%s/testdb?sslmode=disable", host, port.Port())
	os.Setenv("TEST_DB_DSN", dsn)

	pool, err := pgxpool.New(ctx, dsn)
	if t != nil {
		require.NoError(t, err)
	} else if err != nil {
		panic(err)
	}

	return pool, container
}

func TeardownTestPostgres(pool *pgxpool.Pool, container testcontainers.Container) {
	if pool != nil {
		pool.Close()
	}
	if container != nil {
		_ = container.Terminate(context.Background())
	}
}

func InitTestSchema(t *testing.T, pool *pgxpool.Pool) {
	currentDir, err := os.Getwd()
	if err != nil {
		if t != nil {
			t.Fatalf("Failed to get current directory: %v", err)
		} else {
			log.Fatalf("Failed to get current directory: %v", err)
		}
	}

	projectRoot := findProjectRoot(currentDir)
	migrationsPath := filepath.Join(projectRoot, "migrations")

	goose.SetDialect("postgres")

	dsn := os.Getenv("TEST_DB_DSN")
	sqldb, err := sql.Open("postgres", dsn)
	if t != nil {
		require.NoError(t, err)
	} else if err != nil {
		log.Fatalf("Failed to open sql.DB: %v", err)
	}
	defer sqldb.Close()

	err = goose.Up(sqldb, migrationsPath)
	if t != nil {
		require.NoError(t, err)
	} else if err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
}

func findProjectRoot(startDir string) string {
	dir := startDir
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return startDir
		}
		dir = parent
	}
}

func SetupTestEnvironment(t *testing.T) (*pgxpool.Pool, testcontainers.Container) {
	pool, container := SetupTestPostgres(t)
	InitTestSchema(t, pool)
	return pool, container
}
