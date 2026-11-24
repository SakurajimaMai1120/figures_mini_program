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

type redisConfig struct {
	db_name string
	redis.Options
}

func (config *redisConfig) LoadConfig() error {
	return nil
}

type redisExecutor interface {
	redis.Cmdable
}

func (dms *redisDatabase) Init(dms_config *redisConfig) error {
	if dms.conn_handler != nil {
		if err := dms.conn_handler.Close(); err != nil {
			return fmt.Errorf("close previous conn fail: %w", err)
		}
		dms.conn_handler = nil
	}

	client := redis.NewClient(&redis.Options{
		Addr:     dms_config.Addr,
		Password: dms_config.Password,
		DB:       dms_config.DB,
		Protocol: dms_config.Protocol,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if _, err := client.Ping(ctx).Result(); err != nil {
		return fmt.Errorf("%s conn time out: %w", dms_config.db_name, err)
	}

	dms.conn_handler = client
	dms.db_name = dms_config.db_name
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
