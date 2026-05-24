package jwt

import (
	"time"

	"github.com/golang-jwt/jwt"
)

func NewJWTUserMap(id uint, ip string) jwt.MapClaims {
	return jwt.MapClaims{
		"user_id":   id,
		"client_ip": ip,
	}
}

type JWTUser struct {
	ID        uint
	IP        string
	ExpiredAt time.Time
}

func NewJWTUserWithJWTUserMap(m jwt.MapClaims) JWTUser {
	user := JWTUser{}

	// 安全地获取 user_id
	if userID, ok := m["user_id"].(float64); ok {
		user.ID = uint(userID)
	} else if userID, ok := m["user_id"].(int64); ok {
		user.ID = uint(userID)
	}

	// 安全地获取 client_ip
	if clientIP, ok := m["client_ip"].(string); ok {
		user.IP = clientIP
	}

	// 安全地获取 expired_at（由 JWTGenerator 自动添加）
	if expiredAt, ok := m[JWT_KEY_EXPIRED_AT].(float64); ok {
		user.ExpiredAt = time.Unix(int64(expiredAt), 0)
	} else if expiredAt, ok := m[JWT_KEY_EXPIRED_AT].(int64); ok {
		user.ExpiredAt = time.Unix(expiredAt, 0)
	}

	return user
}
