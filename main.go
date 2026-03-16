package main

import (
	"context"

	"github.com/TakuroBreath/job-schedule/internal/app"
)

func main() {
	a := app.NewApp(":8080")
	_ = a.Run(context.Background())
}
