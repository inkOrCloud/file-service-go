package config

import (
	"file-service-go/config/jwt"
	"file-service-go/config/service"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"config",
	fx.Provide(fx.Annotated{Name: service.FXAnnotationName, Target: service.Starter}),
	fx.Provide(fx.Annotated{Name: jwt.FXAnnotationName, Target: jwt.Starter}),
)
