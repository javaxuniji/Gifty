package service

import (
	"time"

	"github.com/yujianfx/gifty-server/internal/model"
	"github.com/yujianfx/gifty-server/internal/repository"
)

type LedgerService struct {
	repo *repository.LedgerRepo
}

func NewLedgerService(repo *repository.LedgerRepo) *LedgerService {
	return &LedgerService{repo: repo}
}

type CreateLedgerReq struct {
	Title       string     `json:"title" binding:"required"`
	EventType   string     `json:"event_type"`
	EventDate   *time.Time `json:"event_date"`
	Description string     `json:"description"`
}

type UpdateLedgerReq struct {
	Title       string     `json:"title" binding:"required"`
	EventType   string     `json:"event_type"`
	EventDate   *time.Time `json:"event_date"`
	Description string     `json:"description"`
}

func (s *LedgerService) CreateLedger(userID uint, req *CreateLedgerReq) (*model.Ledger, error) {
	ledger := &model.Ledger{
		UserID:      userID,
		Title:       req.Title,
		EventType:   req.EventType,
		EventDate:   req.EventDate,
		Description: req.Description,
	}
	if err := s.repo.Create(ledger); err != nil {
		return nil, err
	}
	return ledger, nil
}

func (s *LedgerService) GetLedger(id, userID uint) (*model.Ledger, error) {
	ledger, err := s.repo.GetByID(id, userID)
	if err != nil {
		return nil, ErrLedgerNotFound
	}
	return ledger, nil
}

func (s *LedgerService) ListLedgers(userID uint) ([]model.Ledger, error) {
	return s.repo.List(userID)
}

func (s *LedgerService) UpdateLedger(id, userID uint, req *UpdateLedgerReq) (*model.Ledger, error) {
	ledger, err := s.repo.GetByID(id, userID)
	if err != nil {
		return nil, ErrLedgerNotFound
	}

	ledger.Title = req.Title
	ledger.EventType = req.EventType
	ledger.EventDate = req.EventDate
	ledger.Description = req.Description

	if err := s.repo.Update(ledger); err != nil {
		return nil, err
	}
	return ledger, nil
}

func (s *LedgerService) DeleteLedger(id, userID uint) error {
	// First check if it exists
	_, err := s.repo.GetByID(id, userID)
	if err != nil {
		return ErrLedgerNotFound
	}
	return s.repo.Delete(id, userID)
}
