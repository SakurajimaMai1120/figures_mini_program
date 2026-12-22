package jwt_service

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

/*
*** 密钥文件不提交 github ***
通过 「openssl genrsa -out 密钥文件名称.pem 2048」 命令即可生成 rsa256 密钥
*/
var private_key_file_path string = "/Applications/future/figures_mini_program/后端/private_key.pem"

var (
	jwt_service    *JwtService
	construct_once sync.Once
)

func GetJwtServiceInst() *JwtService {
	construct_once.Do(func() {
		jwt_service = &JwtService{}
	})

	return jwt_service
}

type JwtInfo struct {
	OpenId string `json:"openid"`
	jwt.RegisteredClaims
}

type JwtService struct {
	rsa_key *rsa.PrivateKey
}

func (service *JwtService) Init() error {
	keyPEM, err := os.ReadFile(private_key_file_path)
	if err != nil {
		return fmt.Errorf("read rsa private key file fail: %w", err)
	}

	private_key, err := jwt.ParseRSAPrivateKeyFromPEM(keyPEM)
	if err != nil {
		return fmt.Errorf("parse rsa private key fail: %w", err)
	}

	service.rsa_key = private_key
	return nil
}

func (service *JwtService) GenJwtId() string {
	return uuid.NewString()
}

func (service *JwtService) GenJwtEncryptionToken(openid string, jti string) (string, error) {

	if service.rsa_key == nil {
		return "", errors.New("service is not inited")
	}

	claims := JwtInfo{
		OpenId: openid,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "root",
			Subject:   "login",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			ID:        jti,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(service.rsa_key)
}

func (service *JwtService) ParseJwtEncryptionToken(token_string string) (open_id string, err error) {

	if service.rsa_key == nil {
		return "", errors.New("service is not inited")
	}

	info := &JwtInfo{}
	token, err := jwt.ParseWithClaims(token_string, info, func(t *jwt.Token) (interface{}, error) {
		return &service.rsa_key.PublicKey, nil
	})

	if err != nil {
		return "", err
	}

	if !token.Valid {
		err = errors.New("token string is invalid")
		return "", err
	}

	return info.OpenId, nil
}
