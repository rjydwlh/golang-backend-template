package api

import (
	"github.com/OmnistormX/golang-backend-template/internal/signal"
	"github.com/gin-gonic/gin"
)

// /ws/:id:roomId:token
func wsHandler(c *gin.Context) {
	signal.HandleWebSocket(c)
}
