package registry

import (
	"log/slog"
	"time"

	"github.com/go-kratos/kratos/contrib/registry/consul/v2"
	"github.com/hashicorp/consul/api"
)

func initConsul(conf Config) DiscoveryRegistry {
	apiCfg := api.DefaultConfig()
	apiCfg.Address = conf.Address

	apiClient, err := api.NewClient(apiCfg)
	if err != nil {
		slog.Error("failed to create consul api client", slog.String("error", err.Error()))
		return nil
	}

	slog.Info("consul api client created",
		slog.String("address", apiCfg.Address),
		slog.String("namespace", conf.NameSpace), // 虽然 Consul 不使用该字段，但保持结构统一
		slog.String("group", conf.GroupId),       // 同上
	)

	// 3. Registry Options（可扩展）
	opts := []consul.Option{
		consul.WithHealthCheck(true),
		consul.WithHealthCheckInterval(10),  // 默认心跳检查间隔，可按需调整
		consul.WithTimeout(5 * time.Second), // 查询超时保护
	}

	registry := consul.New(apiClient, opts...)

	slog.Info("consul registry initialized")

	return registry
}
