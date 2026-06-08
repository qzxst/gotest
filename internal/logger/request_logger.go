package logger

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RequestLoggerMiddleware 请求日志中间件
func RequestLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 开始时间
		start := time.Now()

		// 处理请求
		c.Next()

		// 结束时间
		end := time.Now()
		latency := end.Sub(start)

		// 跳过健康检查等路径
		path := c.Request.URL.Path
		if shouldSkipLog(path) {
			return
		}

		// 获取请求信息
		method := c.Request.Method
		statusCode := c.Writer.Status()
		clientIP := GetClientIP(c)
		userAgent := c.Request.UserAgent()
		referer := c.Request.Referer()

		// 获取请求体大小（如果有）
		contentLength := c.Request.ContentLength

		// 记录请求日志
		fields := []zap.Field{
			zap.String("method", method),
			zap.String("path", path),
			zap.Int("status", statusCode),
			zap.String("ip", clientIP),
			zap.String("user_agent", userAgent),
			zap.Duration("latency", latency),
			zap.Int64("content_length", contentLength),
		}

		if referer != "" {
			fields = append(fields, zap.String("referer", referer))
		}

		// 添加错误信息（如果有）
		if len(c.Errors) > 0 {
			fields = append(fields, zap.String("errors", c.Errors.ByType(gin.ErrorTypePrivate).String()))
		}

		// 根据状态码选择日志级别
		if statusCode >= 500 {
			RequestLog("HTTP Request Error", fields...)
		} else if statusCode >= 400 {
			RequestLog("HTTP Request Warning", fields...)
		} else {
			RequestLog("HTTP Request", fields...)
		}

		// 同时输出到应用日志（用于控制台实时查看）
		if statusCode >= 400 {
			Error("Request completed with error", fields...)
		} else {
			Info("Request completed", fields...)
		}
	}
}

// RecoveryWithLog 带日志的恢复中间件
func RecoveryWithLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 检查是否断开了连接
				var brokenPipe bool
				if ne, ok := err.(*net.OpError); ok {
					if se, ok := ne.Err.(*os.SyscallError); ok {
						if strings.Contains(strings.ToLower(se.Error()), "broken pipe") ||
							strings.Contains(strings.ToLower(se.Error()), "connection reset by peer") {
							brokenPipe = true
						}
					}
				}

				// 记录错误日志
				fields := []zap.Field{
					zap.String("method", c.Request.Method),
					zap.String("path", c.Request.URL.Path),
					zap.String("ip", GetClientIP(c)),
					zap.String("user_agent", c.Request.UserAgent()),
					zap.Any("error", err),
				}

				if brokenPipe {
					Warn("Broken pipe connection", fields...)
				} else {
					// 记录堆栈信息
					fields = append(fields, zap.String("stack", string(debug.Stack())))
					Error("Panic recovered", fields...)
				}

				// 如果是断开的管道，直接返回不处理
				if brokenPipe {
					c.Abort()
					return
				}

				// 返回500错误
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"code":    500,
					"message": "Internal Server Error",
				})
			}
		}()

		c.Next()
	}
}

// GetClientIP 获取客户端真实IP
func GetClientIP(c *gin.Context) string {
	// 尝试从 X-Forwarded-For 获取
	xForwardedFor := c.GetHeader("X-Forwarded-For")
	if xForwardedFor != "" {
		// 获取第一个IP
		ips := strings.Split(xForwardedFor, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// 尝试从 X-Real-IP 获取
	xRealIP := c.GetHeader("X-Real-IP")
	if xRealIP != "" {
		return xRealIP
	}

	// 尝试从 X-Forwarded-For 获取
	if ip := c.GetHeader("X-Forwarded-For"); ip != "" {
		return ip
	}

	// 从 RemoteAddr 获取
	if ip, _, err := net.SplitHostPort(strings.TrimSpace(c.Request.RemoteAddr)); err == nil {
		return ip
	}

	return c.ClientIP()
}

// shouldSkipLog 判断是否应该跳过日志记录
func shouldSkipLog(path string) bool {
	// 跳过健康检查和静态资源
	skipPaths := []string{
		"/health",
		"/ping",
		"/favicon.ico",
	}

	for _, skipPath := range skipPaths {
		if path == skipPath {
			return true
		}
	}

	// 跳过静态文件
	staticExts := []string{".css", ".js", ".png", ".jpg", ".jpeg", ".gif", ".ico", ".svg", ".woff", ".ttf"}
	for _, ext := range staticExts {
		if strings.HasSuffix(strings.ToLower(path), ext) {
			return true
		}
	}

	return false
}

// DetailedRequestLogger 详细的请求日志中间件（包含请求体和响应体）
func DetailedRequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 记录请求开始时间
		start := time.Now()

		// 读取请求体
		var reqBody []byte
		if c.Request.Body != nil {
			reqBody, _ = io.ReadAll(c.Request.Body)
			// 重新设置请求体，以便后续中间件可以读取
			c.Request.Body = io.NopCloser(bytes.NewBuffer(reqBody))
		}

		// 创建响应写入器
		bodyWriter := &bodyLogWriter{
			ResponseWriter: c.Writer,
			body:           &strings.Builder{},
		}
		c.Writer = bodyWriter

		// 处理请求
		c.Next()

		// 记录请求日志
		latency := time.Since(start)
		fields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.String("ip", GetClientIP(c)),
			zap.Duration("latency", latency),
			zap.String("query", c.Request.URL.RawQuery),
		}

		// 添加请求体
		if len(reqBody) > 0 && len(reqBody) < 1024 { // 限制大小
			fields = append(fields, zap.String("request_body", string(reqBody)))
		}

		// 添加响应体
		if bodyWriter.body.Len() > 0 && bodyWriter.body.Len() < 1024 {
			fields = append(fields, zap.String("response_body", bodyWriter.body.String()))
		}

		RequestLog("Detailed HTTP Request", fields...)
	}
}

// bodyLogWriter 响应体写入器
type bodyLogWriter struct {
	gin.ResponseWriter
	body *strings.Builder
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}
