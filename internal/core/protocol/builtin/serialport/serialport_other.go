//go:build !windows

// 非 Windows 平台串口：沿用 goburrow/serial（Linux termios 使用 CLOCAL 忽略
// 调制解调器控制线，自动收发方向的 RS485 转换器无需 RTS 控制）。
package serialport

import (
	"io"

	"github.com/goburrow/serial"
)

func open(cfg Config) (io.ReadWriteCloser, error) {
	p, err := serial.Open(&serial.Config{
		Address:  cfg.Port,
		BaudRate: cfg.BaudRate,
		DataBits: cfg.DataBits,
		StopBits: cfg.StopBits,
		Parity:   cfg.Parity,
		Timeout:  cfg.Timeout,
	})
	if err != nil {
		return nil, err
	}
	return p, nil
}
