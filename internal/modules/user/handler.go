package user

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"github.com/rhakagesa/go-hmvc/internal/app"
	"github.com/rhakagesa/go-hmvc/internal/models"
)

type Handler struct {
	*app.BaseHandler
	repo *app.BaseRepo
}

func NewHandler(b *app.BaseHandler) *Handler {
	return &Handler{BaseHandler: b, repo: NewRepo(b.DB)}
}

func (h *Handler) Index(c *gin.Context) {
	if !h.Can(c, "USER", "OPEN") {
		c.String(403, "Akses ditolak")
		return
	}
	h.RenderPage(c, "user/index.html", map[string]any{
		"title":       "Pengguna",
		"active_menu": "user",
		"columns":     h.repo.ColumnsJSON(),
		"can": map[string]bool{
			"create": h.Can(c, "USER", "CREATE"),
			"edit":   h.Can(c, "USER", "EDIT"),
			"delete": h.Can(c, "USER", "DELETE"),
		},
		"roles": h.allRoles(),
	})
}

func (h *Handler) JSONSearch(c *gin.Context) {
	if !h.Can(c, "USER", "OPEN") {
		app.Fail(c, "Akses ditolak")
		return
	}
	app.JSON(c, h.repo.Search(app.ParseDataTables(c)))
}

func (h *Handler) JSONGetOne(c *gin.Context) {
	if !h.Can(c, "USER", "OPEN") {
		app.Fail(c, "Akses ditolak")
		return
	}
	id := c.PostForm("id")
	if id == "" {
		id = c.Query("id")
	}
	row, err := h.repo.GetOne(id)
	if err != nil {
		app.FailErr(c, err, "Gagal menyimpan data pengguna")
		return
	}
	row["roles"] = h.userRoleIDs(toUint(id))
	app.OK(c, "OK", row)
}

func (h *Handler) JSONSave(c *gin.Context) {
	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		app.Fail(c, "Data tidak valid")
		return
	}

	idVal := body["id"]
	isEdit := idVal != nil && fmt.Sprint(idVal) != "" && fmt.Sprint(idVal) != "0"
	perm := "CREATE"
	if isEdit {
		perm = "EDIT"
	}
	if !h.Can(c, "USER", perm) {
		app.Fail(c, "Akses ditolak")
		return
	}

	if email, _ := body["email"].(string); email == "" {
		app.Fail(c, "Email wajib diisi")
		return
	}

	if pw, ok := body["password"].(string); ok && pw != "" {
		hash, _ := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
		body["password"] = string(hash)
	} else {
		delete(body, "password")
		if !isEdit {
			app.Fail(c, "Kata sandi wajib diisi")
			return
		}
	}

	body["is_active"] = boolToInt(body["is_active"])
	rolesRaw := toUintSlice(body["roles"])
	delete(body, "roles")

	id, err := h.repo.Save(c, body)
	if err != nil {
		app.FailErr(c, err, "Gagal menyimpan data pengguna")
		return
	}
	h.setRoles(id, rolesRaw)
	app.OK(c, "Data berhasil disimpan", map[string]any{"id": id})
}

func (h *Handler) JSONDelete(c *gin.Context) {
	if !h.Can(c, "USER", "DELETE") {
		app.Fail(c, "Akses ditolak")
		return
	}
	id := c.PostForm("id")
	if id == "" {
		var body map[string]any
		_ = c.ShouldBindJSON(&body)
		id = fmt.Sprint(body["id"])
	}
	if id == "" || id == "0" {
		app.Fail(c, "ID tidak valid")
		return
	}
	if err := h.repo.Delete(c, id); err != nil {
		app.FailErr(c, err, "Gagal menghapus data pengguna")
		return
	}
	app.OK(c, "Data berhasil dihapus", nil)
}

// --- helper ---

func (h *Handler) allRoles() []models.Role {
	var roles []models.Role
	h.DB.Table("roles").Order("id asc").Find(&roles)
	return roles
}

func (h *Handler) userRoleIDs(userID uint64) []uint64 {
	var ids []uint64
	h.DB.Table("user_roles").Where("user_id = ?", userID).Pluck("role_id", &ids)
	return ids
}

func (h *Handler) setRoles(userID uint64, roleIDs []uint64) {
	h.DB.Exec("DELETE FROM user_roles WHERE user_id = ?", userID)
	for _, rid := range roleIDs {
		h.DB.Exec("INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)", userID, rid)
	}
}

func boolToInt(v any) int {
	switch t := v.(type) {
	case bool:
		if t {
			return 1
		}
	case string:
		if t == "1" || t == "true" || t == "on" {
			return 1
		}
	case float64:
		if t != 0 {
			return 1
		}
	case int:
		if t != 0 {
			return 1
		}
	}
	return 0
}

func toUint(v any) uint64 {
	switch t := v.(type) {
	case float64:
		return uint64(t)
	case int:
		return uint64(t)
	case string:
		var n uint64
		fmt.Sscanf(t, "%d", &n)
		return n
	}
	return 0
}

func toUintSlice(v any) []uint64 {
	out := []uint64{}
	arr, ok := v.([]any)
	if !ok {
		return out
	}
	for _, it := range arr {
		if n := toUint(it); n != 0 {
			out = append(out, n)
		}
	}
	return out
}
