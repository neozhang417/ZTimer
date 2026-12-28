package conf

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
)

const configFile = "../../configs/config.yaml"

func mustLoad(t *testing.T, c config.Config) *Bootstrap {
	t.Helper()
	defer c.Close()
	bc, err := Load(c)
	if err != nil {
		t.Fatal(err)
	}
	return bc
}

func TestDefaultConfig(t *testing.T) {
	// 只读取版本库里的配置，避开开发机的环境变量和 local.yaml。
	bc := mustLoad(t, config.New(config.WithSource(file.NewSource(configFile))))
	d := bc.Data
	if d.Callback.Timeout.AsDuration() != 5*time.Second || d.Callback.ReadLimitBytes != 4<<20 {
		t.Errorf("unexpected callback defaults: %v", d.Callback)
	}
	checkLegacyDefaults(t, d)
	if d.Scheduler.WorkersNum != 100 || d.Scheduler.BucketsNum != 5 ||
		d.Scheduler.TryLockGapMilliSeconds != 1000 || d.Scheduler.TryLockSeconds != 70 ||
		d.Scheduler.SuccessExpireSeconds != 130 || d.Trigger.WorkersNum != 10000 ||
		d.Trigger.ZrangeGapSeconds != 1 || d.Migrator.MigrateStepMinutes != 30 {
		t.Errorf("unexpected worker defaults: %v, %v, %v", d.Scheduler, d.Trigger, d.Migrator)
	}
	if d.Database.MaxIdleConn != 10 || d.Database.MaxOpenConn != 20 || d.Database.MaxIdleTime != 30 ||
		d.Database.SlowThresholdMillisecond != 100 || d.Redis.PoolSize != 20 || d.Redis.Db != 0 {
		t.Error("unexpected connection pool defaults")
	}
	tasks := bc.Server.Task.Tasks
	if len(tasks) != 2 || tasks[0].Type != "once" || tasks[1].Type != "cron" || tasks[1].Schedule != "@every 30m" {
		t.Errorf("unexpected jobs: %v", tasks)
	}
}

func TestLegacyConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	const legacy = `data:
  redis:
    db: 2
  migrator:
    migrateStepMinutes: 10
`
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	bc := mustLoad(t, config.New(config.WithSource(file.NewSource(path))))
	checkLegacyDefaults(t, bc.Data)
	if bc.Data.Redis.Db != 2 || bc.Data.Migrator.MigrateStepMinutes != 10 {
		t.Fatal("existing settings were overwritten")
	}
}

func TestLegacyConfigWithoutRedisSection(t *testing.T) {
	d := &Data{}
	d.applyDefaults()
	if got := d.GetRedis().GetTaskRetention().AsDuration(); got != 24*time.Hour {
		t.Errorf("unexpected default task retention: %v", got)
	}
}

func checkLegacyDefaults(t *testing.T, d *Data) {
	t.Helper()
	if d.EnableLockSeconds != 3 || d.WorkerIdleTimeout.AsDuration() != time.Minute ||
		d.Redis.TaskRetention.AsDuration() != 24*time.Hour || d.Migrator.BatchInterval.AsDuration() != 5*time.Second {
		t.Error("lock, worker, retention or migration defaults changed")
	}
}

func TestEnvironmentOverrides(t *testing.T) {
	t.Setenv("ZTIMER_HTTP_TIMEOUT", "2s")
	t.Setenv("ZTIMER_MYSQL_MAX_OPEN_CONN", "45")
	t.Setenv("ZTIMER_REDIS_POOL_SIZE", "35")
	t.Setenv("ZTIMER_SCHEDULER_BUCKETS", "7")
	t.Setenv("ZTIMER_TRIGGER_WORKERS", "200")
	t.Setenv("ZTIMER_MIGRATOR_SCHEDULE", "@every 15m")
	t.Setenv("ZTIMER_MIGRATOR_BATCH_INTERVAL", "0.25s")
	t.Setenv("ZTIMER_ENABLE_LOCK_SECONDS", "6")
	t.Setenv("ZTIMER_WORKER_IDLE_TIMEOUT", "20s")
	t.Setenv("ZTIMER_TASK_RETENTION", "3600s")
	t.Setenv("ZTIMER_CALLBACK_TIMEOUT", "2.5s")
	t.Setenv("ZTIMER_CALLBACK_READ_LIMIT_BYTES", "2048")

	bc := mustLoad(t, New(configFile))
	d := bc.Data
	if bc.Server.Http.Timeout.AsDuration() != 2*time.Second || bc.Server.Task.Tasks[1].Schedule != "@every 15m" {
		t.Error("server overrides were ignored")
	}
	if d.Database.MaxOpenConn != 45 || d.Redis.PoolSize != 35 || d.Scheduler.BucketsNum != 7 || d.Trigger.WorkersNum != 200 {
		t.Error("pool or scheduler overrides were ignored")
	}
	if d.Migrator.BatchInterval.AsDuration() != 250*time.Millisecond || d.EnableLockSeconds != 6 ||
		d.WorkerIdleTimeout.AsDuration() != 20*time.Second || d.Redis.TaskRetention.AsDuration() != time.Hour ||
		d.Callback.Timeout.AsDuration() != 2500*time.Millisecond || d.Callback.ReadLimitBytes != 2048 {
		t.Error("runtime overrides were ignored")
	}
}

func TestConfigPriority(t *testing.T) {
	dir := t.TempDir()
	configs := map[string]string{
		"config.yaml": `data:
  scheduler:
    workersNum: ${TEST_WORKERS:100}
    bucketsNum: ${TEST_BUCKETS:5}
`,
		"local.yaml": "TEST_WORKERS: 200\nTEST_BUCKETS: 8\n",
	}
	for name, content := range configs {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("ZTIMER_TEST_WORKERS", "300")
	bc := mustLoad(t, New(dir))
	if bc.Data.Scheduler.WorkersNum != 300 || bc.Data.Scheduler.BucketsNum != 8 {
		t.Errorf("unexpected precedence: %v", bc.Data.Scheduler)
	}
}

func TestInvalidEnvironmentOverrides(t *testing.T) {
	for key, value := range map[string]string{
		"ZTIMER_CALLBACK_TIMEOUT":  "invalid",
		"ZTIMER_SCHEDULER_WORKERS": "many",
	} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, value)
			c := New(configFile)
			defer c.Close()
			if _, err := Load(c); err == nil {
				t.Errorf("invalid %s was accepted", key)
			}
		})
	}
}
