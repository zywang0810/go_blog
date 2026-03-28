package views

import (
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// jwtSecretKey 用于 HS256 签名与验签。
// 生产环境请改为从环境变量读取（例如 JWT_SECRET）。
var jwtSecretKey = []byte("your-secret-key")

// GenerateJWT 创建登录令牌，并在返回值里带上 Bearer 前缀，
// 方便前端直接写入 Authorization Header。
func GenerateJWT(userID string, username string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString(jwtSecretKey)
	if err != nil {
		return "", err
	}
	return "Bearer " + tokenString, nil
}

// ParseJWTClaims 解析并校验 JWT，返回 claims。
// 入参既支持纯 token，也支持 "Bearer <token>"，便于复用。
func ParseJWTClaims(tokenString string) (jwt.MapClaims, error) {
	cleanToken := strings.TrimSpace(tokenString)
	if cleanToken == "" {
		return nil, errors.New("empty token")
	}

	if strings.HasPrefix(strings.ToLower(cleanToken), "bearer ") {
		cleanToken = strings.TrimSpace(cleanToken[7:])
	}

	// 解析后的JWT载荷数据会被存储在这个claims对象里，方便后续使用。jwt.MapClaims是一个map[string]interface{}类型的别名，可以用来存储任意键值对的JWT载荷数据。
	claims := jwt.MapClaims{}
	// ParseWithClaims 会自动校验 exp 字段，无需手动验证过期时间。和Parse不同，ParseWithClaims 还会将 claims 解析到我们传入的 claims 对象里，方便后续使用。
	parsedToken, err := jwt.ParseWithClaims(cleanToken, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return jwtSecretKey, nil
	})
	if err != nil {
		return nil, err
	}

	if !parsedToken.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
