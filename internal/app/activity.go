package app

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// LogActivity mencatat aktivitas ke tabel activity_logs.
func LogActivity(db *gorm.DB, causerID uint64, subjectType string, subjectID uint64, event, description string, props any) {
	var propsJSON *string
	if props != nil {
		if b, err := json.Marshal(props); err == nil {
			s := string(b)
			propsJSON = &s
		}
	}

	rec := map[string]any{
		"log_name":     subjectType,
		"description":  description,
		"subject_type": subjectType,
		"subject_id":   subjectID,
		"event":        event,
		"properties":   propsJSON,
		"created_at":   time.Now(),
	}
	if causerID != 0 {
		rec["causer_id"] = causerID
	}
	_ = db.Table("activity_logs").Create(rec).Error
}
