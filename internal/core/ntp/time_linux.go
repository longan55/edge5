//go:build linux

package ntp

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

// SetSystemTime 调整 Linux 系统时钟（CLOCK_REALTIME）
//
// 需要 CAP_SYS_TIME 能力。若以普通用户运行会返回 EPERM。
func SetSystemTime(t time.Time) error {
	utc := t.UTC()
	var ts syscall.Timespec
	ts.Sec = utc.Unix()
	ts.Nsec = int64(utc.Nanosecond())

	// CLOCK_REALTIME = 0
	_, _, errno := syscall.Syscall(syscall.SYS_CLOCK_SETTIME, 0, uintptr(unsafe.Pointer(&ts)), 0)
	if errno != 0 {
		return fmt.Errorf("clock_settime(CLOCK_REALTIME) 失败: %s", errno.Error())
	}
	return nil
}
