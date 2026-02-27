package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yujianfx/gifty-server/internal/middleware"
	"github.com/yujianfx/gifty-server/internal/pkg/errcode"
	"github.com/yujianfx/gifty-server/internal/pkg/response"
	"github.com/yujianfx/gifty-server/internal/service"
)

type AIHandler struct {
	aiSvc *service.AIService
}

func NewAIHandler(aiSvc *service.AIService) *AIHandler {
	return &AIHandler{aiSvc: aiSvc}
}

// In a real application, the upload and parsing should go to OSS/local storage
// and trigger an async task. For simplicity in the MVP, we just accept a URL or upload to local dir.
type UploadReq struct {
	ImageURL string `json:"image_url" binding:"required"`
}

func (h *AIHandler) Upload(c *gin.Context) {
	userID := middleware.GetUserID(c)
	ledgerID, _ := strconv.ParseUint(c.Param("ledgerId"), 10, 32)

	var req UploadReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, errcode.ErrInvalidParam, err.Error())
		return
	}

	task, err := h.aiSvc.CreateTask(uint(ledgerID), userID, req.ImageURL)
	if err == service.ErrLedgerNotFound {
		response.Fail(c, 404, errcode.ErrLedgerNotFound, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "创建AI任务失败")
		return
	}

	// Trigger async processing via Redis queue here in real scenario.
	// We'll process directly or with a background job for MVP.

	response.Success(c, task)
}

func (h *AIHandler) GetTask(c *gin.Context) {
	userID := middleware.GetUserID(c)
	taskID, _ := strconv.ParseUint(c.Param("taskId"), 10, 32)

	task, err := h.aiSvc.GetTask(uint(taskID), userID)
	if err == service.ErrAITaskNotFound {
		response.Fail(c, 404, errcode.ErrAITaskNotFound, err.Error())
		return
	}
	if err == service.ErrPermissionDenied {
		response.Fail(c, 403, errcode.ErrUnauthorized, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "获取AI任务明细失败")
		return
	}

	response.Success(c, task)
}

func (h *AIHandler) ListTasks(c *gin.Context) {
	userID := middleware.GetUserID(c)
	ledgerID, _ := strconv.ParseUint(c.Param("ledgerId"), 10, 32)

	tasks, err := h.aiSvc.ListTasks(uint(ledgerID), userID)
	if err == service.ErrLedgerNotFound {
		response.Fail(c, 404, errcode.ErrLedgerNotFound, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "获取AI任务列表失败")
		return
	}

	response.Success(c, tasks)
}

func (h *AIHandler) ConfirmTask(c *gin.Context) {
	userID := middleware.GetUserID(c)
	taskID, _ := strconv.ParseUint(c.Param("taskId"), 10, 32)

	var req service.ConfirmTaskReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, errcode.ErrInvalidParam, err.Error())
		return
	}

	err := h.aiSvc.ConfirmTask(uint(taskID), userID, &req)
	if err == service.ErrAITaskNotFound {
		response.Fail(c, 404, errcode.ErrAITaskNotFound, err.Error())
		return
	}
	if err == service.ErrAITaskNotReady {
		response.Fail(c, 400, errcode.ErrInvalidParam, err.Error())
		return
	}
	if err == service.ErrPermissionDenied {
		response.Fail(c, 403, errcode.ErrUnauthorized, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "确认任务失败")
		return
	}

	response.Success(c, nil)
}
