package protovalidate

import (
	"context"
	"log/slog"

	"buf.build/go/protovalidate"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/selector"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

var SelectorPaths = []string{
	"oj.demo.file.v1.Service/FinishUploadFileTask",
	"oj.demo.file.v1.Service/AbortUploadFileTask",
	"oj.demo.file.v1.Service/GetFileGetUrl",
	"oj.demo.file.v1.Service/DeleteFile",
}

func NewMiddleware() middleware.Middleware {
	var m middleware.Middleware = func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			slog.Debug("protovalidate middleware: validating request")
			if v, ok := req.(proto.Message); ok {
				err := protovalidate.Validate(v)
				if err != nil {
					slog.Warn("protovalidate middleware: validation failed", "error", err)
					return nil, status.Errorf(codes.InvalidArgument, "%s", err.Error())
				}
			}
			return next(ctx, req)
		}
	}
	s := selector.Server(m)
	for _, path := range SelectorPaths {
		s = s.Path(path)
	}
	m = s.Build()
	return m
}
