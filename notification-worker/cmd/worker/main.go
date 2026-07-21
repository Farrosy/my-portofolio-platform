package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/Farrosy/portfolio-platform/notification-worker/internal/config"
	"github.com/Farrosy/portfolio-platform/notification-worker/internal/consumer"
)

func main() {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	redisConsumer := consumer.NewRedisConsumer(cfg.RedisHost)

	redisConsumer.Start(ctx)
}
