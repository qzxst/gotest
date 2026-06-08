# 项目分析报告

## 一、项目现状分析

### 1. 项目基本信息
- **项目名称**: gotest
- **语言**: Go 1.25.2
- **框架**: Gin Web Framework
- **数据库**: MySQL (GORM ORM)
- **缓存**: Redis
- **日志**: Zap Logger
- **国际化**: 多语言支持 (en, zh, ja)

### 2. 当前项目结构

```
gotest/
├── cmd/                    # CLI 命令
├── config/                 # 配置管理
├── internal/
│   ├── activity/          # 活动模块
│   ├── behavior/          # 行为模块
│   ├── cache/             # 缓存管理 (Redis)
│   ├── controller/        # 控制器
│   ├── crontab/           # 定时任务
│   ├── db/                # 数据库连接
│   ├── helpers/           # 辅助函数
│   ├── i18n/              # 国际化
│   ├── logger/            # 日志管理
│   ├── middleware/        # 中间件
│   ├── model/             # 数据模型
│   ├── repository/        # 数据访问层
│   ├── request/           # 请求对象
│   ├── response/          # 响应对象
│   ├── routes/            # 路由管理
│   ├── server/            # 服务器
│   ├── service/           # 业务逻辑层
│   └── utils/             # 工具类
├── locales/               # 国际化资源文件
├── logs/                  # 日志文件目录
└── main.go
```

### 3. 当前功能模块

| 模块 | 文件 | 功能 |
|------|------|------|
| **用户管理** | user_*.go | 用户注册、登录、信息管理 |
| **订单管理** | order_*.go | 订单创建、支付、发货 |
| **提现管理** | withdraw_order_*.go | 提现订单处理 |
| **支付管理** | rwpay_*.go | 支付服务集成 |
| **用户统计** | user_statistics_*.go | 用户行为统计 |
| **国际化** | i18n/ | 多语言支持 |
| **日志系统** | logger/ | 结构化日志、请求日志 |
| **缓存系统** | cache/ | Redis 缓存操作 |

### 4. 数据模型

**用户相关:**
- User: 基础用户表
- UserInfo: 用户详细信息表
- UserMapTag: 用户标签映射表
- UserId: 用户ID表

**订单相关:**
- Order: 订单表
- WithdrawOrder: 提现订单表
- RwpayOrder: 支付订单表

### 5. 当前存在的问题

❌ **异步功能缺失**
- 没有异步任务队列
- 操作同步执行，可能阻塞主线程
- 无法处理长时间运行的任务

❌ **单一数据库连接**
- 所有模块共用一个MySQL数据库
- 无法按模块分库
- 难以应对高并发场景

❌ **单一Redis实例**
- 只有一个 Redis 连接
- 没有缓存分类管理
- 无缓存隔离策略

❌ **多项目支持不完整**
- 当前只支持单一应用
- 无租户隔离机制
- 无项目级别的配置

❌ **缺少事件驱动**
- 没有事件系统
- 业务耦合度高
- 难以扩展

---

## 二、改进方案设计

### 1. 架构升级图

```mermaid
graph TB
    subgraph "客户端层"
        A["多个客户端应用"]
    end
    
    subgraph "网关层"
        B["API Gateway<br/>项目路由分发"]
    end
    
    subgraph "核心应用层"
        C1["用户服务"]
        C2["订单服务"]
        C3["支付服务"]
        C4["提现服务"]
    end
    
    subgraph "异步处理层"
        D["消息队列<br/>Redis Queue / RabbitMQ"]
        E["Worker Pool<br/>异步任务执行"]
    end
    
    subgraph "数据存储层"
        F1["用户DB<br/>MySQL"]
        F2["订单DB<br/>MySQL"]
        F3["支付DB<br/>MySQL"]
    end
    
    subgraph "缓存层"
        G1["用户缓存<br/>Redis DB:0"]
        G2["订单缓存<br/>Redis DB:1"]
        G3["支付缓存<br/>Redis DB:2"]
    end
    
    subgraph "事件系统"
        H["事件总线<br/>Event Dispatcher"]
    end
    
    A --> B
    B --> C1
    B --> C2
    B --> C3
    B --> C4
    
    C1 --> H
    C2 --> H
    C3 --> H
    C4 --> H
    
    H --> D
    D --> E
    E --> C1
    E --> C2
    
    C1 --> G1
    C1 --> F1
    C2 --> G2
    C2 --> F2
    C3 --> G3
    C3 --> F3
    
    C4 --> F3
```

### 2. 多数据库架构

**按模块分库策略:**

```yaml
数据库配置:
  用户模块:
    host: db1.example.com
    port: 3306
    database: user_db
    表: users, user_info, user_map_tag
    
  订单模块:
    host: db2.example.com
    port: 3306
    database: order_db
    表: orders, order_items
    
  支付模块:
    host: db3.example.com
    port: 3306
    database: payment_db
    表: rwpay_orders, transactions
    
  提现模块:
    host: db3.example.com
    port: 3306
    database: payment_db
    表: withdraw_orders
```

### 3. 多缓存策略

**按业务隔离缓存:**

```yaml
缓存配置:
  User缓存:
    Redis DB: 0
    前缀: user:
    TTL: 1 hour
    
  Order缓存:
    Redis DB: 1
    前缀: order:
    TTL: 30 minutes
    
  Payment缓存:
    Redis DB: 2
    前缀: payment:
    TTL: 15 minutes
    
  Session缓存:
    Redis DB: 3
    前缀: session:
    TTL: 24 hours
```

### 4. 异步任务框架

**任务队列设计:**

```yaml
任务队列:
  订单处理队列:
    - create_order (创建订单)
    - send_order (发货)
    - refund_order (退款)
    
  用户处理队列:
    - send_notification (发送通知)
    - update_statistics (更新统计)
    - sync_external_data (同步外部数据)
    
  支付处理队列:
    - verify_payment (支付验证)
    - webhook_process (webhook处理)
    - settlement (结算)
```

### 5. 多项目支持

**项目隔离机制:**

```yaml
多项目配置:
  项目A:
    project_id: 1
    database: app_a_db
    redis_db: 0
    api_key: xxx
    
  项目B:
    project_id: 2
    database: app_b_db
    redis_db: 1
    api_key: yyy
    
  项目C:
    project_id: 3
    database: app_c_db
    redis_db: 2
    api_key: zzz
```

---

## 三、技术栈推荐

| 需求 | 技术方案 | Go包 | 说明 |
|------|--------|------|------|
| **异步队列** | Redis Queue | github.com/hibiken/asynq | 推荐，已支持Redis |
| | RabbitMQ | github.com/rabbitmq/amqp091-go | 高性能替方案 |
| **事件系统** | Event Bus | 自定义实现 | 简单、低耦合 |
| **多数据库** | GORM多实例 | gorm.io/gorm | 自定义管理器 |
| **连接池** | pgx/mysql驱动 | 原生支持 | 提高并发 |
| **配置管理** | Viper增强 | spf13/viper | 已使用，支持多配置 |
| **监控告警** | Prometheus | prometheus/client_golang | 性能指标 |

---

## 四、实现路线图

### Phase 1: 基础设施 (第1-2周)
- [ ] 多数据库连接管理器
- [ ] 多缓存实例管理器
- [ ] 多项目中间件
- [ ] 配置文件重构

### Phase 2: 异步框架 (第3-4周)
- [ ] 集成 asynq 任务队列
- [ ] 实现 Worker Pool
- [ ] 创建通用任务处理器
- [ ] 添加任务监控

### Phase 3: 事件驱动 (第5周)
- [ ] 实现事件发布者/订阅者
- [ ] 业务逻辑解耦
- [ ] 添加事件追踪

### Phase 4: 数据库分库 (第6-7周)
- [ ] 迁移用户数据
- [ ] 迁移订单数据
- [ ] 迁移支付数据
- [ ] 测试和优化

### Phase 5: 性能优化 (第8周)
- [ ] 缓存预热
- [ ] 连接池调优
- [ ] 慢查询优化
- [ ] 压测和基准测试

---

## 五、代码示例框架

### 多数据库管理器
```go
type DatabaseManager struct {
    connections map[string]*gorm.DB
}

func (dm *DatabaseManager) GetDB(project string, module string) *gorm.DB {
    // 根据项目和模块返回对应数据库连接
}
```

### 多缓存管理器
```go
type CacheManager struct {
    clients map[string]*redis.Client
}

func (cm *CacheManager) GetCache(project string, module string) *redis.Client {
    // 根据项目和模块返回对应缓存实例
}
```

### 异步任务处理
```go
type AsyncTask interface {
    Execute(ctx context.Context) error
    GetRetryPolicy() RetryPolicy
}

type TaskDispatcher struct {
    queue *asynq.Client
}

func (td *TaskDispatcher) Dispatch(task AsyncTask) error {
    // 分发异步任务
}
```

### 事件系统
```go
type Event interface {
    GetType() string
    GetData() interface{}
}

type EventBus struct {
    subscribers map[string][]EventHandler
}

func (eb *EventBus) Publish(event Event) {
    // 发布事件
}
```

---

## 六、配置文件新结构

```yaml
server:
  port: "8081"
  mode: "debug"
  base_path: "/api/v1"

# 多项目配置
projects:
  project_a:
    id: 1
    enabled: true
    database: user_module_db
    redis_db: 0
    
  project_b:
    id: 2
    enabled: true
    database: order_module_db
    redis_db: 1

# 多数据库配置
databases:
  user_module_db:
    type: "mysql"
    host: "db1.example.com"
    port: "3306"
    user: "root"
    password: "***"
    dbname: "user_db"
    
  order_module_db:
    type: "mysql"
    host: "db2.example.com"
    port: "3306"
    user: "root"
    password: "***"
    dbname: "order_db"

# Redis多实例
redis:
  instances:
    user_cache:
      addr: "redis1:6379"
      db: 0
      
    order_cache:
      addr: "redis2:6379"
      db: 1

# 异步任务
task_queue:
  broker: "redis://redis:6379"
  result_ttl: 3600
  max_workers: 10

# 事件系统
event_bus:
  enabled: true
  max_subscribers: 100
```

---

## 七、关键指标

| 指标 | 当前 | 目标 |
|------|------|------|
| 异步处理能力 | ❌ | ✅ 支持 |
| 数据库连接 | 1 | 3+ |
| Redis实例 | 1 | 4+ |
| 项目隔离 | ❌ | ✅ |
| 并发处理 | 低 | 高 (1000+) |
| 可扩展性 | 低 | 高 |

---

## 八、下一步建议

1. **确认技术选型** - 选择 asynq vs RabbitMQ
2. **设计数据库分库方案** - 确认分库维度
3. **创建新的项目目录结构** - 重组代码
4. **编写配置示例** - 指导开发者
5. **建立开发规范** - 确保代码一致性
