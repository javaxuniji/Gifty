package service

import (
	"github.com/yujianfx/gifty-server/internal/model"
	"github.com/yujianfx/gifty-server/internal/repository"
)

type EntryService struct {
	repo       *repository.EntryRepo
	ledgerRepo *repository.LedgerRepo
}

func NewEntryService(repo *repository.EntryRepo, ledgerRepo *repository.LedgerRepo) *EntryService {
	return &EntryService{
		repo:       repo,
		ledgerRepo: ledgerRepo,
	}
}

type CreateEntryReq struct {
	GuestName string  `json:"guest_name" binding:"required"`
	Amount    float64 `json:"amount" binding:"required,gt=0"`
	Category  string  `json:"category"`
	Remark    string  `json:"remark"`
}

type UpdateEntryReq struct {
	GuestName  string  `json:"guest_name" binding:"required"`
	Amount     float64 `json:"amount" binding:"required,gt=0"`
	Category   string  `json:"category"`
	IsReturned bool    `json:"is_returned"`
	Remark     string  `json:"remark"`
}

func (s *EntryService) CreateEntry(ledgerID, userID uint, req *CreateEntryReq) (*model.Entry, error) {
	// Verify ledger belongs to user
	_, err := s.ledgerRepo.GetByID(ledgerID, userID)
	if err != nil {
		return nil, ErrLedgerNotFound
	}

	entry := &model.Entry{
		LedgerID:  ledgerID,
		GuestName: req.GuestName,
		Amount:    req.Amount,
		Category:  req.Category,
		Remark:    req.Remark,
	}

	if err := s.repo.Create(entry); err != nil {
		return nil, err
	}
	return entry, nil
}

func (s *EntryService) ListEntries(ledgerID, userID uint, page, pageSize int, keyword, category string, isReturned *bool) ([]model.Entry, int64, error) {
	// Verify ledger belongs to user
	_, err := s.ledgerRepo.GetByID(ledgerID, userID)
	if err != nil {
		return nil, 0, ErrLedgerNotFound
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	} else if pageSize > 100 {
		pageSize = 100
	}

	return s.repo.List(ledgerID, page, pageSize, keyword, category, isReturned)
}

func (s *EntryService) GetEntry(id, userID uint) (*model.Entry, error) {
	entry, err := s.repo.GetByID(id)
	if err != nil {
		return nil, ErrEntryNotFound
	}

	// Verify ledger belongs to user
	_, err = s.ledgerRepo.GetByID(entry.LedgerID, userID)
	if err != nil {
		return nil, ErrPermissionDenied
	}

	return entry, nil
}

func (s *EntryService) UpdateEntry(id, userID uint, req *UpdateEntryReq) (*model.Entry, error) {
	entry, err := s.repo.GetByID(id)
	if err != nil {
		return nil, ErrEntryNotFound
	}

	// Verify ledger belongs to user
	_, err = s.ledgerRepo.GetByID(entry.LedgerID, userID)
	if err != nil {
		return nil, ErrPermissionDenied
	}

	entry.GuestName = req.GuestName
	entry.Amount = req.Amount
	entry.Category = req.Category
	entry.IsReturned = req.IsReturned
	entry.Remark = req.Remark

	if err := s.repo.Update(entry); err != nil {
		return nil, err
	}
	return entry, nil
}

func (s *EntryService) DeleteEntry(id, userID uint) error {
	entry, err := s.repo.GetByID(id)
	if err != nil {
		return ErrEntryNotFound
	}

	// Verify ledger belongs to user
	_, err = s.ledgerRepo.GetByID(entry.LedgerID, userID)
	if err != nil {
		return ErrPermissionDenied
	}

	return s.repo.Delete(id)
}
