package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Result struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func OK(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Result{Code: 0, Message: message, Data: data})
}

func Fail(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Result{Code: code, Message: message})
}

func Error(c *gin.Context, err error) {
	c.JSON(http.StatusOK, Result{Code: 500, Message: err.Error()})
}

func BindError(c *gin.Context, err error) {
	c.JSON(http.StatusOK, Result{Code: 400, Message: "参数错误: " + err.Error()})
}
