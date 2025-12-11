package middleware

import (
	"file-service-go/config/jwt"
	"file-service-go/middleware/auth"
	"file-service-go/middleware/protovalidate"
	"fmt"

	"go.uber.org/fx"
)

const Group = "middleware"

var Module = fx.Module(
	"middleware",
	fx.Provide(fx.Annotated{Group: Group, Target: protovalidate.NewMiddleware}),
	fx.Provide(
		fx.Annotate(
			auth.NewMiddleWare,
			fx.ParamTags(fmt.Sprintf(`name:"%s"`, jwt.FXAnnotationName)),
			fx.ResultTags(`group:"`+Group+`"`),
		),
	),
)
