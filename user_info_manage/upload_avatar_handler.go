package user_info_manage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"net/http"
	"os"

	"my_golang_demo/config"
	"my_golang_demo/jwt_service"
)

var file_extension_map = map[string]string{
	"jpeg": ".jpg",
	"png":  ".png",
}

type UploadAvatarResp struct {
	Avatar_url string
}

func UploadAvatarHandler(resp_writer http.ResponseWriter, req *http.Request) {

	fmt.Println("上传用户头像")
	defer req.Body.Close()

	auth_string := req.Header.Get("Authorization")
	jwt_inst := jwt_service.GetJwtServiceInst()

	jwt_info, err := jwt_inst.ParseJwtEncryptionToken(auth_string[len("Bearer")+1:])
	if err != nil {
		resp_writer.WriteHeader(http.StatusUnauthorized)
		fmt.Println(fmt.Errorf("parse access token fail: %w", err))
		return
	}

	avatar_src, _, err := req.FormFile("avatar")
	if err != nil {
		resp_writer.WriteHeader(http.StatusBadRequest)
		fmt.Println(fmt.Errorf("get avatar src fail: %w", err))
		return
	}

	_, format, err := image.DecodeConfig(avatar_src)
	if err != nil {
		resp_writer.WriteHeader(http.StatusBadRequest)
		fmt.Println(fmt.Errorf("decode src fail: %w", err))
		return
	}

	ext, ok := file_extension_map[format]
	if !ok {
		resp_writer.WriteHeader(http.StatusBadRequest)
		fmt.Println(fmt.Errorf("invalid avatar type: %w", err))
		return
	}

	if _, err := avatar_src.Seek(0, io.SeekStart); err != nil {
		resp_writer.WriteHeader(http.StatusInternalServerError)
		fmt.Println(fmt.Errorf("move io pointer fail: %w", err))
		return
	}

	tmp_file, err := os.CreateTemp("/tmp", "avatar-*"+ext)
	if err != nil {
		resp_writer.WriteHeader(http.StatusInternalServerError)
		fmt.Println(fmt.Errorf("create avatar temp file fail: %w", err))
		return
	}

	_, copy_err := io.Copy(tmp_file, avatar_src)
	closeErr := tmp_file.Close()
	if err := errors.Join(copy_err, closeErr); err != nil {
		os.Remove(tmp_file.Name())
		resp_writer.WriteHeader(http.StatusInternalServerError)
		fmt.Println(fmt.Errorf("save avatar file fail: %w", err))
		return
	}

	file_hash := sha256.Sum256([]byte(jwt_info.OpenId))
	hash_string := hex.EncodeToString(file_hash[:])
	new_file_path := config.USER_AVATAR_STORE_PATH + hash_string + ext // 文件存储路径 + openid 哈希值 + 图片拓展名
	if err := os.Rename("/tmp"+tmp_file.Name(), new_file_path); err != nil {
		os.Remove(new_file_path)
		resp_writer.WriteHeader(http.StatusInternalServerError)
		fmt.Println(fmt.Errorf("rename avatar file fail: %w", err))
		return
	}

	if err := json.NewEncoder(resp_writer).Encode(UploadAvatarResp{Avatar_url: new_file_path}); err != nil {
		fmt.Println(fmt.Errorf("write url into resp fail: %w", err))
	}
}
