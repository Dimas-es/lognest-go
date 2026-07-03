package lognest

import (
	"testing"
)

func TestExtractResourceInfo(t *testing.T) {
	tests := []struct {
		url           string
		wantResource  string
		wantIsVerb    bool
		wantSanitized string
	}{
		{"/", "Beranda", false, "/"},
		{"/api/tickets", "Ticket", false, "/api/tickets"},
		{"/api/tickets/123e4567-e89b-12d3-a456-426614174000", "Ticket", false, "/api/tickets/:id"},
		{"/api/tickets/123", "Ticket", false, "/api/tickets/:id"},
		{"/api/auth/login", "Login", true, "/api/auth/login"},
		{"/dashboard", "Dashboard", false, "/dashboard"},
		{"/api/categories", "Category", false, "/api/categories"},
		{"/api/user-profiles/123/activate", "Activate", true, "/api/user-profiles/:id/activate"},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			got := extractResourceInfo(tt.url)
			if got.Resource != tt.wantResource {
				t.Errorf("extractResourceInfo().Resource = %v, want %v", got.Resource, tt.wantResource)
			}
			if got.IsVerb != tt.wantIsVerb {
				t.Errorf("extractResourceInfo().IsVerb = %v, want %v", got.IsVerb, tt.wantIsVerb)
			}
			if got.SanitizedPath != tt.wantSanitized {
				t.Errorf("extractResourceInfo().SanitizedPath = %v, want %v", got.SanitizedPath, tt.wantSanitized)
			}
		})
	}
}

func TestBuildMessage(t *testing.T) {
	tests := []struct {
		method        string
		resource      string
		isVerb        bool
		sanitizedPath string
		statusCode    int
		want          string
	}{
		{"POST", "Login", true, "/api/auth/login", 200, "Login (POST /api/auth/login) - 200"},
		{"GET", "Ticket", false, "/api/tickets/:id", 200, "Membuka Ticket (GET /api/tickets/:id) - 200"},
		{"POST", "Ticket", false, "/api/tickets", 201, "Membuat Ticket (POST /api/tickets) - 201"},
		{"PUT", "Ticket", false, "/api/tickets/:id", 200, "Mengubah Ticket (PUT /api/tickets/:id) - 200"},
		{"DELETE", "Ticket", false, "/api/tickets/:id", 200, "Menghapus Ticket (DELETE /api/tickets/:id) - 200"},
		{"OPTIONS", "Ticket", false, "/api/tickets/:id", 200, "Aksi Ticket (OPTIONS /api/tickets/:id) - 200"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := buildMessage(tt.method, tt.resource, tt.isVerb, tt.sanitizedPath, tt.statusCode)
			if got != tt.want {
				t.Errorf("buildMessage() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsStaticAsset(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"/logo.png", true},
		{"/app.js", true},
		{"/styles.css", true},
		{"/api/tickets", false},
		{"/dashboard/users", false},
		{"/avatar.jpg?width=100", true},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := isStaticAsset(tt.path)
			if got != tt.want {
				t.Errorf("isStaticAsset(%v) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}
