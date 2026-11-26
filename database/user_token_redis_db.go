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
	db.prefix = "auth:wechat:openid"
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

func (db *UserSessionCache) Save(openid string, session_key string) error {
	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := executor.Set(ctx, db.prefix+openid, session_key, db.expiration).Err(); err != nil {
		return err
	}

	return nil
}
