# 多语言（i18n）实现指南

本项目实现了完整的多语言国际化（i18n）系统，支持 English (en)、Chinese (zh)、Japanese (ja)。

## 项目结构

```
gotest/
├── locales/                          # 语言文件目录
│   ├── en/messages.json             # 英文消息
│   ├── zh/messages.json             # 中文消息
│   └── ja/messages.json             # 日文消息
└── internal/
    └── i18n/
        ├── i18n.go                  # 核心国际化管理器
        └── middleware.go            # Gin 中间件
```

## 核心功能

### 1. 多语言管理器 (i18n.go)

**主要类和方法：**

```go
// 获取单例实例
localizer := i18n.GetInstance()

// 加载语言文件
localizer.LoadLocales("locales", "en", "zh", "ja")

// 获取翻译
message := localizer.Get("en", "user.login_success")

// 设置默认语言
localizer.SetFallback("en")

// 获取支持的语言列表
languages := localizer.GetAvailableLanguages()
```

### 2. Gin 中间件 (middleware.go)

**语言检测优先级：**

1. **查询参数** - `?lang=zh`
2. **Accept-Language 请求头** - 浏览器发送的语言偏好
3. **Cookie** - 用户之前设置的语言偏好
4. **默认语言** - en

**中间件使用：**

```go
engine.Use(i18n.Middleware("en"))
```

### 3. 响应工具 (utils/i18n_response.go)

简化多语言响应的方法：

```go
// 成功响应
utils.SuccessI18n(c, "common.success", data)

// 失败响应
utils.FailI18n(c, "validation.missing_parameter")

// 获取翻译
message := utils.Translate(c, "user.login_success")

// 获取当前语言
lang := utils.GetLanguage(c)
```

## 使用示例

### 1. 在控制器中使用

```go
package controller

import (
    "gotest/internal/i18n"
    "gotest/internal/utils"
    "github.com/gin-gonic/gin"
)

func MyHandler(c *gin.Context) {
    // 获取当前语言
    lang := i18n.GetLanguage(c)
    
    // 获取翻译
    message := i18n.T(c, "user.login_success")
    
    // 返回多语言响应
    utils.SuccessI18n(c, "common.success", gin.H{
        "user": "John",
    })
}
```

### 2. 添加新的翻译

编辑对应的 `locales/[lang]/messages.json` 文件：

```json
{
  "my_feature": {
    "greeting": "Hello, World!",
    "error": "Something went wrong"
  }
}
```

然后在代码中使用点分法访问：

```go
// 使用点分法访问嵌套键
message := i18n.T(c, "my_feature.greeting")
```

### 3. 发送请求示例

**使用查询参数指定语言：**
```bash
GET http://localhost:8080/api/i18n/test?lang=zh
```

**使用 Accept-Language 头：**
```bash
GET http://localhost:8080/api/i18n/test
Accept-Language: zh-CN,zh;q=0.9
```

**设置 Cookie 持久化语言选择：**
```bash
POST http://localhost:8080/api/i18n/change-language
Content-Type: application/json

{"language": "ja"}
```

## API 端点

项目包含以下多语言 API 端点示例：

### 获取语言信息
```
GET /api/i18n/language-info
```

**响应示例：**
```json
{
  "code": 0,
  "message": "Success",
  "data": {
    "current_language": "en",
    "available_languages": ["en", "zh", "ja"],
    "fallback_language": "en"
  }
}
```

### 测试翻译
```
GET /api/i18n/test?lang=zh
```

**响应示例（中文）：**
```json
{
  "code": 0,
  "message": "成功",
  "data": {
    "login_success": "登录成功",
    "order_created": "订单创建成功",
    "email_invalid": "无效的邮箱地址",
    "current_language": "zh"
  }
}
```

### 切换语言
```
POST /api/i18n/change-language
Content-Type: application/json

{"language": "ja"}
```

**响应示例：**
```json
{
  "code": 0,
  "message": "成功",
  "data": {
    "message": "Language changed successfully",
    "new_language": "ja"
  }
}
```

## 国际化翻译键参考

### 通用消息 (common)
- `common.success` - 成功
- `common.error` - 错误
- `common.invalid_request` - 无效请求
- `common.missing_parameter` - 缺少参数
- `common.unauthorized` - 未授权
- `common.forbidden` - 禁止访问
- `common.not_found` - 未找到
- `common.server_error` - 服务器错误

### 用户相关 (user)
- `user.login_success` - 登录成功
- `user.login_failed` - 登录失败
- `user.password_incorrect` - 密码错误
- `user.user_not_found` - 用户不存在
- `user.user_already_exists` - 用户已存在
- `user.registration_success` - 注册成功
- `user.please_login` - 请登录

### 订单相关 (order)
- `order.order_created` - 订单已创建
- `order.order_not_found` - 订单不存在
- `order.order_cancelled` - 订单已取消
- `order.invalid_order_status` - 订单状态无效
- `order.order_amount_invalid` - 订单金额无效

### 验证相关 (validation)
- `validation.email_invalid` - 邮箱无效
- `validation.password_too_short` - 密码过短
- `validation.username_required` - 用户名必需
- `validation.invalid_action_format` - 无效 action 格式
- `validation.missing_action` - 缺少 action 参数

## 扩展指南

### 添加新语言

1. 在 `locales/` 目录下创建新的语言文件夹
2. 创建 `messages.json` 文件并添加翻译
3. 在 `server.go` 中的 `initializeI18n()` 方法中添加新语言

```go
// 示例：添加法语 (fr)
localizer.LoadLocales(localesPath, "en", "zh", "ja", "fr")
```

### 动态加载翻译

可以从数据库或远程服务动态加载翻译：

```go
// 自定义加载逻辑
messages := loadFromDatabase("language_code")
localizer.messages["custom_lang"] = messages
```

### 参数化翻译

如果需要在翻译中包含动态参数，可以使用模板：

```json
{
  "user": {
    "welcome": "Welcome, {{.name}}!"
  }
}
```

## 注意事项

1. **线程安全** - `Localizer` 使用 `sync.RWMutex` 确保线程安全
2. **性能** - 翻译键使用点分法访问嵌套结构，避免频繁查询
3. **备用语言** - 如果请求的语言不存在，自动回退到默认语言
4. **缓存** - 翻译内容在内存中缓存，避免重复文件 I/O

## 常见问题

**Q: 如何在错误消息中使用多语言？**
```go
err := someOperation()
if err != nil {
    utils.FailI18n(c, "common.server_error")
    return
}
```

**Q: 如何获取用户当前选择的语言？**
```go
lang := i18n.GetLanguage(c)
// 或者
lang := utils.GetLanguage(c)
```

**Q: 翻译键不存在时会发生什么？**
回退到默认语言，如果仍然不存在，返回键名本身作为降级处理。

## 集成到现有控制器

现有的控制器可以这样集成多语言支持：

```go
// 原来的 controller.go
func (ctl *Controller) Initialize() gin.HandlerFunc {
    return func(c *gin.Context) {
        action := c.PostForm("action")
        if action == "" {
            // 使用多语言
            utils.FailI18n(c, "validation.missing_action")
            c.Abort()
            return
        }
        // ... 其他代码
    }
}
```

---

已完全集成多语言系统到项目中，享受无缝的国际化体验！
