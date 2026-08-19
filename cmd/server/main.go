// Command server 是冷链物流温控监控系统的服务入口。
//
// 它负责加载配置、初始化存储与业务服务、注册 HTTP 路由，
// 并启动后台告警引擎，最终以优雅关闭的方式退出。
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"coldchain/internal/config"
	"coldchain/internal/handler"
	"coldchain/internal/seed"
	"coldchain/internal/service"
	"coldchain/internal/store"
	"coldchain/pkg/logger"
)

func main() {
	var (
		configPath string
		seedData   bool
	)
	flag.StringVar(&configPath, "config", "", "配置文件路径（可选，环境变量优先）")
	flag.BoolVar(&seedData, "seed", false, "启动时注入演示数据（仅当数据为空时）")
	flag.Parse()

	// 加载配置。
	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config failed: %v\n", err)
		os.Exit(1)
	}

	// 初始化结构化日志。
	if err := logger.Init(cfg.Log.Level, cfg.Log.Format, cfg.Log.Output); err != nil {
		fmt.Fprintf(os.Stderr, "init logger failed: %v\n", err)
		os.Exit(1)
	}

	// 初始化本地 JSON 存储。
	st, err := store.NewJSONStore(cfg.Data.Dir)
	if err != nil {
		logger.Error("init store failed", "err", err)
		os.Exit(1)
	}

	// 可选：注入演示数据。
	if seedData {
		if _, seeded, err := seed.SeedIfEmpty(st); err != nil {
			logger.Error("seed demo data failed", "err", err)
			os.Exit(1)
		} else if seeded {
			logger.Info("demo data seeded successfully")
		}
	}

	// 组装业务服务与路由。
	svcs := service.NewServices(st, cfg.Alert)
	router := handler.NewRouter(svcs, st)

	server := &http.Server{
		Addr:           ":" + cfg.Server.Port,
		Handler:        router,
		ReadTimeout:    cfg.Server.ReadTimeout,
		WriteTimeout:   cfg.Server.WriteTimeout,
		IdleTimeout:    cfg.Server.IdleTimeout,
		MaxHeaderBytes: cfg.Server.MaxHeaderBytes,
	}

	// 启动后台告警引擎。
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svcs.Engine.Start(ctx)

	// 在独立协程中启动 HTTP 服务。
	errCh := make(chan error, 1)
	go func() {
		logger.Info("server listening", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	// 监听退出信号。
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		logger.Info("shutdown signal received", "signal", sig.String())
	case err := <-errCh:
		logger.Error("server error", "err", err)
	}

	// 优雅关闭：先停止后台引擎，再关闭 HTTP 服务。
	cancel()
	svcs.Engine.Stop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "err", err)
	}
	logger.Info("server exited")
}
