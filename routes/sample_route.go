package routes

import (
	"sales/config"
	"sales/controllers"
	"sales/middlewares"
	"sales/repositories"
	"sales/services"

	"github.com/gin-gonic/gin"
)

func RegisterSampleRoute(rg *gin.RouterGroup) {
	sample := rg.Group("/sample")

	/* Handle Authorization hanya untuk endpoint /sample */
	sample.Use(middlewares.BasicAuth())

	sampleRepo := repositories.NewSampleRepository(config.DB)
	sampleService := services.NewSampleService(sampleRepo)
	sampleController := controllers.NewSampleController(sampleService)

	sample.GET("/hello-world", sampleController.HelloWorld)

	/* Contoh Response OK */
	sample.GET("/sample-ok", sampleController.SampleOK)

	/* Contoh Response Fail */
	sample.GET("/sample-fail", sampleController.SampleFail)

	/* Contoh cata create data */
	sample.POST("/", sampleController.Create)
	
}
