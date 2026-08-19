package service

import (
	"context"
	"sync"
	"time"

	"coldchain/internal/config"
	"coldchain/internal/model"
	"coldchain/internal/store"
	"coldchain/pkg/logger"
)

// AlertEngine 是后台告警扫描引擎。
//
// 它周期性扫描运输中的订单及其最近上报的温度记录，
// 对越界且尚未生成告警的记录补建告警，形成与实时上报路径互补的兜底机制。
type AlertEngine struct {
	store     *store.JSONStore
	evaluator *AlarmEvaluator
	interval  time.Duration
	lookback  time.Duration
	enabled   bool

	stopCh   chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
	log      *logger.Logger
}

// NewAlertEngine 创建告警扫描引擎。
func NewAlertEngine(st *store.JSONStore, evaluator *AlarmEvaluator, cfg config.AlertConfig) *AlertEngine {
	return &AlertEngine{
		store:     st,
		evaluator: evaluator,
		interval:  cfg.Interval,
		lookback:  cfg.LookbackWindow,
		enabled:   cfg.Enabled,
		stopCh:    make(chan struct{}),
		log:       logger.WithField("component", "alert_engine"),
	}
}

// Start 启动后台扫描协程。若引擎被禁用则不启动。
func (e *AlertEngine) Start(ctx context.Context) {
	if !e.enabled {
		e.log.Info("alert engine disabled")
		return
	}
	e.wg.Add(1)
	go e.run(ctx)
	e.log.Info("alert engine started", "interval", e.interval.String())
}

// run 是后台扫描协程主体，通过 select 响应停止信号与定时器。
func (e *AlertEngine) run(ctx context.Context) {
	defer e.wg.Done()
	ticker := time.NewTicker(e.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			e.log.Info("alert engine context cancelled")
			return
		case <-e.stopCh:
			e.log.Info("alert engine stop signal received")
			return
		case <-ticker.C:
			e.scan(ctx)
		}
	}
}

// scan 执行一轮扫描，为越界记录补建告警。
func (e *AlertEngine) scan(ctx context.Context) {
	orders, err := e.store.ListOrdersByStatus(model.OrderStatusInTransit)
	if err != nil {
		e.log.CtxError(ctx, "list in transit orders failed", "err", err)
		return
	}
	since := time.Now().Add(-e.lookback)
	records, err := e.store.ListTemperatureRecordsSince(since)
	if err != nil {
		e.log.CtxError(ctx, "list temperature records failed", "err", err)
		return
	}
	openAlarms, _ := e.store.ListOpenAlarms()

	for _, rec := range records {
		if ctx.Err() != nil {
			return
		}
		for _, order := range orders {
			if order.ID != rec.OrderID {
				continue
			}
			if alreadyAlarmed(openAlarms, rec.ID) {
				break
			}
			alarm, triggered := e.evaluator.Evaluate(order, rec)
			if triggered {
				if err := e.store.CreateAlarm(alarm); err != nil {
					e.log.CtxError(ctx, "create alarm failed", "err", err)
				}
			}
			break
		}
	}
}

// alreadyAlarmed 判断某温度记录是否已存在未处理告警。
func alreadyAlarmed(alarms []*model.Alarm, recordID string) bool {
	for _, a := range alarms {
		if a.RecordID == recordID {
			return true
		}
	}
	return false
}

// Stop 优雅停止后台扫描协程，等待其退出。
//
// 通过关闭 stopCh 向 run 协程发送停止信号，并阻塞等待其退出，
// 保证关闭后不残留后台 goroutine 与相关资源。
func (e *AlertEngine) Stop() {
	e.stopOnce.Do(func() {
		close(e.stopCh)
	})
	e.wg.Wait()
	e.log.Info("alert engine stopped")
}
