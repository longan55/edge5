// Package config 配置文件包
package config

import (
	"log"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

var CONFIG *Config

type Config struct {
	Gateway   GatewayConfig   `mapstructure:"gateway"`
	Server    ServerConfig    `mapstructure:"server"`
	Database  DatabaseConfig  `mapstructure:"database"`
	Cache     CacheConfig     `mapstructure:"cache"`
	MQTT      MQTTConfig      `mapstructure:"mqtt"`
	Log       LogConfig       `mapstructure:"log"`
	Connector ConnectorConfig `mapstructure:"connector"`
	Plugin    PluginConfig    `mapstructure:"plugin"`
	JWT       JWTConfig       `mapstructure:"jwt"`
	Captcha   CaptchaConfig   `mapstructure:"captcha"`
	Serial    SerialConfig    `mapstructure:"serial"`
	NTP       NTPConfig       `mapstructure:"ntp"`
}

// NTPConfig 网络时间协议同步配置
type NTPConfig struct {
	// On 开关，false 时不做任何同步
	On bool `mapstructure:"on"`
	// Server NTP 服务器地址，支持域名/IP。默认国家授时中心 ntp.ntsc.ac.cn
	Server string `mapstructure:"server"`
	// Port UDP 端口，默认 123
	Port int `mapstructure:"port"`
	// Period 同步周期（秒）。默认 86400（24 小时）
	Period int `mapstructure:"period"`
	// Timeout 单次 NTP 查询超时（毫秒）。默认 3000
	Timeout int `mapstructure:"timeout"`
}

type SerialConfig struct {
	Ports map[string]uint `mapstructure:"ports"`
}

func InitConfig(configPath string) *Config {
	if CONFIG != nil {
		return CONFIG
	}

	if configPath == "" {
		configPath = findConfigFile()
	}

	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("failed to read config file: %v", err)
	}

	CONFIG = &Config{}
	if err := viper.Unmarshal(CONFIG); err != nil {
		log.Fatalf("failed to unmarshal config: %v", err)
	}

	setDefaultSerialPorts()
	setDefaultNTP()

	CONFIG.Log.Path, _ = filepath.Abs(CONFIG.Log.Path)
	log.Printf("配置文件: %+v\n", CONFIG)
	return CONFIG
}

func findConfigFile() string {
	candidates := []string{
		"config/config.yaml",
		"./config.yaml",
	}

	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)
		candidates = append([]string{
			filepath.Join(exeDir, "config", "config.yaml"),
			filepath.Join(exeDir, "config.yaml"),
		}, candidates...)
	}

	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	return "config/config.yaml"
}

func setDefaultSerialPorts() {
	if CONFIG.Serial.Ports == nil {
		CONFIG.Serial.Ports = map[string]uint{
			"/dev/ttyS0": 0,
			"/dev/ttyS3": 0,
			"/dev/ttyS4": 0,
			"/dev/ttyS5": 0,
			"/dev/ttyS7": 0,
			"/dev/ttyS8": 0,
			"/dev/ttyS9": 0,
		}
	}
}

func setDefaultNTP() {
	if CONFIG.NTP.Server == "" {
		CONFIG.NTP.Server = "ntp.ntsc.ac.cn"
	}
	if CONFIG.NTP.Port == 0 {
		CONFIG.NTP.Port = 123
	}
	if CONFIG.NTP.Period == 0 {
		CONFIG.NTP.Period = 86400
	}
	if CONFIG.NTP.Timeout == 0 {
		CONFIG.NTP.Timeout = 3000
	}
}
