package middlewares

import (
	"os"
	"sales/response"

	"github.com/gin-gonic/gin"
)

func BasicAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		username, password, ok := c.Request.BasicAuth()

		if !ok {
			c.Header("WWW-Authenticate", `Basic realm="Restricted"`)
			response.Fail(c, "Unauthorized", 401)
			c.Abort()
			return
		}

		if username != os.Getenv("BASIC_AUTH_USERNAME") ||
			password != os.Getenv("BASIC_AUTH_PASSWORD") {
			response.Fail(c, "Unauthorized", 401)
			c.Abort()
			return
		}

		// optional: inject user info
		c.Set("authUser", username)

		c.Next()
	}
}
