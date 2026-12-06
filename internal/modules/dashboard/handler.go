package dashboard

import (
	"github.com/gin-gonic/gin"

	"github.com/rhakagesa/go-hmvc/internal/app"
)

type Handler struct {
	*app.BaseHandler
}

func NewHandler(b *app.BaseHandler) *Handler { return &Handler{BaseHandler: b} }

func (h *Handler) Index(c *gin.Context) {
	var totalUser, totalRole, totalLog int64
	h.DB.Table("users").Where("deleted_at IS NULL").Count(&totalUser)
	h.DB.Table("roles").Count(&totalRole)
	h.DB.Table("activity_logs").Count(&totalLog)

	h.RenderPage(c, "dashboard/index.html", map[string]any{
		"title":       "Dashboard",
		"active_menu": "dashboard",
		"stats": map[string]any{
			"user": totalUser,
			"role": totalRole,
			"log":  totalLog,
		},
	})
}
