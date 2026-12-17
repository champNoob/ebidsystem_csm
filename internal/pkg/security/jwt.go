package security

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret []byte

// ConfigureJWT sets the signing key before the server accepts requests.
func ConfigureJWT(secret string) error {
	if len(secret) < 32 {
		return errors.New("JWT_SECRET must be at least 32 bytes")
	}
	jwtSecret = []byte(secret)
	return nil
}

func JWTSecret() []byte {
	return jwtSecret
}

// 自定义 JWT Claims
type CustomClaims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// 生成访问令牌
func GenerateJWT(userID int64, role string) (string, error) {
	claims := CustomClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	if len(jwtSecret) == 0 {
		return "", errors.New("JWT signing key is not configured")
	}
	return token.SignedString(jwtSecret)
}
