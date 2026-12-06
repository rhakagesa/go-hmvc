package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// LoginRateLimiter membatasi percobaan login gagal per IP.
// Handler login harus memanggil c.Set("login_failed", true) saat kredensial salah.
func LoginRateLimiter(max int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	hits := map[string][]time.Time{}

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		// prune + cek batas
		mu.Lock()
		kept := hits[ip][:0]
		for _, t := range hits[ip] {
			if now.Sub(t) < window {
				kept = append(kept, t)
			}
		}
		hits[ip] = kept
		if len(kept) >= max {
			mu.Unlock()
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"title":   "GAGAL",
				"message": "Terlalu banyak percobaan masuk. Silakan coba lagi nanti.",
			})
			return
		}
		mu.Unlock()

		c.Next()

		// setelah handler: catat hanya bila gagal; reset bila berhasil
		if failed, _ := c.Get("login_failed"); failed == true {
			mu.Lock()
			hits[ip] = append(hits[ip], time.Now())
			mu.Unlock()
		} else {
			mu.Lock()
			delete(hits, ip)
			mu.Unlock()
		}
	}
}
