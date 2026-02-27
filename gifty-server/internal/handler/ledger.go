package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yujianfx/gifty-server/internal/middleware"
	"github.com/yujianfx/gifty-server/internal/pkg/errcode"
	"github.com/yujianfx/gifty-server/internal/pkg/response"
	"github.com/yujianfx/gifty-server/internal/service"
)

type LedgerHandler struct {
	ledgerSvc *service.LedgerService
}

func NewLedgerHandler(ledgerSvc *service.LedgerService) *LedgerHandler {
	return &LedgerHandler{ledgerSvc: ledgerSvc}
}

func (h *LedgerHandler) Create(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req service.CreateLedgerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, errcode.ErrInvalidParam, err.Error())
		return
	}

	ledger, err := h.ledgerSvc.CreateLedger(userID, &req)
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "创建账本失败")
		return
	}

	response.Success(c, ledger)
}

func (h *LedgerHandler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)

	ledgers, err := h.ledgerSvc.ListLedgers(userID)
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "获取账本列表失败")
		return
	}

	response.Success(c, ledgers)
}

func (h *LedgerHandler) Get(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id, _ := strconv.ParseUint(c.Param("ledgerId"), 10, 32)

	ledger, err := h.ledgerSvc.GetLedger(uint(id), userID)
	if err == service.ErrLedgerNotFound {
		response.Fail(c, 404, errcode.ErrLedgerNotFound, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "获取账本明细失败")
		return
	}

	response.Success(c, ledger)
}

func (h *LedgerHandler) Update(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id, _ := strconv.ParseUint(c.Param("ledgerId"), 10, 32)

	var req service.UpdateLedgerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, errcode.ErrInvalidParam, err.Error())
		return
	}

	ledger, err := h.ledgerSvc.UpdateLedger(uint(id), userID, &req)
	if err == service.ErrLedgerNotFound {
		response.Fail(c, 404, errcode.ErrLedgerNotFound, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "更新账本失败")
		return
	}

	response.Success(c, ledger)
}

func (h *LedgerHandler) Delete(c *gin.Context) {
	userID := middleware.GetUserID(c)
	id, _ := strconv.ParseUint(c.Param("ledgerId"), 10, 32)

	err := h.ledgerSvc.DeleteLedger(uint(id), userID)
	if err == service.ErrLedgerNotFound {
		response.Fail(c, 404, errcode.ErrLedgerNotFound, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "删除账本失败")
		return
	}

	response.Success(c, nil)
}
