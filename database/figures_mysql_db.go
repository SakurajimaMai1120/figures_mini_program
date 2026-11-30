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

func (db *FiguresTradeDB) Init(dms_config config.DmsConfig) error {

	var err error

	conf, ok := dms_config.(*config.SQLConfig)
	if !ok {
		return fmt.Errorf("FiguresTradeDB recv invalid config type")
	}

	if err = db.dms.Init(conf); err != nil {
		return fmt.Errorf("%s init fail: %w", conf.Db_name, err)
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

func (db *FiguresTradeDB) UpdateAppUserInfo(ctx context.Context, openid string, key string, value string) error {

	executor, err := db.dms.GetSQLExecutor()
	if err != nil {
		return errors.New("executor is nil")
	}

	sql_cmd := `UPDATE app_user_info SET ?=? WHERE openid=?`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)

	defer cancel()

	if _, exec_err := executor.ExecContext(ctx, sql_cmd, key, value, openid); exec_err != nil {
		return fmt.Errorf("update userinfo %s fail, value: %s\n: %w", key, value, exec_err)
	}

	fmt.Println("update userinfo succ")

	return nil
}

func (db *FiguresTradeDB) CreateFigureInfoTable() error {

	executor, err := db.dms.GetSQLExecutor()
	if err != nil {
		return errors.New("executor is nil")
	}

	sql_cmd := `CREATE TABLE IF NOT EXISTS figures_info (
		id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(64) NOT NULL COMMENT '手办名称',
		ip VARCHAR(64) NOT NULL COMMENT 'ip 名称',
		seller VARCHAR(64) DEFAULT NULL COMMENT '如果个人发售，则填写用户 openid；如果是工作室制作发售，则填空',
		studio VARCHAR(64) DEFAULT NULL COMMENT '如果由工作室制作发售，则填写工作室名称；如果仅是个人转售，则填空',
		price UNSIGNED INT NOT NULL COMMENT '价格',
		status VARCHAR(64) ENUM('PRESALE','RESERVE','SELL') NOT NULL COMMENT '发售状态',
		size VARCHAR(32) DEFAULT NULL COMMENT '尺寸大小',
		title VARCHAR(255) NOT NULL COMMENT '标题',
		introduction VARCHAR(255) DEFAULT COMMENT '简介',
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='手办商品信息表'`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

	defer cancel()

	if _, exec_err := executor.ExecContext(ctx, sql_cmd); exec_err != nil {
		return fmt.Errorf("create figure info table fail: %w", exec_err)
	}

	fmt.Println("create figure info table succ")

	return nil
}

func (db *FiguresTradeDB) SaveUserAccountInfo(ctx context.Context, info *UserAccountInfo) error {
	executor, err := db.dms.GetSQLExecutor()
	if err != nil {
		return errors.New("db is not inited")
	}

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	sql_cmd_pattern := "INSERT INTO app_user_info (id, openid, unionid, nickname, avatar, phone) VALUES(:id, :openid, :unionid, :nickname, :avatar, :phone)"

	if _, err = executor.NamedExecContext(ctx, sql_cmd_pattern, info); err != nil {
		return err
	}

	return nil
}

func (db *FiguresTradeDB) GetUserAccountInfoByOpenid(ctx context.Context, openid string) (*UserAccountInfo, error) {
	executor, err := db.dms.GetSQLExecutor()
	if err != nil {
		return nil, errors.New("db is not inited")
	}

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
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
