package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"

	"github.com/rhakagesa/go-hmvc/internal/app"
	"github.com/rhakagesa/go-hmvc/internal/config"
	"github.com/rhakagesa/go-hmvc/internal/database"
	"github.com/rhakagesa/go-hmvc/internal/middleware"
	"github.com/rhakagesa/go-hmvc/internal/migrations"
	"github.com/rhakagesa/go-hmvc/internal/modules/auth"
	"github.com/rhakagesa/go-hmvc/internal/modules/dashboard"
	"github.com/rhakagesa/go-hmvc/internal/modules/role"
	"github.com/rhakagesa/go-hmvc/internal/modules/setting"
	"github.com/rhakagesa/go-hmvc/internal/modules/user"
	"github.com/rhakagesa/go-hmvc/internal/render"
	"github.com/rhakagesa/go-hmvc/internal/seed"
)

func main() {
	cfg := config.Load()

	// Cek keamanan konfigurasi produksi
	if cfg.IsProduction() {
		sec := cfg.SessionSecret
		if sec == "" || sec == "ubah-secret-ini" || sec == "ubah-secret-ini-di-produksi" || len(sec) < 32 {
			log.Fatal("SESSION_SECRET tidak aman: set nilai acak minimal 32 karakter di .env")
		}
	}
	app.SetProduction(cfg.IsProduction())

	database.EnsureDatabase(cfg)
	db := database.Connect(cfg)

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("gagal pool db: %v", err)
	}
	if err := migrations.Run(sqlDB); err != nil {
		log.Fatalf("gagal migrasi: %v", err)
	}
	if err := seed.Run(db); err != nil {
		log.Fatalf("gagal seed: %v", err)
	}

	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	rd := render.New("web/templates", !cfg.IsProduction())
	base := app.NewBaseHandler(db, rd, cfg.AppName)

	r := gin.Default()

	// Jangan percaya proxy apa pun secara default (cegah spoof X-Forwarded-For).
	_ = r.SetTrustedProxies(nil)

	// Header keamanan dasar
	r.Use(middleware.SecurityHeaders())

	store := cookie.NewStore([]byte(cfg.SessionSecret))
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
		Secure:   cfg.IsProduction(),
		SameSite: http.SameSiteLaxMode,
	})
	r.Use(sessions.Sessions("gohmvc", store))

	r.Static("/static", "./web/static")

	r.GET("/", func(c *gin.Context) {
		if app.LoginUserID(c) != 0 {
			c.Redirect(302, "/dashboard")
			return
		}
		c.Redirect(302, "/login")
	})

	// Publik (belum login) — login dibatasi (anti brute force)
	loginLimiter := middleware.LoginRateLimiter(5, 15*time.Minute)
	auth.Register(r.Group(""), auth.NewHandler(base), loginLimiter)

	// Terlindungi
	protected := r.Group("")
	protected.Use(middleware.Auth(db))
	dashboard.Register(protected, dashboard.NewHandler(base))
	user.Register(protected, user.NewHandler(base))
	role.Register(protected, role.NewHandler(base))
	setting.Register(protected, setting.NewHandler(base))

	log.Printf("Go HMVC berjalan di %s (:%s)", cfg.AppURL, cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
