package models

// Permission mewakili tabel permissions (menu + aksi).
type Permission struct {
	ID    uint64 `gorm:"primaryKey" json:"id"`
	Menu  string `json:"menu"`
	Aksi  string `json:"aksi"`
	Label string `json:"label"`
}

func (Permission) TableName() string { return "permissions" }
