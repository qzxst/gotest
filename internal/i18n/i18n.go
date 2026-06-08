package i18n

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Localizer 管理国际化消息
type Localizer struct {
	messages map[string]map[string]interface{} // lang -> messages
	mu       sync.RWMutex
	fallback string // 默认语言
}

var (
	instance *Localizer
	once     sync.Once
)

// GetInstance 获取单例实例
func GetInstance() *Localizer {
	once.Do(func() {
		instance = &Localizer{
			messages: make(map[string]map[string]interface{}),
			fallback: "en",
		}
	})
	return instance
}

// LoadLocales 加载指定语言的本地化消息
func (l *Localizer) LoadLocales(localesPath string, languages ...string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	for _, lang := range languages {
		filePath := filepath.Join(localesPath, lang, "messages.json")
		data, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to load locale file %s: %w", filePath, err)
		}

		var messages map[string]interface{}
		if err := json.Unmarshal(data, &messages); err != nil {
			return fmt.Errorf("failed to unmarshal locale file %s: %w", filePath, err)
		}

		l.messages[lang] = messages
	}

	return nil
}

// Get 获取指定语言的消息，使用点分法访问嵌套键
// 示例: l.Get("en", "user.login_success")
func (l *Localizer) Get(lang, key string) string {
	l.mu.RLock()
	defer l.mu.RUnlock()

	// 如果指定语言不存在，使用默认语言
	messages, ok := l.messages[lang]
	if !ok {
		messages, ok = l.messages[l.fallback]
		if !ok {
			return key // 返回键名作为降级处理
		}
	}

	return l.getNestedValue(messages, key)
}

// GetWithFallback 获取消息，带有备用语言
func (l *Localizer) GetWithFallback(lang, fallbackLang, key string) string {
	l.mu.RLock()
	messages, ok := l.messages[lang]
	if !ok {
		messages, ok = l.messages[fallbackLang]
	}
	l.mu.RUnlock()

	if !ok {
		return key
	}

	return l.getNestedValue(messages, key)
}

// getNestedValue 使用点分法从嵌套字典中获取值
func (l *Localizer) getNestedValue(messages map[string]interface{}, key string) string {
	keys := parseKey(key)
	var current interface{} = messages

	for _, k := range keys {
		switch v := current.(type) {
		case map[string]interface{}:
			var ok bool
			current, ok = v[k]
			if !ok {
				return key
			}
		default:
			return key
		}
	}

	if str, ok := current.(string); ok {
		return str
	}

	return key
}

// parseKey 解析点分法的键
func parseKey(key string) []string {
	return splitString(key, ".")
}

// splitString 分割字符串
func splitString(s, sep string) []string {
	result := []string{}
	current := ""
	for _, char := range s {
		if string(char) == sep {
			if current != "" {
				result = append(result, current)
				current = ""
			}
		} else {
			current += string(char)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

// SetFallback 设置默认语言
func (l *Localizer) SetFallback(lang string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.fallback = lang
}

// GetAvailableLanguages 获取可用的语言列表
func (l *Localizer) GetAvailableLanguages() []string {
	l.mu.RLock()
	defer l.mu.RUnlock()

	languages := make([]string, 0, len(l.messages))
	for lang := range l.messages {
		languages = append(languages, lang)
	}
	return languages
}
