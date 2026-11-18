package main

import (
	"fmt"
	"io"
	"encoding/json"
	"net/http"
)

type WechatLoginReqBody struct {
	Code string
}

type WechatLoginRespBody struct {
	Code string
}

type WechatSessionBody struct {
	Session_key string
	Open_id string
	Errcode int
	Errmsg string
	Rid string
}

func HandleHttpReq(w http.ResponseWriter, r *http.Request) {
	fmt.Println("获取到小程序的请求")

	defer r.Body.Close()
	json_data, io_err := io.ReadAll(r.Body)
	if io_err != nil {
		fmt.Println("read fail")
	}

	var body_msg WechatLoginReqBody
	json_err := json.Unmarshal(json_data, &body_msg)

	fmt.Printf("err: %v\n", json_err)
	fmt.Printf("code: %s\n", body_msg.Code)

	url_pattern := "https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code"
	appid := "wxb5cdbb4183cac5cf"
	secret := "8c300dce59542ca5d48c7ed18f0bea60"
	
	resp, _ := http.Get(fmt.Sprintf(url_pattern, appid, secret, ""))
	data, _ := io.ReadAll(resp.Body)
	var str WechatSessionBody
	json.Unmarshal(data, &str)
}

func main() {
	http.HandleFunc("/login", HandleHttpReq)

	err := http.ListenAndServe(":9090", nil)

	if err != nil {
		fmt.Println("listen fail")
	}
}