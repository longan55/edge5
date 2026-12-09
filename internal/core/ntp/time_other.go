//go:build !windows && !linux

package ntp

import (
	"fmt"
	"time"
)

// SetSystemTime 在当前平台未实现系统时钟调整，仅返回错误。
//
// 各平台实现请查阅 time_windows.go / time_linux.go。
func SetSystemTime(t time.Time) error {
	return fmt.Errorf("SetSystemTime: 平台 %s 未实现系统时间调整", time.Now().Location().String())
}
