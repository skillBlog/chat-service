package user

import (
	"context"
	"fmt"
	"log"

	userv1 "github.com/chat-service/gen/user/v1"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	userv1.UnimplementedUserServiceServer
}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) Create(ctx context.Context, req *userv1.CreateRequest) (*userv1.CreateResponse, error) {
	log.Printf("[User.Create] name=%q email=%q password=%q password_confirm=%q role=%s",
		req.GetName(),
		req.GetEmail(),
		req.GetPassword(),
		req.GetPasswordConfirm(),
		req.GetRole().String(),
	)

	return &userv1.CreateResponse{Id: 1}, nil
}

func (s *Server) Get(ctx context.Context, req *userv1.GetRequest) (*userv1.GetResponse, error) {
	log.Printf("[User.Get] id=%d", req.GetId())

	now := timestamppb.Now()
	return &userv1.GetResponse{
		Id:        req.GetId(),
		Name:      "stub-user",
		Email:     "stub@example.com",
		Role:      userv1.Role_USER,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (s *Server) Update(ctx context.Context, req *userv1.UpdateRequest) (*emptypb.Empty, error) {
	name := "<nil>"
	if req.GetName() != nil {
		name = fmt.Sprintf("%q", req.GetName().GetValue())
	}

	email := "<nil>"
	if req.GetEmail() != nil {
		email = fmt.Sprintf("%q", req.GetEmail().GetValue())
	}

	log.Printf("[User.Update] id=%d name=%s email=%s", req.GetId(), name, email)

	return &emptypb.Empty{}, nil
}

func (s *Server) Delete(ctx context.Context, req *userv1.DeleteRequest) (*emptypb.Empty, error) {
	log.Printf("[User.Delete] id=%d", req.GetId())

	return &emptypb.Empty{}, nil
}
