package models

import "time"

// User mewakili tabel users.
type User struct {
	ID        uint64     `gorm:"primaryKey" json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	Password  string     `json:"-"`
	IsActive  bool       `json:"is_active"`
	CreatedBy *uint64    `json:"created_by"`
	UpdatedBy *uint64    `json:"updated_by"`
	DeletedBy *uint64    `json:"deleted_by"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
	Roles     []Role     `gorm:"many2many:user_roles;" json:"roles"`
}

func (User) TableName() string { return "users" }
