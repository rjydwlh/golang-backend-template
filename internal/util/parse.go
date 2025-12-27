package util

import (
	"regexp"

	"github.com/gin-gonic/gin"
)

func ParseToken(c *gin.Context) string {
	TokenRaw := c.GetHeader("Authorization")
	if TokenRaw == "" {
		return ""
	}

	re := regexp.MustCompile(`(?i)^Bearer\s+(.+)$`)
	matches := re.FindStringSubmatch(TokenRaw)
	if len(matches) != 2 {
		return ""
	}
	return matches[1]
}
