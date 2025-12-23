package routes

import (
	"sales/config"
	"sales/controllers"
	"sales/docs"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	docs.SwaggerInfo.BasePath = "/api/v1"

	registerSwaggerRoutes(r)

	api := r.Group("api/v1")
	sampleController := controllers.SampleController{
		DB: config.DB,
	}
	RegisterSampleRoute(api, sampleController)
}
