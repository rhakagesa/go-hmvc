package user

import (
	"gorm.io/gorm"

	"github.com/rhakagesa/go-hmvc/internal/app"
)

// NewRepo mendefinisikan konfigurasi tabel users (padanan file model CI3).
func NewRepo(db *gorm.DB) *app.BaseRepo {
	return &app.BaseRepo{
		DB:        db,
		Table:     "users",
		PK:        "id",
		SortType:  "desc",
		TextField: "name",
		LogName:   "Pengguna",
		Fields: []app.Field{
			{Field: "id", Title: "ID", Hidden: true},
			{Field: "name", Title: "Nama", Searchable: true},
			{Field: "email", Title: "Email", Searchable: true},
			{Field: "is_active", Title: "Status"},
			{Field: "created_at", Title: "Dibuat"},
		},
		SelectConditions: "users.deleted_at IS NULL",
	}
}
