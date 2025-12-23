package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func OK[T any](c *gin.Context, data T, message ...string) {
	msg := "Success"
	if len(message) > 0 {
		msg = message[0]
	}

	c.JSON(http.StatusOK, ApiResponse[T]{
		Status:  true,
		Message: msg,
		Data:    data,
	})
}

func Fail(c *gin.Context, message string, httpStatus ...int) {
	status := http.StatusBadRequest
	if len(httpStatus) > 0 {
		status = httpStatus[0]
	}

	c.JSON(status, ApiResponse[any]{
		Status:  false,
		Message: message,
	})
}
