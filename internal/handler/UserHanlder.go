package handler

import (
	"context"
	"data-storage-user-service/internal/service"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type UserHandler struct {
	service service.UserService
}

func NewUserHandler(userService service.UserService) UserHandler {
	return UserHandler{
		service: userService,
	}
}

func (u UserHandler) HandlerMessage(ctx context.Context, message []byte, offset kafka.Offset) error {
	return nil
}
