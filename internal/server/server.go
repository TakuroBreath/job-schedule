package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"

	"github.com/TakuroBreath/job-schedule/api"
	"github.com/nats-io/nats.go"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	nc *nats.Conn
	m  map[int32]*api.Task
	mu sync.Mutex
	id atomic.Int32
	api.UnimplementedTasksServer
}

func NewServer() *Server {
	conn, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		panic(err)
	}
	m := make(map[int32]*api.Task)
	return &Server{
		nc: conn,
		m:  m,
		id: atomic.Int32{},
	}
}

func (s *Server) Create(ctx context.Context, in *api.CreateTaskRequest) (*api.CreateTaskResponse, error) {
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

	s.store(id, &api.Task{Id: id, Status: "Created"})

	if err := s.nc.Publish(ch, m); err != nil {
		return nil, err
	}

	return &api.CreateTaskResponse{Id: id}, nil
}

func (s *Server) List(ctx context.Context, _ *emptypb.Empty) (*api.ListResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := make([]*api.Task, 0, len(s.m))

	for _, v := range s.m {
		res = append(res, v)
	}

	return &api.ListResponse{Task: res}, nil
}

func (s *Server) Get(ctx context.Context, in *api.GetTaskRequest) (*api.GetTaskResponse, error) {
	id := in.GetId()

	return &api.GetTaskResponse{Task: s.get(id)}, nil
}

func (s *Server) store(id int32, task *api.Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[id] = task
}

func (s *Server) get(id int32) *api.Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.m[id]
}
