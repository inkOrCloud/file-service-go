package auth

import "github.com/golang-jwt/jwt/v5"

type UserInfo struct {
	UserId    int32 `json:"user_id"`
	ProfileId int32 `json:"profile_id"`
	jwt.RegisteredClaims
}
