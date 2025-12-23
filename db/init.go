package db

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type Repo struct {
	Client *redis.Client
	ctx    context.Context
}

func Connect(port string, ctx context.Context) (Repo, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:" + port,
		Password: "",
		DB:       0,
	})

	err := rdb.Ping(ctx).Err()
	if err != nil {
		return Repo{}, fmt.Errorf("Failed to connect to Redis: %w", err)
	}

	fmt.Println("Connected to redis successfully")
	return Repo{Client: rdb, ctx: ctx}, nil
}
