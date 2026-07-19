package queue

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"

	"github.com/Farrosy/portfolio-platform/shared/queue"
)

const ContactQueueKey = "contact_messages"

type RedisPublisher struct {
	client *redis.Client
}

func NewRedisPublisher(addr string) *RedisPublisher {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})
	return &RedisPublisher{client: client}
}

// PublishContactMessage mengirim pesan ContactMessage ke Redis list.
func (p *RedisPublisher) PublishContactMessage(ctx context.Context, msg queue.ContactMessage) error {
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("gagal marshal pesan: %w", err)
	}

	if err := p.client.LPush(ctx, ContactQueueKey, payload).Err(); err != nil {
		return fmt.Errorf("gagal push ke redis: %w", err)
	}

	return nil
}
