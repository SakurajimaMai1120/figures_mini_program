package config

var MYSQL_DNS_PATTERN = "root:jzx12345@tcp(127.0.0.1:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local"
var FIGURES_TRADE_DB_NAME = "figures_trade"
var USER_TOKEN_CACHE_NAME = "user_token_cache"
var WECHAT_ASSOC_ACCOUNT_DB_NAME = "Figures"

type DmsConfig interface {
	LoadConfig() error
}
