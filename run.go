package main

import (
	"context"
	"file-service-go/ent"
	"file-service-go/registry"
	"file-service-go/service/manage"
	"file-service-go/util/provider"
	"file-service-go/util/tls"
	"log/slog"
	"net/url"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"go.uber.org/fx"
)

const Version = "v1"

type ServerConfig struct {
	Address  string     `json:"address"`
	Endpoint string     `json:"endpoint"`
	TLS      tls.Config `json:"tls"`
}

type Param struct {
	fx.In
	FileManageService *manage.FileManageService
	Middlewares       []middleware.Middleware `group:"middleware"`
	Config            config.Config           `name:"file_service_config"`
	Registry          registry.DiscoveryRegistry
	EntClient         provider.Provider[*ent.Client]
}

func RunServer(lc fx.Lifecycle, param Param) {
	if err := param.EntClient.Provide().Schema.Create(context.Background()); err != nil {
		slog.Error("failed to create schema", "error", err.Error())
		panic("failed to create schema: " + err.Error())
	}
	var serverOpts []grpc.ServerOption
	serverConfigValue := param.Config.Value("server")
	serverConfig := &ServerConfig{}
	if err := serverConfigValue.Scan(serverConfig); err != nil {
		slog.Error("failed to scan server config", "error", err.Error())
		panic("failed to scan server config: " + err.Error())
	}
	tlsConfig, err := tls.GetTLSConfig(serverConfig.TLS)
	if err != nil {
		slog.Error("failed to get tls config", "error", err.Error())
		panic("failed to get tls config: " + err.Error())
	}
	serverOpts = append(serverOpts, grpc.Address(serverConfig.Address))
	if tlsConfig != nil {
		serverOpts = append(serverOpts, grpc.TLSConfig(tlsConfig))
	}
	for _, m := range param.Middlewares {
		serverOpts = append(serverOpts, grpc.Middleware(m))
	}
	srv := grpc.NewServer(serverOpts...)
	endpoint, err := url.Parse(serverConfig.Endpoint)
	if err != nil {
		slog.Error("failed to parse endpoint", "error", err.Error())
		panic("failed to parse endpoint: " + err.Error())
	}
	kratosApp := kratos.New(
		kratos.Server(srv),
		kratos.Endpoint(endpoint),
		kratos.Version(Version),
		kratos.Registrar(param.Registry),
	)
	err = kratosApp.Run()
	if err != nil {
		slog.Error("failed to run kratos app", "error", err.Error())
		panic("failed to run kratos app: " + err.Error())
	}
	slog.Info("starting file service server", "address", serverConfig.Address, "endpoint", serverConfig.Endpoint)
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			slog.Error("stopping file service server")
			return kratosApp.Stop()
		},
	})
}
