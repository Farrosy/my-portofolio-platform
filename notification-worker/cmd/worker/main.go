package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/Farrosy/portfolio-platform/notification-worker/internal/consumer"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	redisConsumer := consumer.NewRedisConsumer("localhost:6379")

	redisConsumer.Start(ctx)
}
