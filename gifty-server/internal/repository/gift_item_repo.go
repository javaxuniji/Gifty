package repository

import (
	"github.com/yujianfx/gifty-server/internal/model"
	"gorm.io/gorm"
)

type GiftItemRepo struct {
	db *gorm.DB
}

func NewGiftItemRepo(db *gorm.DB) *GiftItemRepo {
	return &GiftItemRepo{db: db}
}

func (r *GiftItemRepo) Create(item *model.GiftItem) error {
	return r.db.Create(item).Error
}

func (r *GiftItemRepo) BatchCreate(items []model.GiftItem) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.Create(&items).Error
}

func (r *GiftItemRepo) GetByID(id uint) (*model.GiftItem, error) {
	var item model.GiftItem
	err := r.db.First(&item, id).Error
	return &item, err
}

func (r *GiftItemRepo) ListByLedger(ledgerID uint) ([]model.GiftItem, error) {
	var items []model.GiftItem
	err := r.db.Where("ledger_id = ?", ledgerID).Order("created_at DESC").Find(&items).Error
	return items, err
}

func (r *GiftItemRepo) Update(id uint, updates map[string]interface{}) error {
	return r.db.Model(&model.GiftItem{}).Where("id = ?", id).Updates(updates).Error
}

func (r *GiftItemRepo) Delete(id uint) error {
	return r.db.Delete(&model.GiftItem{}, id).Error
}
