package model

import "errors"

// Common errors
var (
	ErrDatabase = errors.New("database error")
)

// User auth errors
var (
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrUserEmptyCredentials = errors.New("empty credentials")
)

// Token auth errors
var (
	ErrTokenNotProvided = errors.New("token not provided")
	ErrTokenInvalid     = errors.New("token invalid")
)

// Redemption errors
var ErrRedeemFailed = errors.New("redeem.failed")

// ErrRedeemAgentMismatch 用户已归属其他代理，不能兑换该代理的卡密
var ErrRedeemAgentMismatch = errors.New("该卡密不属于你的服务商，无法兑换，请向你的服务商购买卡密")

// 2FA errors
var ErrTwoFANotEnabled = errors.New("2fa not enabled")
