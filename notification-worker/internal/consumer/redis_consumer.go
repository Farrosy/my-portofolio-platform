package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Farrosy/portfolio-platform/shared/queue"
)

const ContactQueueKey = "contact_messages"

type RedisConsumer struct {
	client *redis.Client
}

func NewRedisConsumer(addr string) *RedisConsumer {
	return &RedisConsumer{
		client: redis.NewClient(&redis.Options{Addr: addr}),
	}
}

// Start menjalankan loop tanpa henti: nunggu pesan baru, proses, ulangi.
func (c *RedisConsumer) Start(ctx context.Context) {
	fmt.Println("Worker mulai menunggu pesan di queue:", ContactQueueKey)

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker berhenti (context cancelled)")
			return
		default:
		}

		// BRPop akan "menunggu" (blocking) sampai ada pesan, timeout 5 detik
		// supaya loop tetap bisa cek ctx.Done() secara berkala.
		result, err := c.client.BRPop(ctx, 5*time.Second, ContactQueueKey).Result()
		if err != nil {
			if err == redis.Nil {
				// Timeout, tidak ada pesan baru — lanjut loop lagi, ini normal.
				continue
			}
			fmt.Println("Error saat BRPop:", err)
			time.Sleep(2 * time.Second)
			continue
		}

		// result[0] = nama key, result[1] = isi pesan (JSON string)
		rawMessage := result[1]

		var msg queue.ContactMessage
		if err := json.Unmarshal([]byte(rawMessage), &msg); err != nil {
			fmt.Println("Gagal parse pesan, skip:", err)
			continue
		}

		c.processMessage(msg)
	}
}

// processMessage untuk sekarang cuma print ke console (dummy "kirim email").
func (c *RedisConsumer) processMessage(msg queue.ContactMessage) {
	fmt.Println("=== Memproses pesan baru ===")
	fmt.Println("Dari:", msg.Name, "<"+msg.Email+">")
	fmt.Println("Isi pesan:", msg.Message)
	fmt.Println("Waktu submit:", msg.CreatedAt)
	fmt.Println("→ [DUMMY] Email berhasil 'dikirim' ke admin.")
	fmt.Println("============================")
}
