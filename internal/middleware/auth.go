package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/rhakagesa/go-hmvc/internal/app"
	"github.com/rhakagesa/go-hmvc/internal/models"
)

// Auth memuat user login + permission, mengisi context. Menolak bila belum login.
func Auth(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid := app.LoginUserID(c)
		if uid == 0 {
			deny(c)
			return
		}

		var u models.User
		if err := db.Where("id = ? AND deleted_at IS NULL", uid).First(&u).Error; err != nil || !u.IsActive {
			app.Logout(c)
			deny(c)
			return
		}

		app.SetAuth(c, &app.AuthUser{ID: u.ID, Name: u.Name})
		perms, isSuper := loadPerms(db, uid)
		app.SetPerms(c, perms, isSuper)
		c.Next()
	}
}

func deny(c *gin.Context) {
	if wantsJSON(c) {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"title": "GAGAL", "message": "Sesi berakhir, silakan login ulang"})
		return
	}
	c.Redirect(http.StatusFound, "/login")
	c.Abort()
}

// loadPerms mengambil daftar izin + status super_admin.
func loadPerms(db *gorm.DB, uid uint64) (map[string]bool, bool) {
	isSuper := false
	perms := map[string]bool{}

	var roles []models.Role
	db.Table("roles").Select("roles.id, roles.nama").
		Joins("JOIN user_roles ur ON ur.role_id = roles.id").
		Where("ur.user_id = ?", uid).Scan(&roles)
	for _, r := range roles {
		if r.Nama == "super_admin" {
			isSuper = true
		}
	}

	if !isSuper {
		var rows []struct {
			Menu string
			Aksi string
		}
		db.Table("permissions").Select("permissions.menu, permissions.aksi").
			Joins("JOIN role_permissions rp ON rp.permission_id = permissions.id").
			Joins("JOIN user_roles ur ON ur.role_id = rp.role_id").
			Where("ur.user_id = ?", uid).Scan(&rows)
		for _, r := range rows {
			perms[r.Menu+":"+r.Aksi] = true
		}
	}
	return perms, isSuper
}

func wantsJSON(c *gin.Context) bool {
	if strings.Contains(c.GetHeader("Accept"), "application/json") {
		return true
	}
	if strings.Contains(c.GetHeader("X-Requested-With"), "XMLHttpRequest") {
		return true
	}
	// endpoint json/* → respons JSON
	return strings.Contains(c.Request.URL.Path, "/json/")
}
