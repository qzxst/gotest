package controller

import (
	"gotest/internal/i18n"
	"gotest/internal/utils"

	"github.com/gin-gonic/gin"
)

// I18nExampleController 多语言示例控制器
type I18nExampleController struct{}

// NewI18nExampleController 创建新的多语言示例控制器
func NewI18nExampleController() *I18nExampleController {
	return &I18nExampleController{}
}

// GetLanguageInfo 获取当前语言信息
// GET /api/i18n/language-info
func (ic *I18nExampleController) GetLanguageInfo(c *gin.Context) {
	currentLang := i18n.GetLanguage(c)
	localizer := i18n.GetInstance()

	response := gin.H{
		"current_language":    currentLang,
		"available_languages": localizer.GetAvailableLanguages(),
		"fallback_language":   "en",
	}

	utils.SuccessI18n(c, "common.success", response)
}

// TestTranslation 测试翻译功能
// POST /api/i18n/test
func (ic *I18nExampleController) TestTranslation(c *gin.Context) {
	currentLang := i18n.GetLanguage(c)

	// 演示多语言翻译
	translations := gin.H{
		"login_success":    i18n.T(c, "user.login_success"),
		"order_created":    i18n.T(c, "order.order_created"),
		"email_invalid":    i18n.T(c, "validation.email_invalid"),
		"current_language": currentLang,
	}

	utils.SuccessI18n(c, "common.success", translations)
}

// ChangePreparedLanguage 改变准备语言（演示）
// POST /api/i18n/change-language
func (ic *I18nExampleController) ChangePreparedLanguage(c *gin.Context) {
	type ChangeLanguageRequest struct {
		Language string `json:"language" binding:"required"`
	}

	var req ChangeLanguageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailI18n(c, "validation.missing_parameter")
		return
	}

	// 验证语言是否支持
	localizer := i18n.GetInstance()
	available := localizer.GetAvailableLanguages()
	supported := false
	for _, lang := range available {
		if lang == req.Language {
			supported = true
			break
		}
	}

	if !supported {
		utils.FailI18n(c, "common.invalid_request")
		return
	}

	// 在实际应用中，这里可以设置 Cookie 或 Session
	c.SetCookie("lang", req.Language, 86400, "/", "", false, true)

	response := gin.H{
		"message":      "Language changed successfully",
		"new_language": req.Language,
	}

	utils.SuccessI18n(c, "common.success", response)
}
