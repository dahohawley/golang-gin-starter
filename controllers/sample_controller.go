package controllers

import (
	"log"
	"net/http"
	"sales/dto"
	"sales/models"
	"sales/response"
	"sales/services"

	"github.com/gin-gonic/gin"
)

type SampleController struct {
	Service *services.SampleService
}

func NewSampleController(service *services.SampleService) *SampleController{
	return &SampleController{
		Service: service,
	}
}

// HelloWorld godoc
// @Summary      Hello world sample
// @Description  Returns a sample hello world message
// @Tags         sample
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /sample/hello-world [get]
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


// SampleCreate godoc
// @Summary Contoh cara create data
// @Description Bisa di trace dari repo, service, controller, router sample
// @Tags sample
// @Accept json
// @Produce json
// @Param payload body dto.CreateSample true "Create sample payload"
// @Router /sample/ [post]
func (h *SampleController) Create(c *gin.Context){
	var payload dto.CreateSample
	if err := c.ShouldBindJSON(&payload); err != nil {
		response.Fail(c, "invalid request body", http.StatusBadRequest)
		return
	}

	log.Println(payload)
	sample := models.Sample{
		FirstName: payload.FirstName,
		LastName:  payload.LastName,
		Email:     payload.Email,
	}

	data, err := h.Service.Create(&sample)
	if err != nil{
		response.Fail(c, "Failed creating Sample")
	}
	
	responseData := dto.CreateSampleResponse{
		FirstName: data.FirstName,
		LastName:  data.LastName,
		Email:     data.Email,
	}

	response.OK(c, responseData, "Success Creating Sample")
}
