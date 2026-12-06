package auth

import (
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"github.com/rhakagesa/go-hmvc/internal/app"
	"github.com/rhakagesa/go-hmvc/internal/models"
)

type Handler struct {
	*app.BaseHandler
}

func NewHandler(b *app.BaseHandler) *Handler { return &Handler{BaseHandler: b} }

func (h *Handler) LoginPage(c *gin.Context) {
	if app.LoginUserID(c) != 0 {
		c.Redirect(302, "/dashboard")
		return
	}
	h.RenderPage(c, "auth/login.html", map[string]any{"title": "Masuk"})
}

func (h *Handler) Login(c *gin.Context) {
	email := c.PostForm("email")
	password := c.PostForm("password")

	var u models.User
	err := h.DB.Where("email = ? AND deleted_at IS NULL", email).First(&u).Error
	if err != nil || !u.IsActive || bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) != nil {
		c.Set("login_failed", true)
		app.Flash(c, "error", "Email atau kata sandi salah")
		c.Redirect(302, "/login")
		return
	}

	app.SetLogin(c, u.ID, u.Name)
	c.Redirect(302, "/dashboard")
}

func (h *Handler) Logout(c *gin.Context) {
	app.Logout(c)
	c.Redirect(302, "/login")
}
