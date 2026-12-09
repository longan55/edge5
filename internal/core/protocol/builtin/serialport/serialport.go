// Package serialport 提供内置协议共用的串口打开能力。
//
// Windows 下显式使能 RTS/DTR 并关闭流控（见 serialport_windows.go），
// 满足部分 USB↔RS485 转换器需要 RTS 高电平才处于接收态的需要；
// 其他平台沿用 goburrow/serial。
package serialport

import (
	"errors"
	"io"
	"time"
)

// ErrTimeout 串口等待数据超时（未收到任何字节）
var ErrTimeout = errors.New("serial: timeout")

// Config 串口参数
type Config struct {
	Port     string        // 串口名，如 COM1
	BaudRate int           // 波特率
	DataBits int           // 数据位
	StopBits int           // 停止位
	Parity   string        // 校验位：N/E/O
	Timeout  time.Duration // 单次读取等待超时
}

// Open 按配置打开串口
func Open(cfg Config) (io.ReadWriteCloser, error) {
	return open(cfg)
}
