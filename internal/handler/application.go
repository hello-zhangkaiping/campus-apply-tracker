package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/service"
)

type ApplicationHandler struct {
	apps *service.ApplicationService
}

func NewApplicationHandler(apps *service.ApplicationService) *ApplicationHandler {
	return &ApplicationHandler{apps: apps}
}

type createApplicationRequest struct {
	Company       string  `json:"company"`
	JobTitle      string  `json:"job_title"`
	Channel       string  `json:"channel"`
	ResumeVersion string  `json:"resume_version"`
	AppliedOn     *string `json:"applied_on"`
	DeadlineOn    *string `json:"deadline_on"`
}

func (h *ApplicationHandler) Create(c *gin.Context) {
	userID := c.GetInt64(ctxUserID)
	if userID <= 0 {
		writeError(c, http.StatusUnauthorized, "unauthorized", "未登录")
		return
	}

	var req createApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "validation_error", "请求体必须是合法的 JSON")
		return
	}

	app, err := h.apps.Create(c.Request.Context(), userID, service.CreateApplicationInput{
		Company:       req.Company,
		JobTitle:      req.JobTitle,
		Channel:       req.Channel,
		ResumeVersion: req.ResumeVersion,
		AppliedOn:     req.AppliedOn,
		DeadlineOn:    req.DeadlineOn,
	})
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			writeError(c, http.StatusBadRequest, "validation_error", "投递信息不合法")
			return
		}
		log.Printf("create application: %v", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "服务端内部错误")
		return
	}

	app.CreatedAt = toAPITime(app.CreatedAt)
	app.UpdatedAt = toAPITime(app.UpdatedAt)
	c.JSON(http.StatusCreated, app) // 暂时返回 app
}
