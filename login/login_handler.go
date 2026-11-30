package login

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"my_golang_demo/config"
	"my_golang_demo/database"
	"my_golang_demo/jwt_service"
	"net/http"
	"time"
)

type WechatLoginReqBody struct {
	Code string `json:"code"`
}

type WechatLoginRespBody struct {
	Code string `json:"code"`
}

type WechatAuthRespBody struct {
	Session_key string `json:"session_key"`
	Open_id     string `json:"openid"`
	Errcode     int
	Errmsg      string
	Rid         string
}

const url_pattern = "https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code"
const appid = "wxb5cdbb4183cac5cf"                // 小程序 AppID
const secret = "8c300dce59542ca5d48c7ed18f0bea60" // 小程序 AppSecretID

var wechatHttpServer = &http.Client{
	Timeout: 5 * time.Second,
}

func HandleLoginReq(resp_writer http.ResponseWriter, req *http.Request) {
	fmt.Println("获取到小程序的请求")
	var err error
	defer req.Body.Close()

	// 解析小程序前端发来的登录消息
	var req_body_msg WechatLoginReqBody
	err = json.NewDecoder(req.Body).Decode(&req_body_msg)
	if err != nil {
		fmt.Println(fmt.Errorf("[Err]: %w", err))
		return
	}

	fmt.Println("成功解析前端发来的登录消息")
	// 向微信服务器请求用户唯一标识
	auth_resp_body_msg, err := wechatLoginAuth(req.Context(), req_body_msg.Code)
	if err != nil {
		fmt.Println(fmt.Errorf("[Err]: %w", err))
		return
	}

	fmt.Println("成功从微信服务器获取 open_id 和 session_key")
	// 检查用户是否已注册
	isRegistered, err := checkWhetherRegistered(req.Context(), auth_resp_body_msg.Open_id)
	if err != nil {
		fmt.Println(fmt.Errorf("[Err]: %w", err))
		return
	}

	fmt.Println("已检查用户是否注册")
	// 没有注册需要保存用户账户信息进数据库
	if !isRegistered {
		user_info := &database.UserAccountInfo{Id: 1, OpenId: auth_resp_body_msg.Open_id, Nickname: "longlong", Avatar: "./photo"}
		if err := saveUserAccountInfo(req.Context(), user_info); err != nil {
			fmt.Println(fmt.Errorf("[Err]: %w", err))
			return
		}
		fmt.Println("用户未注册，已完成注册")
	}

	// 保存用户 session_key
	if err := saveUserSessionKey(auth_resp_body_msg.Open_id, auth_resp_body_msg.Session_key); err != nil {
		fmt.Println(fmt.Errorf("[Err] save session key fail: %w", err))
		return
	}

	fmt.Println("已保存用户 session_key")
	// 写入 JWT Token 到回复报文
	if err := writeAccessTokenIntoResp(resp_writer, auth_resp_body_msg); err != nil {
		fmt.Println(fmt.Errorf("[Err] write access token fail: %w", err))
		return
	}

	fmt.Println("将 jwt token 回填至回复报文")
}

func saveUserSessionKey(openid string, session_key string) error {

	dm := database.GetDatabaseManager()
	db_interface, err := dm.GetDatabase(config.USER_SESSION_KEY_CACHE_NAME)
	if err != nil {
		return fmt.Errorf("get session key cache fail: %w", err)
	}

	session_key_cache := db_interface.(*database.UserSessionCache)
	if session_key_cache == nil {
		return errors.New("session key cache wrong type")
	}

	if err := session_key_cache.Save(openid, session_key); err != nil {
		return err
	}

	return nil
}

func writeAccessTokenIntoResp(resp_writer http.ResponseWriter, auth_resp *WechatAuthRespBody) error {

	jwt_service := jwt_service.GetJwtServiceInst()
	jti := jwt_service.GenJwtId()

	auth_token_string, err := jwt_service.GenJwtEncryptionToken(auth_resp.Open_id, jti)
	if err != nil {
		return fmt.Errorf("gen auth token string fail: %w", err)
	}

	err = json.NewEncoder(resp_writer).Encode(map[string]string{
		"access_token": auth_token_string,
	})

	if err != nil {
		return fmt.Errorf("write token into resp fail: %w", err)
	}
	fmt.Printf("\ntoken: %s\n", auth_token_string)
	return nil
}

func wechatLoginAuth(ctx context.Context, code string) (*WechatAuthRespBody, error) {

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf(url_pattern, appid, secret, code),
		nil,
	)

	if err != nil {
		return nil, fmt.Errorf("new request fail: %w", err)
	}

	resp, err := wechatHttpServer.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	defer resp.Body.Close()

	var auth_resp_body_msg WechatAuthRespBody
	err = json.NewDecoder(resp.Body).Decode(&auth_resp_body_msg)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	if auth_resp_body_msg.Errmsg != "" {
		return nil, fmt.Errorf("errcode: %d\nerrmsg: %s", auth_resp_body_msg.Errcode, auth_resp_body_msg.Errmsg)
	}

	return &auth_resp_body_msg, nil
}

func checkWhetherRegistered(ctx context.Context, openid string) (bool, error) {

	dm := database.GetDatabaseManager()
	db_interface, err := dm.GetDatabase(config.FIGURES_TRADE_DB_NAME)
	if err != nil {
		return false, err
	}

	db := db_interface.(*database.FiguresTradeDB)
	if db == nil {
		return false, errors.New("db type wrong")
	}

	user_info, err := db.GetUserAccountInfoByOpenid(ctx, openid)
	if err != nil {
		return false, err
	}

	if user_info == nil {
		return false, nil
	}

	return true, nil
}

func saveUserAccountInfo(ctx context.Context, user_info *database.UserAccountInfo) error {

	dm := database.GetDatabaseManager()
	db_interface, err := dm.GetDatabase(config.FIGURES_TRADE_DB_NAME)
	if err != nil {
		return err
	}

	db := db_interface.(*database.FiguresTradeDB)
	if db == nil {
		return errors.New("db type wrong")
	}

	if err := db.SaveUserAccountInfo(ctx, user_info); err != nil {
		return err
	}

	return nil
}
