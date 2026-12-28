package biz

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/BitofferHub/pkg/middlewares/log"
	"github.com/BitofferHub/ztimer/internal/conf"
	"github.com/BitofferHub/ztimer/internal/constant"
	"github.com/BitofferHub/ztimer/internal/utils"
)

type TriggerUseCase struct {
	gap        time.Duration
	bucketsNum int64
	taskRepo   TimerTaskRepo
	taskCache  TaskCache
	pool       WorkerPool
	executor   *ExecutorUseCase
}

func NewTriggerUseCase(data *conf.Data, taskRepo TimerTaskRepo, taskCache TaskCache, executor *ExecutorUseCase) *TriggerUseCase {
	cfg := data.GetTrigger()
	return &TriggerUseCase{
		gap:        time.Duration(cfg.ZrangeGapSeconds) * time.Second,
		bucketsNum: data.GetScheduler().BucketsNum,
		taskRepo:   taskRepo,
		taskCache:  taskCache,
		pool:       NewGoWorkerPool(int(cfg.WorkersNum), data.GetWorkerIdleTimeout().AsDuration()),
		executor:   executor,
	}
}

func (w *TriggerUseCase) Work(ctx context.Context, minuteBucketKey string, ack func()) error {

	// 进行为时一分钟的 zrange 处理
	startTime, err := getStartMinute(minuteBucketKey)
	if err != nil {
		return err
	}

	ticker := time.NewTicker(w.gap)
	defer ticker.Stop()

	notifier := NewSafeChan(int(time.Minute / w.gap))
	defer notifier.Close()

	endTime := startTime.Add(time.Minute)
	var wg sync.WaitGroup
	for range ticker.C {
		select {
		case e := <-notifier.GetChan():
			err, _ = e.(error)
			return err
		default:
		}

		wg.Add(1)
		go func(startTime time.Time) {
			defer wg.Done()
			if err := w.handleBatch(ctx, minuteBucketKey, startTime, startTime.Add(w.gap)); err != nil {
				notifier.Put(err)
			}
		}(startTime)

		if startTime = startTime.Add(w.gap); startTime.Equal(endTime) || startTime.After(endTime) {
			break
		}
	}

	wg.Wait()
	select {
	case e := <-notifier.GetChan():
		err, _ = e.(error)
		return err
	default:
	}
	ack()
	log.InfoContextf(ctx, "ack success, key: %s", minuteBucketKey)
	return nil
}

func (w *TriggerUseCase) handleBatch(ctx context.Context, key string, start, end time.Time) error {
	bucket, err := getBucket(key)
	if err != nil {
		return err
	}

	tasks, err := w.getTasksByTime(ctx, key, bucket, start, end)
	if err != nil || len(tasks) == 0 {
		return err
	}

	for _, task := range tasks {
		task := task
		if err := w.pool.Submit(func() {
			if err := w.executor.Work(ctx, utils.UnionTimerIDUnix(uint(task.TimerID), task.RunTimer)); err != nil {
				log.ErrorContextf(ctx, "executor work failed, err: %v", err)
			}
		}); err != nil {
			return err
		}
	}
	return nil
}

func (w *TriggerUseCase) getTasksByTime(ctx context.Context, key string, bucket int, start, end time.Time) ([]*TimerTask, error) {
	// 先走缓存
	tasks, err := w.taskCache.GetTasksByTime(ctx, key, start.UnixMilli(), end.UnixMilli())
	if err == nil {
		return tasks, nil
	}

	// 倘若缓存查询报错，再走db
	tasks, err = w.taskRepo.GetTasksByTimeRange(ctx, start.UnixMilli(), end.UnixMilli(), constant.NotRunned.ToInt())
	if err != nil {
		return nil, err
	}

	var validTask []*TimerTask
	for _, task := range tasks {
		if uint(task.TimerID)%uint(w.bucketsNum) != uint(bucket) {
			continue
		}
		validTask = append(validTask, task)
	}

	return validTask, nil
}

func getStartMinute(slice string) (time.Time, error) {
	timeBucket := strings.Split(slice, "_")
	if len(timeBucket) != 2 {
		return time.Time{}, fmt.Errorf("invalid format of msg key: %s", slice)
	}

	return utils.GetStartMinute(timeBucket[0])
}

func getBucket(slice string) (int, error) {
	timeBucket := strings.Split(slice, "_")
	if len(timeBucket) != 2 {
		return -1, fmt.Errorf("invalid format of msg key: %s", slice)
	}
	return strconv.Atoi(timeBucket[1])
}
