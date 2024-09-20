package auth

import (
	"git.sr.ht/~klahr/fabricate-api/config"
	"github.com/golang-jwt/jwt"
)

func GenerateToken(uuid, clientId string, scopes string, expiry int64) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)
	claims["sub"] = uuid
	claims["exp"] = expiry
	claims["scp"] = scopes
	claims["aud"] = clientId
	secretKey := []byte(config.AppConfig.Auth.HashingSecret)
	t, err := token.SignedString(secretKey)
	if err != nil {
		return "", err
	}
	return t, nil
}
