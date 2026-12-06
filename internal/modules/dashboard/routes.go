package dashboard

import "github.com/gin-gonic/gin"

func Register(rg *gin.RouterGroup, h *Handler) {
	rg.GET("/dashboard", h.Index)
}
