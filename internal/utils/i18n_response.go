package utils

import (
	"gotest/internal/i18n"

	"github.com/gin-gonic/gin"
)

// I18nResponse 多语言响应工具
type I18nResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// SuccessI18n 返回多语言成功响应
func SuccessI18n(c *gin.Context, messageKey string, data interface{}) {
	message := i18n.T(c, messageKey)
	c.JSON(200, I18nResponse{
		Code:    0,
		Message: message,
		Data:    data,
	})
}

// FailI18n 返回多语言失败响应
func FailI18n(c *gin.Context, messageKey string) {
	message := i18n.T(c, messageKey)
	c.JSON(400, I18nResponse{
		Code:    1,
		Message: message,
	})
}

// FailWithDataI18n 返回多语言失败响应（带数据）
func FailWithDataI18n(c *gin.Context, messageKey string, data interface{}) {
	message := i18n.T(c, messageKey)
	c.JSON(400, I18nResponse{
		Code:    1,
		Message: message,
		Data:    data,
	})
}

// ErrorI18n 返回多语言错误响应
func ErrorI18n(c *gin.Context, code int, messageKey string) {
	message := i18n.T(c, messageKey)
	c.JSON(code, I18nResponse{
		Code:    1,
		Message: message,
	})
}

// GetLanguage 获取当前请求的语言
func GetLanguage(c *gin.Context) string {
	return i18n.GetLanguage(c)
}

// Translate 翻译指定的键
func Translate(c *gin.Context, key string) string {
	return i18n.T(c, key)
}
