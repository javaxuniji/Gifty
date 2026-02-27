package handler

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yujianfx/gifty-server/internal/middleware"
	"github.com/yujianfx/gifty-server/internal/pkg/errcode"
	"github.com/yujianfx/gifty-server/internal/pkg/excel"
	"github.com/yujianfx/gifty-server/internal/pkg/response"
	"github.com/yujianfx/gifty-server/internal/repository"
	"github.com/yujianfx/gifty-server/internal/service"
)

type ExportHandler struct {
	entryRepo  *repository.EntryRepo
	ledgerRepo *repository.LedgerRepo
}

func NewExportHandler(entryRepo *repository.EntryRepo, ledgerRepo *repository.LedgerRepo) *ExportHandler {
	return &ExportHandler{
		entryRepo:  entryRepo,
		ledgerRepo: ledgerRepo,
	}
}

func (h *ExportHandler) ExportExcel(c *gin.Context) {
	userID := middleware.GetUserID(c)
	ledgerID, _ := strconv.ParseUint(c.Param("ledgerId"), 10, 32)

	// Verify ledger ownership
	ledger, err := h.ledgerRepo.GetByID(uint(ledgerID), userID)
	if err != nil {
		response.Fail(c, 404, errcode.ErrLedgerNotFound, service.ErrLedgerNotFound.Error())
		return
	}

	entries, err := h.entryRepo.AllByLedger(uint(ledgerID))
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "获取条目失败")
		return
	}

	f, err := excel.GenerateLedgerExcel(ledger, entries)
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "生成Excel失败")
		return
	}
	defer f.Close()

	filename := fmt.Sprintf("%s-礼金明细.xlsx", ledger.Title)
	encodedFilename := url.QueryEscape(filename)

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"; filename*=UTF-8''%s", filename, encodedFilename))
	c.Header("Content-Transfer-Encoding", "binary")

	_ = f.Write(c.Writer)
}
