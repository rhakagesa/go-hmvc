package app

import (
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Renderer adalah kontrak renderer template (implementasi di paket render).
type Renderer interface {
	Render(w io.Writer, page string, data map[string]any) error
}

// BaseHandler adalah padanan MT_Controller: menyediakan RenderPage, Can, JSON,
// dan UserID untuk seluruh modul.
type BaseHandler struct {
	DB       *gorm.DB
	Renderer Renderer
	AppName  string
}

// NewBaseHandler membuat BaseHandler.
func NewBaseHandler(db *gorm.DB, rd Renderer, appName string) *BaseHandler {
	return &BaseHandler{DB: db, Renderer: rd, AppName: appName}
}

// RenderPage merender halaman (layout + partials + page).
func (h *BaseHandler) RenderPage(c *gin.Context, page string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}

	settings := h.Settings()
	data["settings"] = settings
	if v, ok := settings["nama"].(string); ok && v != "" {
		data["app_name"] = v
	} else {
		data["app_name"] = h.AppName
	}
	data["auth"] = CurrentUser(c)
	data["nav_groups"] = h.NavGroups(c)
	data["current_path"] = c.Request.URL.Path
	data["year"] = time.Now().Year()
	data["flash_success"] = PullFlash(c, "success")
	data["flash_error"] = PullFlash(c, "error")

	c.Header("Content-Type", "text/html; charset=utf-8")
	if h.Renderer == nil {
		c.String(http.StatusInternalServerError, "renderer belum dikonfigurasi")
		return
	}
	if err := h.Renderer.Render(c.Writer, page, data); err != nil {
		log.Println("[render error]", err)
		msg := "Terjadi kesalahan saat memuat halaman"
		if !IsProduction() {
			msg = "render error: " + err.Error()
		}
		c.String(http.StatusInternalServerError, msg)
	}
}

// Settings mengambil baris settings (map), []byte dinormalkan menjadi string.
func (h *BaseHandler) Settings() map[string]any {
	rows := []map[string]any{}
	if err := h.DB.Table("settings").Limit(1).Find(&rows).Error; err != nil || len(rows) == 0 {
		return map[string]any{}
	}
	row := rows[0]
	for k, v := range row {
		switch t := v.(type) {
		case []byte:
			row[k] = string(t)
		case nil:
			row[k] = ""
		}
	}
	return row
}

// Can memeriksa izin modul ini.
func (h *BaseHandler) Can(c *gin.Context, menu, aksi string) bool {
	return Can(c, menu, aksi)
}

// ParseDataTables membaca parameter request DataTables.
func ParseDataTables(c *gin.Context) SearchParams {
	p := SearchParams{}
	p.Draw = atoi(c.PostForm("draw"))
	p.Start = atoi(c.PostForm("start"))
	if l := atoi(c.PostForm("length")); l != 0 {
		p.Length = l
	} else {
		p.Length = 10
	}
	p.Search = c.PostForm("search[value]")
	if idx := c.PostForm("order[0][column]"); idx != "" {
		p.SortColumn = c.PostForm("columns[" + idx + "][data]")
		p.SortType = c.PostForm("order[0][dir]")
	}
	return p
}
