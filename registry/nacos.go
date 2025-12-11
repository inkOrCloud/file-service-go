package registry

import (
	"log/slog"

	"github.com/go-kratos/kratos/contrib/registry/nacos/v2"
	"github.com/nacos-group/nacos-sdk-go/clients"
	"github.com/nacos-group/nacos-sdk-go/clients/naming_client"
	"github.com/nacos-group/nacos-sdk-go/common/constant"
	"github.com/nacos-group/nacos-sdk-go/common/logger"
	"github.com/nacos-group/nacos-sdk-go/vo"
)

func initNacos(conf Config) DiscoveryRegistry {

	// 1. 构建 ClientConfig
	clientConfig := constant.ClientConfig{
		NamespaceId:         conf.NameSpace,
		TimeoutMs:           5000,
		NotLoadCacheAtStart: true,
		LogLevel:            "info",
	}

	// 2. 构建 ServerConfig
	serverConfigs := []constant.ServerConfig{
		{
			IpAddr: conf.Address,
			Port:   uint64(conf.Port),
		},
	}

	// 3. 创建 NamingClient
	namingCli, err := clients.NewNamingClient(
		vo.NacosClientParam{
			ClientConfig:  &clientConfig,
			ServerConfigs: serverConfigs,
		},
	)
	if err != nil {
		logger.Error("failed to create nacos naming client", slog.String("error", err.Error()))
		return nil
	}

	logger.Info("nacos naming client created",
		slog.String("address", conf.Address),
		slog.Int("port", conf.Port),
		slog.String("namespace", conf.NameSpace),
		slog.String("group", conf.GroupId),
	)

	// 4. Kratos registry options
	var opts []nacos.Option
	if conf.GroupId != "" {
		opts = append(opts, nacos.WithGroup(conf.GroupId))
	}

	// 5. 创建 Kratos Registry
	registry := nacos.New(namingCli.(naming_client.INamingClient), opts...)

	logger.Info("nacos registry initialized")

	return registry
}
