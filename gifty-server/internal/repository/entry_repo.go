package repository

import (
	"github.com/yujianfx/gifty-server/internal/model"
	"gorm.io/gorm"
)

type EntryRepo struct {
	db *gorm.DB
}

func NewEntryRepo(db *gorm.DB) *EntryRepo {
	return &EntryRepo{db: db}
}

func (r *EntryRepo) Create(entry *model.Entry) error {
	return r.db.Create(entry).Error
}

func (r *EntryRepo) BatchCreate(entries []model.Entry) error {
	return r.db.CreateInBatches(entries, 100).Error
}

func (r *EntryRepo) GetByID(id uint) (*model.Entry, error) {
	var entry model.Entry
	err := r.db.First(&entry, id).Error
	return &entry, err
}

func (r *EntryRepo) List(ledgerID uint, page, pageSize int, keyword, category string, isReturned *bool) ([]model.Entry, int64, error) {
	query := r.db.Where("ledger_id = ?", ledgerID)

	if keyword != "" {
		query = query.Where("guest_name LIKE ?", "%"+keyword+"%")
	}
	if category != "" {
		query = query.Where("category = ?", category)
	}
	if isReturned != nil {
		query = query.Where("is_returned = ?", *isReturned)
	}

	var total int64
	query.Model(&model.Entry{}).Count(&total)

	var entries []model.Entry
	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&entries).Error
	return entries, total, err
}

func (r *EntryRepo) Update(entry *model.Entry) error {
	return r.db.Save(entry).Error
}

func (r *EntryRepo) BatchUpdate(entries []model.Entry) error {
	tx := r.db.Begin()
	for _, entry := range entries {
		if err := tx.Save(&entry).Error; err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit().Error
}

func (r *EntryRepo) Delete(id uint) error {
	return r.db.Delete(&model.Entry{}, id).Error
}

// Stats queries
func (r *EntryRepo) CountByLedger(ledgerID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.Entry{}).Where("ledger_id = ?", ledgerID).Count(&count).Error
	return count, err
}

func (r *EntryRepo) SumAmountByLedger(ledgerID uint) (float64, error) {
	var sum float64
	err := r.db.Model(&model.Entry{}).Where("ledger_id = ?", ledgerID).
		Select("COALESCE(SUM(amount), 0)").Scan(&sum).Error
	return sum, err
}

func (r *EntryRepo) MaxEntry(ledgerID uint) (*model.Entry, error) {
	var entry model.Entry
	err := r.db.Where("ledger_id = ?", ledgerID).Order("amount DESC").First(&entry).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &entry, err
}

type CategoryStat struct {
	Category string  `json:"category"`
	Count    int64   `json:"count"`
	Amount   float64 `json:"amount"`
}

func (r *EntryRepo) CategoryDistribution(ledgerID uint) ([]CategoryStat, error) {
	var stats []CategoryStat
	err := r.db.Model(&model.Entry{}).
		Where("ledger_id = ?", ledgerID).
		Select("category, COUNT(*) as count, SUM(amount) as amount").
		Group("category").
		Find(&stats).Error
	return stats, err
}

type ReturnStat struct {
	Returned int64 `json:"returned"`
	Pending  int64 `json:"pending"`
}

func (r *EntryRepo) ReturnStats(ledgerID uint) (*ReturnStat, error) {
	var returned, pending int64
	r.db.Model(&model.Entry{}).Where("ledger_id = ? AND is_returned = ?", ledgerID, true).Count(&returned)
	r.db.Model(&model.Entry{}).Where("ledger_id = ? AND is_returned = ?", ledgerID, false).Count(&pending)
	return &ReturnStat{Returned: returned, Pending: pending}, nil
}

func (r *EntryRepo) AllByLedger(ledgerID uint) ([]model.Entry, error) {
	var entries []model.Entry
	err := r.db.Where("ledger_id = ?", ledgerID).Order("created_at ASC").Find(&entries).Error
	return entries, err
}

// CommonAmounts returns the top N most frequently used amounts in a ledger
func (r *EntryRepo) CommonAmounts(ledgerID uint, limit int) ([]float64, error) {
	type result struct {
		Amount float64
		Cnt    int64
	}
	var rows []result
	err := r.db.Model(&model.Entry{}).
		Where("ledger_id = ?", ledgerID).
		Select("amount, COUNT(*) as cnt").
		Group("amount").
		Order("cnt DESC").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	amounts := make([]float64, 0, len(rows))
	for _, row := range rows {
		amounts = append(amounts, row.Amount)
	}
	return amounts, nil
}
