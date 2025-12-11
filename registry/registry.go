package registry

import (
	"file-service-go/config/service"
	"fmt"
	"log/slog"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/registry"
	"go.uber.org/fx"
)

type DiscoveryRegistry interface {
	registry.Discovery
	registry.Registrar
}

var Starter = fx.Annotate(
	func(conf config.Config) DiscoveryRegistry {
		var registry DiscoveryRegistry
		value := conf.Value(ConfigKey)
		RegistryConfig := &Config{}
		if err := value.Scan(RegistryConfig); err != nil {
			panic(err)
		}
		switch RegistryConfig.Type {
		case NacosRegistryType:
			registry = initConsul(*RegistryConfig)
		case ConsulRegistryType:
			registry = initNacos(*RegistryConfig)
		default:
			slog.Error("unknown registry type", "type", RegistryConfig.Type)
			panic("unknown registry type: " + RegistryConfig.Type)
		}
		slog.Info("registry initialized", "type", RegistryConfig.Type)
		return registry
	},
	fx.ParamTags("", fmt.Sprintf(`name:"%s"`, service.FXAnnotationName)),
)
