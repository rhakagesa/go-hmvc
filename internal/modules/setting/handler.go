package setting

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rhakagesa/go-hmvc/internal/app"
)

type Handler struct {
	*app.BaseHandler
}

func NewHandler(b *app.BaseHandler) *Handler { return &Handler{BaseHandler: b} }

var allowedFields = []string{
	"nama", "logo", "timezone", "alamat", "telepon", "lokasi",
	"facebook", "instagram", "twitter", "youtube", "tiktok", "whatsapp",
}

func (h *Handler) Index(c *gin.Context) {
	if !h.Can(c, "SETTING", "OPEN") {
		c.String(403, "Akses ditolak")
		return
	}
	h.RenderPage(c, "setting/index.html", map[string]any{
		"title":       "Pengaturan",
		"active_menu": "SETTING",
		"s":           h.Settings(),
		"can_edit":    h.Can(c, "SETTING", "EDIT"),
	})
}

func (h *Handler) JSONSave(c *gin.Context) {
	if !h.Can(c, "SETTING", "EDIT") {
		app.Fail(c, "Akses ditolak")
		return
	}
	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		app.Fail(c, "Data tidak valid")
		return
	}

	data := map[string]any{}
	for _, k := range allowedFields {
		if v, ok := body[k]; ok {
			data[k] = v
		}
	}
	now := time.Now()
	data["updated_at"] = now

	var id uint64
	h.DB.Table("settings").Order("id asc").Limit(1).Pluck("id", &id)
	if id == 0 {
		data["created_at"] = now
		if err := h.DB.Table("settings").Create(data).Error; err != nil {
			app.Fail(c, err.Error())
			return
		}
		h.DB.Raw("SELECT LAST_INSERT_ID()").Scan(&id)
	} else {
		if err := h.DB.Table("settings").Where("id = ?", id).Updates(data).Error; err != nil {
			app.Fail(c, err.Error())
			return
		}
	}

	app.LogActivity(h.DB, app.UserID(c), "setting", id, "updated", "Mengubah Pengaturan", data)
	app.OK(c, "Pengaturan berhasil disimpan", nil)
}
