package role

import (
	"gorm.io/gorm"

	"github.com/rhakagesa/go-hmvc/internal/app"
)

// NewRepo mendefinisikan konfigurasi tabel roles.
func NewRepo(db *gorm.DB) *app.BaseRepo {
	return &app.BaseRepo{
		DB:        db,
		Table:     "roles",
		PK:        "id",
		SortType:  "asc",
		TextField: "nama",
		LogName:   "Role",
		Fields: []app.Field{
			{Field: "id", Title: "ID", Hidden: true},
			{Field: "nama", Title: "Nama", Searchable: true},
			{Field: "keterangan", Title: "Keterangan", Searchable: true},
		},
		SelectConditions: "roles.deleted_at IS NULL",
	}
}
