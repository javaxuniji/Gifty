package repository

import (
	"github.com/yujianfx/gifty-server/internal/model"
	"gorm.io/gorm"
)

type AITaskRepo struct {
	db *gorm.DB
}

func NewAITaskRepo(db *gorm.DB) *AITaskRepo {
	return &AITaskRepo{db: db}
}

func (r *AITaskRepo) Create(task *model.AITask) error {
	return r.db.Create(task).Error
}

func (r *AITaskRepo) GetByID(id uint) (*model.AITask, error) {
	var task model.AITask
	err := r.db.First(&task, id).Error
	return &task, err
}

func (r *AITaskRepo) ListByLedger(ledgerID uint) ([]model.AITask, error) {
	var tasks []model.AITask
	err := r.db.Where("ledger_id = ?", ledgerID).Order("created_at DESC").Find(&tasks).Error
	return tasks, err
}

func (r *AITaskRepo) UpdateStatus(id uint, status, rawResult, parsedResult, errMsg string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if rawResult != "" {
		updates["raw_result"] = rawResult
	}
	if parsedResult != "" {
		updates["parsed_result"] = parsedResult
	}
	if errMsg != "" {
		updates["error_message"] = errMsg
	}
	return r.db.Model(&model.AITask{}).Where("id = ?", id).Updates(updates).Error
}

func (r *AITaskRepo) GetPendingTasks() ([]model.AITask, error) {
	var tasks []model.AITask
	err := r.db.Where("status = ?", model.AITaskStatusPending).Order("created_at ASC").Limit(10).Find(&tasks).Error
	return tasks, err
}
