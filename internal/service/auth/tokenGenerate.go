package auth

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserId   string `json:"user_id"`
	UserName string `json:"user_name,omitempty"` // 建议加上用户名
	Role     string `json:"role,omitempty"`      // 可以加上角色
	jwt.RegisteredClaims
}

// ✅ 从环境变量或配置文件读取密钥
var jwtKey = getJWTKey()

func getJWTKey() []byte {
	key := os.Getenv("JWT_SECRET_KEY")
	if key == "" {
		key = "your_fallback_secret_key_change_this_in_production"
		log.Println("⚠️ 警告: 使用默认JWT密钥，生产环境请设置JWT_SECRET_KEY环境变量")
	}
	return []byte(key)
}

func TokenGenerate(userId, userName string) (string, error) {
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &Claims{
		UserId:   userId,
		UserName: userName,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()), // ✅ 添加生效时间
			Subject:   userId,
			Issuer:    "omnistorm_conference", // ✅ 添加签发者
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func ParseToken(c *gin.Context) string {
	auth := c.Request.Header.Get("Authorization")
	log.Println("Authorization header:", auth)
	if auth == "" {
		return ""
	}

	const prefix = "Bearer "
	if !strings.HasPrefix(auth, prefix) {
		return ""
	}
	return strings.TrimPrefix(auth, prefix)
}

// ✅ 改进的验证函数
func ParseAndValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	log.Println("1")
	// ✅ 先检查 token 是否为空
	if tokenString == "" {
		log.Println("tokenString is empty")
		return nil, jwt.ErrTokenMalformed
	}

	log.Println("2")
	tokenString = strings.TrimPrefix(tokenString, "Bearer ")

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			log.Println("❌ 签名方法不是HMAC")
			return nil, jwt.ErrSignatureInvalid
		}
		return jwtKey, nil
	})
	log.Println("claims:", claims)
	if err != nil {
		log.Printf("❌ Token验证失败: %v", err)
		return nil, err
	}

	log.Println("3")
	if !token.Valid {
		log.Println("❌ Token无效")
		return nil, jwt.ErrTokenInvalidId
	}

	// ✅ 额外检查：验证标准声明
	if claims.ExpiresAt != nil && claims.ExpiresAt.Time.Before(time.Now()) {
		log.Println("❌ Token已过期")
		return nil, jwt.ErrTokenExpired
	}

	if claims.NotBefore != nil && claims.NotBefore.Time.After(time.Now()) {
		log.Println("❌ Token生效时间未到")
		return nil, jwt.ErrTokenNotValidYet
	}

	if claims.Issuer != "" && claims.Issuer != "omnistorm_conference" {
		log.Println("❌ Token签发者不是omnistorm_conference")
		return nil, jwt.ErrTokenInvalidIssuer
	}

	return claims, nil
}

// ✅ 创建 Gin 中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := ParseToken(c)
		if tokenString == "" {
			c.JSON(401, gin.H{"error": "需要认证"})
			c.Abort()
			return
		}

		claims, err := ParseAndValidateToken(tokenString)
		if err != nil {
			switch err {
			case jwt.ErrTokenExpired:
				c.JSON(401, gin.H{"error": "token已过期"})
			case jwt.ErrSignatureInvalid:
				c.JSON(401, gin.H{"error": "无效的token签名"})
			default:
				c.JSON(401, gin.H{"error": "无效的token"})
			}
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserId)
		c.Set("user_name", claims.UserName)
		c.Set("claims", claims)

		c.Next()
	}
}

// ✅ 辅助函数：从 context 获取用户信息
func GetUserId(c *gin.Context) string {
	userId, exists := c.Get("user_id")
	if !exists {
		return ""
	}
	return userId.(string)
}

func GetUserName(c *gin.Context) string {
	userName, exists := c.Get("user_name")
	if !exists {
		return ""
	}
	return userName.(string)
}

func RefreshToken(oldToken string) (string, error) {
	claims, err := ParseAndValidateToken(oldToken)
	if err != nil {
		return "", err
	}

	// 如果 token 即将过期（比如还剩30分钟）
	if time.Until(claims.ExpiresAt.Time) < 30*time.Minute {
		return TokenGenerate(claims.UserId, claims.UserName)
	}

	// 还没到刷新时间，返回原 token
	return oldToken, nil
}

// 简化的验证函数（保持兼容）
func IsTokenValid(tokenString string) (bool, error) {
	_, err := ParseAndValidateToken(tokenString)
	return err == nil, err
}
