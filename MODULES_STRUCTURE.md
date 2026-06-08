# 项目功能模块详细分类

## 📊 功能模块汇总表

```
┌─────────────────────────────────────────────────────────────────┐
│                    功能模块分布图                                 │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  [用户管理] ──┐                                                   │
│              ├─→ [业务核心]  ┌─→ [数据存储]                      │
│  [订单管理] ──┤              │                                    │
│              ├─→ [异步处理] ─┤─→ [多缓存层]                       │
│  [支付管理] ──┘              │   [Redis DB]                       │
│                              └─→ [事件驱动]                       │
│                                                                   │
│  [日志系统]                   [基础设施]                          │
│  [国际化]    ──→ [公共模块] ─→ [中间件]                          │
│  [授权认证]                   [工具函数]                          │
└─────────────────────────────────────────────────────────────────┘
```

## 一、业务模块 (Core Modules)

### 1. 用户模块 (User Module)
**路径**: `internal/model/user.go`, `internal/service/user_service.go`, `internal/repository/user_repository.go`

**模型**:
- `User` - 基础用户表
- `UserInfo` - 用户详细信息 (uid, channelId, platformId等)
- `UserMapTag` - 用户标签映射
- `UserId` - 用户ID表

**功能**:
- ✅ 用户注册/登录
- ✅ 用户信息管理
- ✅ 用户认证
- ✅ 用户统计

**当前问题**:
- ❌ 无异步通知机制
- ❌ 无缓存预热策略
- ❌ 无多项目隔离

**关键字段**:
```
uid, channelId, platformId, loginId, osId
name, email, phone, status
loginTime, registerTime, updateTime
totalOfWithdraw, numOfWithdraw
totalOfRecharge, numOfRecharge
```

---

### 2. 订单模块 (Order Module)
**路径**: `internal/model/order.go`, `internal/service/order_service.go`, `internal/repository/order_repository.go`

**模型**:
- `Order` - 订单主表
- 状态常量: `OrderStatusWaiting`, `OrderStatusSuccess`, `OrderStatusWaitCheck`, `OrderStatusFailed`, `OrderStatusRefunded`

**功能**:
- ✅ 订单创建
- ✅ 订单状态管理
- ✅ 订单发货处理
- ✅ 订单退款处理

**当前问题**:
- ❌ 无异步发货流程
- ❌ 发货延迟可能阻塞主线程
- ❌ 无分布式事务支持

**关键字段**:
```
id(订单ID), providerOrderId(第三方订单ID)
uid(用户ID), channelId(渠道ID)
price, channelFee, discount
status, createTime, sendTime, refundTime
extInfo(扩展信息), bankCard(支付账户)
```

---

### 3. 支付/提现模块 (Payment Module)
**路径**: `internal/model/withdraw_order.go`, `internal/service/rwpay_service.go`, `internal/service/withdraw_order_service.go`

**模型**:
- `WithdrawOrder` - 提现订单表
- `RwpayOrder` - 支付订单表

**功能**:
- ✅ 支付订单处理
- ✅ 提现订单管理
- ✅ 支付回调处理
- ✅ 结算管理

**当前问题**:
- ❌ 无异步支付验证
- ❌ webhook处理为同步
- ❌ 无重试机制

**关键字段**:
```
提现: amount, status, applyTime, processTime
支付: orderId, paymentMethod, amount, status
```

---

### 4. 用户统计模块 (User Statistics Module)
**路径**: `internal/service/user_statistics_service.go`, `internal/repository/user_statistics_repository.go`

**功能**:
- ✅ 用户行为统计
- ✅ 充值/提现统计
- ✅ 订单数据分析

**当前问题**:
- ❌ 无异步统计更新
- ❌ 实时计算可能拖累主线程

---

## 二、基础架构模块 (Infrastructure)

### 1. 数据库模块 (Database Module)
**路径**: `internal/db/db.go`, `internal/db/base_repository.go`

**当前实现**:
```go
var DB *gorm.DB
func InitDB() // 初始化单一MySQL连接
func GetDB() *gorm.DB // 返回全局DB
```

**限制**:
- 单一数据库连接
- 无连接池管理
- 无故障转移

**改进方案**:
```go
type DatabaseManager struct {
    connections map[string]*gorm.DB  // 多数据库连接
    pool map[string]*sql.DB           // 连接池管理
}

// 按项目和模块获取数据库
func (dm *DatabaseManager) GetDB(project, module string) *gorm.DB

// 支持的模块:
// - user_db: 用户相关
// - order_db: 订单相关
// - payment_db: 支付相关
```

---

### 2. 缓存模块 (Cache Module)
**路径**: `internal/cache/redis.go`

**当前实现**:
```go
var RedisClient *redis.Client
func InitRedis() // 初始化单一Redis连接
func Set(key, value, ttl)
func Get(key)
func Del(key)
func Exists(key)
```

**限制**:
- 单一Redis实例
- 无缓存隔离
- 无多DB支持

**改进方案**:
```go
type CacheManager struct {
    clients map[string]*redis.Client  // 多Redis实例
}

// 缓存配置:
// DB 0: 用户缓存 (prefix: user:)
// DB 1: 订单缓存 (prefix: order:)
// DB 2: 支付缓存 (prefix: payment:)
// DB 3: Session缓存 (prefix: session:)

func (cm *CacheManager) GetCache(module string) *redis.Client
```

---

### 3. 日志模块 (Logger Module)
**路径**: `internal/logger/zap_logger.go`, `internal/logger/request_logger.go`

**功能**:
- ✅ 结构化日志 (Zap)
- ✅ 文件轮转 (Lumberjack)
- ✅ 请求日志中间件
- ✅ 错误堆栈追踪

**配置**:
```yaml
log:
  level: "debug"           # 日志级别
  format: "json"           # 输出格式
  output: "both"           # file/console/both
  file_path: "./logs"      # 文件路径
  file_name: "app.log"     # 文件名
  max_size: 100            # MB
  max_backups: 30          # 保留数量
  max_age: 7               # 天数
```

---

### 4. 国际化模块 (I18N Module)
**路径**: `internal/i18n/i18n.go`, `internal/i18n/middleware.go`

**功能**:
- ✅ 多语言支持 (en, zh, ja)
- ✅ 动态加载语言包
- ✅ 中间件自动切换语言

**资源**:
```
locales/
├── en/messages.json
├── zh/messages.json
└── ja/messages.json
```

---

## 三、中间件 & 认证 (Middleware & Auth)

### 1. 认证中间件
**路径**: `internal/middleware/auth.go`

**功能**:
- JWT令牌验证
- 用户权限检查

---

### 2. 日志中间件
**路径**: `internal/middleware/logger.go`

**功能**:
- 请求/响应日志记录
- 性能监控

---

### 3. 国际化中间件
**路径**: `internal/i18n/middleware.go`

**功能**:
- 自动语言切换
- Accept-Language支持

---

## 四、工具 & 辅助 (Utils & Helpers)

### 1. 常量定义
**路径**: `internal/utils/oconst/oconst.go`, `internal/utils/oconst/payment.go`, `internal/utils/oconst/user.go`

**功能**:
- 订单状态常量
- 支付相关常量
- 用户类型常量

---

### 2. 表管理
**路径**: `internal/utils/otable/otable.go`, `internal/utils/otable/user.go`

**功能**:
- 表结构定义
- 字段映射

---

### 3. 响应工具
**路径**: `internal/utils/response.go`, `internal/response/response.go`

**功能**:
- 标准化API响应
- 错误处理

---

### 4. I18N响应
**路径**: `internal/utils/i18n_response.go`

**功能**:
- 多语言错误提示

---

## 五、控制器 & 路由 (Controller & Routes)

### 1. 基础控制器
**路径**: `internal/controller/controller.go`

**功能**:
- 路由分发机制
- Action处理

---

### 2. 特定控制器
- `user_controller.go` - 用户接口
- `order_controller.go` - 订单接口
- `withdraw_order_controller.go` - 提现接口
- `i18n_example_controller.go` - 国际化示例

---

### 3. 路由配置
**路径**: `internal/routes/routes.go`

**当前路由**:
```
POST /api/api.php
  - User.login (登录)
  - 其他action通过参数分发
```

---

## 六、其他模块

### 1. 活动模块 (Activity Module)
**路径**: `internal/activity/`

**说明**: 用于处理用户活动追踪

---

### 2. 行为模块 (Behavior Module)
**路径**: `internal/behavior/`

**说明**: 用于分析用户行为

---

### 3. 定时任务模块 (Crontab Module)
**路径**: `internal/crontab/`

**说明**: 定时任务调度（当前未充分使用）

---

### 4. 辅助函数模块
**路径**: `internal/helpers/helper.go`

**说明**: 通用辅助函数

---

## 七、模块间依赖关系

```
┌─────────────────────────────────────────────────────┐
│ HTTP Request (Gin)                                  │
└────────────────┬────────────────────────────────────┘
                 │
                 ▼
┌─────────────────────────────────────────────────────┐
│ Middleware (Auth, Logger, I18N)                     │
└────────────────┬────────────────────────────────────┘
                 │
                 ▼
┌─────────────────────────────────────────────────────┐
│ Controller (Action Dispatch)                        │
└────────────────┬────────────────────────────────────┘
                 │
    ┌────────────┼────────────┐
    │            │            │
    ▼            ▼            ▼
┌────────┐  ┌────────┐  ┌────────┐
│Service │  │Service │  │Service │
│ (User) │  │(Order) │  │(Payment)
└───┬────┘  └───┬────┘  └───┬────┘
    │           │           │
    ▼           ▼           ▼
┌────────────────────────────────────┐
│ Repository (Data Access)           │
└────────────┬───────────────────────┘
             │
    ┌────────┼────────┐
    │        │        │
    ▼        ▼        ▼
 ┌────┐  ┌────┐  ┌────┐
 │ DB │  │Cache│ │Log │
 └────┘  └────┘  └────┘
```

---

## 八、建议的新模块架构

```
internal/
├── [核心业务]
│   ├── user/
│   │   ├── model.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   ├── handler.go
│   │   └── task.go (异步任务)
│   ├── order/
│   │   ├── model.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   ├── handler.go
│   │   └── task.go (异步任务)
│   └── payment/
│       ├── model.go
│       ├── service.go
│       ├── repository.go
│       ├── handler.go
│       └── task.go (异步任务)
│
├── [基础设施]
│   ├── db/
│   │   ├── manager.go (多数据库管理)
│   │   └── transaction.go (事务管理)
│   ├── cache/
│   │   ├── manager.go (多缓存管理)
│   │   └── strategies.go (缓存策略)
│   ├── queue/
│   │   ├── dispatcher.go (任务分发)
│   │   ├── worker.go (任务执行)
│   │   └── tasks.go (任务定义)
│   ├── event/
│   │   ├── bus.go (事件总线)
│   │   ├── handler.go (事件处理)
│   │   └── events.go (事件定义)
│   └── logger/
│       ├── zap_logger.go
│       ├── request_logger.go
│       └── audit_logger.go
│
├── [通用模块]
│   ├── middleware/
│   ├── i18n/
│   ├── auth/
│   ├── response/
│   └── utils/
│
├── [项目管理]
│   ├── project/
│   │   ├── service.go
│   │   ├── model.go
│   │   └── context.go
│   └── tenant/
│       ├── service.go
│       └── context.go
│
└── [配置]
    └── config/
```

---

## 九、优先级建议

### 🔴 立即实施 (高优先级)
1. **多数据库管理** - 支持按模块分库
2. **多缓存实例** - 按业务隔离缓存
3. **多项目支持** - 实现项目隔离

### 🟡 近期实施 (中优先级)
4. **异步任务队列** - 使用 asynq
5. **事件驱动架构** - 解耦业务逻辑
6. **分布式事务** - 使用Saga模式

### 🟢 后期完善 (低优先级)
7. **监控告警** - Prometheus + Grafana
8. **链路追踪** - Jaeger
9. **性能优化** - 缓存预热、索引优化

---

## 十、关键配置示例

### 多数据库配置
```yaml
databases:
  user_db:
    type: mysql
    host: db1.example.com
    port: 3306
    user: root
    password: xxx
    dbname: user_database
    max_connections: 100
    
  order_db:
    type: mysql
    host: db2.example.com
    port: 3306
    user: root
    password: xxx
    dbname: order_database
    max_connections: 100
```

### 多缓存配置
```yaml
redis:
  user_cache:
    addr: redis1:6379
    db: 0
    password: ""
    
  order_cache:
    addr: redis2:6379
    db: 1
    password: ""
    
  payment_cache:
    addr: redis2:6379
    db: 2
    password: ""
```

### 多项目配置
```yaml
projects:
  project_a:
    id: 1
    name: "Game A"
    database: user_db
    redis_instance: user_cache
    
  project_b:
    id: 2
    name: "Game B"
    database: order_db
    redis_instance: order_cache
```

### 异步任务配置
```yaml
async:
  broker: redis://redis:6379
  queue_name: gotest_queue
  max_workers: 10
  result_ttl: 3600
```
