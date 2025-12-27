package database

import (
	"os"
	"strings"
	"time"

	"github.com/OmnistormX/golang-backend-template/internal/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

// 这里最好再把 DB 封装一下。

// ConnectToDatabase 连接到数据库
func ConnectToDatabase() error {
	var err error

	cfg := config.Cfg.MySQL

	// 连接 MySQL
	gormDB, err := gorm.Open(mysql.Open(cfg.DSN), &gorm.Config{})
	if err != nil {
		return err // 连接失败，终止程序
	}

	// 获取底层 sql.DB 实例，配置连接池
	sqlDB, err := gormDB.DB()
	if err != nil {
		return err
	}

	// 设置连接池参数
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)                                    // 最大活跃连接
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)                                    // 最大空闲连接
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second) // 连接最大生命周期
	sqlDB.SetConnMaxIdleTime(time.Duration(cfg.ConnMaxIdleTime) * time.Second) // 连接最大空闲时间

	// 赋值给全局变量，供其他包使用
	DB = gormDB

	initDataBase()
	return err
}

// initDataBase 初始化数据库表结构
func initDataBase() {

	script, err := os.ReadFile("databaseScript/user.sql")
	if err != nil {
		panic(err)
	}
	for _, line := range strings.Split(string(script), ";") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if Error := DB.Exec(line).Error; Error != nil {
			panic(Error)
		}
	}
}
