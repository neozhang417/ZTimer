package service

import (
	"context"
)

func (s *ZTimerService) MigratorTimer(ctx context.Context) error {
	return s.migratorUC.BatchMigratorTimer(ctx)
}
