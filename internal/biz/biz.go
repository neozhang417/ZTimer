package biz

import (
	"context"

	"github.com/BitofferHub/ztimer/internal/conf"
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewZTimerUseCase,
	NewMigratorUseCase,
	NewSchedulerUseCase,
	NewTriggerUseCase,
	NewExecutorUseCase,
	NewCallbackClient,
)

func NewCallbackClient(data *conf.Data) *JSONClient {
	callback := data.GetCallback()
	return NewHttpClient(
		WithTimeout(callback.GetTimeout().AsDuration()),
		WithReadLimitBytes(callback.GetReadLimitBytes()),
	)
}

// Transaction 在同一个事务上下文中执行数据库操作。
type Transaction interface {
	InTx(context.Context, func(ctx context.Context) error) error
}
