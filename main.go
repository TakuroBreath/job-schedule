package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/TakuroBreath/job-schedule/internal/app"
)

func main() {
	a := app.NewApp(":50051")

	go func() {
		_ = a.Run(context.Background())
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	<-stop
	a.Stop()
}
