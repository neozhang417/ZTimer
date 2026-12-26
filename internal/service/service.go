package service

import (
	pb "github.com/BitofferHub/ztimer/api/ztimer/v1"
	"github.com/BitofferHub/ztimer/internal/biz"
	"github.com/google/wire"
)

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(NewZTimerService)

type ZTimerService struct {
	pb.UnimplementedZTimerServer
	timerUC     *biz.ZTimerUseCase
	schedulerUC *biz.SchedulerUseCase
	migratorUC  *biz.MigratorUseCase
}

func NewZTimerService(timerUC *biz.ZTimerUseCase, schedulerUC *biz.SchedulerUseCase, migratorUC *biz.MigratorUseCase) *ZTimerService {
	return &ZTimerService{timerUC: timerUC, schedulerUC: schedulerUC, migratorUC: migratorUC}
}
