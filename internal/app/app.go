package app

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"
	"time"
	authapp "vault/internal/application/auth"
	depositapp "vault/internal/application/deposit"
	transactionapp "vault/internal/application/transaction"
	"vault/internal/application/transfer"
	userapp "vault/internal/application/user"
	walletapp "vault/internal/application/wallet"
	withdrawalapp "vault/internal/application/withdrawal"
	"vault/internal/config"
	"vault/internal/infrastructure/persistence/postgres"
	transactionpg "vault/internal/infrastructure/persistence/postgres/transaction"
	userpg "vault/internal/infrastructure/persistence/postgres/user"
	walletpg "vault/internal/infrastructure/persistence/postgres/wallet"
	"vault/internal/infrastructure/session"
	"vault/internal/infrastructure/transport/http"
	authhttp "vault/internal/infrastructure/transport/http/auth"
	httpcommon "vault/internal/infrastructure/transport/http/common"
	transactionhttp "vault/internal/infrastructure/transport/http/transaction"
	wallethttp "vault/internal/infrastructure/transport/http/wallet"
	"vault/pkg/logger"

	gormPostgres "gorm.io/driver/postgres"

	"gorm.io/gorm"
)

func Run() {
	cfg := config.Parse()

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.Database.PostgresHost,
		cfg.Database.PostgresUser,
		cfg.Database.PostgresPassword,
		cfg.Database.PostgresPort,
	)
	db, err := gorm.Open(gormPostgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Fatalf("database not opened: %v", err)
	}

	// Достаём *sql.DB, чтобы корректно закрыть пул соединений при shutdown.
	sqlDB, err := db.DB()
	if err != nil {
		logger.Fatalf("failed to get underlying *sql.DB: %v", err)
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			logger.Printf("failed to close database: %v", err)
			return
		}
		logger.Print("database connection closed")
	}()

	unitOfWork := postgres.NewUnitOfWork(db)

	sessionStore := session.NewMemoryStore()

	// DB
	transactionRepo := transactionpg.NewTransactionRepository(db)
	walletRepo := walletpg.NewWalletRepository(db)
	userRepo := userpg.NewUserRepository(db)

	// Usecases
	walletUsecase := walletapp.New(walletRepo)
	transactionUsecase := transactionapp.New(transactionRepo, walletUsecase)
	userUsecase := userapp.New(userRepo)
	authUsecase := authapp.New(userUsecase, sessionStore, 15*time.Minute)

	withdrawalUsecase := withdrawalapp.New(walletUsecase, unitOfWork)
	depositUsecase := depositapp.New(walletUsecase, unitOfWork)
	transferService := transfer.New(walletUsecase, unitOfWork)

	// Handlers
	walletHandler := wallethttp.New(walletUsecase, depositUsecase, withdrawalUsecase, transferService)
	transactionHandler := transactionhttp.New(transactionUsecase)
	authHandler := authhttp.New(authUsecase)

	// HTTP Middlewares
	walletOwnershipMiddleware := httpcommon.NewWalletOwnershipMiddleware(walletUsecase)
	authMiddleware := httpcommon.NewAuthMiddleware(sessionStore)

	// Server
	srv := http.NewServer(cfg.HttpServerPort)
	srv.InitRoutes(
		authMiddleware,
		walletOwnershipMiddleware,
		authHandler,
		walletHandler,
		transactionHandler,
	)

	// GRACEFUL SHUTDOWN

	// signal.NotifyContext — контекст жизни сервера, отменяется по SIGINT/SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Start блокируется до полного завершения graceful shutdown.
	// Не нужен ни горутин, ни канал, ни select — всё внутри Echo.
	if err := srv.Start(ctx); err != nil {
		// Warnf, т.к. Fatalf остановит программу
		// и не даст выполнится остальным defer
		logger.Warnf("http server error: %v", err)
		return
	}

	logger.Print("server stopped gracefully")
}
