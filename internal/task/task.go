package task

import (
	"context"

	"github.com/BitofferHub/ztimer/internal/conf"
	"github.com/BitofferHub/ztimer/internal/service"
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(NewTaskServer)

type TaskServer struct {
	scheduler *TaskScheduler
}

func NewTaskServer(c *conf.Server, s *service.ZTimerService) *TaskServer {
	// 与 server.task.tasks 的原有顺序一致，先调度，再迁移。
	jobs := []Job{
		func() { s.ScheduleTask(context.Background()) },
		func() { s.MigratorTimer(context.Background()) },
	}
	return &TaskServer{scheduler: NewScheduler(NewTasks(c.GetTask(), jobs))}
}

func (t *TaskServer) Stop(ctx context.Context) error {
	t.scheduler.Stop()
	return nil
}

func NewTasks(c *conf.Server_TASK, jobs []Job) []*Task {
	tasks := make([]*Task, 0, len(jobs))
	for i, job := range jobs {
		cfg := c.Tasks[i]
		tasks = append(tasks, &Task{
			Name:     cfg.Name,
			Type:     cfg.Type,
			Schedule: cfg.Schedule,
			Handler:  job,
		})
	}
	return tasks
}
