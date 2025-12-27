package config

import (
	"fmt"
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

// 全局配置实例（公开，供其他包读取）

var (
	LIVEKIT_URL        = "wss://test-f3u6l86o.livekit.cloud"
	LIVEKIT_API_KEY    = "APIz4vNcfMQT3rz"
	LIVEKIT_API_SECRET = "Fq18Aryiep89OPVMWXcTqroaAL6AmAiR6TmNOng4aOE"
	HOST               = "http://localhost:8080"
)

var Cfg Config
var LogFile *os.File

// Config 总配置结构体
type Config struct {
	MySQL MySQLConfig `yaml:"mysql"`
}

// MySQLConfig 数据库配置结构体
type MySQLConfig struct {
	DSN             string `yaml:"dsn"`                // 连接字符串
	MaxOpenConns    int    `yaml:"max_open_conns"`     // 最大活跃连接
	MaxIdleConns    int    `yaml:"max_idle_conns"`     // 最大空闲连接
	ConnMaxLifetime int    `yaml:"conn_max_lifetime"`  // 连接最大生命周期（秒）
	ConnMaxIdleTime int    `yaml:"conn_max_idle_time"` // 连接最大空闲时间（秒）
}

// Init 初始化配置（程序启动时调用）

func LogToFile() error {
	// init log
	logFile, err := os.OpenFile("schedule.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)

	if err != nil {
		if _, err := os.Create("schedule.log"); err != nil {
			return err
		}
		logFile, err = os.OpenFile("schedule.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return err
		}
	}
	log.SetOutput(logFile)
	LogFile = logFile
	return nil
}

func Init() error {
	// 打开配置文件
	fmt.Println(os.Getwd())
	file, err := os.Open("config.yaml")
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&Cfg); err != nil {
		return err
	}
	log.SetFlags(log.LstdFlags | log.Llongfile)

	return nil
}
