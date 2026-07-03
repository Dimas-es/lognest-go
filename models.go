package lognest



type LogIngestionRequest struct {
	ID         string                 `json:"id,omitempty"` // UUID string
	EventType  string                 `json:"event_type"`
	Severity   string                 `json:"severity"`
	Message    string                 `json:"message"`
	Payload    map[string]interface{} `json:"payload,omitempty"`
	StatusCode *int                   `json:"status_code,omitempty"`
}

type BatchLogIngestionRequest struct {
	Logs []LogIngestionRequest `json:"logs"`
}

type LogIngestionResultItem struct {
	Index   int    `json:"index"`
	Status  int    `json:"status"`
	LogID   string `json:"log_id,omitempty"`
	Error   string `json:"error,omitempty"`
}

type BatchLogIngestionResponse struct {
	Status  string                   `json:"status"`
	Results []LogIngestionResultItem `json:"results"`
}

// HTTPRequestDetails is a framework-agnostic struct for capturing HTTP log data.
// Frameworks like Gin, Fiber, or Echo can map their request data to this struct
// and pass it to Client.LogHTTP().
type HTTPRequestDetails struct {
	URL        string                 `json:"url"`
	Method     string                 `json:"method"`
	StatusCode int                    `json:"status_code"`
	UserAgent  string                 `json:"user_agent,omitempty"`
	IP         string                 `json:"ip,omitempty"`
	LatencyMs  int64                  `json:"latency_ms,omitempty"`
	Message    string                 `json:"message,omitempty"`
	Timestamp  string                 `json:"timestamp,omitempty"` // e.g. ISO8601
	Info       map[string]interface{} `json:"info,omitempty"`      // additional context
}

// AuditLogRequest captures information needed for business/audit logs.
type AuditLogRequest struct {
	Action         string                 `json:"action"` // e.g. CREATE, UPDATE, DELETE
	Resource       string                 `json:"resource"`
	ResourceID     string                 `json:"resource_id,omitempty"`
	PerformedBy    interface{}            `json:"performed_by"` // Can be string or struct
	Changes        map[string]interface{} `json:"changes,omitempty"`
	StatusCode     int                    `json:"status_code,omitempty"`
	RequestPayload interface{}            `json:"request_payload,omitempty"`
	Message        string                 `json:"message,omitempty"`
}
