package role

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/rhakagesa/go-hmvc/internal/access"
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

// --- struktur access tree untuk template ---

type treeAction struct {
	ID    uint64
	Code  string
	Label string
}

type treeMenu struct {
	Code    string
	Label   string
	Actions []treeAction
}

type treeGroup struct {
	Code  string
	Label string
	Menus []treeMenu
}

func (h *Handler) Index(c *gin.Context) {
	if !h.Can(c, "ROLE", "OPEN") {
		c.String(403, "Akses ditolak")
		return
	}
	h.RenderPage(c, "role/index.html", map[string]any{
		"title":       "Role & Akses",
		"active_menu": "ROLE",
		"columns":     h.repo.ColumnsJSON(),
		"can": map[string]bool{
			"create": h.Can(c, "ROLE", "CREATE"),
			"edit":   h.Can(c, "ROLE", "EDIT"),
			"delete": h.Can(c, "ROLE", "DELETE"),
		},
		"tree": h.accessTree(),
	})
}

func (h *Handler) JSONSearch(c *gin.Context) {
	if !h.Can(c, "ROLE", "OPEN") {
		app.Fail(c, "Akses ditolak")
		return
	}
	app.JSON(c, h.repo.Search(app.ParseDataTables(c)))
}

func (h *Handler) JSONGetOne(c *gin.Context) {
	if !h.Can(c, "ROLE", "OPEN") {
		app.Fail(c, "Akses ditolak")
		return
	}
	id := c.PostForm("id")
	if id == "" {
		id = c.Query("id")
	}
	row, err := h.repo.GetOne(id)
	if err != nil {
		app.FailErr(c, err, "Gagal menyimpan data role")
		return
	}
	row["permission_ids"] = h.rolePermissionIDs(toUint(id))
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
	if !h.Can(c, "ROLE", perm) {
		app.Fail(c, "Akses ditolak")
		return
	}
	if nama, _ := body["nama"].(string); nama == "" {
		app.Fail(c, "Nama role wajib diisi")
		return
	}

	permIDs := toUintSlice(body["permissions"])
	delete(body, "permissions")

	id, err := h.repo.Save(c, body)
	if err != nil {
		app.FailErr(c, err, "Gagal menyimpan data role")
		return
	}
	h.setPermissions(id, permIDs)
	app.OK(c, "Data berhasil disimpan", map[string]any{"id": id})
}

func (h *Handler) JSONDelete(c *gin.Context) {
	if !h.Can(c, "ROLE", "DELETE") {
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
	// lindungi role super_admin
	var nama string
	h.DB.Table("roles").Where("id = ?", id).Limit(1).Pluck("nama", &nama)
	if nama == "super_admin" {
		app.Fail(c, "Role super_admin tidak boleh dihapus")
		return
	}
	if err := h.repo.Delete(c, id); err != nil {
		app.FailErr(c, err, "Gagal menghapus data role")
		return
	}
	app.OK(c, "Data berhasil dihapus", nil)
}

// --- helper ---

func (h *Handler) accessTree() []treeGroup {
	var perms []models.Permission
	h.DB.Table("permissions").Order("grup asc, menu asc, id asc").Find(&perms)

	groups := []treeGroup{}
	gIdx := map[string]int{}
	mIdx := map[string]int{}
	for _, p := range perms {
		gi, ok := gIdx[p.Grup]
		if !ok {
			groups = append(groups, treeGroup{Code: p.Grup, Label: access.GroupLabel(p.Grup)})
			gi = len(groups) - 1
			gIdx[p.Grup] = gi
		}
		mk := p.Grup + "|" + p.Menu
		mi, ok := mIdx[mk]
		if !ok {
			label := p.Menu
			if m, found := access.MenuByCode(p.Menu); found {
				label = m.Label
			}
			groups[gi].Menus = append(groups[gi].Menus, treeMenu{Code: p.Menu, Label: label})
			mi = len(groups[gi].Menus) - 1
			mIdx[mk] = mi
		}
		groups[gi].Menus[mi].Actions = append(groups[gi].Menus[mi].Actions, treeAction{ID: p.ID, Code: p.Aksi, Label: p.Label})
	}
	return groups
}

func (h *Handler) rolePermissionIDs(roleID uint64) []uint64 {
	ids := []uint64{}
	h.DB.Table("role_permissions").Where("role_id = ?", roleID).Pluck("permission_id", &ids)
	return ids
}

func (h *Handler) setPermissions(roleID uint64, permIDs []uint64) {
	h.DB.Exec("DELETE FROM role_permissions WHERE role_id = ?", roleID)
	for _, pid := range permIDs {
		h.DB.Exec("INSERT INTO role_permissions (role_id, permission_id) VALUES (?,?)", roleID, pid)
	}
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
