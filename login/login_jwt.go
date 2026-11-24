package login

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	OpenId string `json:"openid"`
	jwt.RegisteredClaims
}

type JwtService struct {
	rsa_key string
}

func (service *JwtService) Init() error {
	return nil
}

func (service *JwtService) GenJwtEncryptionToken(openid string) (string, error) {

	claims := Claims{
		OpenId: openid,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "root",
			Subject:   "login",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			ID:        uuid.NewString(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(service.rsa_key)
}
