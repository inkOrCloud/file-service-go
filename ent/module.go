package ent

import "go.uber.org/fx"

var Module = fx.Module(
	"ent",
	fx.Provide(Starter),
)
