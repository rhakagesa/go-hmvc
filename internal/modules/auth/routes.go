package auth

import "github.com/gin-gonic/gin"

func Register(rg *gin.RouterGroup, h *Handler, loginLimiter gin.HandlerFunc) {
	rg.GET("/login", h.LoginPage)
	if loginLimiter != nil {
		rg.POST("/login", loginLimiter, h.Login)
	} else {
		rg.POST("/login", h.Login)
	}
	rg.GET("/logout", h.Logout)
	rg.POST("/logout", h.Logout)
}
