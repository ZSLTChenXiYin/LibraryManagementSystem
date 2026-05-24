package middleware

import (
	"github.com/ZSLTChenXiYin/MyGO/middleware"
	"github.com/gin-gonic/gin"
)

func Auth() gin.HandlerFunc {
	return middleware.Auth("token")
}
