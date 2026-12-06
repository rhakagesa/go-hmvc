package models

import "time"

// Setting mewakili tabel settings.
type Setting struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	NamaToko     string    `json:"nama_toko"`
	Alamat       string    `json:"alamat"`
	NomorTelepon string    `json:"nomor_telepon"`
	Timezone     string    `json:"timezone"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Setting) TableName() string { return "settings" }
