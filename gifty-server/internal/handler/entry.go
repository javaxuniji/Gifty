package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yujianfx/gifty-server/internal/middleware"
	"github.com/yujianfx/gifty-server/internal/pkg/errcode"
	"github.com/yujianfx/gifty-server/internal/pkg/response"
	"github.com/yujianfx/gifty-server/internal/service"
)

type EntryHandler struct {
	entrySvc *service.EntryService
}

func NewEntryHandler(entrySvc *service.EntryService) *EntryHandler {
	return &EntryHandler{entrySvc: entrySvc}
}

func (h *EntryHandler) Create(c *gin.Context) {
	userID := middleware.GetUserID(c)
	ledgerID, _ := strconv.ParseUint(c.Param("ledgerId"), 10, 32)

	var req service.CreateEntryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, errcode.ErrInvalidParam, err.Error())
		return
	}

	entry, err := h.entrySvc.CreateEntry(uint(ledgerID), userID, &req)
	if err == service.ErrLedgerNotFound {
		response.Fail(c, 404, errcode.ErrLedgerNotFound, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "创建条目失败")
		return
	}

	response.Success(c, entry)
}

func (h *EntryHandler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)
	ledgerID, _ := strconv.ParseUint(c.Param("ledgerId"), 10, 32)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	keyword := c.Query("keyword")
	category := c.Query("category")

	var isReturned *bool
	if val, ok := c.GetQuery("is_returned"); ok {
		b, _ := strconv.ParseBool(val)
		isReturned = &b
	}

	entries, total, err := h.entrySvc.ListEntries(uint(ledgerID), userID, page, pageSize, keyword, category, isReturned)
	if err == service.ErrLedgerNotFound {
		response.Fail(c, 404, errcode.ErrLedgerNotFound, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "获取条目列表失败")
		return
	}

	response.SuccessWithPage(c, entries, total, page, pageSize)
}

func (h *EntryHandler) Update(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req service.UpdateEntryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, errcode.ErrInvalidParam, err.Error())
		return
	}

	entry, err := h.entrySvc.UpdateEntry(uint(id), userID, &req)
	if err == service.ErrEntryNotFound {
		response.Fail(c, 404, errcode.ErrEntryNotFound, err.Error())
		return
	}
	if err == service.ErrPermissionDenied {
		response.Fail(c, 403, errcode.ErrUnauthorized, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "更新条目失败")
		return
	}

	response.Success(c, entry)
}

func (h *EntryHandler) Delete(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	err := h.entrySvc.DeleteEntry(uint(id), userID)
	if err == service.ErrEntryNotFound {
		response.Fail(c, 404, errcode.ErrEntryNotFound, err.Error())
		return
	}
	if err == service.ErrPermissionDenied {
		response.Fail(c, 403, errcode.ErrUnauthorized, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "删除条目失败")
		return
	}

	response.Success(c, nil)
}
