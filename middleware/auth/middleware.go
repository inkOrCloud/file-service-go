package auth

import (
	"context"
	"encoding/base64"
	jwtconfig "file-service-go/config/jwt"
	"fmt"
	"log/slog"
	"time"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const UserInfoKey = "user_info"

func NewMiddleWare(conf config.Config) middleware.Middleware {
	var m middleware.Middleware = func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			slog.Debug("auth middleware invoked")
			transporter, ok := transport.FromServerContext(ctx)
			if ok {
				keys := &jwtconfig.Config{}
				if err := conf.Scan(keys); err != nil {
					slog.Error("failed to scan jwt config", "error", err)
					return nil, fmt.Errorf("failed to scan jwt config: %w", err)
				}
				slog.Debug("transport found", "operation", transporter.Operation())
				header := transporter.RequestHeader()
				jwtStr := header.Get("Authorization")
				if jwtStr == "" {
					slog.Warn("missing authorization token")
					return nil, status.Errorf(codes.PermissionDenied, "missing authorization token")
				}
				isVali := false
				for _, key := range keys.Keys {
					keyBytes, err := base64.StdEncoding.DecodeString(key.Key)
					if err != nil {
						slog.Error("failed to decode public key", "error", err)
						continue
					}
					publicKey, err := jwt.ParseRSAPublicKeyFromPEM(keyBytes)
					keyFunc := func(token *jwt.Token) (interface{}, error) {
						if _, ok := token.Method.(*jwt.SigningMethodECDSA); !ok {
							return nil, status.Errorf(
								codes.PermissionDenied,
								"unexpected signing method: %v",
								token.Header["alg"],
							)
						}
						return publicKey, nil
					}
					if err != nil {
						slog.Error("failed to parse RSA public key", "error", err)
						continue
					}
					userInfo := UserInfo{}
					token, err := jwt.ParseWithClaims(
						jwtStr,
						&userInfo,
						keyFunc,
						jwt.WithValidMethods([]string{jwt.SigningMethodES256.Alg()}),
						jwt.WithExpirationRequired(),
					)
					if err != nil {
						slog.Error("failed to parse JWT token", "error", err, "token", jwtStr)
						continue
					}
					exp, err := userInfo.GetExpirationTime()
					if err != nil {
						slog.Error("failed to get expiration time from token", "error", err, "token", jwtStr)
						continue
					}
					if time.Now().After(exp.Time) {
						slog.Error("token has expired", "token", jwtStr)
						break
					}
					if token.Valid {
						isVali = true
						ctx = context.WithValue(ctx, UserInfoKey, &userInfo)
						break
					}
				}
				if !isVali {
					slog.Warn("no valid JWT token found", "token", jwtStr)
					return nil, status.Errorf(codes.PermissionDenied, "invalid authorization token")
				}
			}
			return next(ctx, req)
		}
	}
	return m
}
