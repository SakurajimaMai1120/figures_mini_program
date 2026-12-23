package user_info_manage

import (
	"bytes"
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

	_ "image/jpeg"
	_ "image/png"

	"github.com/golang-jwt/jwt/v5"
)

var file_extension_map = map[string]string{
	"jpeg": ".jpg",
	"png":  ".png",
}

type UserProfileInfo struct {
	Openid                    string
	User_info_modified_fields map[string]string
}

type UserInfoEditRespBody struct {
	Nickname   string `json:"nickname"`
	Avatar_url string `json:"avatar_url"`
}

// 用户昵称和用户头像的大小限制
const (
	MAX_NICK_NAME_BYTES      = 16 * utf8.UTFMax
	MAX_AVATAR_PICTURE_BYTES = 5 << 20 // 5 MB
)

// 请求和回复报文中「用户昵称」和「用户头像」字段名
const (
	NICKNAME_FIELD_NAME_IN_MSG = "nickname"
	AVATAR_FIELD_NAME_IN_MSG   = "avatar"
)

// 返回给前端的内部错误码，用于前端错误提示展示

type UserInfoEditErrcode int

const (
	JWT_TOKEN_EXPIRE UserInfoEditErrcode = iota
	INVALID_NICKNAME_LENGTH
	INVALID_AVATAR_SIZE
	UNSUPPORT_AVATAR_PIC_TYPE
)

type UserInfoEditErr struct {
	Err_code      UserInfoEditErrcode
	Err_msg       string
	Http_err_code int
}

func (err UserInfoEditErr) Error() string {
	return err.Err_msg
}

type UserInfoFieldUpdateFunc func(*multipart.Part, *UserProfileInfo) error

var USER_INFO_FIELD_HANDLE_MAP = map[string]UserInfoFieldUpdateFunc{
	NICKNAME_FIELD_NAME_IN_MSG: editUserNickname,
	AVATAR_FIELD_NAME_IN_MSG:   editUserAvatar,
}

func (msg_body *UserInfoEditRespBody) Serialization(output io.Writer) error {
	return json.NewEncoder(output).Encode(msg_body)
}

func EditUserProfileHandler(resp_writer http.ResponseWriter, req *http.Request) {

	fmt.Println("用户编辑个人资料")
	var profile_info = UserProfileInfo{
		User_info_modified_fields: make(map[string]string),
	}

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
		if errors.Is(err, jwt.ErrTokenExpired) {
			fmt.Println("unauthorized")
			handleErr(resp_writer, http.StatusUnauthorized, JWT_TOKEN_EXPIRE)
			return
		} else {
			fmt.Println(fmt.Errorf("parse jwt token fail: %w\n", err))
			resp_writer.WriteHeader(http.StatusBadRequest)
			return
		}
	}

	profile_info.Openid = open_id

	if err := parseHttpRequestBody(req, &profile_info); err != nil {
		fmt.Println(fmt.Errorf("get reader fail: %v", err))

		var customize_err UserInfoEditErr
		if errors.As(err, &customize_err) {
			handleErr(resp_writer, customize_err.Http_err_code, customize_err.Err_code)
			fmt.Println(customize_err.Err_msg)
			return
		}

		resp_writer.WriteHeader(http.StatusBadRequest)
		return
	}

	account_info, err := updateUserProfile(req.Context(), profile_info)
	if err != nil {
		fmt.Println(fmt.Errorf("edit user avatar fail: %w", err))
		resp_writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	if err := fillHttpResp(resp_writer, *account_info); err != nil {
		resp_writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	fmt.Println("修改用户资料成功")
}

func handleErr(resp_writer http.ResponseWriter, http_code int, errcode UserInfoEditErrcode) {
	resp_writer.Header().Set("Content-type", "application/json; charset=utf-8")
	resp_writer.WriteHeader(http_code)
	json.NewEncoder(resp_writer).Encode(map[string]UserInfoEditErrcode{"errcode": errcode})
}

func parseHttpRequestBody(req *http.Request, info *UserProfileInfo) error {

	multipart_reader, err := req.MultipartReader()
	if err != nil {
		return fmt.Errorf("get reader fail: %w\n", err)
	}

	for {
		part, err := multipart_reader.NextPart()
		if err == io.EOF {
			break
		}

		if err != nil {
			return fmt.Errorf("process multipart fail: %w\n", err)
		}

		key := part.FormName()

		handler, ok := USER_INFO_FIELD_HANDLE_MAP[key]
		if !ok || handler == nil {
			part.Close()
			return fmt.Errorf("cannot handle this field: %s\n", key)
		}

		if err := handler(part, info); err != nil {
			part.Close()
			return fmt.Errorf("handle field %s fail: %w\n", key, err)
		}

		part.Close()
	}

	if len(info.User_info_modified_fields) == 0 {
		return errors.New("request to modify but nothing to modify\n")
	}

	return nil
}

func fillHttpResp(resp_writer http.ResponseWriter, account_info database.UserAccountInfo) error {

	resp_writer.Header().Set("Content-type", "application/json; charset=utf-8")

	var resp_msg_body = UserInfoEditRespBody{
		Nickname:   account_info.Nickname,
		Avatar_url: account_info.Avatar,
	}

	err := resp_msg_body.Serialization(resp_writer)

	if err != nil {
		return fmt.Errorf("write msg into resp fail: %w", err)
	}

	return nil
}

func updateUserProfile(ctx context.Context, info UserProfileInfo) (*database.UserAccountInfo, error) {

	dm := database.GetDatabaseManager()
	db_interface, err := dm.GetDatabase(config.FIGURES_TRADE_DB_NAME)
	if err != nil {
		return nil, fmt.Errorf("get user info db fail: %w", err)
	}

	user_info_db := db_interface.(*database.FiguresTradeDB)
	if user_info_db == nil {
		return nil, errors.New("db type err\n")
	}

	account_info, err := user_info_db.UpdateAppUserInfo(ctx, info.Openid, info.User_info_modified_fields)
	if err != nil {
		return nil, fmt.Errorf("update user info fail: %w", err)
	}

	return account_info, nil
}

func editUserNickname(part *multipart.Part, profile_info *UserProfileInfo) error {

	fmt.Println("用户编辑昵称")
	if part.FileName() != "" {
		return fmt.Errorf("nickname must be a text field\n")
	}

	if _, ok := profile_info.User_info_modified_fields[NICKNAME_FIELD_NAME_IN_MSG]; ok {
		return fmt.Errorf("duplicate nickname field\n")
	}

	data, err := io.ReadAll(io.LimitReader(part, MAX_NICK_NAME_BYTES+1))
	if err != nil {
		return fmt.Errorf("read nickname data fail\n")
	}

	if len(data) > MAX_NICK_NAME_BYTES {
		return UserInfoEditErr{
			Err_code:      INVALID_NICKNAME_LENGTH,
			Err_msg:       "nickname length invalid\n",
			Http_err_code: http.StatusBadRequest,
		}
	}

	nickname := strings.TrimSpace(string(data))
	if nickname == "" {
		return UserInfoEditErr{
			Err_code:      INVALID_NICKNAME_LENGTH,
			Err_msg:       "nickname is empty\n",
			Http_err_code: http.StatusBadRequest,
		}
	}

	profile_info.User_info_modified_fields[NICKNAME_FIELD_NAME_IN_MSG] = nickname
	return nil
}

func editUserAvatar(part *multipart.Part, profile_info *UserProfileInfo) error {

	fmt.Println("上传用户头像")
	if _, ok := profile_info.User_info_modified_fields[AVATAR_FIELD_NAME_IN_MSG]; ok {
		return fmt.Errorf("duplicate avatar field\n")
	}

	// 从 HTTP 请求体中获取图片的二进制内容
	data, err := io.ReadAll(io.LimitReader(part, MAX_AVATAR_PICTURE_BYTES+1))
	if err != nil {
		return fmt.Errorf("read avatar picture fail: %w\n", err)
	}

	if len(data) > MAX_AVATAR_PICTURE_BYTES {
		return UserInfoEditErr{
			Err_code:      INVALID_AVATAR_SIZE,
			Err_msg:       "avatar picture is too large\n",
			Http_err_code: http.StatusBadRequest,
		}
	}

	// 解析图片格式 -> format 变量、配置（深度、颜色等）
	_, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("decode src fail: %w", err)
	}

	// 获取对应图片格式的文件拓展名
	ext, ok := file_extension_map[format]
	if !ok {
		return UserInfoEditErr{
			Err_code:      UNSUPPORT_AVATAR_PIC_TYPE,
			Err_msg:       "invalid avatar type",
			Http_err_code: http.StatusBadRequest,
		}
	}

	// 创建临时文件，如果一上来就替换，后续操作失败会导致新旧头像图片均失效
	tmp_file, err := os.CreateTemp("", "avatar-*"+ext) // os.CreateTemp 默认创建在 /tmp 目录下
	if err != nil {
		return fmt.Errorf("create avatar temp file fail: %w", err)
	}

	_, copy_err := tmp_file.Write(data)
	closeErr := tmp_file.Close()
	if err := errors.Join(copy_err, closeErr); err != nil {
		os.Remove(tmp_file.Name())
		return fmt.Errorf("save avatar file fail: %w", err)
	}

	// 使用 Openid 计算哈希值作为头像文件名
	file_hash := sha256.Sum256([]byte(profile_info.Openid))
	hash_string := hex.EncodeToString(file_hash[:])

	// 暂时方案存储至服务器具体路径下，后续需整改成 Nginx
	new_file_path := config.USER_AVATAR_STORE_PATH + hash_string + ext // 文件存储路径 + openid 哈希值 + 图片拓展名
	if err := os.Rename(tmp_file.Name(), new_file_path); err != nil {
		os.Remove(new_file_path)
		return fmt.Errorf("rename avatar file fail: %w", err)
	}

	// 将访问头像图片的 URL 直接返回
	profile_info.User_info_modified_fields[AVATAR_FIELD_NAME_IN_MSG] =
		"http://" + config.MINI_PROGRAM_BACKEND_SOCK + config.USER_AVATAR_ACCESS_PATH + hash_string + ext
	return nil
}
