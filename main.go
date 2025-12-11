package main

import (
	"file-service-go/config"
	"file-service-go/ent"
	"file-service-go/middleware"
	"file-service-go/registry"
	"file-service-go/service"

	"go.uber.org/fx"
)

func main() {
	app := fx.New(
		middleware.Module,
		service.Module,
		ent.Module,
		config.Module,
		registry.Module,
		fx.Invoke(RunServer),
	)
	app.Run()
}
