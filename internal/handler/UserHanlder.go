package handler

import (
	"context"
	"data-storage-user-service/internal/entity"
	"data-storage-user-service/internal/service"
	customerrors "data-storage-user-service/pkg/errors"
	"errors"
	"strconv"

	pb "gitlab.com/XasterismX/data-storage-api-contract/grpc_go/proto"
)

type UserHandler struct {
	service service.UserService
	pb.UnimplementedUserServiceServer
}

func NewUserHandler(userService service.UserService) UserHandler {
	return UserHandler{
		service: userService,
	}
}

func (u UserHandler) GetUser(ctx context.Context, req *pb.UserRequest) (*pb.UserResponse, error) {
	userId, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, err
	}
	user, err := u.service.GetUserById(ctx, userId)
	if err != nil {
		if errors.Is(err, customerrors.UserNotFoundError) {
			return nil, customerrors.UserNotFoundError
		}
		return nil, err
	}
	return &pb.UserResponse{
		Id:       strconv.Itoa(userId),
		Username: user.Email,
		Password: user.Password,
	}, nil
}

func (u UserHandler) GetAllUsers(ctx context.Context, empty *pb.Empty) (*pb.GetAllUsersResponse, error) {
	var userResponseEntities []*pb.UserResponse
	users, err := u.service.GetAllUser(ctx)
	if err != nil {
		if errors.Is(err, customerrors.UserNotFoundError) {
			return nil, customerrors.UserNotFoundError
		}
		return nil, err
	}
	for i, user := range users {
		userResponseEntities[i] = &pb.UserResponse{
			Id:       strconv.FormatInt(user.Id, 10),
			Username: user.Email,
			Password: user.Password,
		}
	}
	return &pb.GetAllUsersResponse{
		Users: userResponseEntities,
	}, nil
}
func (u UserHandler) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	user, err := u.service.CreateUser(ctx, entity.UserEntity{
		Email:    req.Username,
		Password: req.Password,
	})
	if err != nil {
		if errors.Is(err, customerrors.UserAlreadyExistError) {
			return nil, customerrors.UserAlreadyExistError
		}
		return nil, err
	}
	return &pb.CreateUserResponse{
		Data: strconv.FormatInt(user, 10),
	}, nil
}
