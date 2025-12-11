package jwt

type PublicKey struct {
	Key        string `json:"key" yaml:"key"`
	CreateTime int64  `json:"create_time" yaml:"create_time"`
	TTL        int64  `json:"ttl" yaml:"ttl"`
}

type Config struct {
	Keys []PublicKey `json:"keys" yaml:"keys"`
}
