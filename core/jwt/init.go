package jwt

import (
	"LibraryManagementSystem/core/conf"

	"github.com/ZSLTChenXiYin/MyGO/jwt"
)

const (
	JWT_KEY_EXPIRED_AT = jwt.JWT_KEY_EXPIRED_AT
)

var (
	jwt_generator *jwt.JWTGenerator
)

func Init() error {
	jwt_generator = jwt.NewJWTGenerator(conf.Conf())

	return nil
}

func JWTGenerator() *jwt.JWTGenerator {
	return jwt_generator
}
