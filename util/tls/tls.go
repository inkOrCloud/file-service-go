package tls

import (
	"crypto/tls"
	"log/slog"
)

func GetTLSConfig(conf Config) (*tls.Config, error) {
	if conf.Enable {
		cert, err := tls.LoadX509KeyPair(conf.CertFile, conf.KeyFile)
		if err != nil {
			slog.Error("failed to load tls key pair", "error", err.Error())
			return nil, err
		}
		config := &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS12,
		}
		slog.Info("tls is enabled")
		return config, nil
	}

	slog.Info("tls is disabled, skipping tls config")
	return nil, nil
}
