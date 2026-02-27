package service

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/yujianfx/gifty-server/internal/model"
	"github.com/yujianfx/gifty-server/internal/pkg/llm"
	"github.com/yujianfx/gifty-server/internal/repository"
)

type AIService struct {
	aiTaskRepo *repository.AITaskRepo
	entryRepo  *repository.EntryRepo
	ledgerRepo *repository.LedgerRepo
	llmClient  *llm.LLMClient
}

func NewAIService(aiTaskRepo *repository.AITaskRepo, entryRepo *repository.EntryRepo, ledgerRepo *repository.LedgerRepo, llmClient *llm.LLMClient) *AIService {
	return &AIService{
		aiTaskRepo: aiTaskRepo,
		entryRepo:  entryRepo,
		ledgerRepo: ledgerRepo,
		llmClient:  llmClient,
	}
}

func (s *AIService) CreateTask(ledgerID, userID uint, imageURL string) (*model.AITask, error) {
	// Verify ledger
	_, err := s.ledgerRepo.GetByID(ledgerID, userID)
	if err != nil {
		return nil, ErrLedgerNotFound
	}

	task := &model.AITask{
		LedgerID: ledgerID,
		Status:   model.AITaskStatusPending,
		ImageURL: imageURL,
	}

	if err := s.aiTaskRepo.Create(task); err != nil {
		return nil, err
	}

	// Spawn async goroutine to perform LLM inference
	if s.llmClient != nil {
		go s.processTask(task)
	}

	return task, nil
}

// processTask runs in a goroutine: extracts base64 from imageURL and calls LLM
func (s *AIService) processTask(task *model.AITask) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[AI Worker] panic for task %d: %v", task.ID, r)
			_ = s.aiTaskRepo.UpdateStatus(task.ID, model.AITaskStatusFailed, "", "", "internal panic")
		}
	}()

	_ = s.aiTaskRepo.UpdateStatus(task.ID, model.AITaskStatusProcessing, "", "", "")

	// Extract base64 from data URI (data:image/jpeg;base64,XXXX)
	imageBase64 := task.ImageURL
	if idx := strings.Index(imageBase64, ","); idx != -1 {
		imageBase64 = imageBase64[idx+1:]
	}

	parsed, raw, err := s.llmClient.RecognizeReceipt(imageBase64)
	if err != nil {
		log.Printf("[AI Worker] LLM error for task %d: %v | raw: %s", task.ID, err, raw)
		_ = s.aiTaskRepo.UpdateStatus(task.ID, model.AITaskStatusFailed, raw, "", err.Error())
		return
	}

	log.Printf("[AI Worker] task %d completed, found %d items", task.ID, len(parsed.Items))
	_ = s.UpdateTaskResult(task.ID, model.AITaskStatusCompleted, raw, parsed, "")
}

func (s *AIService) GetTask(taskID, userID uint) (*model.AITask, error) {
	task, err := s.aiTaskRepo.GetByID(taskID)
	if err != nil {
		return nil, ErrAITaskNotFound
	}

	// Verify ownership through ledger
	_, err = s.ledgerRepo.GetByID(task.LedgerID, userID)
	if err != nil {
		return nil, ErrPermissionDenied
	}
	return task, nil
}

func (s *AIService) ListTasks(ledgerID, userID uint) ([]model.AITask, error) {
	// Verify ledger
	_, err := s.ledgerRepo.GetByID(ledgerID, userID)
	if err != nil {
		return nil, ErrLedgerNotFound
	}
	return s.aiTaskRepo.ListByLedger(ledgerID)
}

type ConfirmTaskReq struct {
	Items []ConfirmItem `json:"items" binding:"required,dive"`
}

type ConfirmItem struct {
	GuestName  string  `json:"guest_name" binding:"required"`
	Amount     float64 `json:"amount" binding:"required,gt=0"`
	Category   string  `json:"category"`
	Confidence float64 `json:"confidence"`
}

func (s *AIService) ConfirmTask(taskID, userID uint, req *ConfirmTaskReq) error {
	task, err := s.aiTaskRepo.GetByID(taskID)
	if err != nil {
		return ErrAITaskNotFound
	}

	if task.Status != model.AITaskStatusCompleted {
		return ErrAITaskNotReady
	}

	// Verify ledger ownership
	_, err = s.ledgerRepo.GetByID(task.LedgerID, userID)
	if err != nil {
		return ErrPermissionDenied
	}

	// Generate entries
	var entries []model.Entry
	for _, item := range req.Items {
		confidence := item.Confidence
		entries = append(entries, model.Entry{
			LedgerID:        task.LedgerID,
			AITaskID:        &task.ID,
			GuestName:       item.GuestName,
			Amount:          item.Amount,
			Category:        item.Category,
			SourceImgURL:    fmt.Sprintf("ai_task:%d", task.ID),
			ConfidenceScore: &confidence,
			Remark:          "AI识别",
		})
	}

	if err := s.entryRepo.BatchCreate(entries); err != nil {
		return err
	}

	// Mark task status as confirmed (optional step, maybe a new status type could be added)
	// Or we can just leave it as completed
	return nil
}

// UpdateTaskResult is used by the async worker
func (s *AIService) UpdateTaskResult(taskID uint, status, rawResult string, parsedResult *model.AIRecognitionResult, errMsg string) error {
	var parsedStr string
	if parsedResult != nil {
		b, _ := json.Marshal(parsedResult)
		parsedStr = string(b)
	}

	return s.aiTaskRepo.UpdateStatus(taskID, status, rawResult, parsedStr, errMsg)
}
