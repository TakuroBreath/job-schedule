package server

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/TakuroBreath/job-schedule/api"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	api.UnimplementedTasksServer
}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) Create(ctx context.Context, in *api.CreateTaskRequest) (*api.CreateTaskResponse, error) {
	name := in.GetName()
	ch := in.GetChannel()
	message := in.GetMessage()
	to := in.GetTo()

	slog.Info(fmt.Sprintf("Create task: %s, %s, %s, %s", name, ch, message, to))

	return &api.CreateTaskResponse{Id: 222}, nil
}

func (s *Server) List(ctx context.Context, _ *emptypb.Empty) (*api.ListResponse, error) {
	res := make([]*api.Task, 0)
	res = append(res, &api.Task{
		Id:     1,
		Status: "In progress",
	})
	res = append(res, &api.Task{
		Id:     2,
		Status: "Done",
	})

	return &api.ListResponse{Task: res}, nil
}

func (s *Server) Get(ctx context.Context, in *api.GetTaskRequest) (*api.GetTaskResponse, error) {
	id := in.GetId()

	slog.Info(fmt.Sprintf("Get task: %d", id))

	return &api.GetTaskResponse{Task: &api.Task{Id: id, Status: "In progress"}}, nil
}
