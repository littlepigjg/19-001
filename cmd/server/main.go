// Package main 是冷链物流温控监控系统的 HTTP 服务入口。
//
// 它负责加载配置、初始化存储、装配各领域服务与 HTTP 路由，
// 启动后台告警扫描引擎，并在收到 SIGINT / SIGTERM 时优雅关闭。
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

	cfg, err := config.Load("")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if err := logger.Init(cfg.Log.Level, cfg.Log.Format, cfg.Log.Output); err != nil {
		log.Fatalf("init logger: %v", err)
	}

	st, err := store.NewJSONStore(cfg.Data.Dir)
	if err != nil {
		log.Fatalf("init store: %v", err)
	}

	if *seedFlag {
		if _, seeded, err := seed.SeedIfEmpty(st); err != nil {
			log.Fatalf("seed demo data: %v", err)
		} else if seeded {
			logger.Info("demo data seeded")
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

	// 启动后台告警扫描引擎，使用一个可取消的上下文。
	engineCtx, cancelEngine := context.WithCancel(context.Background())
	defer cancelEngine()
	svcs.Engine.Start(engineCtx)

	// 监听系统关闭信号。
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		logger.Info("shutdown signal received")

		// 优雅关闭：先取消引擎上下文并停止告警引擎，等待其退出。
		cancelEngine()
		svcs.Engine.Stop()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("http server shutdown failed", "err", err)
		}
	}()

	logger.Info("http server listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen: %v", err)
	}
}
