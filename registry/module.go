package registry

import "go.uber.org/fx"

var Module = fx.Module(
	"registry module",
	fx.Provide(Starter),
)
