package database

import (
	"fmt"
	"my_golang_demo/config"
)

type UserTokenCache struct {
	dms redisDatabase
}

func (db UserTokenCache) Init(config config.DmsConfig) error {

	dms_config, ok := config.(*redisConfig)
	if !ok {
		return fmt.Errorf("UserTokenCache recv invalid config type")
	}

	if err := db.dms.Init(dms_config); err != nil {
		return fmt.Errorf("%s init fail: %w\n", dms_config.db_name, err)
	}

	return nil
}
