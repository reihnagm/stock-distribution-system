package lock

import (
	"context"
	"errors"
	"github.com/redis/go-redis/v9"
	"time"
)

type Service struct{ client *redis.Client }

func New(addr string) *Service { return &Service{client: redis.NewClient(&redis.Options{Addr: addr})} }
func (s *Service) WithLock(ctx context.Context, key string, ttl time.Duration, fn func() error) error {
	token := time.Now().Format(time.RFC3339Nano)
	ok, err := s.client.SetNX(ctx, "lock:"+key, token, ttl).Result()
	if err != nil {
		return fn()
	} // graceful fallback if Redis is temporarily unavailable
	if !ok {
		return errors.New("resource sedang diproses, coba lagi")
	}
	defer func() {
		script := redis.NewScript(`if redis.call("get", KEYS[1]) == ARGV[1] then return redis.call("del", KEYS[1]) else return 0 end`)
		_, _ = script.Run(context.Background(), s.client, []string{"lock:" + key}, token).Result()
	}()
	return fn()
}
