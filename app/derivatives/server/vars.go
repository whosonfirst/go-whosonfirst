package server

import (
	"sync"

	"github.com/rs/cors"
	"github.com/whosonfirst/go-whosonfirst/v5/derivatives"
	"github.com/whosonfirst/go-whosonfirst/v5/derivatives/http"
)

// run_options is the private copy of the RunOptions passed to RunWithOptions.
var run_options *RunOptions

// prv is the derivatives provider shared by the handlers, created by setupCommon.
var prv derivatives.Provider

// uris_table is not currently used by this package.
var uris_table *http.URIs

// setupCommonOnce ensures setupCommon is only run once.
var setupCommonOnce sync.Once

// setupCommonError is the error, if any, recorded by setupCommon.
var setupCommonError error

// setupAPIOnce ensures setupAPI is only run once.
var setupAPIOnce sync.Once

// setupAPIError is the error, if any, recorded by setupAPI.
var setupAPIError error

// cors_wrapper adds CORS support to handlers. It is nil unless CORS is enabled.
var cors_wrapper *cors.Cors
