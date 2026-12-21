package user_info_manage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"mime/multipart"
	"my_golang_demo/config"
	"my_golang_demo/database"
	"my_golang_demo/jwt_service"
	"net/http"
	"os"
	"strings"
	"unicode/utf8"
)

var file_extension_map = map[string]string{
	"jpeg": ".jpg",
	"png":  ".png",
}

type UserProfileInfo struct {
	Nickname   string `json:"nickname"`
	Avatar_url string `json:"avatar_url"`
}

type UserInfoEditRespBody struct {
	Nickname   string `json:"nickname"`
	Avatar_url string `json:"avatar_url"`
}

const MAX_NICK_NAME_BYTES = 16 * utf8.UTFMax

func (msg_body *UserInfoEditRespBody) Serialization(output io.WriteCloser) error {
	return json.NewEncoder(output).Encode(msg_body)
}

func EditUserProfileHandler(resp_writer http.ResponseWriter, req *http.Request) {

	fmt.Println("用户编辑个人资料")

	if req.Method != "POST" {
		fmt.Println("Method is not allowed")
		resp_writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	if !strings.HasPrefix(req.Header.Get("Content-type"), "multipart/form-data") {
		fmt.Println("Invalid content type")
		resp_writer.WriteHeader(http.StatusBadRequest)
		return
	}

	access_token := req.Header.Get("Authorization")
	jwt_inst := jwt_service.GetJwtServiceInst()
	open_id, err := jwt_inst.ParseJwtEncryptionToken(access_token[len("Bearer")+1:])
	if err != nil {
		fmt.Println(fmt.Errorf("unauthorized: %w", err))
		resp_writer.WriteHeader(http.StatusUnauthorized)
		return
	}

	profile_info, err := parseHttpRequestBody(req)
	if err != nil {
		fmt.Println(fmt.Errorf("get reader fail: %w", err))
		resp_writer.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := editUserNickname(req, &profile_info); err != nil {
		fmt.Println(fmt.Errorf("edit user nickname fail: %w", err))
		resp_writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	if err := editUserAvatar(req, open_id, &profile_info); err != nil {
		fmt.Println(fmt.Errorf("edit user avatar fail: %w", err))
		resp_writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	if err := saveUserProfileIntoDB(req.Context(), open_id, profile_info); err != nil {
		fmt.Println(fmt.Errorf("edit user avatar fail: %w", err))
		resp_writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	if err := fillHttpResp(resp_writer, profile_info); err != nil {
		resp_writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	fmt.Println("修改用户资料成功")
}

func parseHttpRequestBody(req *http.Request, open_id string) (UserProfileInfo, error) {

	var profile_info = UserProfileInfo{}

	multipart_reader, err := req.MultipartReader()
	if err != nil {
		return profile_info, fmt.Errorf("get reader fail: %w\n", err)
	}

	for {
		part, err := multipart_reader.NextPart()
		if err == io.EOF {
			break
		}

		if err != nil {
			return profile_info, fmt.Errorf("process multipart fail: %w\n", err)
		}

		key := part.FormName()

		switch key {
		case "nickname":
			if err := editUserNickname(part, &profile_info); err != nil {
				part.Close()
				return profile_info, fmt.Errorf("edit nickname fail: %w\n", err)
			}
		case "avatar":
			if err := editUserAvatar(part, open_id, &profile_info); err != nil {
				part.Close()
				return profile_info, fmt.Errorf("edit nickname fail: %w\n", err)
			}
		default:
			part.Close()
			return profile_info, fmt.Errorf("unknown field: %s\n", key)
		}

		part.Close()
	}

	return profile_info, nil
}

func fillHttpResp(resp_writer http.ResponseWriter, profile_info UserProfileInfo) error {

	resp_writer.Header().Set("Content-type", "application/json; charset=utf-8")

	var resp_msg_body = UserInfoEditRespBody{
		Nickname:   profile_info.Nickname,
		Avatar_url: profile_info.Avatar_url,
	}

	err := json.NewEncoder(resp_writer).Encode(resp_msg_body)

	if err != nil {
		return fmt.Errorf("write msg into resp fail: %w", err)
	}

	return nil
}

func saveUserProfileIntoDB(ctx context.Context, open_id string, info UserProfileInfo) error {

	dm := database.GetDatabaseManager()
	db_interface, err := dm.GetDatabase(config.FIGURES_TRADE_DB_NAME)
	if err != nil {
		return fmt.Errorf("get user info db fail: %w", err)
	}

	user_info_db := db_interface.(*database.FiguresTradeDB)
	if user_info_db == nil {
		return errors.New("db type err\n")
	}

	keys := []string{database.USER_INFO_NICKNAME, database.USER_INFO_AVATAR}
	values := []string{info.Nickname, info.Avatar_url}

	if err := user_info_db.UpdateAppUserInfo(ctx, open_id, keys, values); err != nil {
		return fmt.Errorf("update user info fail: %w", err)
	}

	return nil
}

func editUserNickname(part *multipart.Part, profile_info *UserProfileInfo) error {

	if part.FileName() != "" {
		return fmt.Errorf("nickname must be a text field\n")
	}

	if profile_info.Nickname != "" {
		return fmt.Errorf("duplicate nickname field\n")
	}

	data, err := io.ReadAll(io.LimitReader(part, MAX_NICK_NAME_BYTES+1))
	if err != nil {
		return fmt.Errorf("read nickname data fail\n")
	}

	if len(data) > MAX_NICK_NAME_BYTES {
		return fmt.Errorf("nickname length invalid\n")
	}

	nickname := strings.TrimSpace(string(data))
	if nickname == "" {
		return errors.New("nickname is empty")
	}

	profile_info.Nickname = nickname
	return nil
}

func editUserAvatar(part *multipart.Part, open_id string, profile_info *UserProfileInfo) error {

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
	profile_info.Avatar_url = config.MINI_PROGRAM_BACKEND_SOCK + config.USER_AVATAR_ACCESS_PATH + hash_string + ext
	return nil
}
