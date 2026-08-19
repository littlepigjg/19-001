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
	var (
		seedFlag   = flag.Bool("seed", false, "当数据为空时注入演示数据")
		configFile = flag.String("config", "", "可选 JSON 配置文件路径")
	)
	flag.Parse()

	cfg, err := config.Load(*configFile)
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
		stats, seeded, err := seed.SeedIfEmpty(st)
		if err != nil {
			logger.Error("注入演示数据失败", "err", err)
			os.Exit(1)
		}
		if seeded {
			logger.Info("演示数据注入完成",
				"stations", stats.Stations,
				"routes", stats.Routes,
				"vehicles", stats.Vehicles,
				"sensors", stats.Sensors,
				"thresholds", stats.Thresholds,
			)
		}
	}

	svcs := service.NewServices(st, cfg.Alert)
	router := handler.NewRouter(svcs, st)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 启动后台告警扫描引擎。
	svcs.Engine.Start(ctx)
	defer svcs.Engine.Stop()

	addr := ":" + cfg.Server.Port
	srv := &http.Server{
		Addr:           addr,
		Handler:        router,
		ReadTimeout:    cfg.Server.ReadTimeout,
		WriteTimeout:   cfg.Server.WriteTimeout,
		IdleTimeout:    cfg.Server.IdleTimeout,
		MaxHeaderBytes: cfg.Server.MaxHeaderBytes,
	}

	go func() {
		logger.Info("http server listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server 启动失败", "err", err)
			cancel()
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("http server 关闭失败", "err", err)
	}
	cancel()
	logger.Info("http server stopped")
}
