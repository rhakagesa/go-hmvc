package setting

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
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
			app.FailErr(c, err, "Gagal menyimpan pengaturan")
			return
		}
		h.DB.Raw("SELECT LAST_INSERT_ID()").Scan(&id)
	} else {
		if err := h.DB.Table("settings").Where("id = ?", id).Updates(data).Error; err != nil {
			app.FailErr(c, err, "Gagal menyimpan pengaturan")
			return
		}
	}

	app.LogActivity(h.DB, app.UserID(c), "setting", id, "updated", "Mengubah Pengaturan", data)
	app.OK(c, "Pengaturan berhasil disimpan", nil)
}

// JSONUpload menerima file logo (multipart), menyimpan ke web/static/uploads,
// dan mengembalikan path publik (FilePond memakai body response sebagai id).
func (h *Handler) JSONUpload(c *gin.Context) {
	if !h.Can(c, "SETTING", "EDIT") {
		c.String(403, "Akses ditolak")
		return
	}

	fh, err := c.FormFile("logo")
	if err != nil {
		if form, ferr := c.MultipartForm(); ferr == nil && form != nil {
			for _, files := range form.File {
				if len(files) > 0 {
					fh = files[0]
					break
				}
			}
		}
	}
	if fh == nil {
		c.String(400, "File tidak ditemukan")
		return
	}

	ext := strings.ToLower(filepath.Ext(fh.Filename))
	allowed := map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".webp": true, ".gif": true}
	if !allowed[ext] {
		c.String(400, "Tipe file tidak diizinkan")
		return
	}

	// Validasi isi file benar-benar gambar (bukan hanya ekstensi).
	f, err := fh.Open()
	if err != nil {
		c.String(400, "File tidak bisa dibaca")
		return
	}
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	_ = f.Close()
	if !strings.HasPrefix(http.DetectContentType(head[:n]), "image/") {
		c.String(400, "File harus berupa gambar")
		return
	}

	dir := filepath.Join("web", "static", "uploads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		c.String(500, "Gagal menyiapkan folder")
		return
	}
	name := fmt.Sprintf("%d_%s%s", time.Now().Unix(), randHex(6), ext)
	if err := c.SaveUploadedFile(fh, filepath.Join(dir, name)); err != nil {
		c.String(500, "Gagal menyimpan file")
		return
	}

	c.Header("Content-Type", "text/plain")
	c.String(200, "/static/uploads/"+name)
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
