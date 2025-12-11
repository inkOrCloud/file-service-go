package module

import "go.uber.org/fx"

var Module = fx.Module(
	"file manager driver module",
	fx.Provide(Starter),
)
