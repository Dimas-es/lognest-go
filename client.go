package lognest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Client struct {
	opts        Options
	logChan     chan LogIngestionRequest
	stopChan    chan struct{}
	wg          sync.WaitGroup
	httpClient  *http.Client
	dedupeCache sync.Map
	dedupeCount int64
}

// NewDefaultClient initializes a new LogNest Client using default options and environment variables.
func NewDefaultClient() *Client {
	return NewClient(Options{})
}

// NewClient initializes a new LogNest Client and starts the background worker.
func NewClient(opts Options) *Client {
	opts.setDefaults()
	c := &Client{
		opts:       opts,
		logChan:    make(chan LogIngestionRequest, opts.BatchSize*5), // Buffer up to 5x batch size
		stopChan:   make(chan struct{}),
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}

	c.wg.Add(1)
	go c.worker()

	return c
}

// Send queues a log request to be sent in the next batch.
// This call is non-blocking to prevent stalling application execution.
func (c *Client) Send(log LogIngestionRequest) {
	// Enrich payload with SDK metadata
	if log.Payload == nil {
		log.Payload = make(map[string]interface{})
	}
	log.Payload["_sdk"] = "go"
	if c.opts.Environment != "" {
		log.Payload["environment"] = c.opts.Environment
	}
	if c.opts.AppName != "" {
		log.Payload["appName"] = c.opts.AppName
	}
	if c.opts.AppVersion != "" {
		log.Payload["appVersion"] = c.opts.AppVersion
	}

	// Simple deduplication cache (within 1 second for exact same event/message/payload)
	now := time.Now().UnixNano() / int64(time.Millisecond)

	payloadJSON, _ := json.Marshal(log.Payload)
	dedupeKey := fmt.Sprintf("%s:%s:%s", log.EventType, log.Message, string(payloadJSON))

	if lastLoggedVal, ok := c.dedupeCache.Load(dedupeKey); ok {
		if lastLogged, ok := lastLoggedVal.(int64); ok && (now-lastLogged) < 1000 {
			// Drop duplicate log
			return
		}
	}
	c.dedupeCache.Store(dedupeKey, now)

	// Clean up deduplication cache periodically to prevent memory bloat
	if atomic.AddInt64(&c.dedupeCount, 1)%500 == 0 {
		c.dedupeCache.Range(func(key, val interface{}) bool {
			if t, ok := val.(int64); ok && (now-t) > 2000 {
				c.dedupeCache.Delete(key)
			}
			return true
		})
	}

	select {
	case c.logChan <- log:
	default:
		// Queue is full, write a warning to stderr or drop the log.
		// Dropping logs is preferred to avoid memory exhaustion or blockages in high-throughput apps.
		fmt.Println("[LogNest SDK] Warning: Log queue is full, dropping log.")
	}
}

// LogHTTP is a convenience method for logging framework-agnostic HTTP requests.
// It formats the HTTPRequestDetails into the standard LogIngestionRequest payload format.
func (c *Client) LogHTTP(details HTTPRequestDetails) {
	// Sanitize URL and build Indonesian message matching Node.js
	resInfo := extractResourceInfo(details.URL)
	sanitizedURL := resInfo.SanitizedPath

	message := details.Message
	if message == "" {
		message = buildMessage(details.Method, resInfo.Resource, resInfo.IsVerb, sanitizedURL, details.StatusCode)
	}

	payload := make(map[string]interface{})
	
	// Create the nested "http" object that LogNest backend expects
	httpInfo := map[string]interface{}{
		"url":         sanitizedURL,
		"method":      details.Method,
		"status_code": details.StatusCode,
	}
	if details.UserAgent != "" {
		httpInfo["user_agent"] = details.UserAgent
	}
	if details.IP != "" {
		httpInfo["ip"] = details.IP
	}
	if details.LatencyMs > 0 {
		httpInfo["duration_ms"] = details.LatencyMs
	}
	payload["http"] = httpInfo

	// Optional fields
	if details.Timestamp != "" {
		payload["timestamp"] = details.Timestamp
	}
	
	// Merge custom info context
	if details.Info != nil {
		for k, v := range details.Info {
			payload[k] = v
		}
	}

	severity := "INFO"
	eventType := "http.request"
	if details.StatusCode >= 500 {
		severity = "ERROR"
		eventType = "http.server_error"
	} else if details.StatusCode >= 400 {
		severity = "WARNING"
		eventType = "http.client_error"
	}

	c.Send(LogIngestionRequest{
		EventType:  eventType,
		Severity:   severity,
		Message:    message,
		Payload:    payload,
		StatusCode: &details.StatusCode,
	})
}


// Close gracefully shuts down the client, flushing any remaining logs in the queue.
func (c *Client) Close() {
	close(c.stopChan)
	c.wg.Wait()
}

// worker coordinates batch collection and periodic flushing.
func (c *Client) worker() {
	defer c.wg.Done()

	var batch []LogIngestionRequest
	ticker := time.NewTicker(c.opts.FlushInterval)
	defer ticker.Stop()

	for {
		select {
		case log, ok := <-c.logChan:
			if !ok {
				return
			}
			batch = append(batch, log)
			if len(batch) >= c.opts.BatchSize {
				c.sendBatch(batch)
				batch = nil
			}
		case <-ticker.C:
			if len(batch) > 0 {
				c.sendBatch(batch)
				batch = nil
			}
		case <-c.stopChan:
			// Drain remaining logs in channel
			close(c.logChan)
			for log := range c.logChan {
				batch = append(batch, log)
			}
			if len(batch) > 0 {
				c.sendBatch(batch)
			}
			return
		}
	}
}

// sendBatch sends the batch of logs to the LogNest server.
func (c *Client) sendBatch(batch []LogIngestionRequest) {
	reqBody := BatchLogIngestionRequest{Logs: batch}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		fmt.Printf("[LogNest SDK] Error marshalling batch logs: %v\n", err)
		return
	}

	req, err := http.NewRequest("POST", c.opts.EndpointURL, bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("[LogNest SDK] Error creating HTTP request: %v\n", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-KEY", c.opts.APIKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		fmt.Printf("[LogNest SDK] Error sending batch logs to server: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		fmt.Printf("[LogNest SDK] Server returned non-OK status: %d\n", resp.StatusCode)
	}
}

// Audit logs business-critical operations (mutations).
func (c *Client) Audit(req AuditLogRequest) {
	// Auto-generate event type: audit.ticket_create, audit.user_update, etc.
	eventType := fmt.Sprintf("audit.%s_%s", strings.ToLower(req.Resource), strings.ToLower(req.Action))

	// Determine severity from statusCode
	severity := "INFO"
	if req.StatusCode >= 500 {
		severity = "ERROR"
	} else if req.StatusCode >= 400 {
		severity = "WARNING"
	}

	// Auto-generate message if not provided
	message := req.Message
	if message == "" {
		resourceStr := req.Resource
		if req.ResourceID != "" {
			resourceStr = fmt.Sprintf("%s (%s)", req.Resource, req.ResourceID)
		}

		// Extract performer string
		performer := "system"
		if req.PerformedBy != nil {
			switch v := req.PerformedBy.(type) {
			case string:
				performer = v
			default:
				// Map or struct
				if b, err := json.Marshal(v); err == nil {
					var m map[string]interface{}
					if json.Unmarshal(b, &m) == nil {
						if id, ok := m["id"].(string); ok {
							performer = id
						} else if email, ok := m["email"].(string); ok {
							performer = email
						} else if name, ok := m["name"].(string); ok {
							performer = name
						} else {
							performer = string(b)
						}
					} else {
						performer = string(b)
					}
				}
			}
		}
		message = fmt.Sprintf("[AUDIT] %s performed %s on %s", performer, req.Action, resourceStr)
	}

	// Construct rich payload matching Node.js structure
	payload := map[string]interface{}{
		"audit": map[string]interface{}{
			"action":          req.Action,
			"resource":        req.Resource,
			"resource_id":     req.ResourceID,
			"performed_by":    req.PerformedBy,
			"changes":         req.Changes,
			"request_payload": req.RequestPayload,
		},
	}

	// Map HTTP info if statusCode is available
	if req.StatusCode > 0 {
		payload["http"] = map[string]interface{}{
			"status_code": req.StatusCode,
		}
	}

	c.Send(LogIngestionRequest{
		EventType:  eventType,
		Severity:   severity,
		Message:    message,
		Payload:    payload,
		StatusCode: &req.StatusCode,
	})
}

// Info sends a log with INFO severity.
func (c *Client) Info(message string, payload map[string]interface{}, eventType ...string) {
	evt := "app.info"
	if len(eventType) > 0 && eventType[0] != "" {
		evt = eventType[0]
	}
	c.Send(LogIngestionRequest{
		EventType: evt,
		Severity:  "INFO",
		Message:   message,
		Payload:   payload,
	})
}

// Warning sends a log with WARNING severity.
func (c *Client) Warning(message string, payload map[string]interface{}, eventType ...string) {
	evt := "app.warning"
	if len(eventType) > 0 && eventType[0] != "" {
		evt = eventType[0]
	}
	c.Send(LogIngestionRequest{
		EventType: evt,
		Severity:  "WARNING",
		Message:   message,
		Payload:   payload,
	})
}

// Error sends a log with ERROR severity.
func (c *Client) Error(message string, payload map[string]interface{}, eventType ...string) {
	evt := "app.error"
	if len(eventType) > 0 && eventType[0] != "" {
		evt = eventType[0]
	}
	c.Send(LogIngestionRequest{
		EventType: evt,
		Severity:  "ERROR",
		Message:   message,
		Payload:   payload,
	})
}

// StartSession notifies LogNest that the application has started.
func (c *Client) StartSession(message string, payload map[string]interface{}) {
	if message == "" {
		message = "Application session started"
	}
	c.Send(LogIngestionRequest{
		EventType: "product_startup",
		Severity:  "INFO",
		Message:   message,
		Payload:   payload,
	})
}

// EndSession notifies LogNest that the application is shutting down.
func (c *Client) EndSession(message string, payload map[string]interface{}) {
	if message == "" {
		message = "Application session ended"
	}
	c.Send(LogIngestionRequest{
		EventType: "product_shutdown",
		Severity:  "INFO",
		Message:   message,
		Payload:   payload,
	})
}

