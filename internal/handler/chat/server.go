package chat

import (
	"context"
	"log"

	chatv1 "github.com/chat-service/gen/chat/v1"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	chatv1.UnimplementedChatServiceServer
}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) Create(ctx context.Context, req *chatv1.CreateRequest) (*chatv1.CreateResponse, error) {
	log.Printf("[Chat.Create] usernames=%v", req.GetUsernames())

	return &chatv1.CreateResponse{Id: 1}, nil
}

func (s *Server) Delete(ctx context.Context, req *chatv1.DeleteRequest) (*emptypb.Empty, error) {
	log.Printf("[Chat.Delete] id=%d", req.GetId())

	return &emptypb.Empty{}, nil
}

func (s *Server) SendMessage(ctx context.Context, req *chatv1.SendMessageRequest) (*emptypb.Empty, error) {
	timestamp := "<nil>"
	if req.GetTimestamp() != nil {
		timestamp = req.GetTimestamp().AsTime().String()
	}

	log.Printf("[Chat.SendMessage] from=%q text=%q timestamp=%s",
		req.GetFrom(),
		req.GetText(),
		timestamp,
	)

	return &emptypb.Empty{}, nil
}
