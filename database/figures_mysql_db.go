package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"my_golang_demo/config"
	"time"
)

type FiguresTradeDB struct {
	dms sqlDatabase
}

type UserAccountInfo struct {
	Id       uint
	OpenId   string
	UnionId  string
	Nickname string
	Avatar   string
	Phone    string
}

func (db *FiguresTradeDB) Init(config config.DmsConfig) error {

	var err error

	dms_config, ok := config.(*sqlConfig)
	if !ok {
		return fmt.Errorf("FiguresTradeDB recv invalid config type")
	}

	if err = db.dms.Init(dms_config); err != nil {
		return fmt.Errorf("%s init fail: %w", dms_config.db_name, err)
	}

	return nil
}

func (db FiguresTradeDB) Close() error {
	return db.dms.Close()
}

func (db *FiguresTradeDB) CreateAppUserInfoTable() error {
	executor, err := db.dms.GetSQLExecutor()
	if err != nil {
		return errors.New("executor is nil")
	}

	sql_cmd := `CREATE TABLE IF NOT EXISTS app_user_info (
		id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		openid VARCHAR(64) NOT NULL COMMENT '微信用户唯一标识符',
		unionid VARCHAR(64) DEFAULT NULL COMMENT '微信开放平台关联ID',
		nickname VARCHAR(64) NOT NULL COMMENT '小程序内用户名称',
		avatar VARCHAR(255) NOT NULL COMMENT '小程序内用户头像图片链接',
		phone VARCHAR(11) DEFAULT NULL COMMENT '小程序内用户绑定的手机号'
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='小程序用户信息表'`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

	defer cancel()

	if _, exec_err := executor.ExecContext(ctx, sql_cmd); exec_err != nil {
		return fmt.Errorf("create userinfo table fail: %w", exec_err)
	}

	fmt.Println("create userinfo table succ")

	return nil
}

func (db *FiguresTradeDB) SaveUserAccountInfo(info *UserAccountInfo) error {
	executor, err := db.dms.GetSQLExecutor()
	if err != nil {
		return errors.New("db is not inited")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	sql_cmd_pattern := "INSERT INTO app_user_info (id, openid, unionid, nickname, avator, phone) VALUES(:Id, :OpenId, :UnionId, :Nickname, :Avator, :Phone)"

	if _, err = executor.NamedExecContext(ctx, sql_cmd_pattern, info); err != nil {
		return err
	}

	return nil
}

func (db *FiguresTradeDB) GetUserAccountInfoByOpenid(openid string) (*UserAccountInfo, error) {
	executor, err := db.dms.GetSQLExecutor()
	if err != nil {
		return nil, errors.New("db is not inited")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	row_result := executor.QueryRowxContext(
		ctx,
		"SELECT * FROM app_user_info WHERE openid=?",
		openid,
	)

	var info UserAccountInfo
	err = row_result.StructScan(&info)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("query user account info fail: %w", err)
	}

	return &info, nil
}
