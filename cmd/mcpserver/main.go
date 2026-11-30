// cmd/mcpserver —— opic-techbase MCP 服务端组合根。
//
// 独立进程,与 cmd/techbase(主服务)共享同一套 store / service 层:
//   - 主服务暴露 REST + 前端;
//   - 本进程暴露 MCP(Streamable HTTP),供外部 Agent 以「工具」方式调用同一套能力。
//
// 装配顺序:配置 → 日志 → Redis(可选) → PostgreSQL(goose 迁移) → AI 配置表 → 本体/种子
// → MCP HTTP(/mcp 需 Bearer 令牌;/health 免鉴权)。
//
// 不启动:监控调度器、Temporal worker、前端静态托管——这些由主服务负责,
// 避免两个进程重复采样指标或重复消费任务队列。
package main

import (
	"context"
	"flag"
	"net/http"
	"os"
	"strings"
	"time"

	"gitcode.com/opic-ontology/opic-techbase/internal/config"
	"gitcode.com/opic-ontology/opic-techbase/internal/mcpserver"
	"gitcode.com/opic-ontology/opic-techbase/internal/pkg/ontology"
	"gitcode.com/opic-ontology/opic-techbase/internal/service"
	"gitcode.com/opic-ontology/opic-techbase/internal/store"
	"gitcode.com/opic-ontology/opic-techbase/pkg/graceful"
	"gitcode.com/opic-ontology/opic-techbase/pkg/llmcfg"
	"gitcode.com/opic-ontology/opic-techbase/pkg/logger"
	"gitcode.com/opic-ontology/opic-techbase/pkg/redisx"
)

func main() {
	cfgPath := flag.String("config", "", "配置文件路径(默认 ./configs/config.yml)")
	flag.Parse()

	config.Init(*cfgPath)
	_ = logger.InitLogger(config.Config.Log.Level, config.Config.Log.Output, config.Config.Log.Dir)

	// Redis(可选):令牌吊销黑名单查询需要;未启用时 token 包静默降级
	if config.Config.Redis.Enabled {
		if err := redisx.Init(true, config.Config.Redis.Host, config.Config.Redis.Port,
			config.Config.Redis.Password, config.Config.Redis.DB); err != nil {
			logger.Warnf("redis 初始化失败,令牌吊销校验降级: %v", err)
		}
	}

	// PostgreSQL(含 goose 迁移;与主服务同一 schema,幂等)
	if err := store.Open(); err != nil {
		logger.Fatalf("[致命] %v", err)
	}
	if err := llmcfg.EnsureTable(); err != nil {
		logger.Warnf("ai_model_config 建表失败: %v", err)
	}
	if err := llmcfg.EnsureAccountsTable(); err != nil {
		logger.Warnf("ai_provider_account 建表失败: %v", err)
	}

	ontology.Load()
	if err := service.EnsureSeed(); err != nil {
		logger.Fatalf("[致命] 种子数据失败: %v", err)
	}

	addr := ":" + mcpPort()
	srv := &http.Server{
		Addr:              addr,
		Handler:           mcpserver.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	sd := graceful.New(15 * time.Second)
	sd.Register("http", func(ctx context.Context) error { return srv.Shutdown(ctx) })
	sd.Register("redis", func(ctx context.Context) error { redisx.Close(); return nil })

	go func() {
		logger.Infof("opic-techbase MCP server listening %s (/mcp)", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("MCP HTTP 服务退出: %v", err)
		}
	}()

	sd.WaitAndShutdown()
	logger.Infof("opic-techbase MCP server 已优雅退出")
}

// mcpPort MCP 服务端口:默认 9681,避免与主服务 9680 冲突。
func mcpPort() string {
	if v := strings.TrimSpace(os.Getenv("MCP_PORT")); v != "" {
		return v
	}
	return "9681"
}
