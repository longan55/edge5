package main

import (
	"context"
	"edge5/config"
	"edge5/global"
	"edge5/internal/core/cache"
	"edge5/internal/core/connector"
	"edge5/internal/core/ntp"
	"edge5/internal/core/protocol"
	"edge5/internal/core/protocol/builtin"
	_ "edge5/internal/core/protocol/builtin"
	_ "edge5/internal/core/protocol/builtin/a1eprotocol"
	_ "edge5/internal/core/protocol/builtin/delta"
	_ "edge5/internal/core/protocol/builtin/inovance"
	_ "edge5/internal/core/protocol/builtin/mcprotocol"
	_ "edge5/internal/core/protocol/builtin/melsecfx"
	_ "edge5/internal/core/protocol/builtin/mitcncprotocol"
	_ "edge5/internal/core/protocol/builtin/modbusrtu"
	_ "edge5/internal/core/protocol/builtin/panasonic"
	_ "edge5/internal/core/protocol/builtin/s7"
	"edge5/internal/model"
	"edge5/internal/repository"
	"edge5/internal/router"
	"edge5/internal/service"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
)

var version = "v0.0.1_2609201642"

func main() {
	if err := run(); err != nil {
		global.Logger.Fatal("程序启动失败", zap.Error(err))
	}
}

func run() error {
	config.InitConfig("")

	global.InitLogger()
	global.Logger.Info("Edge5 版本: %s", zap.String("version", version))
	global.Logger.Info("Edge5 网关框架启动中...")

	global.MyProcess = &global.Process{}

	if err := global.InitDatabase(); err != nil {
		return fmt.Errorf("初始化数据库失败: %w", err)
	}

	if err := autoMigrate(); err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}

	initDefaultTopics()

	if err := initCache(); err != nil {
		global.Logger.Warn("初始化缓存失败，将跳过缓存（联调模式）", zap.Error(err))
		global.CacheDB = nil
	}

	initConnector()

	if err := initPlugin(); err != nil {
		global.Logger.Warn("协议系统初始化失败", zap.Error(err))
	}

	initNTP()

	if err := initMQTT(); err != nil {
		global.Logger.Warn("MQTT初始化失败，将稍后重试", zap.Error(err))
	}

	if global.MQTTClient != nil {
		global.MQTTClient.SetOnConnectCallback(func() {
			global.Logger.Info("MQTT重连成功，开始上报缓存数据")
			scheduler := service.GetTaskScheduler()
			if scheduler != nil {
				scheduler.FlushAllCache()
			}
		})
	}

	service.NewMessageBuilder(global.Logger)

	startMQTTBusiness()

	service.TestDeviceConnections()

	r := router.SetupRouter(config.CONFIG.Server.Mode)

	service.StartAllTasks()

	srv := &http.Server{
		Addr:           fmt.Sprintf("%s:%d", config.CONFIG.Server.Host, config.CONFIG.Server.Port),
		Handler:        r,
		ReadTimeout:    30 * time.Second,
		WriteTimeout:   30 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	go func() {
		global.Logger.Info(fmt.Sprintf("HTTP服务启动: http://%s:%d", config.CONFIG.Server.Host, config.CONFIG.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			global.Logger.Error("HTTP服务错误", zap.Error(err))
		}
	}()

	global.RegisterQuitTask(func() error {
		global.Logger.Info("关闭HTTP服务...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(ctx)
	}, "关闭HTTP服务", 1)

	waitForSignal()

	global.Logger.Info("程序退出中...")
	protocol.Shutdown(global.Logger)
	global.BeforeExit()
	global.Logger.Info("程序已退出")

	return nil
}

func autoMigrate() error {
	return global.DB.AutoMigrate(
		&model.User{},
		&model.Role{},
		&model.Menu{},
		&model.LoginLog{},
		&model.MQTTConfig{},
		&model.Device{},
		&model.DeviceStatus{},
		&model.ProtocolRegistry{},
		&model.MQTTConfig{},
		&model.MQTTTopicTemplate{},
		&model.MQTTTopicConfig{},
	)
}

func initDefaultTopics() {
	// 按 key 补插缺失的默认主题模板：新库全部插入，老库仅补齐新增 key，
	// 已存在（含用户已修改）的模板不覆盖，保证“默认支持且可在 MQTT 主题页面更新”。
	defaults := repository.GetDefaultTopics()
	inserted := 0
	for _, t := range defaults {
		var cnt int64
		global.DB.Model(&model.MQTTTopicTemplate{}).Where("key = ?", t.Key).Count(&cnt)
		if cnt == 0 {
			if err := global.DB.Create(t).Error; err == nil {
				inserted++
			} else {
				global.Logger.Warn("插入默认MQTT主题模板失败", zap.String("key", t.Key), zap.Error(err))
			}
		}
	}
	if inserted > 0 {
		global.Logger.Info("已补全默认MQTT主题模板", zap.Int("count", inserted))
	}

	var configCount int64
	global.DB.Model(&model.MQTTTopicConfig{}).Where("gateway_sn = ?", config.CONFIG.Gateway.SN).Count(&configCount)
	if configCount == 0 {
		defaultConfig := &model.MQTTTopicConfig{
			Prefix:        "/aixot",
			UpKeyword:     "up",
			DownKeyword:   "down",
			ShowDirection: true,
			GatewaySN:     config.CONFIG.Gateway.SN,
		}
		global.DB.Create(defaultConfig)
		global.Logger.Info("已初始化默认MQTT主题配置")
	}
}

func initCache() error {
	var err error
	global.CacheDB, err = cache.NewBoltCache()
	return err
}

func initConnector() {
	global.ConnectorMgr = connector.NewConnectorManager()
}

func initPlugin() error {
	builtin.InitSerialManagerWithPorts(config.CONFIG.Serial.Ports)
	return protocol.Init(global.DB, global.Logger)
}

func initNTP() {
	if !config.CONFIG.NTP.On {
		global.Logger.Info("NTP 同步未启用")
		return
	}

	timeout := time.Duration(config.CONFIG.NTP.Timeout) * time.Millisecond
	period := time.Duration(config.CONFIG.NTP.Period) * time.Second
	if period < 10*time.Second {
		period = 24 * time.Hour
	}

	cancel := ntp.Start(
		context.Background(),
		ntp.SyncConfig{
			Server:  config.CONFIG.NTP.Server,
			Port:    config.CONFIG.NTP.Port,
			Timeout: timeout,
		},
		period,
		time.Second, // 偏移量 < 1s 不触发系统调时
		global.Logger,
	)

	global.RegisterQuitTask(func() error {
		global.Logger.Info("停止 NTP 定时同步")
		cancel()
		return nil
	}, "停止 NTP 定时同步", 30)

	global.Logger.Info("NTP 定时同步已启动",
		zap.String("server", config.CONFIG.NTP.Server),
		zap.Int("port", config.CONFIG.NTP.Port),
		zap.Duration("timeout", timeout),
		zap.Duration("period", period))
}

func initMQTT() error {
	global.Logger.Info("初始化MQTT：开始规范化配置表")
	if err := normalizeMQTTConfigTable(); err != nil {
		global.Logger.Warn("MQTT 配置表规范化失败，将继续按现有数据尝试连接", zap.Error(err))
	}

	mqttRepo := repository.NewMQTTConfigRepository(global.DB)
	cfg, err := mqttRepo.Get()
	if err != nil {
		global.Logger.Error("MQTT 配置读取失败", zap.Error(err))
		return err
	}

	if cfg == nil {
		global.Logger.Info("数据库中无MQTT配置，使用配置文件(yaml)默认值连接")
		global.MQTTClient = global.NewMqttClient()
		if err := global.MQTTClient.Connect(); err != nil {
			global.Logger.Warn("MQTT 初始连接失败，将依赖自动重连", zap.Error(err))
			return nil
		}

		if waitMQTTConnected(6*time.Second, 500*time.Millisecond) {
			global.Logger.Info("MQTT 初始连接成功，写入数据库")
			_ = mqttRepo.Create(&model.MQTTConfig{
				Broker:              config.CONFIG.MQTT.Broker,
				Protocol:            config.CONFIG.MQTT.Protocol,
				Host:                config.CONFIG.MQTT.Host,
				Port:                config.CONFIG.MQTT.Port,
				Username:            config.CONFIG.MQTT.Username,
				Password:            config.CONFIG.MQTT.Password,
				ClientID:            config.CONFIG.MQTT.ClientID,
				KeepAlive:           config.CONFIG.MQTT.KeepAlive,
				QoS:                 int8(config.CONFIG.MQTT.QoS),
				On:                  true,
				Registered:          false,
				GatewaySN:           config.CONFIG.Gateway.SN,
				SSL:                 config.CONFIG.MQTT.SSL,
				SSLVerify:           config.CONFIG.MQTT.SSLVerify,
				ALPNTag:             config.CONFIG.MQTT.ALPNTag,
				CertType:            config.CONFIG.MQTT.CertType,
				CAFile:              config.CONFIG.MQTT.CAFile,
				CertFile:            config.CONFIG.MQTT.CertFile,
				KeyFile:             config.CONFIG.MQTT.KeyFile,
				Version:             config.CONFIG.MQTT.Version,
				ConnectTimeout:      config.CONFIG.MQTT.ConnectTimeout,
				AutoReconnect:       config.CONFIG.MQTT.AutoReconnect,
				ReconnectPeriod:     config.CONFIG.MQTT.ReconnectPeriod,
				CleanStart:          config.CONFIG.MQTT.CleanStart,
				SessionExpiry:       config.CONFIG.MQTT.SessionExpiry,
				ReceiveMax:          config.CONFIG.MQTT.ReceiveMax,
				MaxPacketSize:       config.CONFIG.MQTT.MaxPacketSize,
				TopicAliasMax:       config.CONFIG.MQTT.TopicAliasMax,
				RequestResponseInfo: config.CONFIG.MQTT.RequestResponse,
				RequestProblemInfo:  config.CONFIG.MQTT.RequestProblem,
				CreatedAt:           time.Time{},
				UpdatedAt:           time.Time{},
			})
		} else {
			global.Logger.Warn("MQTT 初始连接超时（6秒内未连接成功）")
		}
		return nil
	}

	global.Logger.Info("MQTT 配置已从数据库加载",
		zap.Bool("on", cfg.On),
		zap.Bool("registered", cfg.Registered),
		zap.String("protocol", cfg.Protocol),
		zap.String("host", cfg.Host),
		zap.Int("port", cfg.Port),
	)
	syncMQTTToGlobal(cfg)

	if !cfg.On {
		global.Logger.Info("MQTT on=false，不自动连接")
		return nil
	}

	global.Logger.Info("MQTT on=true，开始自动连接")
	global.MQTTClient = global.NewMqttClient()
	if err := global.MQTTClient.Connect(); err != nil {
		global.Logger.Warn("MQTT 初始连接失败，将依赖自动重连", zap.Error(err))
	}

	if waitMQTTConnected(6*time.Second, 500*time.Millisecond) {
		global.Logger.Info("MQTT 自动连接成功")
		cfg.On = true
		_ = mqttRepo.Update(cfg)
	} else {
		global.Logger.Warn("MQTT 自动连接超时（6秒内未连接成功）")
	}

	return nil
}

func syncMQTTToGlobal(cfg *model.MQTTConfig) {
	config.CONFIG.MQTT.Protocol = cfg.Protocol
	config.CONFIG.MQTT.Host = cfg.Host
	config.CONFIG.MQTT.Broker = cfg.Broker
	config.CONFIG.MQTT.Port = cfg.Port
	config.CONFIG.MQTT.Username = cfg.Username
	config.CONFIG.MQTT.Password = cfg.Password
	config.CONFIG.MQTT.ClientID = cfg.ClientID
	config.CONFIG.MQTT.KeepAlive = cfg.KeepAlive
	config.CONFIG.MQTT.QoS = byte(cfg.QoS)
	config.CONFIG.MQTT.SSL = cfg.SSL
	config.CONFIG.MQTT.SSLVerify = cfg.SSLVerify
	config.CONFIG.MQTT.ALPNTag = cfg.ALPNTag
	config.CONFIG.MQTT.CertType = cfg.CertType
	config.CONFIG.MQTT.CAFile = cfg.CAFile
	config.CONFIG.MQTT.CertFile = cfg.CertFile
	config.CONFIG.MQTT.KeyFile = cfg.KeyFile
	config.CONFIG.MQTT.Version = cfg.Version
	config.CONFIG.MQTT.ConnectTimeout = cfg.ConnectTimeout
	config.CONFIG.MQTT.AutoReconnect = cfg.AutoReconnect
	config.CONFIG.MQTT.ReconnectPeriod = cfg.ReconnectPeriod
	config.CONFIG.MQTT.CleanStart = cfg.CleanStart
	config.CONFIG.MQTT.SessionExpiry = cfg.SessionExpiry
	config.CONFIG.MQTT.ReceiveMax = cfg.ReceiveMax
	config.CONFIG.MQTT.MaxPacketSize = cfg.MaxPacketSize
	config.CONFIG.MQTT.TopicAliasMax = cfg.TopicAliasMax
	config.CONFIG.MQTT.RequestResponse = cfg.RequestResponseInfo
	config.CONFIG.MQTT.RequestProblem = cfg.RequestProblemInfo

	global.Logger.Info("MQTT配置已从数据库同步到全局",
		zap.String("protocol", cfg.Protocol),
		zap.String("host", cfg.Host),
		zap.Int("port", cfg.Port),
		zap.Bool("ssl", cfg.SSL),
		zap.String("version", cfg.Version),
		zap.Bool("auto_reconnect", cfg.AutoReconnect),
	)
}

func waitMQTTConnected(timeout time.Duration, pollInterval time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if global.MQTTClient != nil && global.MQTTClient.IsConnected() {
			return true
		}
		time.Sleep(pollInterval)
	}
	return global.MQTTClient != nil && global.MQTTClient.IsConnected()
}

func normalizeMQTTConfigTable() error {
	if global.DB.Migrator().HasColumn(&model.MQTTConfig{}, "status") {
		_ = global.DB.Exec("UPDATE mqtt_config SET on = CASE WHEN status = 1 THEN 1 ELSE 0 END WHERE status IS NOT NULL").Error
	}

	mqttRepo := repository.NewMQTTConfigRepository(global.DB)
	cfg, err := mqttRepo.Get()
	if err != nil {
		return err
	}
	if cfg == nil {
		return nil
	}
	return mqttRepo.Update(cfg)
}

func waitForSignal() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	sig := <-quit

	global.Logger.Info("接收到退出信号",
		zap.String("signal", sig.String()),
		zap.String("code", fmt.Sprintf("%d", sig)))
}

func startMQTTBusiness() {
	mqttRepo := repository.NewMQTTConfigRepository(global.DB)
	cfg, err := mqttRepo.Get()
	if err != nil {
		global.Logger.Warn("加载网关注册状态失败", zap.Error(err))
		global.SetGatewayRegistered(false)
	} else if cfg != nil {
		global.SetGatewayRegistered(cfg.Registered)
		global.Logger.Info("加载网关注册状态", zap.Bool("registered", cfg.Registered))
	} else {
		global.SetGatewayRegistered(false)
		global.Logger.Info("数据库中无MQTT配置，注册状态初始化为未注册")
	}

	deviceRepo := repository.NewDeviceRepository(global.DB)
	deviceStatusRepo := repository.NewDeviceStatusRepository(global.DB)
	systemMonitor := service.NewSystemMonitor(global.Logger)
	mqttBusiness := service.NewMQTTBusinessService(deviceRepo, deviceStatusRepo, mqttRepo, systemMonitor, global.Logger)

	global.MQTTBusinessService = mqttBusiness

	go mqttBusiness.Start()

	global.RegisterQuitTask(func() error {
		global.Logger.Info("关闭MQTT业务服务...")
		mqttBusiness.Stop()
		return nil
	}, "关闭MQTT业务服务", 2)
}
