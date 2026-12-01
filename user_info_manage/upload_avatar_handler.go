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
	// 解析 Jwt Token
	jwt_info, err := jwt_inst.ParseJwtEncryptionToken(auth_string[len("Bearer")+1:])
	if err != nil {
		resp_writer.WriteHeader(http.StatusUnauthorized)
		fmt.Println(fmt.Errorf("parse access token fail: %w", err))
		return
	}

	// 从 HTTP 请求体中获取图片的二进制内容
	avatar_src, _, err := req.FormFile("avatar")
	if err != nil {
		resp_writer.WriteHeader(http.StatusBadRequest)
		fmt.Println(fmt.Errorf("get avatar src fail: %w", err))
		return
	}

	// 解析图片格式 -> format 变量、配置（深度、颜色等）
	_, format, err := image.DecodeConfig(avatar_src)
	if err != nil {
		resp_writer.WriteHeader(http.StatusBadRequest)
		fmt.Println(fmt.Errorf("decode src fail: %w", err))
		return
	}

	// 获取对应图片格式的文件拓展名
	ext, ok := file_extension_map[format]
	if !ok {
		resp_writer.WriteHeader(http.StatusBadRequest)
		fmt.Println(fmt.Errorf("invalid avatar type: %w", err))
		return
	}

	// 在解析图片格式的时候会读取文件内容，因此改变了文件的读写指针，所以要恢复
	if _, err := avatar_src.Seek(0, io.SeekStart); err != nil {
		resp_writer.WriteHeader(http.StatusInternalServerError)
		fmt.Println(fmt.Errorf("move io pointer fail: %w", err))
		return
	}

	// 创建临时文件，如果一上来就替换，后续操作失败会导致新旧头像图片均失效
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

	// 使用 Openid 计算哈希值作为头像文件名
	file_hash := sha256.Sum256([]byte(jwt_info.OpenId))
	hash_string := hex.EncodeToString(file_hash[:])

	// 暂时方案存储至服务器具体路径下，后续需整改成 Nginx
	new_file_path := config.USER_AVATAR_STORE_PATH + hash_string + ext // 文件存储路径 + openid 哈希值 + 图片拓展名
	if err := os.Rename("/tmp"+tmp_file.Name(), new_file_path); err != nil {
		os.Remove(new_file_path)
		resp_writer.WriteHeader(http.StatusInternalServerError)
		fmt.Println(fmt.Errorf("rename avatar file fail: %w", err))
		return
	}

	// 将访问头像图片的 URL 直接返回
	if err := json.NewEncoder(resp_writer).Encode(UploadAvatarResp{Avatar_url: config.MINI_PROGRAM_BACKEND_SOCK + "/avatars/" + new_file_path}); err != nil {
		fmt.Println(fmt.Errorf("write url into resp fail: %w", err))
	}
}
