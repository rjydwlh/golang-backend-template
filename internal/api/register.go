package api

import (
	"net/http"
	"time"

	"github.com/OmnistormX/golang-backend-template/internal/service/auth"
	"github.com/gin-gonic/gin"
)

func registerHandler(c *gin.Context) {
	var req RegisterRequest
	// body, _ := io.ReadAll(c.Request.Body)
	// fmt.Println("Body:", string(body))

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest,
			auth.RegisterResponse{
				Error: "Invalid request body or missing required fields.",
			})
		return
	}
	HashKey := hashKeyGenerate(req.Password)
	if req.CreatedAt.IsZero() {
		req.CreatedAt = time.Now()
	}

	if err := auth.Register(auth.User{
		UserName: req.UserName,
		HashKey:  string(HashKey),
		Email:    req.Email, CreatedAt: req.CreatedAt},
	); err.Error != "" {
		c.JSON(http.StatusConflict, err)
		return
	}

	c.JSON(
		http.StatusOK,
		auth.RegisterResponse{Error: ""},
	)
}
