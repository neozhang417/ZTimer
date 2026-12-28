package data

import (
	"context"
	"strconv"
	"time"

	"github.com/BitofferHub/ztimer/internal/biz"
	"github.com/BitofferHub/ztimer/internal/conf"
	"github.com/BitofferHub/ztimer/internal/utils"
	"github.com/redis/go-redis/v9"
)

type TaskCache struct {
	data       *Data
	bucketsNum int64
	retention  time.Duration
}

func NewTaskCache(cfg *conf.Data, data *Data) *TaskCache {
	return &TaskCache{
		data:       data,
		bucketsNum: cfg.GetScheduler().BucketsNum,
		retention:  cfg.GetRedis().GetTaskRetention().AsDuration(),
	}
}

func (t *TaskCache) BatchCreateTasks(ctx context.Context, tasks []*biz.TimerTask) error {
	if len(tasks) == 0 {
		return nil
	}

	return t.data.cache.Pipeline(ctx, func(pipe redis.Pipeliner) error {
		for _, task := range tasks {
			unix := task.RunTimer
			tableName := t.GetTableName(task)
			member := redis.Z{Score: float64(unix), Member: utils.UnionTimerIDUnix(uint(task.TimerID), unix)}
			pipe.ZAdd(ctx, tableName, member)

			// 按计划执行时间计算过期时间。
			aliveDuration := time.Until(time.UnixMilli(unix).Add(t.retention))
			pipe.Expire(ctx, tableName, aliveDuration)
		}
		return nil
	})
}

func (t *TaskCache) GetTasksByTime(ctx context.Context, table string, start, end int64) ([]*biz.TimerTask, error) {
	timerIDUnixs, err := t.data.cache.ZRangeByScore(ctx, table, strconv.FormatInt(start, 10), strconv.FormatInt(end-1, 10))
	if err != nil {
		return nil, err
	}

	tasks := make([]*biz.TimerTask, 0, len(timerIDUnixs))
	for _, timerIDUnix := range timerIDUnixs {
		timerID, unix, _ := utils.SplitTimerIDUnix(timerIDUnix)
		tasks = append(tasks, &biz.TimerTask{
			TimerID:  int64(timerID),
			RunTimer: unix,
		})
	}

	return tasks, nil
}

func (t *TaskCache) GetTableName(task *biz.TimerTask) string {
	bucketID := int(task.TimerID % t.bucketsNum)
	return utils.GetSliceMsgKey(time.UnixMilli(task.RunTimer), bucketID)
}
