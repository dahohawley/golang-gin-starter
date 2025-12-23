package controllers

import (
	"net/http"
	"sales/config"
	"sales/response"

	"github.com/gin-gonic/gin"
)

type SampleController struct {
	DB config.Database
}

// HelloWorld godoc
// @Summary      Hello world sample
// @Description  Returns a sample hello world message
// @Tags         sample
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /sample/ [get]
func (h *SampleController) HelloWorld(c *gin.Context) {
	responseData := map[string]string{
		"message": "HelloWorld!",
	}
	response.OK(c, responseData)
}

// SampleOK godoc
// @Summary      Sample OK response
// @Description  Returns a sample success payload
// @Tags         sample
// @Produce      json
// @Success      200  {object}  response.ApiResponse[map[string]string]
// @Router       /sample/sample-ok [get]
func (h *SampleController) SampleOK(c *gin.Context) {
	data := gin.H{
		"example": "this is sample OK response",
	}

	response.OK(c, data, "Sample OK success")
}

// SampleFail godoc
// @Summary      Sample failure response
// @Description  Returns a sample error payload
// @Tags         sample
// @Produce      json
// @Failure      401  {object}  response.ApiResponse[any]
// @Router       /sample/sample-fail [get]
func (h *SampleController) SampleFail(c *gin.Context) {
	response.Fail(c, "Sample Fail error", http.StatusUnauthorized)
}
