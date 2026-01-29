package service

import (
	"context"
	"data-storage-user-service/internal/entity"
	"data-storage-user-service/internal/repo"
	customerrors "data-storage-user-service/pkg/errors"
	"data-storage-user-service/pkg/validators"
	"errors"
	"strings"
)

type UserService struct {
	repo *repo.UserRepository
}

func NewUserService(repo *repo.UserRepository) *UserService {
	return &UserService{repo: repo}
}
func (service *UserService) CreateUser(ctx context.Context, userEntity entity.UserEntity) (int64, error) {
	if !validators.ValidateEmail(userEntity.Email) {
		return -1, customerrors.EmailValidationError
	}
	userEntity.Email = strings.ToLower(userEntity.Email)
	createdUserId, err := service.repo.CreateUser(ctx, userEntity)
	if err != nil {
		if errors.Is(err, customerrors.UserAlreadyExistError) {
			return -1, customerrors.UserAlreadyExistError
		}
		return -1, err
	}
	return createdUserId, nil
}
func (service UserService) GetAllUser(ctx context.Context) ([]entity.UserEntity, error) {
	users, err := service.repo.GetAllUSer(ctx)
	if err != nil {
		if errors.Is(err, customerrors.UserNotFoundError) {
			return nil, customerrors.UserNotFoundError
		}
	}
	return users, nil
}
func (service UserService) GetUserById(ctx context.Context, id int) (entity.UserEntity, error) {
	user, err := service.repo.GetUserById(ctx, id)
	if err != nil {
		if errors.Is(err, customerrors.UserNotFoundError) {
			return entity.UserEntity{}, customerrors.UserNotFoundError
		}
		return entity.UserEntity{}, err
	}
	return user, nil
}
