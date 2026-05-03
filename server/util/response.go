package util

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type R struct {
	Code int         `json:"code"`
	Data interface{} `json:"data,omitempty"`
	Msg  string      `json:"msg"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, R{Code: 0, Data: data, Msg: "success"})
}

func Error(c *gin.Context, httpCode, bizCode int, msg string) {
	c.JSON(httpCode, R{Code: bizCode, Msg: msg})
}

func BadRequest(c *gin.Context, msg string) {
	Error(c, http.StatusBadRequest, ErrParam, msg)
}

func Unauthorized(c *gin.Context, msg string) {
	Error(c, http.StatusUnauthorized, ErrUnauthorized, msg)
}

func NotFound(c *gin.Context, msg string) {
	Error(c, http.StatusNotFound, ErrNotFound, msg)
}

func InternalError(c *gin.Context, msg string) {
	Error(c, http.StatusInternalServerError, ErrInternal, msg)
}

func BizError(c *gin.Context, msg string) {
	Error(c, http.StatusBadRequest, ErrBusiness, msg)
}
