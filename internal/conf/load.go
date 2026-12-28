package conf

import (
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/env"
	"github.com/go-kratos/kratos/v2/config/file"
	"google.golang.org/protobuf/types/known/durationpb"
)

// New 保留文件、环境变量的加载顺序，调用方负责在服务退出时关闭配置源。
func New(path string) config.Config {
	return config.New(config.WithSource(
		file.NewSource(path),
		env.NewSource("ZTIMER_"),
	))
}

// Load 读取启动时的配置快照。
func Load(c config.Config) (*Bootstrap, error) {
	if err := c.Load(); err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	var bc Bootstrap
	if err := c.Scan(&bc); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}
	if bc.Data != nil {
		bc.Data.applyDefaults()
	}
	return &bc, nil
}

// 兼容未包含这些选项的旧配置文件，沿用原来的运行参数。
func (d *Data) applyDefaults() {
	if d.EnableLockSeconds <= 0 {
		d.EnableLockSeconds = 3
	}
	if d.WorkerIdleTimeout.AsDuration() <= 0 {
		d.WorkerIdleTimeout = durationpb.New(time.Minute)
	}
	if d.Redis == nil {
		d.Redis = &Data_Redis{}
	}
	if d.Redis.TaskRetention.AsDuration() <= 0 {
		d.Redis.TaskRetention = durationpb.New(24 * time.Hour)
	}
	if d.Migrator != nil && d.Migrator.BatchInterval.AsDuration() <= 0 {
		d.Migrator.BatchInterval = durationpb.New(5 * time.Second)
	}
}
