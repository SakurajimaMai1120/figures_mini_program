package main

import (
	"fmt"
	"my_golang_demo/config"
	"my_golang_demo/database"
	"my_golang_demo/jwt_service"
	"my_golang_demo/login"
	"my_golang_demo/user_info_manage"
	"net/http"

	"github.com/redis/go-redis/v9"
)

// 当前为测试代码
func main() {
	if err := moduleInit(); err != nil {
		fmt.Println(err)
		return
	}

	// 目前简略方案，后续需整改搭配使用 Nginx 负载均衡
	http.Handle(config.USER_AVATAR_ACCESS_PATH,
		http.StripPrefix(config.USER_AVATAR_ACCESS_PATH, http.FileServer(http.Dir(config.USER_AVATAR_STORE_PATH))))

	http.HandleFunc("/login", login.HandleLoginReq)
	http.HandleFunc("/user/profile", user_info_manage.EditUserProfileHandler)
	http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("pong"))
	})
	fmt.Println("服务已开启")
	http.ListenAndServe(config.MINI_PROGRAM_BACKEND_SOCK, nil)
}

func moduleInit() error {
	sql_config := &config.SQLConfig{Db_name: config.FIGURES_TRADE_DB_NAME}
	redis_config := &config.RedisConfig{
		Db_name: config.USER_SESSION_KEY_CACHE_NAME,
		Options: redis.Options{
			Addr:     "127.0.0.1:6379",
			Password: "",
			DB:       0,
			Protocol: 2,
		},
	}

	jwt_service := jwt_service.GetJwtServiceInst()
	if err := jwt_service.Init(); err != nil {
		return fmt.Errorf("jwt service init fail: %w", err)
	}
	fmt.Println("jwt service 初始化完毕")

	fmt.Println("figure 数据库开始初始化")
	figures_db := &database.FiguresTradeDB{}
	if err := figures_db.Init(sql_config); err != nil {
		return fmt.Errorf("figure db init fail: %w", err)
	}
	fmt.Println("figure 数据库完成初始化")

	fmt.Println("session key 数据库开始初始化")
	session_key_db := &database.UserSessionCache{}
	if err := session_key_db.Init(redis_config); err != nil {
		return fmt.Errorf("session key db init fail: %w", err)
	}
	fmt.Println("session key 数据库完成初始化")

	dm := database.GetDatabaseManager()
	if err := dm.RegisterDatabase(config.FIGURES_TRADE_DB_NAME, figures_db); err != nil {
		return fmt.Errorf("figure db register fail: %w", err)
	}
	fmt.Println("figure 数据库成功注册数据库管理")

	if err := dm.RegisterDatabase(config.USER_SESSION_KEY_CACHE_NAME, session_key_db); err != nil {
		return fmt.Errorf("session key db register fail: %w", err)
	}
	fmt.Println("session key 数据库成功注册数据库管理")
	return nil
}
