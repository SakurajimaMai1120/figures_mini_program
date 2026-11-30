package user_info_manage

import (
	"encoding/json"
	"fmt"
	"net/http"

	"my_golang_demo/config"
	"my_golang_demo/database"
	"my_golang_demo/jwt_service"
)

type GetAvatarRequest struct {
	Jwt_token_string string
}

func GetAvatarHandler(resp_writer http.ResponseWriter, req *http.Request) {

	fmt.Println("请求用户头像")
	var req_msg GetAvatarRequest

	if err := json.NewDecoder(req.Body).Decode(&req_msg); err != nil {
		resp_writer.WriteHeader(http.StatusUnprocessableEntity)
		fmt.Println("request format wrong")
		return
	}

	jwt_inst := jwt_service.GetJwtServiceInst()
	jwt_payload, err := jwt_inst.ParseJwtEncryptionToken(req_msg.Jwt_token_string)
	if err != nil {
		resp_writer.WriteHeader(http.StatusUnauthorized)
		fmt.Println("parse jwt token string fail")
		return
	}

	dm := database.GetDatabaseManager()
	db_interface, err := dm.GetDatabase(config.FIGURES_TRADE_DB_NAME)
	if err != nil {
		resp_writer.WriteHeader(http.StatusInternalServerError)
		fmt.Println("get figures db fail")
		return
	}

	db, ok := db_interface.(*database.FiguresTradeDB)
	if !ok {
		resp_writer.WriteHeader(http.StatusInternalServerError)
		fmt.Println("convert db interface fail")
		return
	}

	user_info, err := db.GetUserAccountInfoByOpenid(req.Context(), jwt_payload.OpenId)
	if err != nil {
		resp_writer.WriteHeader(http.StatusInternalServerError)
		fmt.Println(fmt.Errorf("search info fail: %w", err))
		return
	}

	if user_info == nil {
		resp_writer.WriteHeader(http.StatusInternalServerError)
		fmt.Println("user not found")
		return
	}

	if write_num, err := resp_writer.Write([]byte(config.USER_AVATAR_STORE_PATH + user_info.Avatar)); err != nil || write_num != len(user_info.Avatar) {
		resp_writer.WriteHeader(http.StatusInternalServerError)
		fmt.Println(fmt.Errorf("write avatar into resp msg fail: %w", err))
		return
	}
}
