package auth

import "github.com/gin-gonic/gin"

func Register(rg *gin.RouterGroup, h *Handler) {
	rg.GET("/login", h.LoginPage)
	rg.POST("/login", h.Login)
	rg.GET("/logout", h.Logout)
	rg.POST("/logout", h.Logout)
}
