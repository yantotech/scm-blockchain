package middleware

import (
	"net/http"
	"scm-web/config"
	"scm-web/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

// RequireAuth adalah satpam yang mencegat setiap request.
// Memastikan request memiliki header Authorization dan token JWT yang valid.
func RequireAuth(cfg *config.AppConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token otorisasi tidak ditemukan"})
			c.Abort()
			return
		}

		// Format token biasanya "Bearer eyJhbGci..."
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Format token tidak valid, gunakan 'Bearer <token>'"})
			c.Abort()
			return
		}

		tokenStr := parts[1]
		claims, err := utils.ValidateJWT(tokenStr, cfg.JWTSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid atau sudah kedaluwarsa"})
			c.Abort()
			return
		}

		// Simpan data dari token ke dalam context agar bisa dibaca oleh Handler
		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)

		c.Next()
	}
}

// RequireRole mengecek apakah user memiliki role tertentu (contoh: hanya PRODUCER yang bisa akses)
// Middleware ini harus dipanggil SETELAH RequireAuth
func RequireRole(allowedRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role != allowedRole {
			c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak: role tidak sesuai"})
			c.Abort()
			return
		}
		c.Next()
	}
}
