package app

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// JSON menulis respons JSON apa adanya.
func JSON(c *gin.Context, v any) { c.JSON(http.StatusOK, v) }

// OK menulis respons sukses bergaya ERP {title, message, data}.
func OK(c *gin.Context, message string, data any) {
	c.JSON(http.StatusOK, gin.H{"title": "BERHASIL", "message": message, "data": data})
}

// Fail menulis respons gagal.
func Fail(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, gin.H{"title": "GAGAL", "message": message})
}

// FailStatus menulis respons gagal dengan kode status tertentu.
func FailStatus(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"title": "GAGAL", "message": message})
}

func atoi(s string) int {
	n := 0
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return n
		}
		n = n*10 + int(ch-'0')
	}
	return n
}
