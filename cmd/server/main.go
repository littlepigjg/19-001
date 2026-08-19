// Command server 是冷链物流温控监控系统的 HTTP 服务入口。
package main

import (
	"context"
	"flag"
	"log"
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
	flag.Parse()

	cfg := config.Default()
	if err := logger.Init(cfg.Log.Level, cfg.Log.Format, cfg.Log.Output); err != nil {
		log.Fatalf("初始化日志失败: %v", err)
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

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	svcs.Engine.Start(ctx)

	go func() {
		logger.Info("server listening", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	svcs.Engine.Stop()
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
}
