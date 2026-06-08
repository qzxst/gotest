package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response[T any] struct {
    Ret  int    `json:"ret"`
    Data T      `json:"data"`
    Msg  string `json:"msg"`
}

const (
	SUCCESS = 0
	ERROR   = 500
)

func Result[T any](ret int, data T, msg string, c *gin.Context) {
	c.JSON(http.StatusOK, Response[T]{
		Ret:  ret,
		Data: data,
		Msg:  msg,
	})
}

func Ok(c *gin.Context) {
	Result(SUCCESS, map[string]interface{}{}, "操作成功", c)
}

func OkWithData[T any](data T, c *gin.Context) {
	Result(SUCCESS, data, "查询成功", c)
}

func OkWithMessage(message string, c *gin.Context) {
	Result(SUCCESS, map[string]interface{}{}, message, c)
}

func OkDetailed[T any](data T, message string, c *gin.Context) {
	Result(SUCCESS, data, message, c)
}

func Fail(c *gin.Context) {
	Result(ERROR, map[string]interface{}{}, "操作失败", c)
}

func FailWithMessage(message string, c *gin.Context) {
	Result(ERROR, map[string]interface{}{}, message, c)
}

func FailWithCodeAndMessage(code int, message string, c *gin.Context) {
	Result(code, map[string]interface{}{}, message, c)
}
