package seed

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// permissionCatalog adalah daftar izin dasar (menu, aksi, label).
func permissionCatalog() [][3]string {
	return [][3]string{
		{"DASHBOARD", "OPEN", "Lihat Dashboard"},
		{"USER", "OPEN", "Lihat Pengguna"},
		{"USER", "CREATE", "Tambah Pengguna"},
		{"USER", "EDIT", "Ubah Pengguna"},
		{"USER", "DELETE", "Hapus Pengguna"},
		{"ROLE", "OPEN", "Lihat Role"},
		{"ROLE", "CREATE", "Tambah Role"},
		{"ROLE", "EDIT", "Ubah Role"},
		{"ROLE", "DELETE", "Hapus Role"},
		{"ACTIVITY_LOG", "OPEN", "Lihat Activity Log"},
		{"SETTING", "OPEN", "Lihat Setting"},
		{"SETTING", "EDIT", "Ubah Setting"},
	}
}

// Run mengisi data awal: role, permission, dan akun superadmin.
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

	// Permission dasar
	for _, p := range permissionCatalog() {
		if err := db.Exec("INSERT IGNORE INTO permissions (menu, aksi, label) VALUES (?,?,?)",
			p[0], p[1], p[2]).Error; err != nil {
			return err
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
		db.Exec("INSERT INTO settings (nama_toko, timezone, created_at, updated_at) VALUES (?,?,?,?)",
			"Go HMVC", "Asia/Jakarta", time.Now(), time.Now())
	}

	return nil
}
