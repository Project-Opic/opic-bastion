// Package mcpserver —— opic-techbase 的 MCP(Model Context Protocol)服务端。
//
// 定位:独立进程,复用 internal/service 层,把管理控制台能力以「面向任务」的工具形式
// 暴露给外部 Agent 调用。设计约束见 docs/MCP-EVALUATION.md:
//
//   - 传输:Streamable HTTP,Stateless 模式(每个 POST 自包含,Bearer 令牌随请求携带);
//   - 认证:复用主服务的本地 JWT(解析 + 吊销黑名单 + 账号状态/会话代际校验),
//     通过后把用户写入 request context(service.CtxUserID),工具内经 service.FromCtx 取;
//   - 授权:每个工具声明所需权限码,执行前用 service.HasPermission 校验,不满足直接报错,
//     不触达 service 层;
//   - 审计:T1/T2 写操作统一落审计,action 加 MCP: 前缀,便于与人工操作区分;
//   - 输出:返回结构化 DTO 而非原始 DB 行,控制 token 占用并收敛注入面。
package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"gitcode.com/opic-ontology/opic-techbase/internal/pkg/auth"
	"gitcode.com/opic-ontology/opic-techbase/internal/service"
	"gitcode.com/opic-ontology/opic-techbase/pkg/token"
)

// AuthMiddleware 校验 Bearer JWT 并把当前用户注入 request context。
// 与 middleware.LoginRequired 保持同一口径:令牌有效 + 未吊销 + 账号启用 + 会话代际匹配。
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			http.Error(w, "missing bearer token", http.StatusUnauthorized)
			return
		}
		tok := strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
		claims, err := auth.ParseLocalToken(tok)
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}
		if token.Revoked(claims.ID) {
			http.Error(w, "token revoked", http.StatusUnauthorized)
			return
		}
		u, err := service.GetUser(claims.UserID)
		if err != nil || u == nil || service.Int(u["status"]) != 1 ||
			service.Int(u["session_epoch"]) != claims.Epoch {
			http.Error(w, "account disabled or session expired", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), service.CtxUserID, claims.UserID)
		ctx = context.WithValue(ctx, service.CtxUsername, claims.Username)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// errNoAuth 未认证(上下文里没有用户)。
var errNoAuth = errors.New("未认证：请求缺少有效的 Bearer 令牌")

// addTool 注册一个带鉴权的工具。
//
// perm 为空表示「登录即可」;非空则执行前用 service.HasPermission 校验。
// 处理器返回的 error 会转成 MCP 错误结果,不会泄露内部细节(调用方自行控制文案)。
func addTool[In, Out any](s *mcpsdk.Server, t *mcpsdk.Tool, perm string,
	fn func(ctx context.Context, u service.UserInfo, in In) (Out, error)) {
	mcpsdk.AddTool(s, t, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in In) (*mcpsdk.CallToolResult, Out, error) {
		var zero Out
		u := service.FromCtx(ctx)
		if u.ID == 0 {
			return nil, zero, errNoAuth
		}
		if perm != "" {
			ok, err := service.HasPermission(nil, u.ID, perm)
			if err != nil || !ok {
				return nil, zero, fmt.Errorf("权限不足：需要 %s", perm)
			}
		}
		out, err := fn(ctx, u, in)
		if err != nil {
			return nil, zero, err
		}
		return nil, out, nil
	})
}

// Audit 写 MCP 来源的操作审计(action 统一加 MCP: 前缀)。
func Audit(u service.UserInfo, action, detail string) {
	service.WriteAudit(nil, u.ID, u.Username, "MCP:"+action, detail)
}
