package handler

import (
	"time"

	"github.com/gin-gonic/gin"
)

// apiTimeLocation 是接口输出时间统一使用的北京时间偏移（UTC+8，无夏令时）。
var apiTimeLocation = time.FixedZone("UTC+8", 8*60*60)

func toAPITime(t time.Time) time.Time {
	return t.In(apiTimeLocation)
}

func writeError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{
		"error": gin.H{
			"code":    code,
			"message": message,
		},
	})
}
