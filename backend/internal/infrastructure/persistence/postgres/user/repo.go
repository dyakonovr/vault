package user

import (
	"context"
	userapp "vault/internal/application/user"
	"vault/internal/domain"
	"vault/internal/infrastructure/persistence"
	"vault/internal/infrastructure/persistence/postgres/common"

	"gorm.io/gorm"
)

var userDomainErrors = common.DbDomainErrorsMap{
	persistence.ErrDBNoRows:          domain.ErrUserNotFound,
	persistence.ErrDBUniqueViolation: domain.ErrUserAlreadyExists,
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) List(ctx context.Context, params userapp.ListUsersCommand) ([]domain.User, int64, error) {
	var users []common.UserModel
	var count int64

	query := r.db.WithContext(ctx).Model(&common.UserModel{})

	if params.Login != nil {
		query = query.Where("login = ?", params.Login)
	}

	if err := query.Count(&count).Error; err != nil {
		return nil, 0, common.MapDbErrorToDomain(err, userDomainErrors, false)
	}

	err := query.
		Limit(int(params.Limit)).
		Offset(int(params.Offset)).
		Order("id ASC").
		Find(&users).Error
	if err != nil {
		return nil, 0, common.MapDbErrorToDomain(err, userDomainErrors, true)
	}

	res := make([]domain.User, 0, len(users))
	for _, u := range users {
		res = append(res, mapUserToDomain(u))
	}
	return res, count, nil
}

func (r *UserRepository) GetById(ctx context.Context, id int64) (domain.User, error) {
	var user common.UserModel

	query := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&user)
	if query.Error != nil {
		return domain.User{}, common.MapDbErrorToDomain(query.Error, userDomainErrors, false)
	}

	return mapUserToDomain(user), nil
}

func (r *UserRepository) GetByLogin(ctx context.Context, login string) (domain.User, error) {
	var user common.UserModel

	query := r.db.WithContext(ctx).
		Where("login = ?", login).
		Take(&user)
	if query.Error != nil {
		return domain.User{}, common.MapDbErrorToDomain(query.Error, userDomainErrors, false)
	}

	return mapUserToDomain(user), nil
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	userModel := mapDomainToUserModel(user)

	query := r.db.WithContext(ctx).Create(&userModel)
	if query.Error != nil {
		return common.MapDbErrorToDomain(query.Error, userDomainErrors, false)
	}

	user.ID = userModel.ID
	user.CreatedAt = userModel.CreatedAt
	user.UpdatedAt = userModel.UpdatedAt

	return nil
}

func (r *UserRepository) Update(ctx context.Context, user *domain.User) error {
	userModel := mapDomainToUserModel(user)
	if err := r.db.WithContext(ctx).Save(&userModel).Error; err != nil {
		return common.MapDbErrorToDomain(err, userDomainErrors, false)
	}

	return nil
}

func (r *UserRepository) Delete(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&common.UserModel{})
	return common.MapDbErrorToDomain(result.Error, userDomainErrors, false)
}

func mapDomainToUserModel(u *domain.User) common.UserModel {
	return common.UserModel{
		ID:           u.ID,
		Login:        u.Login,
		PasswordHash: u.PasswordHash,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}

func mapUserToDomain(u common.UserModel) domain.User {
	return domain.User{
		ID:           u.ID,
		Login:        u.Login,
		PasswordHash: u.PasswordHash,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}
