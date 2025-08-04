package main

import (
	"awesome-app/app/server"

	"github.com/srvc/appctx"

	"github.com/x-izumin/grapi/pkg/grapiserver"
)

func run() error {
	// Application context
	ctx := appctx.Global()

	s := grapiserver.New(
		grapiserver.WithDefaultLogger(),
		grapiserver.WithServers(
			server.NewBookServiceServer(),
		),
	)
	return s.Serve(ctx)
}
