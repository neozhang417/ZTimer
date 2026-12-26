package service

import (
	"context"
)

func (s *ZTimerService) ScheduleTask(ctx context.Context) error {
	return s.schedulerUC.Work(ctx)
}
