//go:build wireinject

// The build tag makes sure the stub is not built in the final build.
package main

import (
	"github.com/BitofferHub/ztimer/internal/biz"
	"github.com/BitofferHub/ztimer/internal/conf"
	"github.com/BitofferHub/ztimer/internal/data"
	"github.com/BitofferHub/ztimer/internal/interfaces"
	"github.com/BitofferHub/ztimer/internal/server"
	"github.com/BitofferHub/ztimer/internal/service"
	"github.com/BitofferHub/ztimer/internal/task"
	"github.com/go-kratos/kratos/v2"
	"github.com/google/wire"
)

// wireApp 组装服务依赖，使用 make generate 重新生成实现。
func wireApp(*conf.Server, *conf.Data) (*kratos.App, func(), error) {
	panic(wire.Build(
		server.ProviderSet,
		data.ProviderSet,
		biz.ProviderSet,
		service.ProviderSet,
		interfaces.ProviderSet,
		task.ProviderSet,
		newApp))
}
