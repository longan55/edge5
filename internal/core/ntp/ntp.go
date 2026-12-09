// Package ntp 基于 github.com/beevik/ntp 实现的网络时间同步。
//
// 启动时同步一次，之后按配置周期定时同步。仅当本地时钟与 NTP 的偏移
// 绝对值超过 1s 时才真正调用系统 API 调整时间（避免无谓的系统调用）。
//
// Windows 下调用 SetSystemTime 需要 SE_SYSTEMTIME_NAME 特权，Linux 下需要
// CAP_SYS_TIME。在没有权限的账户下 SetSystemTime 会失败，此时仅记录偏移量
// 供参考，不影响程序正常运行。
package ntp

import (
	"context"
	"fmt"
	"time"

	ntplib "github.com/beevik/ntp"
	"go.uber.org/zap"
)

// SyncConfig 单次同步参数
type SyncConfig struct {
	Server  string        // NTP 服务器（域名或 IP）
	Port    int           // UDP 端口，0 表示默认 123
	Timeout time.Duration // 单次查询超时，0 表示 5s
}

// SyncOnce 执行一次 NTP 查询并返回本地时钟与 NTP 的偏移量
// 正数表示本地时钟比 NTP 慢，需要往前拨。
func SyncOnce(ctx context.Context, cfg SyncConfig) (offset time.Duration, err error) {
	if cfg.Port == 0 {
		cfg.Port = 123
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 5 * time.Second
	}

	// beevik/ntp 仅接受 host:port 格式；Port 为 123 时直接省略端口
	host := cfg.Server
	if cfg.Port != 123 {
		host = fmt.Sprintf("%s:%d", cfg.Server, cfg.Port)
	}

	resp, err := ntplib.QueryWithOptions(host, ntplib.QueryOptions{
		Timeout: cfg.Timeout,
	})
	if err != nil {
		return 0, fmt.Errorf("NTP 查询 %s 失败: %w", cfg.Server, err)
	}

	return resp.ClockOffset, nil
}

// Start 启动 NTP 定时同步任务。返回一个 CancelFunc，调用后定时 goroutine 会
// 在当前 ticker 轮次结束或下一轮前退出（最长一个 tick 周期 + 一次 NTP 查询时间）。
//
// 启动时先异步执行一次 SyncOnce，之后每隔 period 秒执行一次。若 period <= 0
// 则使用默认 86400（24h）。offsetThreshold 为触发系统调时的偏移阈值，
// 默认 1 * time.Second。
func Start(ctx context.Context, cfg SyncConfig, period time.Duration, offsetThreshold time.Duration, logger *zap.Logger) context.CancelFunc {
	if period <= 0 {
		period = 24 * time.Hour
	}
	if offsetThreshold <= 0 {
		offsetThreshold = time.Second
	}

	child, cancel := context.WithCancel(ctx)

	runOnce := func() {
		offset, err := SyncOnce(child, cfg)
		if err != nil {
			if logger != nil {
				logger.Warn("NTP 时间同步失败",
					zap.String("server", cfg.Server),
					zap.Error(err))
			}
			return
		}
		absOffset := offset
		if absOffset < 0 {
			absOffset = -absOffset
		}
		if absOffset < offsetThreshold {
			if logger != nil {
				logger.Info("NTP 时间偏移在阈值内，跳过系统调时",
					zap.String("server", cfg.Server),
					zap.Duration("offset", offset),
					zap.Duration("threshold", offsetThreshold))
			}
			return
		}

		newTime := time.Now().Add(offset)
		if err := SetSystemTime(newTime); err != nil {
			if logger != nil {
				logger.Warn("NTP 时间同步：系统调时失败（可能缺少权限）",
					zap.String("server", cfg.Server),
					zap.Duration("offset", offset),
					zap.Error(err))
			}
			return
		}
		if logger != nil {
			logger.Info("NTP 时间同步成功",
				zap.String("server", cfg.Server),
				zap.Duration("offset", offset),
				zap.Time("adjusted_to", newTime))
		}
	}

	// 首次启动：异步同步一次（不阻塞 main 流程）
	go runOnce()

	// 定时循环
	go func() {
		ticker := time.NewTicker(period)
		defer ticker.Stop()
		for {
			select {
			case <-child.Done():
				if logger != nil {
					logger.Info("NTP 定时同步已停止",
						zap.String("server", cfg.Server))
				}
				return
			case <-ticker.C:
				runOnce()
			}
		}
	}()

	return cancel
}
