package excel

import (
	"fmt"

	"github.com/xuri/excelize/v2"
	"github.com/yujianfx/gifty-server/internal/model"
)

func GenerateLedgerExcel(ledger *model.Ledger, entries []model.Entry) (*excelize.File, error) {
	f := excelize.NewFile()

	sheet := "Sheet1"
	f.SetSheetName(f.GetSheetName(1), sheet)

	// Write Headers
	headers := []string{"序号", "姓名", "金额(元)", "分类", "是否还礼", "备注", "记录时间"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, header)
	}

	// Write Data
	for i, entry := range entries {
		rowIdx := i + 2
		returned := "否"
		if entry.IsReturned {
			returned = "是"
		}

		f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), i+1)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", rowIdx), entry.GuestName)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", rowIdx), entry.Amount)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", rowIdx), entry.Category)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", rowIdx), returned)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", rowIdx), entry.Remark)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", rowIdx), entry.CreatedAt.Format("2006-01-02 15:04:05"))
	}

	// Style header
	style, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#E0EBF5"}, Pattern: 1},
	})
	if err == nil {
		f.SetRowStyle(sheet, 1, 1, style)
	}

	// set column width
	f.SetColWidth(sheet, "B", "B", 15)
	f.SetColWidth(sheet, "C", "C", 12)
	f.SetColWidth(sheet, "D", "D", 12)
	f.SetColWidth(sheet, "F", "F", 20)
	f.SetColWidth(sheet, "G", "G", 20)

	return f, nil
}
