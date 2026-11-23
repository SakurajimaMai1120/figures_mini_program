package database

import (
	"context"
	"errors"
	"fmt"
	"my_golang_demo/config"
	"time"
)

type Figures_trade_db struct {
	executor sqlExecutor
}

func (db *Figures_trade_db) Init() error {

	dms := &sqlDatabase{}

	var err error
	if err = dms.Init(config.FIGURES_TRADE_DB_NAME); err != nil {
		return fmt.Errorf("%s init fail: %w", config.FIGURES_TRADE_DB_NAME, err)
	}

	if db.executor, err = dms.GetSQLExecutor(); err != nil {
		return fmt.Errorf("%s get sql executor fail: %w", config.FIGURES_TRADE_DB_NAME, err)
	}

	return nil
}

func (db *Figures_trade_db) CreateAppUserInfoTable() error {
	if db.executor == nil {
		return errors.New("executor is nil")
	}

	create_table_sql_cmd := `CREATE TABLE IF NOT EXISTS app_user_info (
		id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		openid VARCHAR(64) NOT NULL COMMENT '微信用户唯一标识符',
		unionid VARCHAR(64) DEFAULT NULL COMMENT '微信开放平台关联ID',
		nickname VARCHAR(64) NOT NULL COMMENT '小程序内用户名称',
		avatar VARCHAR(255) NOT NULL COMMENT '小程序内用户头像图片链接',
		phone VARCHAR(11) DEFAULT NULL COMMENT '小程序内用户绑定的手机号'
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='小程序用户信息表'`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

	defer cancel()

	if _, exec_err := db.executor.ExecContext(ctx, create_table_sql_cmd); exec_err != nil {
		return fmt.Errorf("create userinfo table fail: %w", exec_err)
	}

	fmt.Println("create userinfo table succ")

	return nil
}
