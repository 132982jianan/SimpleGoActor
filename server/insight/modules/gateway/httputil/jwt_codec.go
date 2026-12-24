package httputil

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

const jwtHeaderHS256 = `{"alg":"HS256","typ":"JWT"}` //固定 HS256 JWT 头部 JSON

/*
Insight GM 后台 JWT 载荷声明结构
*/
type JWTClaims struct {
	SessionID      string `json:"jti"` //数据库会话唯一标识
	Username       string `json:"sub"` //GM 用户名
	Role           string `json:"rol"` //账号角色标识
	SessionVersion int64  `json:"ver"` //账号会话版本号
	IssuedAt       int64  `json:"iat"` //签发时间戳（秒）
	ExpiresAt      int64  `json:"exp"` //过期时间戳（秒）
}

/*
功能: SignHS256Token 使用 HS256 算法签发标准 JWT 字符串
*/
func SignHS256Token(claims JWTClaims, secret string) (string, error) {
	// 1. 编码固定头部与声明载荷
	headerEncoded := base64.RawURLEncoding.EncodeToString([]byte(jwtHeaderHS256))
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("marshal jwt claims failed: %w", err)
	}
	payloadEncoded := base64.RawURLEncoding.EncodeToString(payloadBytes)

	// 2. 计算 HMAC-SHA256 签名并拼接三段式 JWT
	signingInput := headerEncoded + "." + payloadEncoded
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signingInput))
	signatureEncoded := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return signingInput + "." + signatureEncoded, nil
}

/*
功能: VerifyHS256Token 校验 HS256 JWT 签名与过期时间并解析载荷声明
*/
func VerifyHS256Token(token string, secret string) (*JWTClaims, error) {
	// 1. 拆分三段式 JWT 并重算签名执行常量时间比对
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("malformed jwt token")
	}
	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signingInput))
	expectedSig := mac.Sum(nil)
	actualSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(expectedSig, actualSig) {
		return nil, fmt.Errorf("invalid jwt signature")
	}

	// 2. 反序列化声明并校验过期时间
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("decode jwt payload failed: %w", err)
	}
	var claims JWTClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, fmt.Errorf("unmarshal jwt claims failed: %w", err)
	}
	if claims.ExpiresAt <= time.Now().Unix() {
		return nil, fmt.Errorf("jwt token expired")
	}
	if claims.SessionID == "" || claims.Username == "" {
		return nil, fmt.Errorf("incomplete jwt claims")
	}
	return &claims, nil
}
