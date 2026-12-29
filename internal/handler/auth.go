package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/service"
)

type AuthHandler struct {
	auth *service.AuthService
}

type credentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req credentialsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "validation_error", "请求体必须是合法的 JSON")
		return
	}

	user, err := h.auth.Register(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			writeError(c, http.StatusBadRequest, "validation_error", "用户名或密码不合法")
		case errors.Is(err, service.ErrUsernameTaken):
			writeError(c, http.StatusConflict, "conflict", "用户名已被使用")
		default:
			log.Printf("register error: %v", err) // 记录日志，不返回给客户端
			writeError(c, http.StatusInternalServerError, "internal_error", "服务器内部错误")
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{"user": user})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req credentialsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "validation_error", "请求体必须是合法的 JSON")
		return
	}

	res, err := h.auth.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCredentials):
			writeError(c, http.StatusUnauthorized, "invalid_credentials", "用户名或密码错误")
		default:
			log.Printf("login error: %v", err)
			writeError(c, http.StatusInternalServerError, "internal_error", "服务器内部错误")
		}
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetInt64(ctxUserID)
	if userID <= 0 {
		writeError(c, http.StatusUnauthorized, "unauthorized", "未登录")
		return
	}

	user, err := h.auth.GetUser(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidToken) {
			writeError(c, http.StatusUnauthorized, "unauthorized", "未登录或登录已过期")
			return
		}

		log.Printf("me error: %v", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "服务器内部错误")
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}
