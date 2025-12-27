package api

// import (
// 	"net/http"

// 	"github.com/gin-gonic/gin"
// )

// type JoinMeetingRequest struct {
// 	RoomID      string `json:"roomId"`
// 	UserID      string `json:"userId"`
// 	HashKey     string `json:"hashKey"`
// 	IsEncrypted bool   `json:"isEncrypted" default:"false"`
// }

// type CreateMeetingResponse struct {
// 	Error string `json:"error"`
// }

// func CreateMeetingHandler(c *gin.Context) {
// 	var req JoinMeetingRequest
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		c.JSON(http.StatusBadRequest,
// 			CreateMeetingResponse{
// 				Error: "Invalid request body or missing required fields.",
// 			})
// 		return
// 	}
// 	if req.IsEncrypted {

// 	}
// }
