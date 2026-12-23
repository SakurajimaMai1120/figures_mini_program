package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"my_golang_demo/config"
	"slices"
	"strings"
	"time"
)

type FiguresTradeDB struct {
	dms sqlDatabase
}

type UserAccountInfo struct {
	Id         uint      `json:"id"`
	OpenId     string    `json:"openid"`
	UnionId    string    `json:"unionid"`
	Nickname   string    `json:"nickname"`
	Avatar     string    `json:"avatar"`
	Phone      string    `json:"phone"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
}

type CreateOrderInput struct {
}

// app_user_info 数据表字段名
const (
	USER_INFO_OPEN_ID  = "openid"
	USER_INFO_UNION_ID = "unionid"
	USER_INFO_NICKNAME = "nickname"
	USER_INFO_AVATAR   = "avatar"
	USER_INFO_PHONE    = "phone"
)

var USER_INFO_TABLE_FIELDS = []string{USER_INFO_OPEN_ID, USER_INFO_UNION_ID, USER_INFO_NICKNAME, USER_INFO_AVATAR, USER_INFO_PHONE}

func (db *FiguresTradeDB) Init(dms_config config.DmsConfig) error {

	conf, ok := dms_config.(*config.SQLConfig)
	if !ok {
		return fmt.Errorf("FiguresTradeDB recv invalid config type")
	}

	if err := db.dms.Init(conf); err != nil {
		return fmt.Errorf("%s init fail: %w", conf.Db_name, err)
	}

	if err := db.CreateAppUserInfoTable(); err != nil {
		return fmt.Errorf("create app user info db fail: %w", err)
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
		` + USER_INFO_OPEN_ID + ` VARCHAR(64) NOT NULL COMMENT '微信用户唯一标识符',
		` + USER_INFO_UNION_ID + ` VARCHAR(64) DEFAULT NULL COMMENT '微信开放平台关联ID',
		` + USER_INFO_NICKNAME + ` VARCHAR(16) NOT NULL COMMENT '小程序内用户名称',
		` + USER_INFO_AVATAR + ` VARCHAR(255) NOT NULL COMMENT '小程序内用户头像图片链接',
		` + USER_INFO_PHONE + ` VARCHAR(11) DEFAULT NULL COMMENT '小程序内用户绑定的手机号',
		created_at DATETIME NOT NULL COMMENT '用户注册时间',
		updated_at DATETIME NOT NULL COMMENT '用户个人资料修改时间',
		UNIQUE KEY uk_app_user_info_openid (` + USER_INFO_OPEN_ID + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='小程序用户信息表'`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

	defer cancel()

	if _, exec_err := executor.ExecContext(ctx, sql_cmd); exec_err != nil {
		return fmt.Errorf("create userinfo table fail: %w", exec_err)
	}

	fmt.Println("create userinfo table succ")

	return nil
}

func (db *FiguresTradeDB) UpdateAppUserInfo(ctx context.Context, openid string, fields map[string]string) (*UserAccountInfo, error) {

	if len(fields) == 0 {
		return nil, errors.New("nothing to update\n")
	}

	set := make([]string, 0, len(fields))
	args := make([]any, 0, len(fields)+1)

	for key, value := range fields {
		if slices.Contains(USER_INFO_TABLE_FIELDS, key) {
			set = append(set, key+"=?")
			args = append(args, value)
			continue
		}
		fmt.Printf("key: %s is not valid field\n", key)
	}

	set = append(set, "updated_at=?")
	args = append(args, time.Now().UTC())

	args = append(args, openid)
	sql_cmd := `UPDATE app_user_info SET ` + strings.Join(set, ", ") + ` WHERE openid=?`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	// 开启事务
	tx, err := db.dms.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction fail: %w\n", err)
	}
	defer tx.Rollback()

	if _, exec_err := tx.ExecContext(ctx, sql_cmd, args...); exec_err != nil {
		return nil, fmt.Errorf("update userinfo %s fail: %w", openid, exec_err)
	}

	var user_info UserAccountInfo
	err = tx.QueryRowxContext(
		ctx,
		`SELECT * from app_user_info WHERE openid=?`,
		openid,
	).StructScan(&user_info)

	if err != nil {
		return nil, fmt.Errorf("query user info after updating fail: %w\n", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit transaction fail: %w\n", err)
	}

	fmt.Println("update userinfo succ")

	return &user_info, nil
}

func (db *FiguresTradeDB) CreateFigureInfoTable() error {

	executor, err := db.dms.GetSQLExecutor()
	if err != nil {
		return errors.New("executor is nil")
	}

	sql_cmd := `CREATE TABLE IF NOT EXISTS figures_info (
		id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(64) NOT NULL COMMENT '手办名称',
		ip VARCHAR(64) NOT NULL COMMENT 'ip 名称',
		size VARCHAR(32) DEFAULT NULL COMMENT '尺寸大小',
		title VARCHAR(255) NOT NULL COMMENT '标题',
		introduction VARCHAR(255) DEFAULT NULL COMMENT '简介',
		detail TEXT DEFAULT NULL COMMENT '商品详情',
		producer VARCHAR(255) DEFAULT NULL COMMENT '制作方',
		seller VARCHAR(255) DEFAULT NULL COMMENT '销售方',
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='手办商品信息表'`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

	defer cancel()

	if _, exec_err := executor.ExecContext(ctx, sql_cmd); exec_err != nil {
		return fmt.Errorf("create figure info table fail: %w", exec_err)
	}

	fmt.Println("create figure info table succ")

	return nil
}

func (db *FiguresTradeDB) CreateAuctionInfoTable() error {

	executor, err := db.dms.GetSQLExecutor()
	if err != nil {
		return errors.New("executor is nil")
	}

	sql_cmd := `CREATE TABLE IF NOT EXISTS auction_info (
		id VARCHAR(64) PRIMARY KEY,
		product_id BIGINT UNSIGNED NOT NULL COMMENT '商品编号',
		starting_price BIGINT UNSIGNED NOT NULL COMMENT '起拍价，单位为：分',
		minimum_increase INT UNSIGNED NOT NULL COMMENT '最低加价增幅，单位为：分',
		auction_price BIGINT UNSIGNED NOT NULL COMMENT '成交价，单位为：分',
		bid_deposit BIGINT UNSIGNED NOT NULL COMMENT '竞拍保证金，单元为：分',
		started_at DATETIME NOT NULL COMMENT '竞拍开始时间',
		ended_at DATETIME NOT NULL COMMENT '竞拍截止时间',
		bidding_records JSON DEFAULT NULL COMMENT '竞价记录',
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='手办拍卖表'`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

	defer cancel()

	if _, exec_err := executor.ExecContext(ctx, sql_cmd); exec_err != nil {
		return fmt.Errorf("create auction info table fail: %w", exec_err)
	}

	fmt.Println("create auction info table succ")

	return nil
}

func (db *FiguresTradeDB) CreateOrderTable() error {
	executor, err := db.dms.GetSQLExecutor()
	if err != nil {
		return errors.New("executor is nil")
	}

	sql_cmd := `CREATE TABLE IF NOT EXISTS figure_orders (
		id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		order_no VARCHAR(64) NOT NULL COMMENT '订单编号',
		openid VARCHAR(64) NOT NULL COMMENT '下单用户的用户标识',
		status VARCHAR(32) ENUM('PENDING_PAYMENT','PAID','SHIPPED','COMPLETED','CANCELED') NOT NULL COMMENT '订单状态',
		total_amount_cents BIGINT NOT NULL COMMENT '订单总金额，单位：分，防止精度丢失',
		payment_no VARCHAR(128) DEFAULT NULL COMMENT '第三方交易单号',
		created_at DATETIME NOT NULL COMMENT '订单创建时间',
		paid_at DATETIME NOT NULL COMMENT '订单支付时间',
		shipped_at DATETIME NOT NULL COMMENT '订单发货时间',
		completed_at DATETIME NOT NULL COMMENT '订单完成时间',
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='手办商品订单表'`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

	defer cancel()

	if _, exec_err := executor.ExecContext(ctx, sql_cmd); exec_err != nil {
		return fmt.Errorf("create figure orders table fail: %w", exec_err)
	}

	fmt.Println("create figure orders table succ")

	return nil
}

func (db *FiguresTradeDB) CreateOrderItemTable() error {
	executor, err := db.dms.GetSQLExecutor()
	if err != nil {
		return errors.New("executor is nil")
	}

	sql_cmd := `CREATE TABLE IF NOT EXISTS figure_order_items (
		id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		order_no VARCHAR(64) NOT NULL COMMENT '订单编号',
		product_id BIGINT UNSIGNED NOT NULL COMMENT '商品编号',
		product_title VARCHAR(255) NOT NULL COMMENT '下单时商品名称快照',
		quantity INT UNSIGNED NOT NULL COMMENT '下单数量',
		product_price BIGINT UNSIGNED NOT NULL COMMENT '下单时商品价格快照',
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='手办商品订单明细表'`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

	defer cancel()

	if _, exec_err := executor.ExecContext(ctx, sql_cmd); exec_err != nil {
		return fmt.Errorf("create figure order items table fail: %w", exec_err)
	}

	fmt.Println("create figure order items table succ")

	return nil
}

func (db *FiguresTradeDB) SaveUserAccountInfo(ctx context.Context, info *UserAccountInfo) error {
	executor, err := db.dms.GetSQLExecutor()
	if err != nil {
		return errors.New("db is not inited")
	}

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	info.Created_at = time.Now().UTC()
	sql_cmd_pattern := "INSERT INTO app_user_info (id, openid, unionid, nickname, avatar, phone, created_at) " +
		"VALUES(:id, :openid, :unionid, :nickname, :avatar, :phone, :created_at)"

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

func (db *FiguresTradeDB) CreateOrder(ctx context.Context, openid string, input *CreateOrderInput) error {
	return nil
}
