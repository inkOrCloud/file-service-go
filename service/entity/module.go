package entity

import (
	"file-service-go/ent"
	"file-service-go/util/provider"
	"file-service-go/util/provider/atomic"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"entity service",
	fx.Provide(func(db provider.Provider[*ent.Client]) provider.Provider[*Service] {
		return atomic.New[*Service](NewService(db))
	}),
)
