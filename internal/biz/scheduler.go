package biz

import (
	"context"
	"time"

	"github.com/BitofferHub/pkg/middlewares/lock"
	"github.com/BitofferHub/pkg/middlewares/log"
	"github.com/BitofferHub/ztimer/internal/conf"
	"github.com/BitofferHub/ztimer/internal/utils"
	wt "watchtower.local/sdk/log"
)

type SchedulerUseCase struct {
	config  *conf.Scheduler
	pool    WorkerPool
	trigger *TriggerUseCase
}

func NewSchedulerUseCase(data *conf.Data, trigger *TriggerUseCase) *SchedulerUseCase {
	cfg := data.GetScheduler()
	return &SchedulerUseCase{
		config:  cfg,
		pool:    NewGoWorkerPool(int(cfg.WorkersNum), data.GetWorkerIdleTimeout().AsDuration()),
		trigger: trigger,
	}
}

func (w *SchedulerUseCase) Work(ctx context.Context) error {
	ticker := time.NewTicker(time.Duration(w.config.TryLockGapMilliSeconds) * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		select {
		case <-ctx.Done():
			log.WarnContextf(ctx, "stopped")
			return nil
		default:
		}

		w.handleSlices(ctx)
	}
	return nil
}

func (w *SchedulerUseCase) handleSlices(ctx context.Context) {
	for i := 0; i < int(w.config.BucketsNum); i++ {
		w.handleSlice(ctx, i)
	}
}

func (w *SchedulerUseCase) handleSlice(ctx context.Context, bucketID int) {
	defer func() {
		// 捕获异常，不再上报
		if r := recover(); r != nil {
			log.ErrorContextf(ctx, "handleSlice %v run err. Recovered from panic:%v", bucketID, r)
		}
	}()
	wt.FromContext(ctx).Debugf("scheduler_%v start: %v", bucketID, time.Now())
	now := time.Now()
	if err := w.pool.Submit(func() {
		w.asyncHandleSlice(ctx, now.Add(-time.Minute), bucketID)
	}); err != nil {
		log.ErrorContextf(ctx, "[handle slice] submit task failed, err: %v", err)
	}
	if err := w.pool.Submit(func() {
		w.asyncHandleSlice(ctx, now, bucketID)
	}); err != nil {
		log.ErrorContextf(ctx, "[handle slice] submit task failed, err: %v", err)
	}
	wt.FromContext(ctx).Debugf("scheduler_%v end: %v", bucketID, time.Now())
}

func (w *SchedulerUseCase) asyncHandleSlice(ctx context.Context, t time.Time, bucketID int) {
	lockKey := utils.GetTimeBucketLockKey(t, bucketID)
	locker := lock.NewRedisLock(lockKey,
		lock.WithExpireSeconds(w.config.TryLockSeconds))
	err := locker.Lock(ctx)
	if err != nil {
		//log.InfoContextf(ctx, "asyncHandleSlice 获取分布式锁失败: %v", err.Error())
		// 抢锁失败, 直接跳过执行, 下一轮
		return
	}

	log.InfoContextf(ctx, "get scheduler lock success, key: %s", lockKey)

	ack := func() {
		if err := locker.DelayExpire(ctx, w.config.SuccessExpireSeconds); err != nil {
			log.ErrorContextf(ctx, "expire lock failed, lock key: %s, err: %v", lockKey, err)
		}
	}

	sliceKey := utils.GetSliceMsgKey(t, bucketID)
	if err := w.trigger.Work(ctx, sliceKey, ack); err != nil {
		log.ErrorContextf(ctx, "trigger work failed, SliceMsgKey[%v] err: %v", sliceKey, err)
	}
}
