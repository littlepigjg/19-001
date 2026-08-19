// Package main 是冷链物流温控监控系统的 HTTP 服务入口。
//
// 它负责加载配置、初始化存储与服务、注册路由、启动后台告警扫描引擎，
// 并监听 SIGINT / SIGTERM 实现优雅关闭。
package main

import (
	"context"
	"errors"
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
	seedFlag := flag.Bool("seed", false, "若数据为空则注入演示数据")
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

	srv := &http.Server{
		Addr:           ":" + cfg.Server.Port,
		Handler:        router,
		ReadTimeout:    cfg.Server.ReadTimeout,
		WriteTimeout:   cfg.Server.WriteTimeout,
		IdleTimeout:    cfg.Server.IdleTimeout,
		MaxHeaderBytes: cfg.Server.MaxHeaderBytes,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	svcs.Engine.Start(ctx)

	go func() {
		logger.Info("server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "err", err)
	}
	svcs.Engine.Stop()
	logger.Info("server stopped")
}
