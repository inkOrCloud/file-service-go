package jwt

import (
	"context"
	config2 "file-service-go/config/util"
	"log/slog"

	"github.com/go-kratos/kratos/v2/config"
	"go.uber.org/fx"
)

const FXAnnotationName = "jwt_config"

func Starter(lc fx.Lifecycle) config.Config {
	op := config2.BuildConfigOption("jwt_public_key")
	conf := config.New(op...)
	if err := conf.Load(); err != nil {
		panic(err)
	}
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			slog.Info("jwt config shutting down")
			if err := conf.Close(); err != nil {
				slog.Error("failed to close jwt config", "error", err)
				return err
			}
			return nil
		},
	})
	return conf
}
