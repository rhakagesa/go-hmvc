package user

import "github.com/gin-gonic/gin"

func Register(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/user")
	g.GET("", h.Index)
	g.POST("/json/search", h.JSONSearch)
	g.POST("/json/get_one", h.JSONGetOne)
	g.POST("/json/save", h.JSONSave)
	g.POST("/json/delete", h.JSONDelete)
}
