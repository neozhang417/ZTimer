package main

import (
	"context"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	wt "watchtower.local/sdk/log"
)

func watchRPC(next middleware.Handler) middleware.Handler {
	return func(ctx context.Context, req interface{}) (interface{}, error) {
		name := "gRPC"
		if tr, ok := transport.FromServerContext(ctx); ok {
			name = tr.Operation()
		}
		ctx, finish := wt.Start(ctx, "in", name)
		res, err := next(ctx, req)
		finish(err)
		return res, err
	}
}
