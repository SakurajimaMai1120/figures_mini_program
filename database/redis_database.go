package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type redisDatabase struct {
	db_name      string
	conn_handler *redis.Client
}

type redisExecutor interface {
	redis.Cmdable
}

func (dms *redisDatabase) Init(db_name string) error {
	if dms.conn_handler != nil {
		dms.db_name = db_name
		return nil
	}

	client := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
		Protocol: 2,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if _, err := client.Ping(ctx).Result(); err != nil {
		return fmt.Errorf("conn time out: %w", err)
	}

	dms.conn_handler = client
	dms.db_name = db_name
	return nil
}

func (dms *redisDatabase) Close() error {
	if dms.conn_handler == nil {
		return errors.New("conn handler nil")
	}

	if err := dms.conn_handler.Close(); err != nil {
		return err
	}

	dms.conn_handler = nil
	return nil
}

func (db *redisDatabase) GetRedisExecutor() (redisExecutor, error) {
	if db.conn_handler == nil {
		return nil, errors.New("RedisExecutor is nil")
	}

	return db.conn_handler, nil
}
