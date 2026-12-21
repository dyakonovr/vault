package wallet

import (
	"context"
	"vault/internal/domain"
	"vault/internal/infrastructure/persistence"
	"vault/internal/infrastructure/persistence/postgres/common"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var walletDomainErrors = common.DbDomainErrorsMap{
	persistence.ErrDBNoRows:          domain.ErrWalletNotFound,
	persistence.ErrDBUniqueViolation: domain.ErrWalletAlreadyExists,
}

type WalletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) *WalletRepository {
	return &WalletRepository{
		db: db,
	}
}

func (r *WalletRepository) GetById(ctx context.Context, id int64) (domain.Wallet, error) {
	var wallet common.WalletModel

	query := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&wallet)
	if query.Error != nil {
		return domain.Wallet{}, common.MapDbErrorToDomain(query.Error, walletDomainErrors, false)
	}

	return mapWalletToDomain(wallet), nil
}

func (r *WalletRepository) GetByIdForUpdate(ctx context.Context, id int64) (domain.Wallet, error) {
	var wallet common.WalletModel

	query := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).
		First(&wallet)
	if query.Error != nil {
		return domain.Wallet{}, common.MapDbErrorToDomain(query.Error, walletDomainErrors, false)
	}

	return mapWalletToDomain(wallet), nil
}

func (r *WalletRepository) GetByUserId(ctx context.Context, userID int64) (domain.Wallet, error) {
	var wallet common.WalletModel

	query := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Take(&wallet)
	if query.Error != nil {
		return domain.Wallet{}, common.MapDbErrorToDomain(query.Error, walletDomainErrors, false)
	}

	return mapWalletToDomain(wallet), nil
}

func (r *WalletRepository) Create(ctx context.Context, wallet *domain.Wallet) error {
	walletModel := mapDomainToWalletModel(wallet)

	query := r.db.WithContext(ctx).Create(&walletModel)
	if query.Error != nil {
		return common.MapDbErrorToDomain(query.Error, walletDomainErrors, false)
	}

	wallet.ID = walletModel.ID
	wallet.CreatedAt = walletModel.CreatedAt
	wallet.UpdatedAt = walletModel.UpdatedAt

	return nil
}

func (r *WalletRepository) Update(ctx context.Context, wallet *domain.Wallet) error {
	walletModel := mapDomainToWalletModel(wallet)
	if err := r.db.WithContext(ctx).Save(&walletModel).Error; err != nil {
		return common.MapDbErrorToDomain(err, walletDomainErrors, false)
	}

	return nil
}

func mapDomainToWalletModel(w *domain.Wallet) common.WalletModel {
	return common.WalletModel{
		ID:        w.ID,
		UserID:    w.UserID,
		Balance:   w.Balance,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
	}
}

func mapWalletToDomain(w common.WalletModel) domain.Wallet {
	return domain.Wallet{
		ID:        w.ID,
		UserID:    w.UserID,
		Balance:   w.Balance,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
	}
}
