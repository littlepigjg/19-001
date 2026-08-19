package main

import (
	"context"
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
	seedFlag := flag.Bool("seed", false, "仅当数据为空时注入演示数据")
	flag.Parse()

	cfg, err := config.Load("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		os.Exit(1)
	}

	if err := logger.Init(cfg.Log.Level, cfg.Log.Format, cfg.Log.Output); err != nil {
		fmt.Fprintf(os.Stderr, "初始化日志失败: %v\n", err)
		os.Exit(1)
	}

	st, err := store.NewJSONStore(cfg.Data.Dir)
	if err != nil {
		logger.Error("初始化存储失败", "err", err)
		os.Exit(1)
	}

	if *seedFlag {
		if _, _, err := seed.SeedIfEmpty(st); err != nil {
			logger.Error("注入演示数据失败", "err", err)
			os.Exit(1)
		}
	}

	svcs := service.NewServices(st, cfg.Alert)
	router := handler.NewRouter(svcs, st)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	svcs.Engine.Start(ctx)
	defer svcs.Engine.Stop()

	srv := &http.Server{
		Addr:           ":" + cfg.Server.Port,
		Handler:        router,
		ReadTimeout:    cfg.Server.ReadTimeout,
		WriteTimeout:   cfg.Server.WriteTimeout,
		IdleTimeout:    cfg.Server.IdleTimeout,
		MaxHeaderBytes: cfg.Server.MaxHeaderBytes,
	}

	go func() {
		logger.Info("http server started", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server error", "err", err)
			cancel()
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown error", "err", err)
	}
	logger.Info("server stopped")
}
