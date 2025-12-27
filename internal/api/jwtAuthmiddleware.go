package api

import (
	"log"

	"github.com/OmnistormX/golang-backend-template/internal/service/auth"
	"github.com/gin-gonic/gin"
)

// 保护路由，进入之前设置路由守卫，如果token无效则拒绝访问
func JWTAuthMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {
		log.Println(c.GetHeader("Authorization"))
		if _, err := auth.IsTokenValid(c.GetHeader("Authorization")); err == nil {
			c.Next()
		} else {
			log.Println("token invalid:", err)
			c.Abort()
		}
	}
}
