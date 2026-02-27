package service

import (
	"encoding/json"
	"log"
	"strings"

	"github.com/yujianfx/gifty-server/internal/model"
	"github.com/yujianfx/gifty-server/internal/pkg/llm"
	"github.com/yujianfx/gifty-server/internal/repository"
)

type GiftService struct {
	giftRepo   *repository.GiftItemRepo
	ledgerRepo *repository.LedgerRepo
	aiTaskRepo *repository.AITaskRepo
	llmClient  *llm.LLMClient
}

func NewGiftService(giftRepo *repository.GiftItemRepo, ledgerRepo *repository.LedgerRepo, aiTaskRepo *repository.AITaskRepo, llmClient *llm.LLMClient) *GiftService {
	return &GiftService{
		giftRepo:   giftRepo,
		ledgerRepo: ledgerRepo,
		aiTaskRepo: aiTaskRepo,
		llmClient:  llmClient,
	}
}

func (s *GiftService) ListGifts(ledgerID, userID uint) ([]model.GiftItem, error) {
	_, err := s.ledgerRepo.GetByID(ledgerID, userID)
	if err != nil {
		return nil, ErrLedgerNotFound
	}
	return s.giftRepo.ListByLedger(ledgerID)
}

func (s *GiftService) DeleteGift(giftID, userID uint) error {
	item, err := s.giftRepo.GetByID(giftID)
	if err != nil {
		return ErrAITaskNotFound
	}
	// verify ownership via ledger
	_, err = s.ledgerRepo.GetByID(item.LedgerID, userID)
	if err != nil {
		return ErrPermissionDenied
	}
	return s.giftRepo.Delete(giftID)
}

// CreateGiftAITask creates a pending AI task of type 'gift' and spawns a goroutine to process it
func (s *GiftService) CreateGiftAITask(ledgerID, userID uint, imageURL string) (*model.AITask, error) {
	_, err := s.ledgerRepo.GetByID(ledgerID, userID)
	if err != nil {
		return nil, ErrLedgerNotFound
	}

	task := &model.AITask{
		LedgerID: ledgerID,
		TaskType: "gift",
		Status:   model.AITaskStatusPending,
		ImageURL: imageURL,
	}

	if err := s.aiTaskRepo.Create(task); err != nil {
		return nil, err
	}

	if s.llmClient != nil {
		go s.processGiftTask(task)
	}

	return task, nil
}

func (s *GiftService) processGiftTask(task *model.AITask) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[Gift Worker] panic for task %d: %v", task.ID, r)
			_ = s.aiTaskRepo.UpdateStatus(task.ID, model.AITaskStatusFailed, "", "", "internal panic")
		}
	}()

	_ = s.aiTaskRepo.UpdateStatus(task.ID, model.AITaskStatusProcessing, "", "", "")

	imageBase64 := task.ImageURL
	if idx := strings.Index(imageBase64, ","); idx != -1 {
		imageBase64 = imageBase64[idx+1:]
	}

	parsed, raw, err := s.llmClient.RecognizeGifts(imageBase64)
	if err != nil {
		log.Printf("[Gift Worker] LLM error for task %d: %v | raw: %s", task.ID, err, raw)
		_ = s.aiTaskRepo.UpdateStatus(task.ID, model.AITaskStatusFailed, raw, "", err.Error())
		return
	}

	log.Printf("[Gift Worker] task %d completed, found %d gift items", task.ID, len(parsed.Items))
	var parsedStr string
	b, _ := json.Marshal(parsed)
	parsedStr = string(b)
	_ = s.aiTaskRepo.UpdateStatus(task.ID, model.AITaskStatusCompleted, raw, parsedStr, "")
}

type ConfirmGiftTaskReq struct {
	Items []ConfirmGiftItem `json:"items" binding:"required,dive"`
}

type ConfirmGiftItem struct {
	GiftName         string  `json:"gift_name" binding:"required"`
	GiverName        string  `json:"giver_name"`
	Quantity         int     `json:"quantity"`
	ValueMin         float64 `json:"value_min"`
	ValueMax         float64 `json:"value_max"`
	ReturnSuggestion string  `json:"return_suggestion"`
	Confidence       float64 `json:"confidence"`
}

func (s *GiftService) GetGiftTask(taskID, userID uint) (*model.AITask, error) {
	task, err := s.aiTaskRepo.GetByID(taskID)
	if err != nil {
		return nil, ErrAITaskNotFound
	}
	_, err = s.ledgerRepo.GetByID(task.LedgerID, userID)
	if err != nil {
		return nil, ErrPermissionDenied
	}
	return task, nil
}

func (s *GiftService) ConfirmGiftTask(taskID, userID uint, req *ConfirmGiftTaskReq) error {
	task, err := s.aiTaskRepo.GetByID(taskID)
	if err != nil {
		return ErrAITaskNotFound
	}
	if task.Status != model.AITaskStatusCompleted {
		return ErrAITaskNotReady
	}
	_, err = s.ledgerRepo.GetByID(task.LedgerID, userID)
	if err != nil {
		return ErrPermissionDenied
	}

	var items []model.GiftItem
	for _, it := range req.Items {
		qty := it.Quantity
		if qty <= 0 {
			qty = 1
		}
		items = append(items, model.GiftItem{
			LedgerID:         task.LedgerID,
			AITaskID:         &task.ID,
			GiverName:        it.GiverName,
			GiftName:         it.GiftName,
			Quantity:         qty,
			ValueMin:         it.ValueMin,
			ValueMax:         it.ValueMax,
			ReturnSuggestion: it.ReturnSuggestion,
			Confidence:       it.Confidence,
		})
	}

	return s.giftRepo.BatchCreate(items)
}
