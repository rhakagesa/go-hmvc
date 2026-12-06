package models

import "time"

// Role mewakili tabel roles.
type Role struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	Nama       string    `json:"nama"`
	Keterangan string    `json:"keterangan"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Role) TableName() string { return "roles" }
