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

type EventHandler struct {
	events *service.EventService
}

type CreateEventRequest struct {
	Name        string `json:"name"`
	ScheduledAt string `json:"scheduled_at"`
	Note        string `json:"note"`
}

type eventDetailResponse struct {
	model.Event
	Reschedules []any `json:"reschedules"`
}

func NewEventHandler(events *service.EventService) *EventHandler {
	return &EventHandler{events: events}
}

func (h *EventHandler) Create(c *gin.Context) {
	userID := c.GetInt64(ctxUserID)
	if userID <= 0 {
		writeError(c, http.StatusUnauthorized, "unauthorized", "未登录")
		return
	}

	applicationID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || applicationID <= 0 {
		writeError(c, http.StatusBadRequest, "validation_error", "投递 id 不合法")
		return
	}

	var req CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "validation_error", "请求体必须是合法的 JSON")
		return
	}

	event, err := h.events.Create(c.Request.Context(), userID, applicationID, service.CreateEventInput{
		Name:        req.Name,
		ScheduledAt: &req.ScheduledAt,
		Note:        req.Note,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			writeError(c, http.StatusBadRequest, "validation_error", "事件信息不合法")
		case errors.Is(err, service.ErrApplicationNotFound):
			writeError(c, http.StatusNotFound, "not_found", "投递不存在")
		case errors.Is(err, service.ErrEventStateConflict):
			writeError(c, http.StatusConflict, "conflict", "当前投递状态不允许添加事件")
		default:
			log.Printf("create event: %v", err)
			writeError(c, http.StatusInternalServerError, "internal_error", "服务端内部错误")
		}
		return
	}

	event.ScheduledAt = toAPITime(event.ScheduledAt)
	event.CreatedAt = toAPITime(event.CreatedAt)
	event.UpdatedAt = toAPITime(event.UpdatedAt)

	c.JSON(http.StatusCreated, eventDetailResponse{
		Event:       *event,
		Reschedules: []any{},
	})
}
