package manage

import "go.uber.org/fx"

var Module = fx.Module(
	"file manage service module",
	fx.Provide(Starter),
)
