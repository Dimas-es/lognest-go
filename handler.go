package lognest

import (
	"context"
	"log/slog"
)

type SlogHandler struct {
	client *Client
	opts   slog.HandlerOptions
	attrs  []slog.Attr
	group  string
}

// NewSlogHandler creates a new slog.Handler that forwards logs to the LogNest Client.
func NewSlogHandler(client *Client, opts *slog.HandlerOptions) *SlogHandler {
	var handlerOpts slog.HandlerOptions
	if opts != nil {
		handlerOpts = *opts
	}
	return &SlogHandler{
		client: client,
		opts:   handlerOpts,
	}
}

func (h *SlogHandler) Enabled(ctx context.Context, level slog.Level) bool {
	minLevel := slog.LevelInfo
	if h.opts.Level != nil {
		minLevel = h.opts.Level.Level()
	}
	return level >= minLevel
}

func (h *SlogHandler) Handle(ctx context.Context, r slog.Record) error {
	payload := make(map[string]interface{})

	// Add attributes from the handler configuration
	for _, attr := range h.attrs {
		payload[attr.Key] = attr.Value.Any()
	}

	// Add attributes from the log record
	r.Attrs(func(attr slog.Attr) bool {
		payload[attr.Key] = attr.Value.Any()
		return true
	})

	// Map slog.Level to LogNest Severity levels (INFO, WARNING, ERROR)
	severity := "INFO"
	switch {
	case r.Level >= slog.LevelError:
		severity = "ERROR"
	case r.Level >= slog.LevelWarn:
		severity = "WARNING"
	default:
		severity = "INFO"
	}

	// Extract event_type (LogNest expects 'namespace.action' format, e.g. 'auth.login')
	// If not provided, fallback to 'app.log'
	eventType := "app.log"
	if et, ok := payload["event_type"].(string); ok {
		eventType = et
		delete(payload, "event_type")
	}

	// Extract status_code if present
	var statusCode *int
	if sc, ok := payload["status_code"]; ok {
		var code int
		switch v := sc.(type) {
		case int:
			code = v
			statusCode = &code
		case int64:
			code = int(v)
			statusCode = &code
		case float64:
			code = int(v)
			statusCode = &code
		}
		delete(payload, "status_code")
	}

	req := LogIngestionRequest{
		EventType:  eventType,
		Severity:   severity,
		Message:    r.Message,
		Payload:    payload,
		StatusCode: statusCode,
	}

	h.client.Send(req)
	return nil
}

func (h *SlogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newAttrs := make([]slog.Attr, len(h.attrs)+len(attrs))
	copy(newAttrs, h.attrs)
	copy(newAttrs[len(h.attrs):], attrs)
	return &SlogHandler{
		client: h.client,
		opts:   h.opts,
		attrs:  newAttrs,
		group:  h.group,
	}
}

func (h *SlogHandler) WithGroup(name string) slog.Handler {
	return &SlogHandler{
		client: h.client,
		opts:   h.opts,
		attrs:  h.attrs,
		group:  name,
	}
}
