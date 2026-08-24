package response

import (
	"context"
	"encoding/json"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// Code 业务响应码
type Code int

const (
	CodeOK Code = 0
	CodeErr Code = 1000
	CodeBadRequest Code = 1001
	CodeNotFound Code = 1002
	CodeInternal Code = 1500
)

// Resp 统一响应结构
type Resp struct {
	Code Code `json:"code"`
	Msg string `json:"msg"`
	Data any `json:"data,omitempty"`
}

// JSON 输出 JSON 响应
func JSON(c *app.RequestContext, code Code, msg string, data any) {
	c.JSON(consts.StatusOK, Resp{Code: code, Msg: msg, Data: data})
}

// OK 成功响应
func OK(c *app.RequestContext, data any) {
	JSON(c, CodeOK, "ok", data)
}

// Err 通用错误响应
func Err(c *app.RequestContext, code Code, msg string) {
	JSON(c, code, msg, nil)
}

// MustBindJSON 绑定 JSON 请求体，失败时直接响应并返回 false
func MustBindJSON(c *app.RequestContext, v any) bool {
	raw, err := c.Body()
	if err != nil {
		Err(c, CodeBadRequest, "read body: "+err.Error())
		return false
	}
	if len(raw) == 0 {
		Err(c, CodeBadRequest, "empty body")
		return false
	}
	if err := json.Unmarshal(raw, v); err != nil {
		Err(c, CodeBadRequest, "invalid json: "+err.Error())
		return false
	}
	return true
}

// GetRequestContext 返回 Hertz 内部 ctx（便于中间件使用）
// 注：app.RequestContext 不是 context.Context，本 helper 在 v0.10 中已弃用，
// 业务 handler 直接接收 context.Context 作为第一参数即可。
func GetRequestContext(c context.Context) context.Context { return c }