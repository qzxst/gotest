package logger

// ============================================
// Zap 日志系统 - 使用说明
// ============================================

// 本日志系统基于 zap + lumberjack，提供高性能的日志记录功能
// 支持以下特性：
// 1. 多种日志级别：Debug, Info, Warn, Error, Fatal
// 2. 结构化日志（JSON格式）
// 3. 日志轮转（按大小、时间、数量）
// 4. 请求日志单独记录
// 5. 同时输出到文件和控制台

// ============================================
// 基本使用
// ============================================

// 1. 初始化日志系统（在程序启动时调用一次）
//    logger.InitLogger()

// 2. 基本日志记录
//    logger.Debug("这是一条调试日志")
//    logger.Info("这是一条信息日志")
//    logger.Warn("这是一条警告日志")
//    logger.Error("这是一条错误日志", logger.LogError(err))
//    logger.Fatal("这是一条致命日志")

// 3. 格式化日志
//    logger.Infof("用户 %s 登录成功，IP: %s", username, ip)
//    logger.Errorf("数据库连接失败: %v", err)

// 4. 结构化日志（键值对）
//    logger.Infow("用户操作",
//        "user_id", 123,
//        "action", "login",
//        "ip", "192.168.1.100",
//    )

// ============================================
// 带字段的日志记录
// ============================================

// 5. 使用字段函数添加结构化数据
//    logger.Info("用户登录",
//        logger.String("username", "test"),
//        logger.Int("user_id", 123),
//        logger.String("ip", "192.168.1.100"),
//    )

// 6. 错误日志
//    err := someFunction()
//    if err != nil {
//        logger.Error("操作失败", logger.LogError(err))
//    }

// 7. 任意类型字段
//    logger.Info("用户信息",
//        logger.Any("user", userObject),
//        logger.Int64("duration", 1234567890),
//        logger.Bool("success", true),
//    )

// ============================================
// 请求日志
// ============================================

// 8. 请求日志通过中间件自动记录
//    在 server.go 中已集成，无需手动调用
//    所有HTTP请求会自动记录到 request.log 文件

// 9. 手动记录请求日志
//    logger.RequestLog("自定义请求日志",
//        logger.String("method", "POST"),
//        logger.String("path", "/api/users"),
//        logger.Int("status", 200),
//    )

// ============================================
// 高级用法
// ============================================

// 10. 获取原始 zap.Logger
//     zapLogger := logger.GetLogger()
//     zapLogger.Info("使用原始logger")

// 11. 获取 SugaredLogger
//     sugarLogger := logger.GetSugarLogger()
//     sugarLogger.Debugf("调试: %v", data)

// 12. 同步日志缓冲区（程序退出前调用）
//     defer logger.Sync()

// 13. 创建带上下文的logger
//     ctxLogger := logger.WithFields(
//         logger.String("request_id", "12345"),
//         logger.String("module", "user"),
//     )
//     ctxLogger.Info("处理用户请求")

// ============================================
// 中间件使用
// ============================================

// 14. 请求日志中间件（已在server.go中集成）
//     router.Use(logger.RequestLoggerMiddleware())

// 15. 恢复中间件（已在server.go中集成）
//     router.Use(logger.RecoveryWithLog())

// 16. 详细请求日志中间件（包含请求体和响应体）
//     router.Use(logger.DetailedRequestLogger())

// ============================================
// 配置说明
// ============================================

// 在 config/app.yaml 中配置：
// log:
//   level: "debug"              # 日志级别: debug, info, warn, error, fatal
//   format: "json"              # 日志格式: json, console
//   output: "both"              # 输出方式: file, console, both
//   file_path: "./logs"         # 日志文件路径
//   file_name: "app.log"        # 日志文件名
//   max_size: 100               # 单个日志文件最大大小（MB）
//   max_backups: 30             # 保留旧文件的最大数量
//   max_age: 7                  # 保留旧文件的最大天数
//   compress: true              # 是否压缩旧文件
//   show_line: true             # 是否显示代码行号
//   request_log: true           # 是否记录请求日志
//   request_log_file: "request.log"  # 请求日志文件名

// ============================================
// 实际使用示例
// ============================================

// 示例1：在Service层使用
/*
func (s *UserService) CreateUser(user *model.User) error {
    logger.Info("开始创建用户",
        logger.String("username", user.Username),
        logger.String("email", user.Email),
    )

    if err := s.repo.Create(user); err != nil {
        logger.Error("创建用户失败",
            logger.String("username", user.Username),
            logger.LogError(err),
        )
        return err
    }

    logger.Info("创建用户成功",
        logger.Uint("user_id", user.ID),
    )
    return nil
}
*/

// 示例2：在Controller层使用
/*
func (c *UserController) GetUser(ctx *gin.Context) {
    id := ctx.Param("id")

    logger.Infow("获取用户信息",
        "user_id", id,
        "client_ip", logger.GetClientIP(ctx),
    )

    user, err := c.svc.GetUserByID(id)
    if err != nil {
        logger.Errorw("获取用户失败",
            "user_id", id,
            "error", err,
        )
        ctx.JSON(500, gin.H{"error": err.Error()})
        return
    }

    logger.Infof("成功获取用户: %s", user.Username)
    ctx.JSON(200, user)
}
*/

// 示例3：在Repository层使用
/*
func (r *UserRepository) FindByEmail(email string) (*model.User, error) {
    logger.Debug("查询用户",
        logger.String("email", email),
    )

    var user model.User
    err := r.db.Where("email = ?", email).First(&user).Error
    if err != nil {
        logger.Warn("用户不存在",
            logger.String("email", email),
            logger.LogError(err),
        )
        return nil, err
    }

    return &user, nil
}
*/
