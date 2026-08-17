package user

import (
	"context"
	"encoding/json"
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

func (r *RedisService) CreateToken(ctx context.Context, userID int64, email string) (*string, error) {
	l, _ := zap.NewProduction()

	// Generate random UUID
	token := uuid.New().String()

	session, err := json.Marshal(struct {
		UserID int64  `json:"userID"`
		Email  string `json:"email"`
	}{UserID: userID, Email: email})
	if err != nil {
		return nil, err
	}

	if err := r.redisconn.Set(ctx, token, session, 1*time.Hour).Err(); err != nil {
		l.Error("Error while setting key in redis")
		return nil, err
	}
	l.Info("Key Set Successfully")
	return &token, nil
}

var _ RedisRepository = (*RedisService)(nil)
