package lognest

import (
	"os"
	"strings"
	"time"
)

type Options struct {
	// APIKey is the X-API-KEY used to authenticate with the LogNest server.
	// Defaults to LOGNEST_API_KEY environment variable.
	APIKey string

	// EndpointURL is the full URL to the LogNest batch ingestion endpoint or just the base URL.
	// Defaults to LOGNEST_API_URL environment variable or "http://localhost:8000".
	EndpointURL string

	// BatchSize is the maximum number of logs to queue before sending a batch.
	// Defaults to 100 if <= 0.
	BatchSize int

	// FlushInterval is the maximum time to wait before sending a batch.
	// Defaults to 5 seconds if <= 0.
	FlushInterval time.Duration

	// Environment specifies the current environment (e.g. "production", "development").
	// Defaults to LOGNEST_ENVIRONMENT or NODE_ENV.
	Environment string

	// AppName specifies the application name.
	AppName string

	// AppVersion specifies the application version.
	AppVersion string

	// CaptureRequestBody determines if HTTP middlewares should read and log request bodies.
	CaptureRequestBody bool
}

// setDefaults sets default values for options.
func (o *Options) setDefaults() {
	if o.APIKey == "" {
		o.APIKey = os.Getenv("LOGNEST_API_KEY")
	}

	if o.EndpointURL == "" {
		o.EndpointURL = os.Getenv("LOGNEST_API_URL")
		if o.EndpointURL == "" {
			o.EndpointURL = "http://localhost:8000"
		}
	}

	// Normalize Endpoint URL (append /api/v1/logs/batch if it's just the base URL)
	if !strings.HasSuffix(o.EndpointURL, "/api/v1/logs/batch") {
		o.EndpointURL = strings.TrimSuffix(o.EndpointURL, "/") + "/api/v1/logs/batch"
	}

	if o.BatchSize <= 0 {
		o.BatchSize = 100
	}
	if o.FlushInterval <= 0 {
		o.FlushInterval = 5 * time.Second
	}

	if o.Environment == "" {
		o.Environment = os.Getenv("LOGNEST_ENVIRONMENT")
		if o.Environment == "" {
			o.Environment = os.Getenv("NODE_ENV")
		}
	}
}
