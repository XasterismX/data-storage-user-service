package main

import (
	"context"
	"data-storage-user-service/internal/consumer"
	"data-storage-user-service/internal/handler"
	"data-storage-user-service/internal/repo"
	"data-storage-user-service/internal/service"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/viper"
)

var address = []string{"localhost:9092"}

func main() {
	initConfig()
	ctx := context.Background()
	userRepo := repo.NewUserRepository(ctx)

	userService := service.NewUserService(userRepo)

	userHandler := handler.NewUserHandler(*userService)
	c, err := consumer.NewConsumer(userHandler, address, "userID", "users")
	if err != nil {
		log.Fatalf("Failed to create consumer: %s\n", err)
	}
	go func() {
		c.Start()
	}()
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	c.Stop()
}
func initConfig() {
	viper.AddConfigPath(".")
	viper.SetConfigName("dev")
	viper.SetConfigType("env")
	viper.SetConfigFile("./.env")

	viper.AutomaticEnv()

	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("Fatal error config file: %s \n", err))
	}
}
