package server

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/rs/cors"
	"github.com/whosonfirst/go-whosonfirst/v5/derivatives"
)

// setupCommon creates the derivatives provider, recording any failure in setupCommonError.
func setupCommon() {

	ctx := context.Background()
	var err error

	// defined in vars.go
	prv, err = derivatives.NewProvider(ctx, run_options.ProviderURI)

	if err != nil {
		setupCommonError = fmt.Errorf("Failed to set up provider, %w", err)
		return
	}
}

// setupAPI performs the common setup and, if enabled, configures CORS, recording any failure in setupAPIError.
func setupAPI() {

	setupCommonOnce.Do(setupCommon)

	if setupCommonError != nil {
		slog.Error("Failed to set up common configuration", "error", setupCommonError)
		setupAPIError = fmt.Errorf("Failed to set up common configuration, %w", setupCommonError)
		return
	}

	if run_options.EnableCORS {

		cors_wrapper = cors.New(cors.Options{
			AllowedOrigins:   run_options.CORSAllowedOrigins,
			AllowCredentials: false,
			Debug:            false,
		})
	}
}
