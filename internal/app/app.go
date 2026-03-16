package app

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"github.com/TakuroBreath/job-schedule/api"
	"github.com/TakuroBreath/job-schedule/internal/server"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type App struct {
	Port   string
	Server *server.Server
}

func NewApp(port string) *App {
	return &App{
		Port:   port,
		Server: server.NewServer(),
	}
}

func (a *App) Run(ctx context.Context) error {
	slog.Info("Starting app...")
	l, err := net.Listen("tcp", a.Port)
	if err := err; err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	gRPCServer := grpc.NewServer()

	reflection.Register(gRPCServer)

	slog.Info("Starting gRPC server...")

	api.RegisterTasksServer(gRPCServer, a.Server)
	if err := gRPCServer.Serve(l); err != nil {
		return fmt.Errorf("failed to serve: %w", err)
	}

	return nil
}
