package setting

import "github.com/gin-gonic/gin"

func Register(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/setting")
	g.GET("", h.Index)
	g.POST("/json/save", h.JSONSave)
	g.POST("/json/upload", h.JSONUpload)
}
