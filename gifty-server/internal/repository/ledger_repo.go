package repository

import (
	"github.com/yujianfx/gifty-server/internal/model"
	"gorm.io/gorm"
)

type LedgerRepo struct {
	db *gorm.DB
}

func NewLedgerRepo(db *gorm.DB) *LedgerRepo {
	return &LedgerRepo{db: db}
}

func (r *LedgerRepo) Create(ledger *model.Ledger) error {
	return r.db.Create(ledger).Error
}

func (r *LedgerRepo) GetByID(id, userID uint) (*model.Ledger, error) {
	var ledger model.Ledger
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&ledger).Error
	return &ledger, err
}

func (r *LedgerRepo) List(userID uint) ([]model.Ledger, error) {
	var ledgers []model.Ledger
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&ledgers).Error
	return ledgers, err
}

func (r *LedgerRepo) Update(ledger *model.Ledger) error {
	return r.db.Save(ledger).Error
}

func (r *LedgerRepo) Delete(id, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Ledger{}).Error
}
