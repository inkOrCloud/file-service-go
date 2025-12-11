package ent

import (
	"context"
	"file-service-go/config/service"
	"file-service-go/util/provider"
	"file-service-go/util/provider/rw"
	"fmt"
	"log/slog"

	config2 "github.com/go-kratos/kratos/v2/config"
	"go.uber.org/fx"
)

const DBConfigKey = "database"

type Config struct {
	DriverType string
	DSN        string
}

var Starter = fx.Annotate(
	func(lc fx.Lifecycle, config config2.Config) provider.Provider[*Client] {
		dbConfigValue := config.Value(DBConfigKey)
		dbConfig := &Config{}
		if err := dbConfigValue.Scan(dbConfig); err != nil {
			slog.Error("failed to scan database config", "error", err)
			panic(err)
		}
		client, err := Open(dbConfig.DriverType, dbConfig.DSN)
		if err != nil {
			slog.Error("failed to open database connection", "error", err)
			panic(err)
		}
		p := rw.New[*Client](client, func(c *Client) error {
			if c == nil {
				return nil
			}
			return c.Close()
		})
		err = config.Watch(DBConfigKey, func(key string, value config2.Value) {
			slog.Info("database config changed, reloading...", "key", key)
			newDBConfig := &Config{}
			if err := value.Scan(newDBConfig); err != nil {
				slog.Error("failed to scan new database config", "key", key, "error", err)
				return
			}
			newClient, err := Open(newDBConfig.DriverType, newDBConfig.DSN)
			if err != nil {
				slog.Error("failed to open new database connection", "key", key, "error", err)
				return
			}
			if err := p.Swap(newClient); err != nil {
				slog.Error("failed to swap database client", "key", key, "error", err)
				return
			}
			slog.Info("database client swapped successfully")
		})
		if err != nil {
			slog.Error("failed to watch database config", "error", err)
			panic(err)
		}
		lc.Append(fx.Hook{
			OnStop: func(ctx context.Context) error {
				slog.Info("database starter shutting down")
				if err := p.Swap(nil); err != nil {
					slog.Error("database starter failed to close client", "error", err)
					return err
				}
				return nil
			},
		})
		return p
	},
	fx.ParamTags("", fmt.Sprintf(`name:"%s"`, service.FXAnnotationName)),
)
