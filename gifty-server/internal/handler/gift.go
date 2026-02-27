package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yujianfx/gifty-server/internal/middleware"
	"github.com/yujianfx/gifty-server/internal/pkg/errcode"
	"github.com/yujianfx/gifty-server/internal/pkg/response"
	"github.com/yujianfx/gifty-server/internal/repository"
	"github.com/yujianfx/gifty-server/internal/service"
)

type GiftHandler struct {
	giftSvc   *service.GiftService
	entryRepo *repository.EntryRepo
}

func NewGiftHandler(giftSvc *service.GiftService, entryRepo *repository.EntryRepo) *GiftHandler {
	return &GiftHandler{giftSvc: giftSvc, entryRepo: entryRepo}
}

// UploadGift starts an AI gift recognition task
func (h *GiftHandler) UploadGift(c *gin.Context) {
	userID := middleware.GetUserID(c)
	ledgerID, _ := strconv.ParseUint(c.Param("ledgerId"), 10, 32)

	var req struct {
		ImageURL string `json:"image_url" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, errcode.ErrInvalidParam, err.Error())
		return
	}

	task, err := h.giftSvc.CreateGiftAITask(uint(ledgerID), userID, req.ImageURL)
	if err == service.ErrLedgerNotFound {
		response.Fail(c, 404, errcode.ErrLedgerNotFound, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "创建礼品识别任务失败")
		return
	}
	response.Success(c, task)
}

// GetGiftTask returns a gift AI task by id
func (h *GiftHandler) GetGiftTask(c *gin.Context) {
	userID := middleware.GetUserID(c)
	taskID, _ := strconv.ParseUint(c.Param("taskId"), 10, 32)

	task, err := h.giftSvc.GetGiftTask(uint(taskID), userID)
	if err == service.ErrAITaskNotFound {
		response.Fail(c, 404, errcode.ErrAITaskNotFound, err.Error())
		return
	}
	if err == service.ErrPermissionDenied {
		response.Fail(c, 403, errcode.ErrUnauthorized, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "获取任务失败")
		return
	}
	response.Success(c, task)
}

// ConfirmGiftTask confirms AI result and saves gift items to DB
func (h *GiftHandler) ConfirmGiftTask(c *gin.Context) {
	userID := middleware.GetUserID(c)
	taskID, _ := strconv.ParseUint(c.Param("taskId"), 10, 32)

	var req service.ConfirmGiftTaskReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, errcode.ErrInvalidParam, err.Error())
		return
	}

	err := h.giftSvc.ConfirmGiftTask(uint(taskID), userID, &req)
	if err == service.ErrAITaskNotFound {
		response.Fail(c, 404, errcode.ErrAITaskNotFound, err.Error())
		return
	}
	if err == service.ErrAITaskNotReady {
		response.Fail(c, 400, errcode.ErrInvalidParam, "任务尚未完成")
		return
	}
	if err == service.ErrPermissionDenied {
		response.Fail(c, 403, errcode.ErrUnauthorized, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "确认礼品任务失败")
		return
	}
	response.Success(c, nil)
}

// ListGifts returns all gift items for a ledger
func (h *GiftHandler) ListGifts(c *gin.Context) {
	userID := middleware.GetUserID(c)
	ledgerID, _ := strconv.ParseUint(c.Param("ledgerId"), 10, 32)

	items, err := h.giftSvc.ListGifts(uint(ledgerID), userID)
	if err == service.ErrLedgerNotFound {
		response.Fail(c, 404, errcode.ErrLedgerNotFound, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "获取礼品列表失败")
		return
	}
	response.Success(c, items)
}

// DeleteGift deletes a single gift item
func (h *GiftHandler) DeleteGift(c *gin.Context) {
	userID := middleware.GetUserID(c)
	giftID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	err := h.giftSvc.DeleteGift(uint(giftID), userID)
	if err == service.ErrPermissionDenied {
		response.Fail(c, 403, errcode.ErrUnauthorized, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "删除礼品失败")
		return
	}
	response.Success(c, nil)
}

// CommonAmounts returns the top common gift-money amounts in a ledger
func (h *GiftHandler) CommonAmounts(c *gin.Context) {
	ledgerID, _ := strconv.ParseUint(c.Param("ledgerId"), 10, 32)
	amounts, err := h.entryRepo.CommonAmounts(uint(ledgerID), 5)
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "获取常用金额失败")
		return
	}
	response.Success(c, amounts)
}
