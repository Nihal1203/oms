package app

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

func connectPostgres(ctx context.Context) (*pgx.Conn, error) {
	conn, err := pgx.Connect(ctx, "postgres://postgres:mypassword@localhost:5432/bank")
	if err != nil {
		return nil, err
	}

	log.Println("Postgres connected successfully")
	return conn, nil
}

func connectRedis(ctx context.Context) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   0,
	})
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	log.Println("Redis connected successfully")
	return client, nil
}

// func connectRabbitmq() (*amqp.Publisher, *amqp.Subscriber, error) {
// 	rabbitURL := "amqp://guest:guest@localhost:5672/"
// 	amqpConfig := amqp.NewDurableQueueConfig(rabbitURL)

// 	publisher, err := amqp.NewPublisher(amqpConfig, watermill.NewStdLogger(false, false))
// 	if err != nil {
// 		return nil, nil, err
// 	}

// 	subscriber, err := amqp.NewSubscriber(amqpConfig, watermill.NewStdLogger(false, false))
// 	if err != nil {
// 		return nil, nil, err
// 	}

// 	return publisher, subscriber, nil

// }
