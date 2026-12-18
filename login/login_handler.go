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
	"strings"
	"time"

	"github.com/google/uuid"
)

type WechatLoginReqBody struct {
	Code string `json:"code"`
}

type WechatLoginRespBody struct {
	Access_token string `json:"access_token"`
	Is_new_user  bool   `json:"is_new_user"`
	Nickname     string `json:"nickname"`
	Avatar_url   string `json:"avatar_url"`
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
	var resp WechatLoginRespBody

	// 解析小程序前端发来的登录消息
	var req_body_msg WechatLoginReqBody
	err = json.NewDecoder(req.Body).Decode(&req_body_msg)
	if err != nil {
		fmt.Println(fmt.Errorf("[Err]: %w", err))
		resp_writer.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := validateLoginReq(req_body_msg); err != nil {
		fmt.Println(fmt.Errorf("[Err]: %w", err))
		resp_writer.WriteHeader(http.StatusBadRequest)
		return
	}

	fmt.Println("成功解析前端发来的登录消息")
	// 向微信服务器请求用户唯一标识
	open_id, session_key, err := wechatLoginAuth(req.Context(), req_body_msg.Code)
	if err != nil {
		fmt.Println(fmt.Errorf("[Err]: %w", err))
		resp_writer.WriteHeader(http.StatusBadGateway)
		return
	}

	fmt.Println("成功从微信服务器获取 open_id 和 session_key")
	// 应用层缺少并发控制
	// 检查用户是否已注册
	user_info, err := getUserAccountInfoByOpenid(req.Context(), open_id)
	if err != nil {
		fmt.Println(fmt.Errorf("[Err]: %w", err))
		resp_writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	fmt.Println("已检查用户是否注册")
	// 没有注册需要保存用户账户信息进数据库
	if user_info == nil {
		user_info = &database.UserAccountInfo{
			Id:       0,
			OpenId:   open_id,
			Nickname: generateRandomNickName(),
			Avatar:   generateRandomAvatar(),
		}

		if err := saveUserAccountInfo(req.Context(), user_info); err != nil {
			fmt.Println(fmt.Errorf("[Err]: %w", err))
			resp_writer.WriteHeader(http.StatusInternalServerError)
			return
		}

		resp.Is_new_user = true
		fmt.Println("用户未注册，已完成注册")
	}

	resp.Avatar_url = user_info.Avatar
	resp.Nickname = user_info.Nickname

	server := jwt_service.GetJwtServiceInst()
	jti := server.GenJwtId()

	// 保存用户 session_key
	if err := saveUserSessionKey(req.Context(), jti, open_id, session_key); err != nil {
		fmt.Println(fmt.Errorf("[Err] save session key fail: %w", err))
		resp_writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	fmt.Println("已保存用户 session_key")
	// 生成 JWT Token
	auth_token_string, err := server.GenJwtEncryptionToken(open_id, jti)
	if err != nil {
		fmt.Println(fmt.Errorf("gen auth token string fail: %w", err))
		resp_writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	resp.Access_token = auth_token_string

	// 填写回复报文
	if err := fillHttpResp(resp_writer, resp); err != nil {
		fmt.Println(fmt.Errorf("[Err] write access token fail: %w", err))
		resp_writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	fmt.Println("将 jwt token 回填至回复报文")
}

func validateLoginReq(req WechatLoginReqBody) error {

	if strings.TrimSpace(req.Code) == "" {
		return errors.New("code is empty string")
	}
	return nil
}

func generateRandomNickName() string {
	return "lulu" + uuid.NewString()[:12]
}

func generateRandomAvatar() string {
	return ""
}

func saveUserSessionKey(ctx context.Context, jti string, openid string, session_key string) error {

	dm := database.GetDatabaseManager()
	db_interface, err := dm.GetDatabase(config.USER_SESSION_KEY_CACHE_NAME)
	if err != nil {
		return fmt.Errorf("get session key cache fail: %w", err)
	}

	session_key_cache := db_interface.(*database.UserSessionCache)
	if session_key_cache == nil {
		return errors.New("session key cache wrong type")
	}

	if err := session_key_cache.Save(ctx, jti, openid, session_key); err != nil {
		return err
	}

	return nil
}

func fillHttpResp(resp_writer http.ResponseWriter, auth_resp WechatLoginRespBody) error {

	resp_writer.Header().Set("Content-type", "application/json; charset=utf-8")
	err := json.NewEncoder(resp_writer).Encode(auth_resp)

	if err != nil {
		return fmt.Errorf("write token into resp fail: %w", err)
	}

	return nil
}

func wechatLoginAuth(ctx context.Context, code string) (open_id, session_key string, err error) {

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf(url_pattern, appid, secret, code),
		nil,
	)

	if err != nil {
		err = fmt.Errorf("new request fail: %w", err)
		return open_id, session_key, err
	}

	resp, err := wechatHttpServer.Do(req)
	if err != nil {
		return open_id, session_key, err
	}

	defer resp.Body.Close()

	var auth_resp_body_msg WechatAuthRespBody
	err = json.NewDecoder(resp.Body).Decode(&auth_resp_body_msg)
	if err != nil {
		return open_id, session_key, err
	}

	if auth_resp_body_msg.Errmsg != "" {
		err = fmt.Errorf("errcode: %d\nerrmsg: %s", auth_resp_body_msg.Errcode, auth_resp_body_msg.Errmsg)
		return open_id, session_key, err
	}

	if auth_resp_body_msg.Open_id == "" || auth_resp_body_msg.Session_key == "" {
		err = errors.New("open_id or session_key is empty")
		return open_id, session_key, err
	}

	return auth_resp_body_msg.Open_id, auth_resp_body_msg.Session_key, nil
}

func getUserAccountInfoByOpenid(ctx context.Context, openid string) (*database.UserAccountInfo, error) {

	dm := database.GetDatabaseManager()
	db_interface, err := dm.GetDatabase(config.FIGURES_TRADE_DB_NAME)
	if err != nil {
		return nil, err
	}

	db := db_interface.(*database.FiguresTradeDB)
	if db == nil {
		return nil, errors.New("db type wrong")
	}

	user_info, err := db.GetUserAccountInfoByOpenid(ctx, openid)
	if err != nil {
		return nil, err
	}

	if user_info == nil {
		return nil, nil
	}

	return user_info, nil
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
