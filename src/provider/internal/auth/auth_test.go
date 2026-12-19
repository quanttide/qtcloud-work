package auth

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testKey(t *testing.T) (*rsa.PrivateKey, string) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return priv, string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
}

func signToken(t *testing.T, key *rsa.PrivateKey, claims map[string]any) string {
	t.Helper()
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	payload, _ := json.Marshal(claims)
	unsigned := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	sum := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func serviceClaims(scope string) map[string]any {
	now := time.Now()
	return map[string]any{
		"iss":   DefaultServiceIssuer,
		"sub":   "qtcloud-provider",
		"aud":   DefaultServiceAudience,
		"scope": scope,
		"iat":   now.Unix(),
		"exp":   now.Add(15 * time.Minute).Unix(),
	}
}

func TestServiceTokenAccepted(t *testing.T) {
	priv, pemText := testKey(t)
	a, err := New(Config{PublicKeyPEM: pemText})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "/workspaces", nil)
	r.Header.Set("Authorization", "Bearer "+signToken(t, priv, serviceClaims(ScopeProvider)))
	if status, _, _ := a.Authenticate(r); status != 0 {
		t.Fatalf("合法服务 token 应通过，得到 %d", status)
	}
}

func TestServiceTokenRejectsExpiredWrongAudienceAndMissingScope(t *testing.T) {
	priv, pemText := testKey(t)
	a, err := New(Config{PublicKeyPEM: pemText})
	if err != nil {
		t.Fatal(err)
	}

	expired := serviceClaims(ScopeProvider)
	expired["exp"] = time.Now().Add(-time.Minute).Unix()
	if status, code, _ := a.Authenticate(bearer(expired, priv, t)); status != http.StatusUnauthorized || code != "token_expired" {
		t.Errorf("过期 token status=%d code=%s，期望 401 token_expired", status, code)
	}

	otherAud := serviceClaims(ScopeProvider)
	otherAud["aud"] = "qtcloud-agent"
	if status, _, _ := a.Authenticate(bearer(otherAud, priv, t)); status != http.StatusUnauthorized {
		t.Errorf("audience 不符应 401，得到 %d", status)
	}

	noScope := serviceClaims("work:read")
	if status, _, _ := a.Authenticate(bearer(noScope, priv, t)); status != http.StatusForbidden {
		t.Errorf("缺少 scope 应 403，得到 %d", status)
	}

	tampered := bearer(serviceClaims(ScopeProvider), priv, t)
	tampered.Header.Set("Authorization", tampered.Header.Get("Authorization")+"x")
	if status, _, _ := a.Authenticate(tampered); status != http.StatusUnauthorized {
		t.Errorf("签名被篡改应 401，得到 %d", status)
	}
}

func TestLegacyTokenAcceptedAndMissingRejected(t *testing.T) {
	a, err := New(Config{LegacyToken: "legacy-token"})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "/workspaces", nil)
	r.Header.Set(LegacyHeader, "legacy-token")
	if status, _, _ := a.Authenticate(r); status != 0 {
		t.Fatalf("过渡令牌应通过，得到 %d", status)
	}

	r = httptest.NewRequest(http.MethodGet, "/workspaces", nil)
	r.Header.Set(LegacyHeader, "wrong")
	if status, _, _ := a.Authenticate(r); status != http.StatusUnauthorized {
		t.Errorf("错误过渡令牌应 401，得到 %d", status)
	}

	r = httptest.NewRequest(http.MethodGet, "/workspaces", nil)
	if status, _, _ := a.Authenticate(r); status != http.StatusUnauthorized {
		t.Errorf("缺凭据应 401，得到 %d", status)
	}
}

func TestUnconfiguredAuthenticatorFailClosed(t *testing.T) {
	a, err := New(Config{})
	if err != nil {
		t.Fatal(err)
	}
	if a != nil {
		t.Fatalf("未配置凭据应返回 nil，得到 %+v", a)
	}
	var nilAuth *Authenticator
	if status, code, _ := nilAuth.Authenticate(httptest.NewRequest(http.MethodGet, "/workspaces", nil)); status != http.StatusServiceUnavailable || code != "service_unavailable" {
		t.Errorf("未配置鉴权应 503，得到 %d %s", status, code)
	}
}

func bearer(claims map[string]any, key *rsa.PrivateKey, t *testing.T) *http.Request {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/workspaces", nil)
	r.Header.Set("Authorization", "Bearer "+signToken(t, key, claims))
	return r
}
