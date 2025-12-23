package routes

import (
	"sales/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterSampleRoute(rg *gin.RouterGroup, handler controllers.SampleController) {
	sample := rg.Group("/sample")
	sample.GET("/", handler.HelloWorld)

	/* Contoh Response OK */
	sample.GET("/sample-ok", handler.SampleOK)

	/* Contoh Response Fail */
	sample.GET("/sample-fail", handler.SampleFail)
}
