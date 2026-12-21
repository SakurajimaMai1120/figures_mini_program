package config

import "github.com/redis/go-redis/v9"

// 暂时定义成全局变量，后续需整改成 config.yaml，由配置管理加载
var MINI_PROGRAM_BACKEND_SOCK = "127.0.0.1:9090"
var MYSQL_DNS_PATTERN = "root:jzx12345@tcp(127.0.0.1:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local"
var FIGURES_TRADE_DB_NAME = "figures_trade"
var USER_SESSION_KEY_CACHE_NAME = "user_session_key_cache"
var WECHAT_ASSOC_ACCOUNT_DB_NAME = "Figures"
var USER_AVATAR_STORE_PATH = "/Applications/avatars/"
var USER_AVATAR_ACCESS_PATH = "/avatar/"

type DmsConfig interface {
	LoadConfig() error
}

type SQLConfig struct {
	Db_name string
}

func (config *SQLConfig) LoadConfig() error {
	return nil
}

type RedisConfig struct {
	Db_name string
	redis.Options
}

func (config *RedisConfig) LoadConfig() error {
	return nil
}
