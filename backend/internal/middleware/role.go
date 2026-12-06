package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"o2sn-backend/internal/response"
)

// RequireRole — padanan App\Http\Middleware\CheckRole.php.
// Pemakaian: router.Use(middleware.RequireRole("verifikator", "admin_provinsi"))
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}

	return func(c *gin.Context) {
		user := CurrentUser(c)
		if user == nil || !allowed[user.Role] {
			response.Error(c, http.StatusForbidden, "Anda tidak memiliki akses ke fitur ini.", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}
