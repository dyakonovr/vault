package postgres

import (
	"context"
	walletapp "vault/internal/application/wallet"
	"vault/internal/infrastructure/persistence/postgres/transaction"
	"vault/internal/infrastructure/persistence/postgres/wallet"

	"gorm.io/gorm"
)

type UnitOfWork struct {
	db *gorm.DB
}

func NewUnitOfWork(db *gorm.DB) *UnitOfWork {
	return &UnitOfWork{
		db: db,
	}
}

func (uow *UnitOfWork) StartTransaction(ctx context.Context, caller func(resources walletapp.TransactionalResources) error) error {
	return uow.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return caller(DepositRepositories{
			walletRepo:      wallet.NewWalletRepository(tx),
			transactionRepo: transaction.NewTransactionRepository(tx),
		})
	})
}

type DepositRepositories struct {
	walletRepo      *wallet.WalletRepository
	transactionRepo *transaction.TransactionRepository
}

func (r DepositRepositories) WalletRepository() walletapp.WalletRepository           { return r.walletRepo }
func (r DepositRepositories) TransactionRepository() walletapp.TransactionRepository { return r.transactionRepo }
