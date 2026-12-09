//go:build windows

package ntp

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32          = syscall.NewLazyDLL("kernel32.dll")
	procSetSystemTime = kernel32.NewProc("SetSystemTime")
)

// SetSystemTime 调整 Windows 系统时钟（UTC）
//
// 需要进程持有 SE_SYSTEMTIME_NAME 特权。普通用户账户调用会返回
// ERROR_ACCESS_DENIED (errno=5)，这是预期行为，调用方应记录日志而非 panic。
func SetSystemTime(t time.Time) error {
	// SetSystemTime 要求 UTC 时间
	utc := t.UTC()

	st := &windows.Systemtime{
		Year:         uint16(utc.Year()),
		Month:        uint16(utc.Month()),
		DayOfWeek:    uint16(utc.Weekday()),
		Day:          uint16(utc.Day()),
		Hour:         uint16(utc.Hour()),
		Minute:       uint16(utc.Minute()),
		Second:       uint16(utc.Second()),
		Milliseconds: uint16(utc.Nanosecond() / int(time.Millisecond)),
	}

	r, _, errno := procSetSystemTime.Call(uintptr(unsafe.Pointer(st)))
	if r == 0 {
		if errno == syscall.EACCES {
			return fmt.Errorf("SetSystemTime: 访问被拒绝（可能缺少 SE_SYSTEMTIME_NAME 特权）")
		}
		return fmt.Errorf("SetSystemTime: %s", errno.Error())
	}
	return nil
}
