package service

import (
	"context"
	config2 "file-service-go/config/util"
	"flag"

	"log/slog"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"go.uber.org/fx"
)

const FXAnnotationName = "file_service_config"

func Starter(lc fx.Lifecycle) config.Config {
	op := config2.BuildConfigOption("file-service")
	configFilePath := flag.String("config", "", "config file path")
	flag.Parse()
	if *configFilePath != "" {
		op = append(op, config.WithSource(file.NewSource(*configFilePath)))
	}
	conf := config.New(op...)
	if err := conf.Load(); err != nil {
		panic(err)
	}
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			slog.Info("file service config shutting down")
			if err := conf.Close(); err != nil {
				slog.Error("failed to close file service config", "error", err)
				return err
			}
			return nil
		},
	})
	return conf
}
