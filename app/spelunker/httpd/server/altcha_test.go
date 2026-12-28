package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/aaronland/go-http/v5/altcha"
)

func TestDeriveAltchaURI(t *testing.T) {

	ctx := context.Background()

	altcha_uri := "altcha://?audience=test&secret={secret}&session-secret={session-secret}"

	derived, err := deriveAltchaURI(ctx, altcha_uri, "constant://?val=a%26b%0A", "constant://?val=second")

	if err != nil {
		t.Fatalf("Failed to derive URI, %v", err)
	}

	u, err := url.Parse(derived)

	if err != nil {
		t.Fatalf("Failed to parse derived URI, %v", err)
	}

	q := u.Query()

	if q.Get("secret") != "a&b" || q.Get("session-secret") != "second" || q.Get("audience") != "test" {
		t.Fatalf("Unexpected parameters, %v", q)
	}

	literal_uri := "altcha://?audience=test&secret=abc&session-secret=def"

	derived, err = deriveAltchaURI(ctx, literal_uri, "constant://?val=ignored", "")

	if err != nil || derived != literal_uri {
		t.Fatalf("Expected URI without placeholders to be unchanged, %s %v", derived, err)
	}

	_, err = deriveAltchaURI(ctx, altcha_uri, "constant://?val=first", "")

	if err == nil {
		t.Fatalf("Expected an error for a placeholder without a matching URI")
	}
}

func TestGatedHandlerFunc(t *testing.T) {

	ctx := context.Background()

	gate, err := altcha.NewGate(ctx, "debug://")

	if err != nil {
		t.Fatalf("Failed to create gate, %v", err)
	}

	ok_func := func(ctx context.Context) (http.Handler, error) {

		fn := func(rsp http.ResponseWriter, req *http.Request) {
			rsp.WriteHeader(http.StatusOK)
		}

		return http.HandlerFunc(fn), nil
	}

	h, err := gatedHandlerFunc(gate, ok_func)(ctx)

	if err != nil {
		t.Fatalf("Failed to create handler, %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rsp := httptest.NewRecorder()

	h.ServeHTTP(rsp, req)

	if rsp.Code != http.StatusUnauthorized {
		t.Fatalf("Expected %d without a session but got %d", http.StatusUnauthorized, rsp.Code)
	}
}
