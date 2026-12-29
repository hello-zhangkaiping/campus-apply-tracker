package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/model"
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

// applicationSummaryResponse 是列表里的投递项。next_event 等事件模块完成后填。
type applicationSummaryResponse struct {
	model.Application
	NextEvent any `json:"next_event"`
}

// applicationDetailResponse 是投递详情的响应体。
type applicationDetailResponse struct {
	model.Application
	NextEvent any   `json:"next_event"`
	Events    []any `json:"events"`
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
	c.JSON(http.StatusCreated, applicationDetailResponse{
		Application: *app,
		Events:      []any{},
	})
}

func (h *ApplicationHandler) List(c *gin.Context) {
	userID := c.GetInt64(ctxUserID)
	if userID <= 0 {
		writeError(c, http.StatusUnauthorized, "unauthorized", "未登录")
		return
	}

	q := c.Query("q")

	apps, err := h.apps.List(c.Request.Context(), userID, q)
	if err != nil {
		log.Printf("list applications: %v", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "服务端内部错误")
		return
	}

	items := make([]applicationSummaryResponse, 0, len(apps))
	for _, app := range apps {
		app.CreatedAt = toAPITime(app.CreatedAt)
		app.UpdatedAt = toAPITime(app.UpdatedAt)
		items = append(items, applicationSummaryResponse{Application: app})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *ApplicationHandler) GetByID(c *gin.Context) {
	userID := c.GetInt64(ctxUserID)
	if userID <= 0 {
		writeError(c, http.StatusUnauthorized, "unauthorized", "未登录")
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(c, http.StatusBadRequest, "validation_error", "投递 id 不合法")
		return
	}

	app, err := h.apps.GetByID(c.Request.Context(), userID, id)
	if err != nil {
		if errors.Is(err, service.ErrApplicationNotFound) {
			writeError(c, http.StatusNotFound, "not_found", "投递不存在")
			return
		}
		log.Printf("get_by_id applications: %v", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "服务端内部错误")
		return
	}

	app.CreatedAt = toAPITime(app.CreatedAt)
	app.UpdatedAt = toAPITime(app.UpdatedAt)
	c.JSON(http.StatusOK, applicationDetailResponse{
		Application: *app,
		Events:      []any{},
	})
}
