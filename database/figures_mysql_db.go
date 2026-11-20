package database

import (
	"context"
	"errors"
	"fmt"
	"my_golang_demo/config"
	"time"
)

type Figures_trade_db struct {
	db_name string
}

func (db *Figures_trade_db) Init() error {
	sql_db := &sqlDatabase{}
	dm := GetDatabase_Manager()

	if err := sql_db.Init(config.FIGURES_TRADE_DB_NAME); err != nil {
		return fmt.Errorf("%s init fail: %w", config.FIGURES_TRADE_DB_NAME, err)
	}

	if err := dm.RegisterDatabase(config.FIGURES_TRADE_DB_NAME, sql_db); err != nil {
		return fmt.Errorf("%s reg to dm fail: %w", config.FIGURES_TRADE_DB_NAME, err)
	}

	db.db_name = config.FIGURES_TRADE_DB_NAME
	return nil
}

func (db *Figures_trade_db) CreateAppUserInfoTable() error {
	var err error

	dm := GetDatabase_Manager()
	dms_interface, err := dm.GetDatabase(db.db_name)
	if err != nil {
		return fmt.Errorf("conn database fail: %w", err)
	}

	dms, ok := dms_interface.(*sqlDatabase)
	if !ok {
		return errors.New("type cast fail")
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

	if _, exec_err := dms.ExecContext(ctx, create_table_sql_cmd); exec_err != nil {
		return fmt.Errorf("create userinfo table fail: %w", exec_err)
	}

	fmt.Println("create userinfo table succ")

	return nil
}
