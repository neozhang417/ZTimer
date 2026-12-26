package server

import (
	v1 "github.com/BitofferHub/ztimer/api/ztimer/v1"
	"github.com/BitofferHub/ztimer/internal/conf"
	"github.com/BitofferHub/ztimer/internal/service"
	mmd "github.com/go-kratos/kratos/v2/middleware/metadata"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

func NewGRPCServer(c *conf.Server, s *service.ZTimerService) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			mmd.Server(),
			MiddlewareTraceID(),
			MiddlewareLog(),
		),
	}
	if c.Grpc.Network != "" {
		opts = append(opts, grpc.Network(c.Grpc.Network))
	}
	if c.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(c.Grpc.Addr))
	}
	if c.Grpc.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.Grpc.Timeout.AsDuration()))
	}
	srv := grpc.NewServer(opts...)
	v1.RegisterZTimerServer(srv, s)
	// 保留旧客户端使用的 RPC 路径。两版消息的字段编号和类型相同。
	legacy := v1.ZTimer_ServiceDesc
	legacy.ServiceName = "api.xtimer.v1.XTimer"
	srv.RegisterService(&legacy, s)
	return srv
}
