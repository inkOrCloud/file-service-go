package task

import (
	"context"
	"file-service-go/config/service"
	"file-service-go/util/provider"
	"file-service-go/util/provider/rw"
	"fmt"
	"log/slog"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"
)

const ConfigKey = "task-manager"

type Config struct {
	RedisAddress string
}

var Starter = fx.Annotate(
	func(lc fx.Lifecycle, conf config.Config) provider.Provider[*Service] {
		slog.Info("initializing task service")
		c := &Config{}
		value := conf.Value(ConfigKey)
		if err := value.Scan(c); err != nil {
			slog.Error("scan task service config failed", "error", err)
			panic(fmt.Sprintf("scan task service config failed: %v", err))
		}
		redisOp, err := redis.ParseURL(c.RedisAddress)
		if err != nil {
			slog.Error("parse redis url failed", "error", err)
			panic(fmt.Sprintf("parse redis url failed: %v", err))
		}
		redisClient := redis.NewClient(redisOp)
		p := rw.New[*Service](&Service{redis: redisClient}, func(s *Service) error {
			if s != nil && s.redis != nil {
				slog.Info("closing task service")
				return s.redis.Close()
			}
			return nil
		})
		err = conf.Watch(ConfigKey, func(key string, value config.Value) {
			slog.Info("reloading task service config")
			newC := &Config{}
			if err := value.Scan(newC); err != nil {
				slog.Error("scan task service config failed", "error", err)
				return
			}
			redisOp, err := redis.ParseURL(newC.RedisAddress)
			if err != nil {
				slog.Error("parse redis url failed", "error", err)
				return
			}
			newRedisClient := redis.NewClient(redisOp)
			newService := &Service{redis: newRedisClient}
			if err := p.Swap(newService); err != nil {
				slog.Error("swap task service failed", "error", err)
				return
			}
		})
		if err != nil {
			slog.Error("watch task service config failed", "error", err)
			panic(fmt.Sprintf("watch task service config failed: %v", err))
		}
		lc.Append(fx.Hook{
			OnStop: func(ctx context.Context) error {
				slog.Info("task service shutting down")
				if err := p.Swap(nil); err != nil {
					slog.Error("task service shutdown failed", "error", err)
					return err
				}
				return nil
			},
		})
		slog.Info("task service initialized successfully")
		return p
	},
	fx.ParamTags("", fmt.Sprintf(`name:"%s"`, service.FXAnnotationName)),
)
