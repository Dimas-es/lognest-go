package lognest

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

// responseWriterInterceptor intercepts the HTTP response to capture the status code.
type responseWriterInterceptor struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriterInterceptor) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// getIP extracts the IP address from headers or RemoteAddr.
func getIP(r *http.Request) string {
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		ips := strings.Split(ip, ",")
		return strings.TrimSpace(ips[0])
	}
	return r.RemoteAddr
}

// isNoise checks if a request is noise that should be ignored (matching JS Next.js/Express logic).
func isNoise(method, path string) bool {
	if strings.HasPrefix(path, "/_next") ||
		strings.HasPrefix(path, "/__next") ||
		path == "/favicon.ico" ||
		strings.Contains(path, "/_next/webpack-hmr") ||
		strings.Contains(path, "/api/v1/logs") {
		return true
	}

	// Skip static assets
	if isStaticAsset(path) {
		return true
	}

	// Skip GET requests to /api/* to reduce noise
	if method == "GET" && strings.HasPrefix(path, "/api/") {
		return true
	}

	return false
}

// HTTPMiddleware is a standard net/http middleware that automatically captures
// HTTP requests and logs them using the LogNest Client.
func HTTPMiddleware(client *Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			urlPath := r.URL.Path

			if isNoise(r.Method, urlPath) {
				next.ServeHTTP(w, r)
				return
			}

			start := time.Now()

			// Intercept the response writer to capture the status code
			interceptor := &responseWriterInterceptor{
				ResponseWriter: w,
				statusCode:     http.StatusOK, // default to 200 if WriteHeader is not called
			}

			// Process request
			next.ServeHTTP(interceptor, r)

			// Calculate latency
			latency := time.Since(start).Milliseconds()

			// Log the request
			client.LogHTTP(HTTPRequestDetails{
				URL:        urlPath,
				Method:     r.Method,
				StatusCode: interceptor.statusCode,
				UserAgent:  r.UserAgent(),
				IP:         getIP(r),
				LatencyMs:  latency,
				Timestamp:  start.UTC().Format(time.RFC3339),
			})
		})
	}
}

// AuditMiddleware (equivalent to expressMutationMiddleware) captures only mutations (POST, PUT, DELETE, PATCH).
// It logs them as audit events using client.Audit.
func AuditMiddleware(client *Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			method := r.Method
			if method == "GET" || method == "OPTIONS" || method == "HEAD" {
				next.ServeHTTP(w, r)
				return
			}

			urlPath := r.URL.Path

			// Check ignored paths (e.g. self-calls)
			if strings.Contains(urlPath, "/api/v1/logs") {
				next.ServeHTTP(w, r)
				return
			}

			start := time.Now()

			var requestPayload interface{}
			if client.opts.CaptureRequestBody {
				if r.Body != nil {
					bodyBytes, _ := io.ReadAll(r.Body)
					// Restore r.Body
					r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

					// Try to parse bodyBytes as JSON
					var parsed map[string]interface{}
					if err := json.Unmarshal(bodyBytes, &parsed); err == nil {
						requestPayload = parsed
					} else {
						// Fallback to string if not valid JSON
						requestPayload = string(bodyBytes)
					}
				}
			}

			// Intercept ResponseWriter
			interceptor := &responseWriterInterceptor{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			next.ServeHTTP(interceptor, r)

			duration := time.Since(start).Milliseconds()

			// Infer resource name from URL path (e.g. /api/tickets -> Ticket)
			parts := strings.Split(strings.Split(urlPath, "?")[0], "/")
			var cleanParts []string
			for _, p := range parts {
				if p != "" {
					cleanParts = append(cleanParts, p)
				}
			}

			rawResource := "resource"
			if len(cleanParts) > 0 {
				rawResource = cleanParts[len(cleanParts)-1]
			}
			// Capitalize resource
			resource := rawResource
			if len(rawResource) > 0 {
				resource = strings.ToUpper(rawResource[:1]) + rawResource[1:]
			}

			action := "OTHER"
			switch method {
			case "POST":
				action = "CREATE"
			case "PUT", "PATCH":
				action = "UPDATE"
			case "DELETE":
				action = "DELETE"
			}

			client.Audit(AuditLogRequest{
				Action:         action,
				Resource:       resource,
				PerformedBy:    "anonymous", // default matching JS
				StatusCode:     interceptor.statusCode,
				RequestPayload: requestPayload,
				Changes: map[string]interface{}{
					"duration_ms": duration,
				},
			})
		})
	}
}
