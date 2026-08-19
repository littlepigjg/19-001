// Package main 是冷链物流温控监控系统的 HTTP 服务入口。
//
// 负责加载配置、初始化存储与各领域服务、注册路由，
// 启动后台告警扫描引擎，并在收到终止信号后优雅关闭。
package main

import (
	"context"
	"flag"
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
	seedFlag := flag.Bool("seed", false, "当数据为空时注入演示数据")
	flag.Parse()

	cfg, err := config.Load("")
	if err != nil {
		logger.Error("load config failed", "err", err)
		os.Exit(1)
	}

	if err := logger.Init(cfg.Log.Level, cfg.Log.Format, cfg.Log.Output); err != nil {
		logger.Error("init logger failed", "err", err)
		os.Exit(1)
	}

	st, err := store.NewJSONStore(cfg.Data.Dir)
	if err != nil {
		logger.Error("init store failed", "err", err)
		os.Exit(1)
	}

	if *seedFlag {
		if _, _, err := seed.SeedIfEmpty(st); err != nil {
			logger.Error("seed data failed", "err", err)
			os.Exit(1)
		}
	}

	svcs := service.NewServices(st, cfg.Alert)
	router := handler.NewRouter(svcs, st)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	svcs.Engine.Start(ctx)

	srv := &http.Server{
		Addr:           ":" + cfg.Server.Port,
		Handler:        router,
		ReadTimeout:    cfg.Server.ReadTimeout,
		WriteTimeout:   cfg.Server.WriteTimeout,
		IdleTimeout:    cfg.Server.IdleTimeout,
		MaxHeaderBytes: cfg.Server.MaxHeaderBytes,
	}

	go func() {
		logger.Info("server started", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "err", err)
			cancel()
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown failed", "err", err)
	}
	svcs.Engine.Stop()
	logger.Info("server stopped")
}
