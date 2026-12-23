package server

import (
	"context"
	"net"
	gohttp "net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aaronland/go-http/v5/auth"
)

type denyAuthenticator struct {
	auth.Authenticator
}

func (denyAuthenticator) WrapHandler(gohttp.Handler) gohttp.Handler {

	return gohttp.HandlerFunc(func(rsp gohttp.ResponseWriter, req *gohttp.Request) {
		rsp.WriteHeader(gohttp.StatusUnauthorized)
	})
}

// Registration is global and must happen only once, even with -count > 1
var registerDeny = sync.OnceValue(func() error {

	return auth.RegisterAuthenticator(context.Background(), "deny", func(context.Context, string) (auth.Authenticator, error) {
		return denyAuthenticator{}, nil
	})
})

func TestAPIHandlersAreAuthenticated(t *testing.T) {

	ctx := context.Background()

	err := registerDeny()

	if err != nil {
		t.Fatalf("Failed to register authenticator, %v", err)
	}

	l, err := net.Listen("tcp", "127.0.0.1:0")

	if err != nil {
		t.Fatalf("Failed to find a free port, %v", err)
	}

	addr := l.Addr().String()
	l.Close()

	opts := &RunOptions{
		AuthenticatorURI:   "deny://",
		ServerURI:          "http://" + addr,
		SpatialDatabaseURI: "rtree://",
		PathAPI:            "/api",
		PathPing:           "/health/ping",
	}

	err_ch := make(chan error, 1)

	// The server runs until the test binary exits
	go func() {
		err_ch <- RunWithOptions(ctx, opts)
	}()

	for i := 0; ; i++ {

		rsp, err := gohttp.Get("http://" + addr + opts.PathPing)

		if err == nil {
			rsp.Body.Close()
			break
		}

		select {
		case err := <-err_ch:
			t.Fatalf("Server failed, %v", err)
		case <-time.After(20 * time.Millisecond):
		}

		if i > 250 {
			t.Fatalf("Server did not start, %v", err)
		}
	}

	for _, path := range []string{"point-in-polygon", "point-in-polygon-with-tile", "intersects"} {

		rsp, err := gohttp.Post("http://"+addr+"/api/"+path, "application/json", strings.NewReader("{}"))

		if err != nil {
			t.Fatalf("Failed to request %s, %v", path, err)
		}

		rsp.Body.Close()

		if rsp.StatusCode != gohttp.StatusUnauthorized {
			t.Errorf("Expected %s to require authentication, got status %d", path, rsp.StatusCode)
		}
	}
}
