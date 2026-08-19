// Package main 是冷链物流温控监控系统的 HTTP 服务入口。
//
// 启动后监听配置端口（默认 8080），提供 RESTful API 与前端静态页面，
// 支持通过 -seed 参数注入演示数据，并在收到 SIGINT/SIGTERM 时优雅关闭。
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
	seedFlag := flag.Bool("seed", false, "首次启动时注入演示数据")
	configFile := flag.String("config", "", "可选的 JSON 配置文件路径")
	flag.Parse()

	cfg, err := config.Load(*configFile)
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

	errCh := make(chan error, 1)
	go func() {
		logger.Info("server starting", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		if err != nil {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		logger.Info("shutdown signal received")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("server shutdown failed", "err", err)
			os.Exit(1)
		}
		svcs.Engine.Stop()
		logger.Info("server stopped")
	}
}
