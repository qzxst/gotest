package middleware

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func LoggerToFileMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 记录请求开始时间
		startTime := time.Now()

		// 2. 🌟 核心：在业务执行前，主动触发 Form 表单解析
		// Gin 内部会自动缓存解析后的表单数据，后续的 c.ShouldBind 依然能正常拿到数据
		_ = c.Request.ParseForm()

		// 获取所有的 Form 表单键值对
		formParams := c.Request.PostForm

		var formStr string
		if len(formParams) > 0 {
			// 将表单数据转为紧凑的 JSON 字符串以便在单行日志中记录
			formBytes, _ := json.Marshal(formParams)
			formStr = string(formBytes)
		} else {
			formStr = "{}"
		}

		// 3. 放行，执行后续业务逻辑
		c.Next()

		// 4. 业务执行完毕，计算耗时并组装日志
		endTime := time.Now()
		latency := endTime.Sub(startTime)

		// 收集元数据
		timeStamp := endTime.Format("2006-01-02 15:04:05") // 建议使用更易读的本地时间格式
		method := c.Request.Method
		path := c.Request.URL.Path
		proto := c.Request.Proto
		statusCode := c.Writer.Status()
		clientIP := c.ClientIP()
		errMessage := c.Errors.ByType(gin.ErrorTypePrivate).String()

		// 5. 🌟 按照标准格式拼接，并把 Form 数据追加进去
		logLine := fmt.Sprintf("[%s] %s | %d | %s | %s | %s | %s | Form: %s | Error: %s\n",
			timeStamp,
			clientIP,
			statusCode,
			latency.String(),
			method,
			path,
			proto,
			formStr, // 这里就是你想要的 Form 提交的数据
			errMessage,
		)

		// 6. 输出日志 (根据你的需求，可以直接 fmt.Print、写文件或者传给 logrus/zap)
		fmt.Print(logLine)
	}
}
