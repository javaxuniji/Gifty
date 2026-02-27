package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"type:varchar(64);uniqueIndex;not null" json:"username"`
	PasswordHash string    `gorm:"type:varchar(255);not null" json:"-"`
	Nickname     string    `gorm:"type:varchar(64)" json:"nickname"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Ledger struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	UserID      uint           `gorm:"index;not null" json:"user_id"`
	Title       string         `gorm:"type:varchar(128);not null" json:"title"`
	EventType   string         `gorm:"type:varchar(32)" json:"event_type"`
	EventDate   *time.Time     `gorm:"type:date" json:"event_date"`
	Description string         `gorm:"type:text" json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type Entry struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	LedgerID        uint           `gorm:"index;not null" json:"ledger_id"`
	AITaskID        *uint          `gorm:"index" json:"ai_task_id,omitempty"`
	GuestName       string         `gorm:"type:varchar(64);index;not null" json:"guest_name"`
	Amount          float64        `gorm:"type:decimal(12,2);not null" json:"amount"`
	Category        string         `gorm:"type:varchar(32)" json:"category"`
	IsReturned      bool           `gorm:"default:false" json:"is_returned"`
	SourceImgURL    string         `gorm:"type:varchar(512)" json:"source_img_url,omitempty"`
	ConfidenceScore *float64       `gorm:"type:decimal(4,3)" json:"confidence_score,omitempty"`
	Remark          string         `gorm:"type:text" json:"remark,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

const (
	AITaskStatusPending    = "pending"
	AITaskStatusProcessing = "processing"
	AITaskStatusCompleted  = "completed"
	AITaskStatusFailed     = "failed"
)

type AITask struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	LedgerID     uint      `gorm:"index;not null" json:"ledger_id"`
	TaskType     string    `gorm:"type:varchar(20);default:'receipt'" json:"task_type"`
	Status       string    `gorm:"type:varchar(20);index;default:'pending'" json:"status"`
	ImageURL     string    `gorm:"type:mediumtext;not null" json:"image_url"`
	RawResult    string    `gorm:"type:longtext" json:"raw_result,omitempty"`
	ParsedResult string    `gorm:"type:longtext" json:"parsed_result,omitempty"`
	ErrorMessage string    `gorm:"type:text" json:"error_message,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// AIRecognitionItem is used for JSON parsing of AI results
type AIRecognitionItem struct {
	Name       string  `json:"name"`
	Amount     float64 `json:"amount"`
	Confidence float64 `json:"confidence"`
}

type AIRecognitionResult struct {
	Items []AIRecognitionItem `json:"items"`
}

// GiftItem represents a single gift record recognized by AI or added manually
type GiftItem struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	LedgerID         uint      `gorm:"index;not null" json:"ledger_id"`
	AITaskID         *uint     `gorm:"index" json:"ai_task_id,omitempty"`
	GiverName        string    `gorm:"type:varchar(64)" json:"giver_name"`
	GiftName         string    `gorm:"type:varchar(128);not null" json:"gift_name"`
	Quantity         int       `gorm:"default:1" json:"quantity"`
	ValueMin         float64   `gorm:"type:decimal(10,2)" json:"value_min"`
	ValueMax         float64   `gorm:"type:decimal(10,2)" json:"value_max"`
	ReturnSuggestion string    `gorm:"type:text" json:"return_suggestion"`
	Confidence       float64   `gorm:"type:decimal(4,3)" json:"confidence"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// GiftRecognitionItem is used for parsing AI gift results
type GiftRecognitionItem struct {
	GiftName         string  `json:"gift_name"`
	Quantity         int     `json:"quantity"`
	ValueMin         float64 `json:"value_min"`
	ValueMax         float64 `json:"value_max"`
	ReturnSuggestion string  `json:"return_suggestion"`
	Confidence       float64 `json:"confidence"`
}

type GiftRecognitionResult struct {
	Items []GiftRecognitionItem `json:"items"`
}
