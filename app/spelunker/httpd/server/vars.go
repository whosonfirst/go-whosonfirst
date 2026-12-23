package server

import (
	html_template "html/template"
	"sync"

	"github.com/aaronland/go-http/v5/auth"
	"github.com/rs/cors"
	"github.com/whosonfirst/go-whosonfirst/v5/derivatives"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	wof_http "github.com/whosonfirst/go-whosonfirst/v5/spelunker/http"
)

// run_options is the private copy of the RunOptions passed to RunWithOptions.
var run_options *RunOptions

// sp is the Spelunker instance shared by the handlers.
var sp spelunker.Spelunker

// pr is the derivatives provider backed by sp.
var pr derivatives.Provider

// authenticator is the authenticator used by the web handlers.
var authenticator auth.Authenticator

// uris_table is the set of application URIs, including the root URL.
var uris_table *wof_http.URIs

// html_templates are the parsed HTML templates.
var html_templates *html_template.Template

// setupCommonOnce ensures setupCommon is only run once.
var setupCommonOnce sync.Once

// setupCommonError is the error, if any, recorded by setupCommon.
var setupCommonError error

// setupWWWOnce ensures setupWWW is only run once.
var setupWWWOnce sync.Once

// setupWWWError is the error, if any, recorded by setupWWW.
var setupWWWError error

// setupAPIOnce ensures setupAPI is only run once.
var setupAPIOnce sync.Once

// setupAPIError is the error, if any, recorded by setupAPI.
var setupAPIError error

// cors_wrapper adds CORS support to API handlers. It is created by setupAPI.
var cors_wrapper *cors.Cors
