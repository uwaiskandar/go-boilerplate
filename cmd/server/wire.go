//go:build wireinject

// The build tag makes sure the stub is not built in the final build.
package main

import (
	"go-boilerplate/internal/biz"
	"go-boilerplate/internal/conf"
	"go-boilerplate/internal/data"
	"go-boilerplate/internal/server"
	"go-boilerplate/internal/service"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// wireApp initializes the Kratos application.
func wireApp(*conf.Server, *conf.Data, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		server.ProviderSet,
		data.ProviderSet,
		biz.ProviderSet,
		service.ProviderSet,
		newApp,
	))
}
