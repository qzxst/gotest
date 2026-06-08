package i18n

import (
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	LanguageContextKey = "language"
	DefaultLanguage    = "en"
)

// Middleware 国际化中间件
// 从请求头中提取语言信息
func Middleware(defaultLang string) gin.HandlerFunc {
	return func(c *gin.Context) {
		lang := defaultLang

		// 优先级 1: 查询参数 ?lang=en
		if paramLang := c.Query("lang"); paramLang != "" {
			lang = paramLang
		}

		// 优先级 2: 请求头 Accept-Language
		if lang == defaultLang {
			if acceptLang := c.GetHeader("Accept-Language"); acceptLang != "" {
				// 解析 Accept-Language 头
				// 格式示例: en-US,en;q=0.9,zh-CN;q=0.8,zh;q=0.7
				lang = parseAcceptLanguage(acceptLang, defaultLang)
			}
		}

		// 优先级 3: Cookie
		if lang == defaultLang {
			if cookieLang, err := c.Cookie("lang"); err == nil && cookieLang != "" {
				lang = cookieLang
			}
		}

		// 验证语言是否被支持
		localizer := GetInstance()
		available := localizer.GetAvailableLanguages()
		if !contains(available, lang) {
			lang = defaultLang
		}

		// 存储到上下文
		c.Set(LanguageContextKey, lang)

		// 设置响应头
		c.Header("Content-Language", lang)

		c.Next()
	}
}

// GetLanguage 从 Gin 上下文获取当前语言
func GetLanguage(c *gin.Context) string {
	if lang, exists := c.Get(LanguageContextKey); exists {
		if langStr, ok := lang.(string); ok {
			return langStr
		}
	}
	return DefaultLanguage
}

// T 翻译函数的简写
func T(c *gin.Context, key string) string {
	lang := GetLanguage(c)
	return GetInstance().Get(lang, key)
}

// parseAcceptLanguage 解析 Accept-Language 头
func parseAcceptLanguage(acceptLang, defaultLang string) string {
	// 简单处理：取第一个有效的语言
	languages := strings.Split(acceptLang, ",")
	for _, lang := range languages {
		// 移除 q 值和空格
		lang = strings.TrimSpace(lang)
		lang = strings.Split(lang, ";")[0]
		if lang != "" {
			// 处理 en-US 格式，转换为 en
			if parts := strings.Split(lang, "-"); len(parts) > 0 {
				return parts[0]
			}
		}
	}
	return defaultLang
}

// contains 检查数组是否包含元素
func contains(arr []string, item string) bool {
	for _, a := range arr {
		if a == item {
			return true
		}
	}
	return false
}
