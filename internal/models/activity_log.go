package models

import "time"

// ActivityLog mewakili tabel activity_logs.
type ActivityLog struct {
	ID          uint64    `gorm:"primaryKey" json:"id"`
	LogName     string    `json:"log_name"`
	Description string    `json:"description"`
	SubjectType string    `json:"subject_type"`
	SubjectID   *uint64   `json:"subject_id"`
	CauserID    *uint64   `json:"causer_id"`
	Event       string    `json:"event"`
	Properties  string    `json:"properties"`
	CreatedAt   time.Time `json:"created_at"`
}

func (ActivityLog) TableName() string { return "activity_logs" }
