package user

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type RedisService struct {
	redisconn *redis.Client
}

func NewRedisService(redisconn *redis.Client) RedisRepository {
	return &RedisService{
		redisconn: redisconn,
	}
}

func (r *RedisService) CreateToken(ctx context.Context, email string) (*string, error) {
	l, _ := zap.NewProduction()

	// Generate random UUID
	token := uuid.New().String()

	// Store UUID as key and email as value
	if err := r.redisconn.Set(ctx, token, email, 1*time.Hour).Err(); err != nil {
		l.Error("Error while setting key in redis")
		return nil, err
	}
	l.Info("Key Set Successfully")
	return &token, nil
}

var _ RedisRepository = (*RedisService)(nil)
