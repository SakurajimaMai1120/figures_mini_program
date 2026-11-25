package login

import (
	"encoding/json"
	"errors"
	"fmt"
	"my_golang_demo/config"
	"my_golang_demo/database"
	"net/http"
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

	// 向微信服务器请求用户唯一标识
	auth_resp_body_msg, err := wechatLoginAuth(req_body_msg.Code)
	if err != nil {
		fmt.Println(fmt.Errorf("[Err]: %w", err))
		return
	}

	// 检查用户是否已注册
	isRegistered, err := checkWhetherRegistered(auth_resp_body_msg.Open_id)
	if err != nil {
		fmt.Println(fmt.Errorf("[Err]: %w", err))
		return
	}

	// 没有注册需要保存用户账户信息进数据库
	if !isRegistered {
		user_info := &database.UserAccountInfo{}
		if err := saveUserAccountInfo(user_info); err != nil {
			fmt.Println(fmt.Errorf("[Err]: %w", err))
			return
		}
	}

}

func wechatLoginAuth(code string) (*WechatAuthRespBody, error) {
	var err error

	resp, err := http.Get(fmt.Sprintf(url_pattern, appid, secret, code))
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

func checkWhetherRegistered(openid string) (bool, error) {

	dm := database.GetDatabaseManager()
	db_interface, err := dm.GetDatabase(config.WECHAT_ASSOC_ACCOUNT_DB_NAME)
	if err != nil {
		return false, err
	}

	db := db_interface.(*database.FiguresTradeDB)
	if db == nil {
		return false, errors.New("db type wrong")
	}

	user_info, err := db.GetUserAccountInfoByOpenid(openid)
	if err != nil {
		return false, err
	}

	if user_info == nil {
		return false, nil
	}

	return true, nil
}

func saveUserAccountInfo(user_info *database.UserAccountInfo) error {

	dm := database.GetDatabaseManager()
	db_interface, err := dm.GetDatabase(config.WECHAT_ASSOC_ACCOUNT_DB_NAME)
	if err != nil {
		return err
	}

	db := db_interface.(*database.FiguresTradeDB)
	if db == nil {
		return errors.New("db type wrong")
	}

	if err := db.SaveUserAccountInfo(user_info); err != nil {
		return err
	}

	return nil
}
