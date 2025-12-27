package api

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/OmnistormX/golang-backend-template/internal/config"
	"github.com/gin-gonic/gin"
)

func uploadHandler(c *gin.Context) {
	// 1. 接收文件
	uploadDir := "upload/"
	dir, _ := os.Getwd()
	log.Println(dir + "/" + uploadDir)
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		os.Mkdir(uploadDir, 0755)
	}
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(400, gin.H{"error": "需要文件"})
		return
	}
	defer file.Close()

	// 生成唯一文件名
	ext := filepath.Ext(header.Filename)
	timestamp := time.Now().UnixNano()
	filename := fmt.Sprintf("%d%s", timestamp, ext)

	//  保存文件
	filePath := filepath.Join(uploadDir, filename)
	out, err := os.Create(filePath)
	if err != nil {
		c.JSON(500, gin.H{"error": "保存失败"})
		return
	}
	defer out.Close()

	_, err = io.Copy(out, file)
	if err != nil {
		c.JSON(500, gin.H{"error": "保存失败"})
		return
	}

	downloadURL := fmt.Sprintf("%s/download/%s", config.HOST, filename)

	c.JSON(200, gin.H{
		"success":  true,
		"url":      downloadURL,
		"filename": filename,
		"size":     header.Size,
		"message":  "上传成功",
	})
}

func downloadHandler(c *gin.Context) {
	filename := c.Param("filename")
	uploadDir := "upload/"
	filePath := filepath.Join(uploadDir, filename)
	log.Println("downloadHandler", filePath)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		c.JSON(404, gin.H{"error": "文件不存在"})
		return
	}
	http.ServeFile(c.Writer, c.Request, filePath)
}
