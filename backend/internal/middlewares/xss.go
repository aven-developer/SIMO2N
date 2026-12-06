package middlewares

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/microcosm-cc/bluemonday"
)

// XSSMiddleware globally intercepts requests to sanitize inputs
func XSSMiddleware() gin.HandlerFunc {
	// StrictPolicy strips all HTML tags and attributes
	p := bluemonday.StrictPolicy()

	return func(c *gin.Context) {
		contentType := c.Request.Header.Get("Content-Type")

		// 1. Handle JSON Payloads
		if strings.Contains(contentType, "application/json") {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err == nil && len(bodyBytes) > 0 {
				var bodyData interface{}
				if err := json.Unmarshal(bodyBytes, &bodyData); err == nil {
					switch v := bodyData.(type) {
					case map[string]interface{}:
						sanitizeMap(v, p)
					case []interface{}:
						sanitizeSlice(v, p)
					}
					// Marshal back the sanitized data
					sanitizedBytes, _ := json.Marshal(bodyData)
					// Repopulate body so subsequent bindings can read it
					c.Request.Body = io.NopCloser(bytes.NewBuffer(sanitizedBytes))
				} else {
					// If JSON is invalid, just pass it along (should fail at binding)
					c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
				}
			}
		}

		// 2. Handle Form Data (Multipart and URL-encoded)
		if strings.Contains(contentType, "multipart/form-data") || strings.Contains(contentType, "application/x-www-form-urlencoded") {
			// Try parsing multipart form first (this will fallback to urlencoded if needed in some cases, but explicitly check)
			if err := c.Request.ParseMultipartForm(32 << 20); err == nil {
				if c.Request.MultipartForm != nil {
					for key, values := range c.Request.MultipartForm.Value {
						for i, v := range values {
							c.Request.MultipartForm.Value[key][i] = p.Sanitize(v)
						}
					}
				}
			} else if err := c.Request.ParseForm(); err == nil {
				for key, values := range c.Request.Form {
					for i, v := range values {
						c.Request.Form[key][i] = p.Sanitize(v)
					}
				}
			}
		}

		c.Next()
	}
}

func sanitizeMap(m map[string]interface{}, p *bluemonday.Policy) {
	for k, v := range m {
		switch typedV := v.(type) {
		case string:
			m[k] = p.Sanitize(typedV)
		case map[string]interface{}:
			sanitizeMap(typedV, p)
		case []interface{}:
			sanitizeSlice(typedV, p)
		}
	}
}

func sanitizeSlice(s []interface{}, p *bluemonday.Policy) {
	for i, v := range s {
		switch typedV := v.(type) {
		case string:
			s[i] = p.Sanitize(typedV)
		case map[string]interface{}:
			sanitizeMap(typedV, p)
		case []interface{}:
			sanitizeSlice(typedV, p)
		}
	}
}
