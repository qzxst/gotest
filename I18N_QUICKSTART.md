# 多语言版本快速入门

## 概述

你的 Go 项目已升级为完整的多语言（i18n）版本。现在支持英文、中文和日文三种语言，具备完善的国际化框架。

## 🎯 核心特性

✅ **三语言支持** - 英文 (en)、中文 (zh)、日文 (ja)  
✅ **智能语言检测** - 查询参数、Accept-Language 头、Cookie 三级检测  
✅ **线程安全** - 完全的并发访问支持  
✅ **易于扩展** - 简单添加新语言和翻译键  
✅ **零入侵** - 无需修改现有代码即可使用  

## 📁 新增文件结构

```
gotest/
├── locales/                          # 💬 语言文件目录
│   ├── en/messages.json             # 英文翻译
│   ├── zh/messages.json             # 中文翻译
│   └── ja/messages.json             # 日文翻译
├── internal/
│   ├── i18n/
│   │   ├── i18n.go                  # ⚙️ 核心国际化管理器
│   │   └── middleware.go            # 🔧 Gin 中间件
│   ├── controller/
│   │   └── i18n_example_controller.go   # 📚 示例控制器
│   └── utils/
│       └── i18n_response.go         # 🎨 多语言响应工具
├── I18N_GUIDE.md                    # 📖 完整指南
└── I18N_QUICKSTART.md               # 📖 本文件
```

## 🚀 快速开始

### 1. 启动应用

```bash
go run main.go
# 或者使用编译后的二进制
./gotest.exe
```

### 2. 测试多语言 API

**获取语言信息（英文）：**
```bash
curl http://localhost:8080/api/i18n/language-info
```

**测试翻译（中文）：**
```bash
curl "http://localhost:8080/api/i18n/test?lang=zh"
```

**测试翻译（日文）：**
```bash
curl "http://localhost:8080/api/i18n/test?lang=ja"
```

**改变语言（设置 Cookie）：**
```bash
curl -X POST http://localhost:8080/api/i18n/change-language \
  -H "Content-Type: application/json" \
  -d '{"language":"zh"}'
```

## 💻 在你的代码中使用

### 方式 1：简单翻译

```go
import (
    "gotest/internal/i18n"
    "github.com/gin-gonic/gin"
)

func MyHandler(c *gin.Context) {
    // 获取当前语言的翻译
    message := i18n.T(c, "user.login_success")
    c.JSON(200, gin.H{"message": message})
}
```

### 方式 2：多语言响应

```go
import (
    "gotest/internal/utils"
    "github.com/gin-gonic/gin"
)

func LoginHandler(c *gin.Context) {
    // 验证用户...
    if err != nil {
        utils.FailI18n(c, "user.login_failed")
        return
    }
    
    // 返回成功响应
    utils.SuccessI18n(c, "user.login_success", gin.H{
        "token": "xxx",
    })
}
```

### 方式 3：获取当前语言

```go
import "gotest/internal/i18n"

func SomeHandler(c *gin.Context) {
    currentLang := i18n.GetLanguage(c)
    // 根据语言进行不同的处理
}
```

## 📝 添加新的翻译

### 步骤 1：编辑语言文件

编辑 `locales/zh/messages.json`，添加新的键值对：

```json
{
  "payment": {
    "success": "支付成功",
    "failed": "支付失败",
    "pending": "支付处理中"
  }
}
```

### 步骤 2：在代码中使用

```go
message := i18n.T(c, "payment.success")
```

## 🌐 添加新语言

### 步骤 1：创建语言文件夹

```bash
mkdir locales/fr  # 添加法语
```

### 步骤 2：创建翻译文件

复制 `locales/en/messages.json` 到 `locales/fr/messages.json`，并翻译内容。

### 步骤 3：更新服务器配置

编辑 `internal/server/server.go`，在 `initializeI18n()` 方法中添加新语言：

```go
if err := localizer.LoadLocales(localesPath, "en", "zh", "ja", "fr"); err != nil {
    logger.Error("Failed to initialize i18n", logger.LogError(err))
}
```

## 🔍 语言检测优先级

当用户发送请求时，系统会按以下顺序检测语言：

1. **查询参数** `?lang=zh` ⭐⭐⭐⭐⭐ 最高优先级
2. **Accept-Language 请求头** ⭐⭐⭐⭐
3. **Cookie** `lang=zh` ⭐⭐⭐
4. **默认语言** `en` ⭐ 最低优先级

### 示例：

```bash
# 优先级 1 - 查询参数 (最高)
GET http://localhost:8080/api?lang=zh

# 优先级 2 - 请求头
GET http://localhost:8080/api
Accept-Language: zh-CN,zh;q=0.9

# 优先级 3 - Cookie (需要先设置)
GET http://localhost:8080/api
Cookie: lang=zh

# 优先级 4 - 默认语言
GET http://localhost:8080/api
```

## 🎨 响应格式

所有 i18n 响应遵循统一的格式：

```json
{
  "code": 0,
  "message": "成功",
  "data": {
    "key": "value"
  }
}
```

- `code` - 状态码（0=成功，1=失败）
- `message` - 本地化消息
- `data` - 响应数据（可选）

## 📚 翻译键参考

### 通用 (common)
```
common.success              成功
common.error               错误
common.invalid_request     无效请求
common.unauthorized        未授权
common.forbidden           禁止访问
common.not_found           未找到
common.server_error        服务器错误
```

### 用户 (user)
```
user.login_success         登录成功
user.login_failed          登录失败
user.password_incorrect    密码错误
user.user_not_found        用户不存在
user.user_already_exists   用户已存在
user.registration_success  注册成功
user.please_login          请登录
```

### 订单 (order)
```
order.order_created        订单已创建
order.order_not_found      订单不存在
order.order_cancelled      订单已取消
order.invalid_order_status 订单状态无效
order.order_amount_invalid 订单金额无效
```

### 验证 (validation)
```
validation.email_invalid         邮箱无效
validation.password_too_short    密码过短
validation.username_required     用户名必需
validation.invalid_action_format 无效 action 格式
validation.missing_action        缺少 action 参数
```

## 🔧 配置修改

如需修改默认语言，编辑 `internal/server/server.go`：

```go
// 改为默认中文
s.engine.Use(i18n.Middleware("zh"))

// 改为默认日文
s.engine.Use(i18n.Middleware("ja"))
```

## ⚡ 性能特性

- ✅ **内存缓存** - 翻译在内存中缓存，无重复 I/O
- ✅ **线程安全** - 使用 `sync.RWMutex` 保证并发安全
- ✅ **快速查询** - 嵌套键使用点分法快速访问
- ✅ **自动回退** - 缺少的翻译自动回退到默认语言

## 🐛 调试建议

查看当前请求的语言信息：

```go
import "gotest/internal/i18n"

func DebugHandler(c *gin.Context) {
    lang := i18n.GetLanguage(c)
    localizer := i18n.GetInstance()
    
    c.JSON(200, gin.H{
        "current_language": lang,
        "available": localizer.GetAvailableLanguages(),
    })
}
```

## 📖 详细文档

完整的使用指南请参阅 `I18N_GUIDE.md` 文件。

## ✨ 示例场景

### 场景 1: 用户登录错误提示

```go
func LoginHandler(c *gin.Context) {
    var req LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.FailI18n(c, "validation.missing_parameter")
        return
    }
    
    user, err := authService.Login(req.Username, req.Password)
    if err != nil {
        utils.FailI18n(c, "user.login_failed")
        return
    }
    
    utils.SuccessI18n(c, "user.login_success", gin.H{
        "token": generateToken(user),
    })
}
```

### 场景 2: API 错误处理

```go
func CreateOrderHandler(c *gin.Context) {
    order, err := orderService.Create(...)
    if err != nil {
        if errors.Is(err, ErrInvalidAmount) {
            utils.FailI18n(c, "order.order_amount_invalid")
        } else if errors.Is(err, ErrOrderNotFound) {
            utils.FailI18n(c, "order.order_not_found")
        } else {
            utils.FailI18n(c, "common.server_error")
        }
        return
    }
    
    utils.SuccessI18n(c, "order.order_created", order)
}
```

## 🎓 最佳实践

1. **使用点分法键** - `user.login_success` 而不是 `user_login_success`
2. **分类组织** - 按模块分组翻译键（user, order, common 等）
3. **一致的命名** - 遵循约定俗成的命名规则
4. **及时维护** - 添加新功能时同步更新所有语言文件
5. **测试覆盖** - 对关键翻译路径进行测试

---

🎉 **恭喜！你的 Go 项目已经支持多语言了！**

如有问题，请参阅 `I18N_GUIDE.md` 获取完整文档。
