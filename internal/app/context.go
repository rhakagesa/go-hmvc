package app

import (
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// AuthUser adalah user yang sedang login (dari session).
type AuthUser struct {
	ID   uint64
	Name string
}

const (
	ctxUser  = "ctx_auth_user"
	ctxPerms = "ctx_perms"
	ctxSuper = "ctx_is_super"
)

// SetAuth menyimpan user ke context request.
func SetAuth(c *gin.Context, u *AuthUser) { c.Set(ctxUser, u) }

// CurrentUser mengambil user login dari context.
func CurrentUser(c *gin.Context) *AuthUser {
	if v, ok := c.Get(ctxUser); ok {
		if u, ok := v.(*AuthUser); ok {
			return u
		}
	}
	return nil
}

// UserID mengambil id user login (0 bila belum login).
func UserID(c *gin.Context) uint64 {
	if u := CurrentUser(c); u != nil {
		return u.ID
	}
	return 0
}

// SetPerms menyimpan set izin + flag super admin ke context.
func SetPerms(c *gin.Context, perms map[string]bool, isSuper bool) {
	c.Set(ctxPerms, perms)
	c.Set(ctxSuper, isSuper)
}

// Can memeriksa izin (menu + aksi). super_admin selalu true.
func Can(c *gin.Context, menu, aksi string) bool {
	if v, ok := c.Get(ctxSuper); ok {
		if b, _ := v.(bool); b {
			return true
		}
	}
	if v, ok := c.Get(ctxPerms); ok {
		if set, ok := v.(map[string]bool); ok {
			return set[menu+":"+aksi]
		}
	}
	return false
}

// SetLogin menyimpan identitas user ke session.
func SetLogin(c *gin.Context, userID uint64, name string) {
	s := sessions.Default(c)
	s.Set("user_id", userID)
	s.Set("user_name", name)
	_ = s.Save()
}

// LoginUserID mengambil id user dari session (0 bila belum login).
func LoginUserID(c *gin.Context) uint64 {
	s := sessions.Default(c)
	if v := s.Get("user_id"); v != nil {
		switch t := v.(type) {
		case uint64:
			return t
		case int:
			return uint64(t)
		case int64:
			return uint64(t)
		case float64:
			return uint64(t)
		}
	}
	return 0
}

// LoginName mengambil nama user dari session.
func LoginName(c *gin.Context) string {
	s := sessions.Default(c)
	if v := s.Get("user_name"); v != nil {
		if str, ok := v.(string); ok {
			return str
		}
	}
	return ""
}

// Logout menghapus session.
func Logout(c *gin.Context) {
	s := sessions.Default(c)
	s.Clear()
	_ = s.Save()
}

// Flash menyimpan pesan sekali tampil.
func Flash(c *gin.Context, kind, msg string) {
	s := sessions.Default(c)
	s.Set("flash_"+kind, msg)
	_ = s.Save()
}

// PullFlash mengambil lalu menghapus pesan flash.
func PullFlash(c *gin.Context, kind string) string {
	s := sessions.Default(c)
	key := "flash_" + kind
	if v := s.Get(key); v != nil {
		s.Delete(key)
		_ = s.Save()
		if str, ok := v.(string); ok {
			return str
		}
	}
	return ""
}
