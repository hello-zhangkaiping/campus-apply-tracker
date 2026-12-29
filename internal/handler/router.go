package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/service"
)

func NewRouter(authSvc *service.AuthService) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	authHandler := NewAuthHandler(authSvc)

	api := r.Group("/api")
	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)

	authed := api.Group("")
	authed.Use(JWTAuth(authSvc))
	authed.GET("/me", authHandler.Me)

	return r
}
