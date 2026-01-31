package main

import (
	"context"
	"data-storage-user-service/internal/handler"
	"data-storage-user-service/internal/repo"
	"data-storage-user-service/internal/service"
	"fmt"
	"log"
	"net"
	"sync"

	"github.com/spf13/viper"
	pb "gitlab.com/XasterismX/data-storage-api-contract/grpc_go/proto"
	"google.golang.org/grpc"
)

var address = []string{"localhost:9092"}

func main() {
	wg := sync.WaitGroup{}
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	initConfig()
	ctx := context.Background()
	userRepo := repo.NewUserRepository(ctx)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(*userService)
	grpcServer := grpc.NewServer()
	pb.RegisterUserServiceServer(grpcServer, userHandler)
	wg.Add(1)
	go func() {
		log.Printf("grpc server listening at %v", listener.Addr())
		if err := grpcServer.Serve(listener); err != nil {
			wg.Done()
			log.Fatalf("failed to serve: %v", err)
		}
	}()
	wg.Wait()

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
