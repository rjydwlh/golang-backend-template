package api

import (
	"log"
	"net/http"

	"github.com/OmnistormX/golang-backend-template/internal/service/auth"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	userRoutes := r.Group("/user")
	{
		userRoutes.POST("/login", loginHandler)
		userRoutes.POST("/register", registerHandler)
	}

	// userRoutes.GET("/ws", wsHandler)
	wsRoutes := r.Group("/ws", wsProtectMiddleware)
	wsRoutes.GET("/", wsHandler)

	r.POST("/upload", JWTAuthMiddleware(), uploadHandler)
	// r.GET("/download/:filename", downloadHandler)
	r.GET("/download/:filename", JWTAuthMiddleware(), downloadHandler)
}

func wsProtectMiddleware(c *gin.Context) {
	// 检查房间是否存在
	token := c.Query("token")
	if _, err := auth.IsTokenValid(token); err != nil {
		log.Println("token:", token)
		log.Println("error: Invalid token, ", err.Error())
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid token",
		})
		c.Abort()
		return
	}
	c.Next()
}
