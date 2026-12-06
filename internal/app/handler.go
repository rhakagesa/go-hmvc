package app

import (
	"io"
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
	data["auth"] = CurrentUser(c)
	data["app_name"] = h.AppName
	data["year"] = time.Now().Year()
	data["flash_success"] = PullFlash(c, "success")
	data["flash_error"] = PullFlash(c, "error")

	c.Header("Content-Type", "text/html; charset=utf-8")
	if h.Renderer == nil {
		c.String(http.StatusInternalServerError, "renderer belum dikonfigurasi")
		return
	}
	if err := h.Renderer.Render(c.Writer, page, data); err != nil {
		c.String(http.StatusInternalServerError, "render error: %v", err)
	}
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
