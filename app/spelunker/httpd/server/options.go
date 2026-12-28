package server

import (
	"context"
	"flag"
	"fmt"
	html_template "html/template"
	io_fs "io/fs"
	"net/url"

	"github.com/aaronland/go-http/v5/route"
	"github.com/mitchellh/copystructure"
	"github.com/sfomuseum/go-flags/flagset"
	sfom_funcs "github.com/sfomuseum/go-template/funcs"
	wof_http "github.com/whosonfirst/go-whosonfirst/v5/spelunker/http"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker/http/static"
	wof_funcs "github.com/whosonfirst/go-whosonfirst/v5/spelunker/http/templates/funcs"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker/http/templates/html"
)

// RunOptions defines options for the Spelunker web application.
type RunOptions struct {
	// ServerURI is the aaronland/go-http/v5/server.Server URI used to listen for requests.
	ServerURI string `json:"server_uri"`
	// SpelunkerURI is the URI of the underlying Spelunker database.
	SpelunkerURI string `json:"spelunker_uri"`
	// AuthenticatorURI is the aaronland/go-http/v5/auth.Authenticator URI used by the web handlers.
	AuthenticatorURI string `json:"authenticator_uri"`
	// AltchaURI is the aaronland/go-http/v5/altcha.Gate URI protecting record, search and listing pages.
	// If empty then "null://", which lets every request through, is used.
	AltchaURI string `json:"altcha_uri"`
	// AltchaSecretURI is the gocloud.dev/runtimevar URI used when the "secret" parameter of AltchaURI is "{secret}".
	AltchaSecretURI string `json:"altcha_secret_uri"`
	// AltchaSessionSecretURI is the gocloud.dev/runtimevar URI used when the "session-secret" parameter of
	// AltchaURI is "{session-secret}".
	AltchaSessionSecretURI string `json:"altcha_session_secret_uri"`
	// URIs are the paths that handlers are registered on.
	URIs *wof_http.URIs `json:"uris"`
	// HTMLTemplates are the filesystems whose "*.html" files are parsed as templates.
	HTMLTemplates []io_fs.FS `json:"templates,omitemtpy"`
	// HTMLTemplateFuncs are the functions available to HTML templates.
	HTMLTemplateFuncs html_template.FuncMap `json:"template_funcs,omitempty"`
	// StaticAssets is the filesystem of static files served by the application.
	StaticAssets io_fs.FS `json:"static_assets,omitempty"`
	// CustomHandlers maps paths to additional handlers. It is not currently used by RunWithOptions.
	CustomHandlers map[string]route.RouteHandlerFunc `json:"custom_handlers,omitempty"`
	// Verbose enables debug logging.
	Verbose bool `json:"verbose"`
}

// Clone returns a copy of o, or an error if copying fails. HTMLTemplates, HTMLTemplateFuncs and StaticAssets
// are shared with o rather than deep copied.
func (o *RunOptions) Clone() (*RunOptions, error) {

	v, err := copystructure.Copy(o)

	if err != nil {
		return nil, fmt.Errorf("Failed to create local run options, %w", err)
	}

	new_opts := v.(*RunOptions)

	// Things that aren't handled by copystructure
	// TBD...

	new_opts.HTMLTemplates = o.HTMLTemplates
	new_opts.HTMLTemplateFuncs = o.HTMLTemplateFuncs
	new_opts.StaticAssets = o.StaticAssets

	return new_opts, nil
}

// RunOptionsFromFlagSet parses fs, applies SPELUNKER-prefixed environment variables to its flags
// and returns a RunOptions derived from the result.
func RunOptionsFromFlagSet(ctx context.Context, fs *flag.FlagSet) (*RunOptions, error) {

	flagset.Parse(fs)

	err := flagset.SetFlagsFromEnvVars(fs, "SPELUNKER")

	if err != nil {
		return nil, fmt.Errorf("Failed to assign flags from environment variables, %w", err)
	}

	return RunOptionsFromParsedFlags(ctx)
}

// RunOptionsFromParsedFlags returns a RunOptions derived from the already-parsed package level flag values,
// using the default URIs, templates and static assets. It also updates the package level root_url and uris_table
// variables. args are ignored. It returns an error if the root URL can't be parsed.
func RunOptionsFromParsedFlags(ctx context.Context, args ...string) (*RunOptions, error) {

	if root_url == "" {
		root_url = server_uri
	}

	root_u, err := url.Parse(root_url)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse root_url '%s', %w", root_url, err)
	}

	uris_table = wof_http.DefaultURIs()
	uris_table.RootURL = root_u.String()

	t_funcs := html_template.FuncMap{
		"IsAvailable": sfom_funcs.IsAvailable,
		// "Add":              sfom_funcs.Add,
		"JoinPath": sfom_funcs.JoinPath,
		// "QRCodeB64":        sfom_funcs.QRCodeB64,
		// "QRCodeDataURI":    sfom_funcs.QRCodeDataURI,
		// "IsEven":           sfom_funcs.IsEven,
		// "IsOdd":            sfom_funcs.IsOdd,
		"FormatStringTime": sfom_funcs.FormatStringTime,
		"FormatUnixTime":   sfom_funcs.FormatUnixTime,
		"GjsonGet":         sfom_funcs.GjsonGet,
		// https://github.com/golang/go/issues/57773
		"URIForId":         wof_http.URIForIdSimple,
		"URIForRecent":     wof_http.URIForRecentSimple,
		"NameForSource":    wof_funcs.NameForSource,
		"FormatNumber":     wof_funcs.FormatNumber,
		"AppendPagination": wof_funcs.AppendPagination,
		"IsAPlacetype":     wof_funcs.IsAPlacetype,
	}

	opts := &RunOptions{
		ServerURI:              server_uri,
		AuthenticatorURI:       authenticator_uri,
		SpelunkerURI:           spelunker_uri,
		AltchaURI:              altcha_uri,
		AltchaSecretURI:        altcha_secret_uri,
		AltchaSessionSecretURI: altcha_session_secret_uri,
		URIs:                   uris_table,
		HTMLTemplates:          []io_fs.FS{html.FS},
		HTMLTemplateFuncs:      t_funcs,
		StaticAssets:           static.FS,
		Verbose:                verbose,
	}

	return opts, nil
}
