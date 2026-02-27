package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yujianfx/gifty-server/internal/middleware"
	"github.com/yujianfx/gifty-server/internal/pkg/errcode"
	"github.com/yujianfx/gifty-server/internal/pkg/response"
	"github.com/yujianfx/gifty-server/internal/service"
)

type StatsHandler struct {
	statsSvc *service.StatsService
}

func NewStatsHandler(statsSvc *service.StatsService) *StatsHandler {
	return &StatsHandler{statsSvc: statsSvc}
}

func (h *StatsHandler) GetLedgerStats(c *gin.Context) {
	userID := middleware.GetUserID(c)
	ledgerID, _ := strconv.ParseUint(c.Param("ledgerId"), 10, 32)

	stats, err := h.statsSvc.GetLedgerStats(uint(ledgerID), userID)
	if err == service.ErrLedgerNotFound {
		response.Fail(c, 404, errcode.ErrLedgerNotFound, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "获取统计数据失败")
		return
	}

	response.Success(c, stats)
}
