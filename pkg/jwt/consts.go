package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	accessSecret  = []byte("Welcome_To_Red_Rock")
	refreshSecret = []byte("I_Want_To_Join_Red_Rock")
	AccessTTL     = 15 * time.Minute   // 访问令牌有效期
	RefreshTTL    = 7 * 24 * time.Hour // 刷新令牌有效期
	issuer        = "StuClassMS.ApiNode"
)

type CustomClaims struct {
	UUID   string `json:"uuid"`
	UserID string `json:"uid"`
	Role   string `json:"role"` // "admin" or "student"
	Type   string `json:"type"` // "access" or "refresh"
	jwt.RegisteredClaims
}
