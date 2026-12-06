package models

// Permission mewakili tabel permissions (menu + aksi + grup).
type Permission struct {
	ID    uint64 `gorm:"primaryKey" json:"id"`
	Menu  string `json:"menu"`
	Aksi  string `json:"aksi"`
	Label string `json:"label"`
	Grup  string `json:"grup"`
}

func (Permission) TableName() string { return "permissions" }
