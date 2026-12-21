package testhelper

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func StartContainer(ctx context.Context) (host string, port string, terminate func(), err error) {
	req := testcontainers.ContainerRequest{
		Image:        "postgres:16-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "test",
			"POSTGRES_PASSWORD": "test",
			"POSTGRES_DB":       "test",
		},
		WaitingFor: wait.ForListeningPort("5432/tcp").WithStartupTimeout(60 * time.Second),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return "", "", nil, fmt.Errorf("failed to start container: %w", err)
	}

	host, err = container.Host(ctx)
	if err != nil {
		return "", "", nil, fmt.Errorf("failed to get host: %w", err)
	}

	p, err := container.MappedPort(ctx, "5432")
	if err != nil {
		return "", "", nil, fmt.Errorf("failed to get port: %w", err)
	}

	terminate = func() {
		sqlDB, _ := DB.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
		container.Terminate(context.Background())
	}

	return host, p.Port(), terminate, nil
}

func InitDB(dsn string, moduleRoot string) error {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	migrationsPath := filepath.Join(moduleRoot, "migrations")
	migrationSQL, err := os.ReadFile(filepath.Join(migrationsPath, "000001_init.up.sql"))
	if err != nil {
		return fmt.Errorf("failed to read migration file: %w", err)
	}

	if err := db.Exec(string(migrationSQL)).Error; err != nil {
		return fmt.Errorf("failed to run migration: %w", err)
	}

	DB = db
	return nil
}

func SetupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	if DB == nil {
		t.Fatal("test DB not initialized")
	}
	return DB
}

func CleanTable(t *testing.T, table string) {
	t.Helper()
	DB.Exec("DELETE FROM " + table)
}
