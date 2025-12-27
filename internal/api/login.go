package api

import (
	"fmt"
	"log"
	"net/http"

	"github.com/OmnistormX/golang-backend-template/internal/service/auth"
	"github.com/OmnistormX/golang-backend-template/internal/util"
	"github.com/gin-gonic/gin"
)

func loginHandler(c *gin.Context) {
	var req LoginRequest
	// 如果 token 存在，直接使用 token 登录
	Token := util.ParseToken(c)
	if Token != "" {
		res := auth.LoginWithToken(Token)
		fmt.Println(res.Error)
		if res.Error != "" {
			c.JSON(
				http.StatusUnauthorized,
				auth.LoginResponse{Error: res.Error},
			)
			return
		} else {
			c.JSON(
				http.StatusOK,
				auth.LoginResponse{Error: ""},
			)
			return
		}
	}

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, auth.LoginResponse{
			Error: "Invalid request body or missing required fields.",
		})
		return
	}

	resq := auth.Login(req.UserName, req.Password)
	if resq.Error != "" {
		c.JSON(http.StatusUnauthorized, resq)
		return
	}

	user := auth.User{}
	auth.DB.Find(&user, "username = ?", req.UserName)

	token, err := auth.TokenGenerate(
		fmt.Sprintf("%d", user.ID),
		req.Password,
	)
	if err != nil {
		c.JSON(
			http.StatusInternalServerError,
			auth.LoginResponse{
				Error: "Failed to generate token.",
			},
		)
		return
	}

	log.Println("token:", token)
	c.JSON(http.StatusOK, auth.LoginResponse{
		Token:    token,
		UserId:   resq.UserId,
		UserName: resq.UserName,
	})
}
