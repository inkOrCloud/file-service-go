package task

import "go.uber.org/fx"

var Module = fx.Module(
	"task service module",
	fx.Provide(Starter),
)
