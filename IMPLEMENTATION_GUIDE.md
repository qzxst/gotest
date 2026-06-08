# 多功能体系实现指南

## 概览

本指南详细描述如何在你的 Go 项目中实现：
1. **多数据库支持** - 按模块/项目分库
2. **多缓存实例** - Redis多DB隔离
3. **多项目支持** - 租户隔离
4. **异步任务处理** - 基于 asynq
5. **事件驱动架构** - 解耦业务逻辑

---

## 第一阶段：多数据库管理 (Week 1-2)

### 1.1 安装依赖

```bash
go get gorm.io/driver/mysql@latest
go get github.com/spf13/viper@latest
```

### 1.2 创建数据库管理器

创建文件：`internal/db/manager.go`

```go
package db

import (
	"fmt"
	"log"
	"sync"

	"gotest/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Type    string `mapstructure:"type"`
	Host    string `mapstructure:"host"`
	Port    string `mapstructure:"port"`
	User    string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	Charset  string `mapstructure:"charset"`
}

// DatabaseManager 管理多个数据库连接
type DatabaseManager struct {
	connections map[string]*gorm.DB
	configs     map[string]DatabaseConfig
	mu          sync.RWMutex
}

var dbManager *DatabaseManager

// InitDatabaseManager 初始化数据库管理器
func InitDatabaseManager(cfg *config.Config) error {
	dbManager = &DatabaseManager{
		connections: make(map[string]*gorm.DB),
		configs:     make(map[string]DatabaseConfig),
	}

	// 从配置文件加载所有数据库配置
	// 假设配置结构为:
	// databases:
	//   user_db:
	//     host: localhost
	//     port: 3306
	//     ...

	// 这里需要根据实际配置结构调整
	databases := cfg.GetDatabases() // 你需要在 config 中添加这个方法

	for name, dbCfg := range databases {
		if err := dbManager.Connect(name, dbCfg); err != nil {
			return fmt.Errorf("failed to connect to database %s: %v", name, err)
		}
	}

	return nil
}

// Connect 连接到指定的数据库
func (dm *DatabaseManager) Connect(name string, cfg DatabaseConfig) error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local&timeout=30s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
		cfg.Charset,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}

	dm.connections[name] = db
	dm.configs[name] = cfg

	log.Printf("Connected to database: %s (%s:%s/%s)", name, cfg.Host, cfg.Port, cfg.DBName)
	return nil
}

// GetDB 根据名称获取数据库连接
func (dm *DatabaseManager) GetDB(name string) *gorm.DB {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	if db, exists := dm.connections[name]; exists {
		return db
	}

	log.Printf("Warning: database %s not found, returning default", name)
	return nil
}

// GetDBByProject 根据项目获取数据库
func (dm *DatabaseManager) GetDBByProject(projectID int) *gorm.DB {
	// 根据项目ID映射到具体的数据库名称
	dbName := fmt.Sprintf("project_%d_db", projectID)
	return dm.GetDB(dbName)
}

// GetDBByModule 根据模块获取数据库
func (dm *DatabaseManager) GetDBByModule(module string) *gorm.DB {
	// 支持的模块: user, order, payment
	dbName := fmt.Sprintf("%s_db", module)
	return dm.GetDB(dbName)
}

// GetDatabaseManager 获取全局数据库管理器
func GetDatabaseManager() *DatabaseManager {
	return dbManager
}

// CloseAll 关闭所有连接
func (dm *DatabaseManager) CloseAll() error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	for name, db := range dm.connections {
		sqlDB, err := db.DB()
		if err != nil {
			log.Printf("Error closing database %s: %v", name, err)
			continue
		}
		sqlDB.Close()
	}

	return nil
}
```

### 1.3 更新配置结构

编辑 `config/config.go`，添加多数据库支持：

```go
type DatabaseConfig struct {
	Type     string `mapstructure:"type"`
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	Charset  string `mapstructure:"charset"`
}

type Config struct {
	Server    ServerConfig
	Database  DatabaseConfig // 保留默认数据库配置以兼容
	Databases map[string]DatabaseConfig `mapstructure:"databases"` // 新增
	Redis     RedisConfig
	JWT       JWTConfig
	Log       LogConfig
	Projects  map[string]ProjectConfig `mapstructure:"projects"` // 新增
}

type ProjectConfig struct {
	ID       int    `mapstructure:"id"`
	Name     string `mapstructure:"name"`
	Database string `mapstructure:"database"`
	RedisDB  int    `mapstructure:"redis_db"`
}

func (c *Config) GetDatabases() map[string]DatabaseConfig {
	if c.Databases != nil {
		return c.Databases
	}
	// 兼容旧配置
	return map[string]DatabaseConfig{
		"default": c.Database,
	}
}

func (c *Config) GetProjects() map[string]ProjectConfig {
	if c.Projects != nil {
		return c.Projects
	}
	return make(map[string]ProjectConfig)
}
```

### 1.4 更新 app.yaml 配置

编辑 `config/app.yaml`，添加多数据库配置：

```yaml
server:
  port: "8081"
  mode: "debug"
  base_path: "/api/v1"

# 默认数据库配置（兼容）
database:
  type: "mysql"
  host: "localhost"
  port: "3306"
  user: "root"
  password: "password"
  dbname: "default_db"
  charset: "utf8mb4"

# 多数据库配置
databases:
  user_db:
    type: "mysql"
    host: "localhost"
    port: "3306"
    user: "root"
    password: "password"
    dbname: "user_database"
    charset: "utf8mb4"

  order_db:
    type: "mysql"
    host: "localhost"
    port: "3306"
    user: "root"
    password: "password"
    dbname: "order_database"
    charset: "utf8mb4"

  payment_db:
    type: "mysql"
    host: "localhost"
    port: "3306"
    user: "root"
    password: "password"
    dbname: "payment_database"
    charset: "utf8mb4"

# 多项目配置
projects:
  game_a:
    id: 1
    name: "Game A"
    database: "user_db"
    redis_db: 0

  game_b:
    id: 2
    name: "Game B"
    database: "order_db"
    redis_db: 1

redis:
  addr: "localhost:6379"
  password: ""
  db: 0

jwt:
  secret: "your-secret-key"
  expires: 7200

log:
  level: "debug"
  format: "json"
  output: "both"
  file_path: "./logs"
  file_name: "app.log"
  max_size: 100
  max_backups: 30
  max_age: 7
  compress: true
  show_line: true
  request_log: true
  request_log_file: "request.log"
```

---

## 第二阶段：多缓存管理 (Week 2)

### 2.1 创建缓存管理器

创建文件：`internal/cache/manager.go`

```go
package cache

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gotest/config"
	"github.com/redis/go-redis/v9"
)

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// CacheManager 管理多个Redis实例
type CacheManager struct {
	clients map[string]*redis.Client
	configs map[string]RedisConfig
	mu      sync.RWMutex
}

var cacheManager *CacheManager

// InitCacheManager 初始化缓存管理器
func InitCacheManager(redisConfigs map[string]RedisConfig) error {
	cacheManager = &CacheManager{
		clients: make(map[string]*redis.Client),
		configs: make(map[string]RedisConfig),
	}

	for name, cfg := range redisConfigs {
		if err := cacheManager.Connect(name, cfg); err != nil {
			return fmt.Errorf("failed to connect to redis %s: %v", name, err)
		}
	}

	return nil
}

// Connect 连接到指定的Redis实例
func (cm *CacheManager) Connect(name string, cfg RedisConfig) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx := context.Background()
	_, err := client.Ping(ctx).Result()
	if err != nil {
		return err
	}

	cm.clients[name] = client
	cm.configs[name] = cfg

	fmt.Printf("Connected to Redis: %s (%s, DB:%d)\n", name, cfg.Addr, cfg.DB)
	return nil
}

// GetCache 根据模块名获取缓存客户端
func (cm *CacheManager) GetCache(module string) *redis.Client {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	cacheName := fmt.Sprintf("%s_cache", module)
	if client, exists := cm.clients[cacheName]; exists {
		return client
	}

	// 降级到默认缓存
	if client, exists := cm.clients["default"]; exists {
		return client
	}

	return nil
}

// Get 获取缓存值
func (cm *CacheManager) Get(module, key string) (string, error) {
	client := cm.GetCache(module)
	if client == nil {
		return "", fmt.Errorf("cache client not found for module: %s", module)
	}

	return client.Get(context.Background(), key).Result()
}

// Set 设置缓存值
func (cm *CacheManager) Set(module, key string, value interface{}, expiration time.Duration) error {
	client := cm.GetCache(module)
	if client == nil {
		return fmt.Errorf("cache client not found for module: %s", module)
	}

	return client.Set(context.Background(), key, value, expiration).Err()
}

// Del 删除缓存
func (cm *CacheManager) Del(module, key string) error {
	client := cm.GetCache(module)
	if client == nil {
		return fmt.Errorf("cache client not found for module: %s", module)
	}

	return client.Del(context.Background(), key).Err()
}

// Exists 检查缓存是否存在
func (cm *CacheManager) Exists(module, key string) (bool, error) {
	client := cm.GetCache(module)
	if client == nil {
		return false, fmt.Errorf("cache client not found for module: %s", module)
	}

	result, err := client.Exists(context.Background(), key).Result()
	if err != nil {
		return false, err
	}

	return result > 0, nil
}

// GetCacheManager 获取全局缓存管理器
func GetCacheManager() *CacheManager {
	return cacheManager
}

// CloseAll 关闭所有连接
func (cm *CacheManager) CloseAll() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	for name, client := range cm.clients {
		if err := client.Close(); err != nil {
			fmt.Printf("Error closing redis %s: %v\n", name, err)
		}
	}

	return nil
}
```

### 2.2 更新 app.yaml 中的 Redis 配置

```yaml
redis:
  instances:
    user_cache:
      addr: "localhost:6379"
      password: ""
      db: 0

    order_cache:
      addr: "localhost:6379"
      password: ""
      db: 1

    payment_cache:
      addr: "localhost:6379"
      password: ""
      db: 2

    session_cache:
      addr: "localhost:6379"
      password: ""
      db: 3

    default:
      addr: "localhost:6379"
      password: ""
      db: 0
```

---

## 第三阶段：多项目支持 (Week 2)

### 3.1 创建项目上下文中间件

创建文件：`internal/middleware/project.go`

```go
package middleware

import (
	"fmt"

	"gotest/config"
	"github.com/gin-gonic/gin"
)

const ProjectContextKey = "project_id"
const ProjectNameContextKey = "project_name"

// ProjectMiddleware 项目隔离中间件
func ProjectMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头或查询参数获取项目ID
		projectID := c.GetHeader("X-Project-ID")
		if projectID == "" {
			projectID = c.DefaultQuery("project_id", "1")
		}

		// 验证项目是否存在
		cfg := config.GetConfig()
		projects := cfg.GetProjects()

		projectFound := false
		projectName := ""

		for name, proj := range projects {
			if fmt.Sprintf("%d", proj.ID) == projectID {
				projectFound = true
				projectName = name
				break
			}
		}

		if !projectFound {
			c.JSON(400, gin.H{"error": "invalid project"})
			c.Abort()
			return
		}

		// 将项目ID存储在上下文中
		c.Set(ProjectContextKey, projectID)
		c.Set(ProjectNameContextKey, projectName)

		c.Next()
	}
}

// GetProjectID 从上下文获取项目ID
func GetProjectID(c *gin.Context) string {
	projectID, exists := c.Get(ProjectContextKey)
	if !exists {
		return "1" // 默认项目
	}
	return projectID.(string)
}

// GetProjectName 从上下文获取项目名称
func GetProjectName(c *gin.Context) string {
	projectName, exists := c.Get(ProjectNameContextKey)
	if !exists {
		return "default"
	}
	return projectName.(string)
}
```

---

## 第四阶段：异步任务系统 (Week 3-4)

### 4.1 安装 asynq

```bash
go get github.com/hibiken/asynq@latest
```

### 4.2 创建任务定义

创建文件：`internal/queue/tasks.go`

```go
package queue

import (
	"encoding/json"

	"github.com/hibiken/asynq"
)

// 任务类型
const (
	TypeSendNotification = "notification:send"
	TypeProcessOrder     = "order:process"
	TypeVerifyPayment    = "payment:verify"
	TypeUpdateStatistics = "statistics:update"
	TypeRefundOrder      = "order:refund"
)

// NotificationPayload 通知任务数据
type NotificationPayload struct {
	UserID  int64  `json:"user_id"`
	Message string `json:"message"`
	Channel string `json:"channel"` // email, sms, push
}

// OrderPayload 订单任务数据
type OrderPayload struct {
	OrderID string `json:"order_id"`
	UserID  int64  `json:"user_id"`
	Action  string `json:"action"` // process, refund
}

// PaymentPayload 支付任务数据
type PaymentPayload struct {
	TransactionID string `json:"transaction_id"`
	Amount        float64 `json:"amount"`
}

// StatisticsPayload 统计任务数据
type StatisticsPayload struct {
	UserID    int64 `json:"user_id"`
	EventType string `json:"event_type"` // login, recharge, withdraw
}

// NewSendNotificationTask 创建发送通知任务
func NewSendNotificationTask(payload *NotificationPayload) (*asynq.Task, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeSendNotification, data), nil
}

// NewProcessOrderTask 创建订单处理任务
func NewProcessOrderTask(payload *OrderPayload) (*asynq.Task, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeProcessOrder, data), nil
}

// NewVerifyPaymentTask 创建支付验证任务
func NewVerifyPaymentTask(payload *PaymentPayload) (*asynq.Task, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeVerifyPayment, data), nil
}

// NewUpdateStatisticsTask 创建统计更新任务
func NewUpdateStatisticsTask(payload *StatisticsPayload) (*asynq.Task, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeUpdateStatistics, data), nil
}
```

### 4.3 创建任务处理器

创建文件：`internal/queue/handlers.go`

```go
package queue

import (
	"context"
	"encoding/json"
	"fmt"

	"gotest/internal/logger"
	"github.com/hibiken/asynq"
)

// HandleSendNotification 处理发送通知任务
func HandleSendNotification(ctx context.Context, t *asynq.Task) error {
	var p NotificationPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v", err)
	}

	logger.Info(fmt.Sprintf("Sending notification to user %d: %s", p.UserID, p.Message))

	// 实现具体的通知逻辑
	// 1. 调用邮件服务/短信服务/推送服务
	// 2. 保存发送记录
	// 3. 处理失败重试

	return nil
}

// HandleProcessOrder 处理订单任务
func HandleProcessOrder(ctx context.Context, t *asynq.Task) error {
	var p OrderPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v", err)
	}

	logger.Info(fmt.Sprintf("Processing order %s for user %d", p.OrderID, p.UserID))

	// 实现具体的订单处理逻辑
	// 1. 查询订单信息
	// 2. 执行相应的操作（发货/退款等）
	// 3. 更新订单状态
	// 4. 发送通知

	return nil
}

// HandleVerifyPayment 处理支付验证任务
func HandleVerifyPayment(ctx context.Context, t *asynq.Task) error {
	var p PaymentPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v", err)
	}

	logger.Info(fmt.Sprintf("Verifying payment %s for amount %.2f", p.TransactionID, p.Amount))

	// 实现具体的支付验证逻辑
	// 1. 调用第三方支付API验证
	// 2. 更新支付状态
	// 3. 触发订单发货流程
	// 4. 处理失败情况

	return nil
}

// HandleUpdateStatistics 处理统计更新任务
func HandleUpdateStatistics(ctx context.Context, t *asynq.Task) error {
	var p StatisticsPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v", err)
	}

	logger.Info(fmt.Sprintf("Updating statistics for user %d, event: %s", p.UserID, p.EventType))

	// 实现具体的统计逻辑
	// 1. 查询用户信息
	// 2. 更新相应的统计字段
	// 3. 保存到数据库

	return nil
}
```

### 4.4 创建任务分发器

创建文件：`internal/queue/dispatcher.go`

```go
package queue

import (
	"fmt"

	"gotest/internal/logger"
	"github.com/hibiken/asynq"
)

type TaskDispatcher struct {
	client *asynq.Client
}

// NewTaskDispatcher 创建任务分发器
func NewTaskDispatcher(redisAddr string) *TaskDispatcher {
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr})
	return &TaskDispatcher{client: client}
}

// DispatchSendNotification 分发发送通知任务
func (td *TaskDispatcher) DispatchSendNotification(payload *NotificationPayload) error {
	task, err := NewSendNotificationTask(payload)
	if err != nil {
		return err
	}

	info, err := td.client.Enqueue(
		task,
		asynq.MaxRetry(3),
		asynq.Timeout(0), // 无超时限制
	)

	if err != nil {
		logger.Error(fmt.Sprintf("Failed to enqueue task: %v", err))
		return err
	}

	logger.Info(fmt.Sprintf("Task enqueued: %s (ID: %s)", info.Type, info.ID))
	return nil
}

// DispatchProcessOrder 分发订单处理任务
func (td *TaskDispatcher) DispatchProcessOrder(payload *OrderPayload) error {
	task, err := NewProcessOrderTask(payload)
	if err != nil {
		return err
	}

	info, err := td.client.Enqueue(
		task,
		asynq.MaxRetry(5),
		asynq.Timeout(0),
	)

	if err != nil {
		logger.Error(fmt.Sprintf("Failed to enqueue task: %v", err))
		return err
	}

	logger.Info(fmt.Sprintf("Task enqueued: %s (ID: %s)", info.Type, info.ID))
	return nil
}

// DispatchVerifyPayment 分发支付验证任务
func (td *TaskDispatcher) DispatchVerifyPayment(payload *PaymentPayload) error {
	task, err := NewVerifyPaymentTask(payload)
	if err != nil {
		return err
	}

	info, err := td.client.Enqueue(
		task,
		asynq.MaxRetry(3),
		asynq.Timeout(0),
	)

	if err != nil {
		logger.Error(fmt.Sprintf("Failed to enqueue task: %v", err))
		return err
	}

	logger.Info(fmt.Sprintf("Task enqueued: %s (ID: %s)", info.Type, info.ID))
	return nil
}

// Close 关闭分发器
func (td *TaskDispatcher) Close() error {
	return td.client.Close()
}
```

### 4.5 创建任务服务器

创建文件：`internal/queue/server.go`

```go
package queue

import (
	"fmt"

	"gotest/internal/logger"
	"github.com/hibiken/asynq"
)

type TaskServer struct {
	server *asynq.Server
}

// NewTaskServer 创建任务服务器
func NewTaskServer(redisAddr string, maxWorkers int) *TaskServer {
	server := asynq.NewServer(
		asynq.RedisClientOpt{Addr: redisAddr},
		asynq.Config{
			Concurrency: maxWorkers,
			Queues: map[string]int{
				"default":  10,
				"critical": 20,
			},
		},
	)

	return &TaskServer{server: server}
}

// RegisterHandlers 注册所有任务处理器
func (ts *TaskServer) RegisterHandlers() {
	mux := asynq.NewServeMux()

	// 注册各个任务处理器
	mux.HandleFunc(TypeSendNotification, HandleSendNotification)
	mux.HandleFunc(TypeProcessOrder, HandleProcessOrder)
	mux.HandleFunc(TypeVerifyPayment, HandleVerifyPayment)
	mux.HandleFunc(TypeUpdateStatistics, HandleUpdateStatistics)

	ts.server.Handle(mux)
}

// Start 启动任务服务器
func (ts *TaskServer) Start() error {
	logger.Info("Starting task server...")
	return ts.server.Start(asynq.HandlerFunc(func() {}))
}

// Stop 停止任务服务器
func (ts *TaskServer) Stop() {
	logger.Info("Stopping task server...")
	ts.server.Shutdown()
}
```

---

## 第五阶段：集成到主程序 (Week 4)

### 5.1 更新 server.go

编辑 `internal/server/server.go`，集成所有新功能：

```go
package server

import (
	"fmt"

	"gotest/config"
	"gotest/internal/cache"
	"gotest/internal/db"
	"gotest/internal/i18n"
	"gotest/internal/logger"
	"gotest/internal/middleware"
	"gotest/internal/queue"
	"gotest/internal/routes"

	"github.com/gin-gonic/gin"
)

type Server struct {
	engine            *gin.Engine
	config            *config.Config
	dbManager         *db.DatabaseManager
	cacheManager      *cache.CacheManager
	taskDispatcher    *queue.TaskDispatcher
	taskServer        *queue.TaskServer
}

func NewServer() *Server {
	return &Server{
		config: config.GetConfig(),
	}
}

func (s *Server) Initialize() {
	gin.SetMode(s.config.Server.Mode)

	// 初始化日志
	if err := logger.InitLogger(); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
	} else {
		logger.Info("Logger initialized")
	}

	// 初始化多数据库
	if err := db.InitDatabaseManager(s.config); err != nil {
		logger.Error(fmt.Sprintf("Failed to initialize databases: %v", err))
	} else {
		logger.Info("Databases initialized")
		s.dbManager = db.GetDatabaseManager()
	}

	// 初始化多缓存
	redisConfigs := s.config.GetRedisInstances() // 需要在 config 中添加此方法
	if err := cache.InitCacheManager(redisConfigs); err != nil {
		logger.Error(fmt.Sprintf("Failed to initialize cache: %v", err))
	} else {
		logger.Info("Cache initialized")
		s.cacheManager = cache.GetCacheManager()
	}

	// 初始化国际化
	s.initializeI18n()

	// 初始化异步任务系统
	s.taskDispatcher = queue.NewTaskDispatcher(s.config.Redis.Addr)
	logger.Info("Task dispatcher initialized")

	// 启动异步任务服务器（在后台运行）
	s.taskServer = queue.NewTaskServer(s.config.Redis.Addr, 10)
	s.taskServer.RegisterHandlers()
	go func() {
		if err := s.taskServer.Start(); err != nil {
			logger.Error(fmt.Sprintf("Task server error: %v", err))
		}
	}()
	logger.Info("Task server started")

	// 初始化 Gin 引擎
	s.engine = gin.New()
	s.engine.SetTrustedProxies(nil)

	// 添加中间件
	s.engine.Use(logger.RecoveryWithLog())
	if s.config.Server.Mode == gin.DebugMode {
		s.engine.Use(gin.Logger())
	}
	if s.config.Log.RequestLog {
		s.engine.Use(logger.RequestLoggerMiddleware())
	}

	// 添加项目隔离中间件
	s.engine.Use(middleware.ProjectMiddleware())

	// 添加国际化中间件
	s.engine.Use(i18n.Middleware("en"))

	// 初始化路由
	routes.SetupRoutes(s.engine)

	logger.Info("Server initialized",
		logger.String("port", s.config.Server.Port),
		logger.String("mode", s.config.Server.Mode),
	)
}

func (s *Server) Run() error {
	logger.Info(fmt.Sprintf("Starting server on port %s", s.config.Server.Port))
	defer s.shutdown()
	return s.engine.Run(":" + s.config.Server.Port)
}

func (s *Server) shutdown() {
	logger.Info("Shutting down server...")

	if s.taskServer != nil {
		s.taskServer.Stop()
	}

	if s.taskDispatcher != nil {
		s.taskDispatcher.Close()
	}

	if s.dbManager != nil {
		s.dbManager.CloseAll()
	}

	if s.cacheManager != nil {
		s.cacheManager.CloseAll()
	}

	logger.Sync()
}

func (s *Server) initializeI18n() {
	localizer := i18n.GetInstance()
	localizer.SetFallback("en")

	if err := localizer.LoadLocales("./locales", "en", "zh", "ja"); err != nil {
		logger.Error(fmt.Sprintf("Failed to initialize i18n: %v", err))
	} else {
		logger.Info("i18n initialized")
	}
}

// GetTaskDispatcher 获取任务分发器
func (s *Server) GetTaskDispatcher() *queue.TaskDispatcher {
	return s.taskDispatcher
}
```

---

## 第六阶段：事件驱动系统 (Week 5)

### 6.1 创建事件系统

创建文件：`internal/event/event.go`

```go
package event

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Event 事件接口
type Event interface {
	GetType() string
	GetTimestamp() time.Time
	GetData() interface{}
}

// BaseEvent 基础事件
type BaseEvent struct {
	Type      string
	Timestamp time.Time
	Data      interface{}
}

func (e *BaseEvent) GetType() string {
	return e.Type
}

func (e *BaseEvent) GetTimestamp() time.Time {
	return e.Timestamp
}

func (e *BaseEvent) GetData() interface{} {
	return e.Data
}

// EventHandler 事件处理器
type EventHandler func(ctx context.Context, event Event) error

// EventBus 事件总线
type EventBus struct {
	handlers map[string][]EventHandler
	mu       sync.RWMutex
}

var eventBus *EventBus

// InitEventBus 初始化事件总线
func InitEventBus() {
	eventBus = &EventBus{
		handlers: make(map[string][]EventHandler),
	}
}

// Subscribe 订阅事件
func (eb *EventBus) Subscribe(eventType string, handler EventHandler) {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	eb.handlers[eventType] = append(eb.handlers[eventType], handler)
}

// Publish 发布事件
func (eb *EventBus) Publish(ctx context.Context, event Event) error {
	eb.mu.RLock()
	handlers, exists := eb.handlers[event.GetType()]
	eb.mu.RUnlock()

	if !exists {
		return fmt.Errorf("no handlers for event type: %s", event.GetType())
	}

	for _, handler := range handlers {
		// 异步执行处理器
		go func(h EventHandler) {
			if err := h(ctx, event); err != nil {
				fmt.Printf("Error handling event: %v\n", err)
			}
		}(handler)
	}

	return nil
}

// GetEventBus 获取全局事件总线
func GetEventBus() *EventBus {
	return eventBus
}

// 定义具体事件类型

const (
	EventTypeUserRegistered   = "user.registered"
	EventTypeUserLoggedIn     = "user.logged_in"
	EventTypeOrderCreated     = "order.created"
	EventTypeOrderCompleted   = "order.completed"
	EventTypePaymentVerified  = "payment.verified"
	EventTypeNotificationSent = "notification.sent"
)

// UserRegisteredEvent 用户注册事件
type UserRegisteredEvent struct {
	BaseEvent
	UserID   int64
	Email    string
	Username string
}

// OrderCreatedEvent 订单创建事件
type OrderCreatedEvent struct {
	BaseEvent
	OrderID string
	UserID  int64
	Amount  float64
}

// OrderCompletedEvent 订单完成事件
type OrderCompletedEvent struct {
	BaseEvent
	OrderID string
	UserID  int64
}

// PaymentVerifiedEvent 支付验证事件
type PaymentVerifiedEvent struct {
	BaseEvent
	TransactionID string
	UserID        int64
	Amount        float64
	Status        string
}
```

### 6.2 在业务逻辑中使用事件

编辑 `internal/service/user_service.go`，添加事件发布：

```go
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gotest/internal/cache"
	"gotest/internal/event"
	"gotest/internal/model"
	"gotest/internal/repository"
	"gotest/internal/request"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService() *UserService {
	return &UserService{
		repo: repository.NewUserRepository(),
	}
}

func (s *UserService) CreateUser(user *model.User) error {
	existingUser := &model.User{}
	if err := s.repo.FindByEmail(existingUser, user.Email); err == nil && existingUser.ID != 0 {
		return errors.New("user email already exists")
	}

	if err := s.repo.Create(user); err != nil {
		return err
	}

	// 发布用户注册事件
	ctx := context.Background()
	registerEvent := &event.UserRegisteredEvent{
		BaseEvent: event.BaseEvent{
			Type:      event.EventTypeUserRegistered,
			Timestamp: time.Now(),
		},
		UserID:   int64(user.ID),
		Email:    user.Email,
		Username: user.Username,
	}

	if eb := event.GetEventBus(); eb != nil {
		eb.Publish(ctx, registerEvent)
	}

	return nil
}

// 其他方法...
```

---

## 总结

完成以上步骤后，你将有：

✅ **多数据库支持** - 按模块/项目分库
✅ **多缓存实例** - 按业务隔离缓存  
✅ **多项目支持** - 完整的租户隔离
✅ **异步任务处理** - 基于 asynq 的任务队列
✅ **事件驱动架构** - 解耦的业务逻辑

### 后续优化

1. **添加 Saga 模式** - 处理分布式事务
2. **实现缓存预热** - 启动时加载热点数据
3. **添加指标监控** - Prometheus 集成
4. **链路追踪** - Jaeger 集成
5. **限流降级** - 熔断器模式
6. **API 网关** - 统一请求分发

### 测试建议

1. 编写单元测试覆盖各个模块
2. 集成测试验证多数据库/缓存
3. 负载测试验证异步系统性能
4. 故障转移测试验证可靠性
