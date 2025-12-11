package util

import (
	"log/slog"
	"os"
	"strconv"

	consulconfig "github.com/go-kratos/kratos/contrib/config/consul/v2"
	nacosconfig "github.com/go-kratos/kratos/contrib/config/nacos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/hashicorp/consul/api"
	"github.com/nacos-group/nacos-sdk-go/clients"
	"github.com/nacos-group/nacos-sdk-go/common/constant"
	"github.com/nacos-group/nacos-sdk-go/vo"
)

const (
	EnvKeyCenterType      = "CENTER_TYPE"
	EnvKeyCenterAddr      = "CENTER_ADDR"
	EnvKeyCenterPort      = "CENTER_PORT"
	EnvKeyCenterNameSpace = "CENTER_NAME_SPACE"
	EnvKeyCenterGroupId   = "CENTER_GROUP_ID"
)

const (
	CenterTypeNacos  = "nacos"
	CenterTypeConsul = "consul"
	NoCenter         = "none"
)

// BuildConfigOption builds a config.Config based on environment variables and the given configId.
// configId: Identifier for the configuration, corresponding to dataId under nacos and path under consul
func BuildConfigOption(configId string) []config.Option {
	slog.Info("init config source")
	var configOp []config.Option
	var centerType = os.Getenv(EnvKeyCenterType)
	var centerAddr = os.Getenv(EnvKeyCenterAddr)
	var centerPortStr = os.Getenv(EnvKeyCenterPort)
	var centerPort, err = strconv.Atoi(centerPortStr)
	var centerNameSpace = os.Getenv(EnvKeyCenterNameSpace)
	if err != nil && centerPortStr != "" {
		panic("CENTER_PORT is not a number")
	}
	var centerGroupId = os.Getenv(EnvKeyCenterGroupId)
	var initNacos = func() {
		if centerGroupId == "" {
			centerGroupId = "DEFAULT_GROUP"
		}
		clientConfig := &constant.ClientConfig{
			NamespaceId: centerNameSpace,
		}
		serverConfig := constant.ServerConfig{
			IpAddr: centerAddr,
			Port:   uint64(centerPort),
		}
		configClient, err := clients.NewConfigClient(
			vo.NacosClientParam{
				ClientConfig:  clientConfig,
				ServerConfigs: []constant.ServerConfig{serverConfig},
			},
		)
		if err != nil {
			panic(err)
		}
		configOp = append(configOp, config.WithSource(
			nacosconfig.NewConfigSource(
				configClient,
				nacosconfig.WithGroup(centerGroupId),
				nacosconfig.WithDataID(configId),
			),
		))
	}
	var initConsul = func() {
		clientConfig := &api.Config{
			Address: centerAddr + ":" + centerPortStr,
		}
		if centerNameSpace != "" {
			clientConfig.Namespace = centerNameSpace
		}
		client, err := api.NewClient(clientConfig)
		if err != nil {
			panic(err)
		}
		consulSource, err := consulconfig.New(client, consulconfig.WithPath(configId))
		if err != nil {
			panic(err)
		}
		configOp = append(configOp, config.WithSource(consulSource))
	}
	switch centerType {
	case CenterTypeNacos:
		slog.Info("init nacos")
		initNacos()
	case CenterTypeConsul:
		slog.Info("init consul")
		initConsul()
	case NoCenter, "":
		slog.Info("no remote config center")
	default:
		panic("unknown config center type")
	}
	return configOp
}
