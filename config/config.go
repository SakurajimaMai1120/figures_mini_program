package config

import "github.com/redis/go-redis/v9"

var MYSQL_DNS_PATTERN = "root:jzx12345@tcp(127.0.0.1:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local"
var FIGURES_TRADE_DB_NAME = "figures_trade"
var USER_SESSION_KEY_CACHE_NAME = "user_session_key_cache"
var WECHAT_ASSOC_ACCOUNT_DB_NAME = "Figures"
var USER_AVATAR_STORE_PATH = ""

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
