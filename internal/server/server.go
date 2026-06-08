package server

import (
	"fmt"
	"path/filepath"

	"gotest/config"
	"gotest/internal/cache"
	"gotest/internal/db"
	"gotest/internal/i18n"
	"gotest/internal/logger"
	"gotest/internal/routes"

	"github.com/gin-gonic/gin"
)

type Server struct {
	engine *gin.Engine
	config *config.Config
}

func NewServer() *Server {
	return &Server{
		config: config.GetConfig(),
	}
}

func (s *Server) Initialize() {
	// 设置Gin模式
	gin.SetMode(s.config.Server.Mode)

	// 初始化日志系统
	if err := logger.InitLogger(); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
	} else {
		logger.Info("Logger initialized successfully")
	}

	// 初始化数据库
	db.InitDB()

	// 初始化Redis
	if err := cache.InitRedis(); err != nil {
		logger.Error("Failed to initialize Redis", logger.LogError(err))
	} else {
		logger.Info("Redis initialized successfully")
	}

	// 初始化多语言
	s.initializeI18n()

	// 使用 gin.New() 替代 gin.Default() 避免警告
	s.engine = gin.New()

	// 设置受信任的代理（解决安全警告）
	s.engine.SetTrustedProxies(nil) // 不信任任何代理，直接使用客户端IP

	// 手动添加中间件
	s.engine.Use(logger.RecoveryWithLog()) // 带日志的恢复中间件

	// 根据模式添加日志中间件
	if s.config.Server.Mode == gin.DebugMode {
		s.engine.Use(gin.Logger()) // 仅在debug模式下启用日志
	}

	// 使用请求日志中间件（如果配置启用）
	if s.config.Log.RequestLog {
		s.engine.Use(logger.RequestLoggerMiddleware())
	}

	// 添加国际化中间件
	s.engine.Use(i18n.Middleware(s.config.App.Local))

	// 初始化路由
	routes.SetupRoutes(s.engine)

	logger.Info("Server initialized",
		logger.String("port", s.config.Server.Port),
		logger.String("mode", s.config.Server.Mode),
	)
	fmt.Printf("Server initialized on port %s\n", s.config.Server.Port)
}

func (s *Server) Run() error {
	logger.Info("Starting server", logger.String("address", ":"+s.config.Server.Port))
	defer logger.Sync() // 确保所有日志都被写入
	return s.engine.Run(":" + s.config.Server.Port)
}

// initializeI18n 初始化国际化系统
func (s *Server) initializeI18n() {
	localizer := i18n.GetInstance()

	// 设置默认语言
	localizer.SetFallback("en")

	// 加载所有支持的语言
	localesPath := filepath.Join(".", "locales")
	if err := localizer.LoadLocales(localesPath, "en", "zh", "ja"); err != nil {
		logger.Error("Failed to initialize i18n", logger.LogError(err))
	} else {
		logger.Info("i18n initialized successfully",
			logger.String("supported_languages", fmt.Sprintf("%v", localizer.GetAvailableLanguages())),
		)
	}
}
