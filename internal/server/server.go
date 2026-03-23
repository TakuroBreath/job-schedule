package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"

	"github.com/TakuroBreath/job-schedule/api/tasks"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	m  map[int32]*tasks.Task
	mu sync.Mutex
	id atomic.Int32
	tasks.UnimplementedTasksServer
}

func NewServer() *Server {
	m := make(map[int32]*tasks.Task)
	return &Server{
		m:  m,
		id: atomic.Int32{},
	}
}

func (s *Server) Create(ctx context.Context, in *tasks.CreateTaskRequest) (*tasks.CreateTaskResponse, error) {
	name := in.GetName()
	ch := in.GetChannel()
	message := in.GetMessage()
	to := in.GetTo()
	id := s.id.Add(1)

	type task struct {
		Id      int32  `json:"id"`
		Name    string `json:"name"`
		Channel string `json:"channel"`
		Message string `json:"message"`
		To      string `json:"to"`
	}

	m, err := json.Marshal(task{Id: id, Name: name, Channel: ch, Message: message, To: to})
	if err != nil {
		return nil, err
	}

	slog.Info(fmt.Sprintf("Create task: %s", m))

	s.store(id, &tasks.Task{Id: id, Status: "Created"})

	return &tasks.CreateTaskResponse{Id: id}, nil
}

func (s *Server) List(ctx context.Context, _ *emptypb.Empty) (*tasks.ListResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := make([]*tasks.Task, 0, len(s.m))

	for _, v := range s.m {
		res = append(res, v)
	}

	return &tasks.ListResponse{Task: res}, nil
}

func (s *Server) Get(ctx context.Context, in *tasks.GetTaskRequest) (*tasks.GetTaskResponse, error) {
	id := in.GetId()

	return &tasks.GetTaskResponse{Task: s.get(id)}, nil
}

func (s *Server) store(id int32, task *tasks.Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[id] = task
}

func (s *Server) get(id int32) *tasks.Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.m[id]
}
