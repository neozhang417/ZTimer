package data

import (
	"testing"
	"time"

	"github.com/BitofferHub/ztimer/internal/biz"
	"github.com/BitofferHub/ztimer/internal/conf"
	"google.golang.org/protobuf/types/known/durationpb"
)

func TestTaskCacheConfig(t *testing.T) {
	cache := NewTaskCache(&conf.Data{
		Scheduler: &conf.Scheduler{BucketsNum: 5},
		Redis:     &conf.Data_Redis{TaskRetention: durationpb.New(2 * time.Hour)},
	}, nil)
	if cache.retention != 2*time.Hour {
		t.Errorf("unexpected retention: %v", cache.retention)
	}

	runAt := time.Date(2026, 1, 2, 3, 4, 59, 0, time.Local)
	task := &biz.TimerTask{TimerID: 17, RunTimer: runAt.UnixMilli()}
	if key := cache.GetTableName(task); key != "2026-01-02 03:04_2" {
		t.Errorf("unexpected Redis task key: %s", key)
	}
}
