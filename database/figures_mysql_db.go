package database

import (
	"fmt"
	"my_golang_demo/config"
)

type figures_db struct {
	db_name string
}

func (db *figures_db) Init(db_name string) error {
	db.db_name = db_name
	dm := GetDatabase_Manager()
	sql_db := &SQLDatabase{}
	if err := sql_db.Init(db_name); err != nil {
		return fmt.Errorf("%s init fail: %w", db_name, err)
	}

	if err := dm.RegisterDatabase(db_name, sql_db); err != nil {

	}
	return nil
}

func CreateAppUserInfoTable() error {
	var err error

	dm := GetDatabase_Manager()
	db, err := dm.GetDatabase(config.WECHAT_ASSOC_ACCOUNT_DB_NAME)
	if err != nil {
		return fmt.Errorf("conn database fail: %w", err)
	}

	create_table_sql_cmd := `CREATE TABLE IF NOT EXISTS app_user_info (
		id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		openid VARCHAR(64) NOT NULL COMMENT '微信用户唯一标识符',
		unionid VARCHAR(64) DEFAULT NULL COMMENT '微信开放平台关联ID',
		nickname VARCHAR(64) NOT NULL COMMENT '小程序内用户名称',
		avatar VARCHAR(255) NOT NULL COMMENT '小程序内用户头像图片链接',
		phone VARCHAR(11) DEFAULT NULL COMMENT '小程序内用户绑定的手机号'
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='小程序用户信息表'`

	if _, exec_err := db.Exec(create_table_sql_cmd); exec_err != nil {
		return fmt.Errorf("create userinfo table fail: %w", exec_err)
	}

	fmt.Println("create userinfo table succ")

	return nil
}
