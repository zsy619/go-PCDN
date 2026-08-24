package middleware

import (
	"context"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gopcdn/backend/internal/pkg/logger"
	"github.com/gopcdn/backend/internal/pkg/response"
	"go.uber.org/zap"
)

// Logger 请求日志中间件
func Logger() app.HandlerFunc {
	return func(c context.Context, ctx *app.RequestContext) {
		start := time.Now()
		ctx.Next(c)
		latency := time.Since(start)
		logger.L.Info("http",
			zap.String("method", string(ctx.Method())),
			zap.String("path", string(ctx.Path())),
			zap.Int("status", ctx.Response.StatusCode()),
			zap.Duration("latency", latency),
			zap.String("ip", ctx.ClientIP()),
		)
	}
}

// AuthToken 简易 token 鉴权（header X-PCDN-Token）
// 校验失败时直接响应并不调用 Next，等同于中止后续中间件
func AuthToken(expected string) app.HandlerFunc {
	return func(c context.Context, ctx *app.RequestContext) {
		token := string(ctx.GetHeader("X-PCDN-Token"))
		if token == "" || token != expected {
			response.Err(ctx, response.CodeBadRequest, "invalid or missing token")
			return
		}
		ctx.Next(c)
	}
}

// Recovery panic 恢复
func Recovery() app.HandlerFunc {
	return func(c context.Context, ctx *app.RequestContext) {
		defer func() {
			if r := recover(); r != nil {
				logger.L.Error("panic", zap.Any("err", r))
				response.Err(ctx, response.CodeInternal, "internal error")
			}
	}()
		ctx.Next(c)
	}
}
