package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/BitofferHub/pkg/middlewares/log"
	v1 "github.com/BitofferHub/ztimer/api/ztimer/v1"
	"github.com/BitofferHub/ztimer/internal/conf"
	"github.com/BitofferHub/ztimer/internal/constant"
	"github.com/BitofferHub/ztimer/internal/utils"
	"time"
	wt "watchtower.local/sdk/log"
)

type ExecutorUseCase struct {
	confData   *conf.Data
	httpClient *JSONClient
	timerRepo  TimerRepo
	taskRepo   TimerTaskRepo
}

func NewExecutorUseCase(confData *conf.Data, timerRepo TimerRepo, taskRepo TimerTaskRepo, taskCache TaskCache, httpClient *JSONClient) *ExecutorUseCase {
	return &ExecutorUseCase{
		confData:   confData,
		timerRepo:  timerRepo,
		taskRepo:   taskRepo,
		httpClient: httpClient,
	}
}

func (w *ExecutorUseCase) Work(ctx context.Context, timerIDUnixKey string) error {
	// 拿到消息，查询一次完整的 timer 定义
	timerID, unix, err := utils.SplitTimerIDUnix(timerIDUnixKey)
	if err != nil {
		return err
	}
	fields := wt.Get(ctx)
	fields.Task = fmt.Sprint(timerID)
	fields.Resource = timerIDUnixKey
	ctx, finish := wt.Start(wt.With(ctx, fields), "function", "Executor.Work")
	err = w.executeAndPostProcess(ctx, timerID, unix)
	finish(err)
	return err
}

func (w *ExecutorUseCase) executeAndPostProcess(ctx context.Context, timerID int64, unix int64) error {
	// 未执行，则查询 timer 完整的定义，执行回调
	timer, err := w.timerRepo.FindByID(ctx, timerID)
	if err != nil {
		return fmt.Errorf("get timer failed, id: %d, err: %w", timerID, err)
	}

	// 定时器已经处于去激活态，则无需处理任务
	if timer.Status != constant.Enabled.ToInt() {
		log.WarnContextf(ctx, "timer has alread been unabled, timerID: %d", timerID)
		return nil
	}

	f := wt.Get(ctx)
	f.Task = fmt.Sprint(timerID)
	ctx = wt.With(ctx, f)
	execTime := time.Now()
	wt.Metric(ctx, "任务调度延迟", float64(execTime.UnixMilli()-unix))
	resp, err := w.execute(ctx, timer)
	return w.postProcess(ctx, resp, err, timer.App, uint(timerID), unix, execTime)
}

func (w *ExecutorUseCase) execute(ctx context.Context, timer *Timer) (map[string]interface{}, error) {
	var (
		resp map[string]interface{}
		err  error
	)

	notifyHTTPParam := v1.NotifyHTTPParam{}
	err = json.Unmarshal([]byte(timer.NotifyHTTPParam), &notifyHTTPParam)
	if err != nil {
		log.Errorf("json unmarshal for NotifyHTTPParam err %s", err.Error())
		return nil, err
	}

	// 简单支持POST就行
	ctx, finish := wt.Start(ctx, "out", "HTTP.callback")
	defer func() { finish(err) }()
	err = w.httpClient.Post(ctx, notifyHTTPParam.Url, notifyHTTPParam.Header, notifyHTTPParam.Body, &resp)
	return resp, err
}

func (w *ExecutorUseCase) postProcess(ctx context.Context, resp map[string]interface{}, execErr error, app string, timerID uint, unix int64, execTime time.Time) error {

	task, err := w.taskRepo.GetTasksByTimerIdAndRunTimer(ctx, int64(timerID), unix)
	if err != nil {
		return fmt.Errorf("get task failed, timerID: %d, runTimer: %v, err: %w", timerID, time.UnixMilli(unix), err)
	}

	// output
	if execErr != nil {
		task.Output = execErr.Error()
	} else {
		respBody, _ := json.Marshal(resp)
		task.Output = string(respBody)
	}

	// Status
	if execErr != nil {
		task.Status = constant.Failed.ToInt()
	} else {
		task.Status = constant.Successed.ToInt()
	}

	// gapTime
	task.CostTime = int(execTime.UnixMilli() - task.RunTimer)

	_, err = w.taskRepo.Update(ctx, task)
	if err != nil {
		return fmt.Errorf("task postProcess failed, timerID: %d, runTimer: %v, err: %w", timerID, time.UnixMilli(unix), err)
	}

	return nil
}
