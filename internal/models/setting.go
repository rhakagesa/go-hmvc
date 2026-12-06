package models

import "time"

// Setting mewakili tabel settings (generik, dipakai lintas proyek).
type Setting struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	Nama      string    `json:"nama"`
	Logo      string    `json:"logo"`
	Timezone  string    `json:"timezone"`
	Alamat    string    `json:"alamat"`
	Telepon   string    `json:"telepon"`
	Lokasi    string    `json:"lokasi"`
	Facebook  string    `json:"facebook"`
	Instagram string    `json:"instagram"`
	Twitter   string    `json:"twitter"`
	Youtube   string    `json:"youtube"`
	Tiktok    string    `json:"tiktok"`
	Whatsapp  string    `json:"whatsapp"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Setting) TableName() string { return "settings" }
