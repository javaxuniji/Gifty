package service

import (
	"github.com/yujianfx/gifty-server/internal/model"
	"github.com/yujianfx/gifty-server/internal/repository"
)

type StatsService struct {
	entryRepo  *repository.EntryRepo
	ledgerRepo *repository.LedgerRepo
}

func NewStatsService(entryRepo *repository.EntryRepo, ledgerRepo *repository.LedgerRepo) *StatsService {
	return &StatsService{
		entryRepo:  entryRepo,
		ledgerRepo: ledgerRepo,
	}
}

type LedgerStats struct {
	TotalGuests          int64                     `json:"total_guests"`
	TotalAmount          float64                   `json:"total_amount"`
	MaxEntry             *model.Entry              `json:"max_entry"`
	CategoryDistribution []repository.CategoryStat `json:"category_distribution"`
	ReturnStats          *repository.ReturnStat    `json:"return_stats"`
}

func (s *StatsService) GetLedgerStats(ledgerID, userID uint) (*LedgerStats, error) {
	// Verify ownership
	if _, err := s.ledgerRepo.GetByID(ledgerID, userID); err != nil {
		return nil, ErrLedgerNotFound
	}

	totalGuests, err := s.entryRepo.CountByLedger(ledgerID)
	if err != nil {
		return nil, err
	}

	totalAmount, err := s.entryRepo.SumAmountByLedger(ledgerID)
	if err != nil {
		return nil, err
	}

	maxEntry, err := s.entryRepo.MaxEntry(ledgerID)
	if err != nil {
		return nil, err
	}

	categoryDist, err := s.entryRepo.CategoryDistribution(ledgerID)
	if err != nil {
		return nil, err
	}

	returnStats, err := s.entryRepo.ReturnStats(ledgerID)
	if err != nil {
		return nil, err
	}

	return &LedgerStats{
		TotalGuests:          totalGuests,
		TotalAmount:          totalAmount,
		MaxEntry:             maxEntry,
		CategoryDistribution: categoryDist,
		ReturnStats:          returnStats,
	}, nil
}
