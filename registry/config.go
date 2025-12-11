package registry

const ConfigKey = "registry"

type OriginType string

const (
	NacosRegistryType  OriginType = "nacos"
	ConsulRegistryType            = "consul"
	NoRegistryType                = "none"
)

type Config struct {
	Type      OriginType `json:"type"`
	Address   string     `json:"address"`
	Port      int        `json:"port"`
	NameSpace string     `json:"namespace"`
	GroupId   string     `json:"group_id"`
}
