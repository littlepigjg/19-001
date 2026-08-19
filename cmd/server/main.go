// Package main 是冷链物流温控监控系统的入口。
//
// 负责加载配置、初始化日志与存储、组装业务服务与 HTTP 路由，
// 启动后台告警扫描引擎，并在收到 SIGINT/SIGTERM 时优雅关闭。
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
	seedFlag := flag.Bool("seed", false, "首次启动时注入演示数据（站点/线路/车辆/传感器/阈值规则）")
	flag.Parse()

	// 加载配置：环境变量优先，其次为可选的 JSON 配置文件。
	cfg, err := config.Load("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		os.Exit(1)
	}

	// 初始化全局结构化日志。
	if err := logger.Init(cfg.Log.Level, cfg.Log.Format, cfg.Log.Output); err != nil {
		fmt.Fprintf(os.Stderr, "初始化日志失败: %v\n", err)
		os.Exit(1)
	}

	// 创建本地 JSON 存储。
	st, err := store.NewJSONStore(cfg.Data.Dir)
	if err != nil {
		logger.Error("创建存储失败", "err", err)
		os.Exit(1)
	}

	// 可选：首次启动时注入演示数据。
	if *seedFlag {
		if _, _, err := seed.SeedIfEmpty(st); err != nil {
			logger.Error("注入演示数据失败", "err", err)
			os.Exit(1)
		}
	}

	// 组装业务服务与 HTTP 路由。
	svcs := service.NewServices(st, cfg.Alert)
	router := handler.NewRouter(svcs, st)

	// 启动后台告警扫描引擎。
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
		logger.Info("服务已启动", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("服务运行出错", "err", err)
			cancel()
		}
	}()

	// 监听退出信号，执行优雅关闭。
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("收到退出信号，开始优雅关闭")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("服务关闭失败", "err", err)
	}
	svcs.Engine.Stop()
	cancel()
	logger.Info("服务已停止")
}
