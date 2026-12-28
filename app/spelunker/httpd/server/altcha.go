package server

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aaronland/go-http/v5/altcha"
	"github.com/aaronland/go-http/v5/route"
	"github.com/aaronland/gocloud/runtimevar"
)

// runtimevar waits for a variable to exist, so lookups need a deadline.
const altcha_secret_timeout = 10 * time.Second

// deriveAltchaURI returns 'altcha_uri' with a "secret" parameter of "{secret}" replaced by the value of the
// runtimevar 'secret_uri', and a "session-secret" parameter of "{session-secret}" replaced by the value of
// 'session_secret_uri'. Leading and trailing whitespace is removed from those values. URIs which do not use
// the "altcha" scheme, or either placeholder, are returned unchanged.
func deriveAltchaURI(ctx context.Context, altcha_uri string, secret_uri string, session_secret_uri string) (string, error) {

	u, err := url.Parse(altcha_uri)

	if err != nil {
		// Do not include the error since it contains the URI and therefore the secrets.
		return "", fmt.Errorf("Failed to parse ALTCHA URI")
	}

	if u.Scheme != "altcha" {
		return altcha_uri, nil
	}

	q, err := url.ParseQuery(u.RawQuery)

	if err != nil {
		return "", fmt.Errorf("Failed to parse ALTCHA URI query")
	}

	params := []struct {
		name string
		uri  string
	}{
		{"secret", secret_uri},
		{"session-secret", session_secret_uri},
	}

	changed := false

	for _, p := range params {

		if q.Get(p.name) != "{"+p.name+"}" {
			continue
		}

		if p.uri == "" {
			return "", fmt.Errorf("?%s={%s} requires the -altcha-%s-uri flag", p.name, p.name, p.name)
		}

		var_ctx, cancel := context.WithTimeout(ctx, altcha_secret_timeout)
		defer cancel()

		value, err := runtimevar.StringVar(var_ctx, p.uri)

		if err != nil {
			return "", fmt.Errorf("Failed to derive ?%s= from -altcha-%s-uri, %w", p.name, p.name, err)
		}

		q.Set(p.name, strings.TrimSpace(value))
		changed = true
	}

	if !changed {
		return altcha_uri, nil
	}

	u.RawQuery = q.Encode()
	return u.String(), nil
}

// gatedHandlerFunc returns a route.RouteHandlerFunc whose handler requires a session from 'gate'. The handler
// derived from 'next' is still only initialized when it is first requested.
func gatedHandlerFunc(gate altcha.Gate, next route.RouteHandlerFunc) route.RouteHandlerFunc {

	return func(ctx context.Context) (http.Handler, error) {

		h, err := next(ctx)

		if err != nil {
			return nil, err
		}

		return altcha.EnsureSessionHandler(gate, h), nil
	}
}
