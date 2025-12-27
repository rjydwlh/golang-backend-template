package main

import (
	"log"

	"github.com/OmnistormX/golang-backend-template/internal/api"
	"github.com/OmnistormX/golang-backend-template/internal/config"
	"github.com/OmnistormX/golang-backend-template/internal/database"
	"github.com/OmnistormX/golang-backend-template/internal/service/auth"
	"github.com/gin-gonic/gin"
)

func main() {
	// 加载 Config.yaml
	config.Init()
	isProd := false
	if isProd {
		config.LogToFile()
		defer config.LogFile.Close()
	}

	defer config.LogFile.Close()
	if err := database.ConnectToDatabase(); err != nil {
		log.Fatal("failed to connect to database: ", err)
	}

	auth.SetDB(database.DB)
	r := gin.Default()
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(200)
			return
		}

		c.Next()
	})
	api.RegisterRoutes(r)
	log.Println("Server started on port 8080")
	r.Run(":8080")

}
