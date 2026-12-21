package database

import (
	"context"
	"fmt"
	"my_golang_demo/config"
	"time"
)

type UserSessionCache struct {
	dms        redisDatabase
	prefix     string
	expiration time.Duration
}

func (db *UserSessionCache) Init(dms_config config.DmsConfig) error {
	db.prefix = "jwt_auth:jti:"
	conf, ok := dms_config.(*config.RedisConfig)
	if !ok {
		return fmt.Errorf("UserTokenCache recv invalid config type")
	}

	if err := db.dms.Init(conf); err != nil {
		return fmt.Errorf("%s init fail: %w\n", conf.Db_name, err)
	}

	return nil
}

func (db *UserSessionCache) Close() error {
	return db.dms.Close()
}

func (db *UserSessionCache) Save(ctx context.Context, jti string, open_id string, session_key string) error {

	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return err
	}

	if err := executor.HSet(
		ctx,
		db.prefix+jti,
		"open_id", open_id,
		"session_key", session_key,
	).Err(); err != nil {
		return fmt.Errorf("save session fail: %w", err)
	}

	return nil
}
