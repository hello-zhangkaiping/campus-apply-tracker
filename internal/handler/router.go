package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/service"
)

type RouterDeps struct {
	Auth         *service.AuthService
	Applications *service.ApplicationService
	Events       *service.EventService
}

func NewRouter(deps RouterDeps) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	authHandler := NewAuthHandler(deps.Auth)
	appHandler := NewApplicationHandler(deps.Applications)
	eventHandler := NewEventHandler(deps.Events)

	api := r.Group("/api")
	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)

	authed := api.Group("")
	authed.Use(JWTAuth(deps.Auth))
	authed.GET("/me", authHandler.Me)
	authed.POST("/applications", appHandler.Create)
	authed.GET("/applications", appHandler.List)
	authed.GET("/applications/:id", appHandler.GetByID)
	authed.PATCH("/applications/:id", appHandler.Update)
	authed.POST("/applications/:id/events", eventHandler.Create)

	return r
}
