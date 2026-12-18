package user_info_manage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"my_golang_demo/config"
	"my_golang_demo/jwt_service"
	"net/http"
	"os"
)

var file_extension_map = map[string]string{
	"jpeg": ".jpg",
	"png":  ".png",
}

type UserInfoEditRespBody struct {
	Nickname   string `json:"nickname"`
	Avatar_url string `json:"avatar_url"`
}

func (msg_body *UserInfoEditRespBody) Serialization(output io.WriteCloser) error {
	return json.NewEncoder(output).Encode(msg_body)
}

func EditUserProfileHandler(resp_writer http.ResponseWriter, req *http.Request) {

	fmt.Println("用户编辑个人资料")
	var resp_msg_body UserInfoEditRespBody

	access_token := req.Header.Get("Authorization")
	jwt_inst := jwt_service.GetJwtServiceInst()
	open_id, err := jwt_inst.ParseJwtEncryptionToken(access_token[len("Bearer")+1:])
	if err != nil {
		fmt.Println(fmt.Errorf("unauthorized: %w", err))
		resp_writer.WriteHeader(http.StatusUnauthorized)
		return
	}

	if err := req.ParseMultipartForm(32 << 20); err != nil {
		fmt.Println(fmt.Errorf("parse multipart form fail: %w", err))
		resp_writer.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := EditUserNickname(req, &resp_msg_body); err != nil {
		fmt.Println(fmt.Errorf("edit user nickname fail: %w", err))
		resp_writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	if err := EditUserAvatar(req, open_id, &resp_msg_body); err != nil {
		fmt.Println(fmt.Errorf("edit user avatar fail: %w", err))
		resp_writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	if err := fillHttpResp(resp_writer, resp_msg_body); err != nil {
		resp_writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	fmt.Println("修改用户资料成功")
}

func fillHttpResp(resp_writer http.ResponseWriter, resp_msg_body UserInfoEditRespBody) error {

	resp_writer.Header().Set("Content-type", "application/json; charset=utf-8")
	err := json.NewEncoder(resp_writer).Encode(resp_msg_body)

	if err != nil {
		return fmt.Errorf("write msg into resp fail: %w", err)
	}

	return nil
}

func EditUserNickname(req *http.Request, resp_msg_body *UserInfoEditRespBody) error {
	return nil
}

func EditUserAvatar(req *http.Request, open_id string, resp_msg_body *UserInfoEditRespBody) error {

	fmt.Println("上传用户头像")

	// 从 HTTP 请求体中获取图片的二进制内容
	avatar_src, _, err := req.FormFile("avatar")
	if err != nil {
		return fmt.Errorf("get avatar src fail: %w", err)
	}

	// 解析图片格式 -> format 变量、配置（深度、颜色等）
	_, format, err := image.DecodeConfig(avatar_src)
	if err != nil {
		return fmt.Errorf("decode src fail: %w", err)
	}

	// 获取对应图片格式的文件拓展名
	ext, ok := file_extension_map[format]
	if !ok {
		return fmt.Errorf("invalid avatar type: %w", err)
	}

	// 在解析图片格式的时候会读取文件内容，因此改变了文件的读写指针，所以要恢复
	if _, err := avatar_src.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("move io pointer fail: %w", err)
	}

	// 创建临时文件，如果一上来就替换，后续操作失败会导致新旧头像图片均失效
	tmp_file, err := os.CreateTemp("", "avatar-*"+ext) // os.CreateTemp 默认创建在 /tmp 目录下
	if err != nil {
		return fmt.Errorf("create avatar temp file fail: %w", err)
	}

	_, copy_err := io.Copy(tmp_file, avatar_src)
	closeErr := tmp_file.Close()
	if err := errors.Join(copy_err, closeErr); err != nil {
		os.Remove(tmp_file.Name())
		return fmt.Errorf("save avatar file fail: %w", err)
	}

	// 使用 Openid 计算哈希值作为头像文件名
	file_hash := sha256.Sum256([]byte(open_id))
	hash_string := hex.EncodeToString(file_hash[:])

	// 暂时方案存储至服务器具体路径下，后续需整改成 Nginx
	new_file_path := config.USER_AVATAR_STORE_PATH + hash_string + ext // 文件存储路径 + openid 哈希值 + 图片拓展名
	if err := os.Rename(tmp_file.Name(), new_file_path); err != nil {
		os.Remove(new_file_path)
		return fmt.Errorf("rename avatar file fail: %w", err)
	}

	// 将访问头像图片的 URL 直接返回
	resp_msg_body.Avatar_url = config.MINI_PROGRAM_BACKEND_SOCK + "/avatars/" + hash_string + ext
	return nil
}
