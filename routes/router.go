package routes

import (
	"sales/docs"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	docs.SwaggerInfo.BasePath = "/api/v1"

	registerSwaggerRoutes(r)

	// Use leading slash so grouped routes register under /api/v1/...
	api := r.Group("/api/v1")
	RegisterSampleRoute(api)
}
