package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/service"
)

const ctxUserID = "user_id"

func JWTAuth(authSvc *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeError(c, http.StatusUnauthorized, "Unauthorized", "未登录或登录已过期")
			return
		}

		userID, err := authSvc.ParseToken(strings.TrimSpace(parts[1]))
		if err != nil {
			writeError(c, http.StatusUnauthorized, "Unauthorized", "未登录或登录已过期")
			return
		}

		c.Set(ctxUserID, userID)
		c.Next()
	}
}
