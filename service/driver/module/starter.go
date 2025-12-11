package module

import (
	"context"
	"file-service-go/config/service"
	"file-service-go/service/driver"
	"file-service-go/service/driver/s3"
	"file-service-go/util/provider"
	"file-service-go/util/provider/rw"
	"fmt"
	"log/slog"

	"github.com/go-kratos/kratos/v2/config"
	"go.uber.org/fx"
)

const FileManagerConfigKey = "file_manager"

type Type string

const (
	TypeS3 Type = "s3"
)

type Config struct {
	Type Type
}

func createDriver(driverType Type, value config.Value) (driver.FileManagerDriver, error) {
	switch driverType {
	case TypeS3:
		conf := &s3.Config{}
		if err := value.Scan(conf); err != nil {
			slog.Error("file driver starter failed to scan s3 config", "error", err)
		}
		if err := value.Scan(conf); err != nil {
			slog.Error("file driver starter failed to scan s3 config", "error", err)
			return nil, err
		}
		slog.Info("file driver starter creating s3 driver")
		d, err := s3.New(conf)
		if err != nil {
			slog.Error("file driver starter failed to create s3 driver", "error", err)
			return nil, err
		}
		slog.Info("file driver starter s3 driver created")
		return d, nil
	default:
		slog.Error("file driver starter unknown type", "type", driverType)
		panic("file driver starter unknown type: " + string(driverType))
	}
}

var Starter = fx.Annotate(
	func(lc fx.Lifecycle, conf config.Config) provider.Provider[driver.FileManagerDriver] {
		slog.Info("file driver starter initialized")
		value := conf.Value(FileManagerConfigKey)
		c := &Config{}
		if err := value.Scan(c); err != nil {
			slog.Error("file driver starter failed to scan config", "error", err)
			panic(err)
		}
		slog.Info("file driver starter config loaded", "type", c.Type)
		var p provider.Provider[driver.FileManagerDriver]
		p = rw.New[driver.FileManagerDriver](nil, func(v driver.FileManagerDriver) error {
			if v != nil {
				err := v.Close()
				if err != nil {
					slog.Error("file driver starter failed to close driver", "error", err)
				} else {
					slog.Info("file driver starter driver closed")
				}
				return err
			}
			return nil
		})
		d, err := createDriver(c.Type, conf.Value(string(c.Type)))
		if err != nil {
			slog.Error("file driver starter failed to create driver", "error", err)
			panic(err)
		}
		_ = p.Swap(d)
		err = conf.Watch(FileManagerConfigKey, func(key string, value config.Value) {
			c := &Config{}
			if err := value.Scan(c); err != nil {
				slog.Error("file driver starter failed to scan config", "error", err)
				return
			}
			slog.Info("file driver starter config changed", "type", c.Type)
			newD, err := createDriver(c.Type, conf.Value(string(c.Type)))
			if err != nil {
				slog.Error("file driver starter failed to create driver", "error", err)
				return
			}
			err = p.Swap(newD)
			if err != nil {
				slog.Error("file driver starter failed to swap driver", "error", err)
				return
			}
			slog.Info("file driver starter driver swapped successfully")
		})
		lc.Append(fx.Hook{
			OnStop: func(ctx context.Context) error {
				slog.Info("file driver starter shutting down")
				if err := p.Swap(nil); err != nil {
					slog.Error("file driver starter failed to close driver", "error", err)
					return err
				}
				return nil
			},
		})
		return p
	},
	fx.ParamTags("", fmt.Sprintf(`name:"%s"`, service.FXAnnotationName)),
)
