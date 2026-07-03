package lognest

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	uuidRegex      = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	numericIdRegex = regexp.MustCompile(`^\d+$`)

	knownActionVerbs = map[string]bool{
		"login":      true,
		"logout":     true,
		"register":   true,
		"signup":     true,
		"signin":     true,
		"signout":    true,
		"search":     true,
		"export":     true,
		"import":     true,
		"reset":      true,
		"verify":     true,
		"confirm":    true,
		"forgot":     true,
		"upload":     true,
		"download":   true,
		"sync":       true,
		"refresh":    true,
		"activate":   true,
		"deactivate": true,
		"publish":    true,
		"unpublish":  true,
		"send":       true,
		"resend":     true,
		"cancel":     true,
		"approve":    true,
		"reject":     true,
	}

	staticExtensions = map[string]bool{
		".svg":   true,
		".png":   true,
		".jpg":   true,
		".jpeg":  true,
		".gif":   true,
		".webp":  true,
		".ico":   true,
		".css":   true,
		".js":    true,
		".mjs":   true,
		".woff":  true,
		".woff2": true,
		".ttf":   true,
		".map":   true,
		".json":  true,
	}
)

type ResourceInfo struct {
	Resource      string
	IsVerb        bool
	SanitizedPath string
}

// extractResourceInfo extracts a clean resource name and verb type from a URL path.
func extractResourceInfo(urlPath string) ResourceInfo {
	cleanUrl := strings.Split(urlPath, "?")[0]

	if cleanUrl == "/" || cleanUrl == "" {
		return ResourceInfo{Resource: "Beranda", IsVerb: false, SanitizedPath: "/"}
	}

	// Split by '/' and filter out empty segments
	partsRaw := strings.Split(cleanUrl, "/")
	var parts []string
	for _, p := range partsRaw {
		if p != "" {
			parts = append(parts, p)
		}
	}

	// Sanitize path: replace UUID and numeric segments with :id
	var sanitizedParts []string
	for _, p := range parts {
		if uuidRegex.MatchString(p) || numericIdRegex.MatchString(p) {
			sanitizedParts = append(sanitizedParts, ":id")
		} else {
			sanitizedParts = append(sanitizedParts, p)
		}
	}
	sanitizedPath := "/" + strings.Join(sanitizedParts, "/")

	// Strip leading 'api' prefix and IDs for resource name extraction
	var meaningfulParts []string
	for _, p := range parts {
		if p != "api" && !uuidRegex.MatchString(p) && !numericIdRegex.MatchString(p) {
			meaningfulParts = append(meaningfulParts, p)
		}
	}

	if len(meaningfulParts) == 0 {
		return ResourceInfo{Resource: "Beranda", IsVerb: false, SanitizedPath: sanitizedPath}
	}

	// Use the last meaningful segment as the resource name
	lastSegment := strings.ToLower(meaningfulParts[len(meaningfulParts)-1])

	// Check if it's a known action verb
	if knownActionVerbs[lastSegment] {
		verbCapitalized := strings.Title(lastSegment)
		return ResourceInfo{Resource: verbCapitalized, IsVerb: true, SanitizedPath: sanitizedPath}
	}

	// It's a noun — singularize and capitalize
	noun := lastSegment
	if strings.HasSuffix(noun, "ies") && len(noun) > 4 {
		noun = noun[:len(noun)-3] + "y" // categories -> category
	} else if strings.HasSuffix(noun, "s") && !strings.HasSuffix(noun, "ss") && len(noun) > 3 {
		noun = noun[:len(noun)-1] // tickets -> ticket
	}

	// Capitalize and handle kebab-case / underscore
	noun = strings.ReplaceAll(noun, "-", " ")
	noun = strings.ReplaceAll(noun, "_", " ")
	nounParts := strings.Fields(noun)
	for i, np := range nounParts {
		nounParts[i] = strings.Title(np)
	}
	resourceName := strings.Join(nounParts, " ")

	return ResourceInfo{Resource: resourceName, IsVerb: false, SanitizedPath: sanitizedPath}
}

// buildMessage maps HTTP method + resource type to a human-readable Indonesian verb.
func buildMessage(method, resource string, isVerb bool, sanitizedPath string, statusCode int) string {
	if isVerb {
		return fmt.Sprintf("%s (%s %s) - %d", resource, method, sanitizedPath, statusCode)
	}

	var verb string
	switch strings.ToUpper(method) {
	case "GET":
		verb = "Membuka"
	case "POST":
		verb = "Membuat"
	case "PUT", "PATCH":
		verb = "Mengubah"
	case "DELETE":
		verb = "Menghapus"
	default:
		verb = "Aksi"
	}

	return fmt.Sprintf("%s %s (%s %s) - %d", verb, resource, method, sanitizedPath, statusCode)
}

// isStaticAsset checks if the URL path points to a static file based on extensions.
func isStaticAsset(path string) bool {
	cleanPath := strings.Split(path, "?")[0]
	idx := strings.LastIndex(cleanPath, ".")
	if idx == -1 {
		return false
	}
	ext := strings.ToLower(cleanPath[idx:])
	return staticExtensions[ext]
}
