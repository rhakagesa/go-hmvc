package seed

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/rhakagesa/go-hmvc/internal/access"
)

// Run mengisi data awal: role, permission (dari katalog), setting, superadmin.
func Run(db *gorm.DB) error {
	// Role dasar
	roles := [][2]string{
		{"super_admin", "Super Administrator"},
		{"admin", "Administrator"},
		{"staff", "Staff"},
	}
	for _, r := range roles {
		if err := db.Exec("INSERT IGNORE INTO roles (nama, keterangan, created_at, updated_at) VALUES (?,?,?,?)",
			r[0], r[1], time.Now(), time.Now()).Error; err != nil {
			return err
		}
	}

	// Sinkron katalog -> permissions
	for _, m := range access.Menus() {
		for _, a := range m.Actions {
			label := m.Label + " - " + a.Label
			if err := db.Exec(
				"INSERT INTO permissions (menu, aksi, label, grup) VALUES (?,?,?,?) "+
					"ON DUPLICATE KEY UPDATE label = VALUES(label), grup = VALUES(grup)",
				m.Code, a.Code, label, m.Group,
			).Error; err != nil {
				return err
			}
		}
	}

	// Akun superadmin (hanya bila belum ada user sama sekali)
	var count int64
	db.Table("users").Count(&count)
	if count == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		now := time.Now()
		if err := db.Exec("INSERT INTO users (name, email, password, is_active, created_at, updated_at) VALUES (?,?,?,?,?,?)",
			"Super Admin", "admin@example.com", string(hash), 1, now, now).Error; err != nil {
			return err
		}
		var uid uint64
		db.Raw("SELECT LAST_INSERT_ID()").Scan(&uid)

		var roleID uint64
		db.Table("roles").Where("nama = ?", "super_admin").Limit(1).Pluck("id", &roleID)
		if roleID != 0 {
			db.Exec("INSERT IGNORE INTO user_roles (user_id, role_id) VALUES (?,?)", uid, roleID)
		}
	}

	// Setting awal
	var settingCount int64
	db.Table("settings").Count(&settingCount)
	if settingCount == 0 {
		db.Exec("INSERT INTO settings (nama, timezone, created_at, updated_at) VALUES (?,?,?,?)",
			"Go HMVC", "Asia/Jakarta", time.Now(), time.Now())
	}

	return nil
}
