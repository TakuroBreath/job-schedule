package app

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"github.com/TakuroBreath/job-schedule/api"
	"github.com/TakuroBreath/job-schedule/internal/broker"
	"github.com/TakuroBreath/job-schedule/internal/server"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type App struct {
	Port       string
	Server     *server.Server
	gRPCServer *grpc.Server
	broker     *broker.Broker
}

func NewApp(port string) *App {
	return &App{
		Port:       port,
		Server:     server.NewServer(),
		broker:     broker.NewBroker(),
		gRPCServer: grpc.NewServer(),
	}
}

func (a *App) Run(ctx context.Context) error {
	slog.Info("Starting app...")
	l, err := net.Listen("tcp", a.Port)
	if err := err; err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	reflection.Register(a.gRPCServer)

	slog.Info("Starting gRPC server...")

	api.RegisterTasksServer(a.gRPCServer, a.Server)
	api.RegisterBrokerServer(a.gRPCServer, a.broker)
	if err := a.gRPCServer.Serve(l); err != nil {
		return fmt.Errorf("failed to serve: %w", err)
	}

	return nil
}

func (a *App) Stop() {
	slog.Info("Stopping app...")

	a.gRPCServer.GracefulStop()
}
