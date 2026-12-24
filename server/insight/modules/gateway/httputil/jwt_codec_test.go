package httputil

import (
	"testing"
	"time"
)

/*
功能: TestHS256TokenRoundTrip 验证 HS256 JWT 签发、验签、篡改拦截与过期拦截
*/
func TestHS256TokenRoundTrip(t *testing.T) {
	secret := "test-insight-secret"
	claims := JWTClaims{
		SessionID:      "sess-001",
		Username:       "admin",
		Role:           RoleSuperAdmin,
		SessionVersion: 3,
		IssuedAt:       time.Now().Unix(),
		ExpiresAt:      time.Now().Add(1 * time.Hour).Unix(),
	}

	token, err := SignHS256Token(claims, secret)
	if err != nil {
		t.Fatalf("sign token failed: %v", err)
	}
	parsed, err := VerifyHS256Token(token, secret)
	if err != nil {
		t.Fatalf("verify token failed: %v", err)
	}
	if parsed.SessionID != claims.SessionID || parsed.Username != claims.Username || parsed.SessionVersion != claims.SessionVersion {
		t.Fatalf("claims mismatch: got %+v", parsed)
	}

	if _, err := VerifyHS256Token(token, "wrong-secret"); err == nil {
		t.Fatalf("expected error with wrong secret")
	}

	expiredClaims := claims
	expiredClaims.ExpiresAt = time.Now().Add(-10 * time.Second).Unix()
	expiredToken, err := SignHS256Token(expiredClaims, secret)
	if err != nil {
		t.Fatalf("sign expired token failed: %v", err)
	}
	if _, err := VerifyHS256Token(expiredToken, secret); err == nil {
		t.Fatalf("expected error for expired token")
	}
}
