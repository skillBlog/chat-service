package main

import (
	"fmt"
	"log"
	"net"

	chathandler "github.com/chat-service/internal/handler/chat"
	userhandler "github.com/chat-service/internal/handler/user"
	chatv1 "github.com/chat-service/gen/chat/v1"
	userv1 "github.com/chat-service/gen/user/v1"
	"google.golang.org/grpc"
)

const defaultPort = 50051

func main() {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", defaultPort))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	srv := grpc.NewServer()
	userv1.RegisterUserServiceServer(srv, userhandler.NewServer())
	chatv1.RegisterChatServiceServer(srv, chathandler.NewServer())

	log.Printf("gRPC server listening on :%d", defaultPort)
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
