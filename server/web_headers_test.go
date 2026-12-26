package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSetUIContentHeaders(t *testing.T) {
	tests := []struct {
		name              string
		ext               string
		wantContentType   string
		wantCacheControl  string
		wantPragma        string
		wantExpires       string
	}{
		{
			name:             "HTML files should not be cached",
			ext:              ".html",
			wantContentType:  "text/html",
			wantCacheControl: "no-cache",
			wantPragma:       "no-cache",
			wantExpires:      "0",
		},
		{
			name:             "CSS files should be cached for one year",
			ext:              ".css",
			wantContentType:  "text/css",
			wantCacheControl: "public, max-age=31536000",
		},
		{
			name:             "JavaScript files should be cached for one year",
			ext:              ".js",
			wantContentType:  "application/javascript",
			wantCacheControl: "public, max-age=31536000",
		},
		{
			name:             "SVG files should be cached for one year",
			ext:              ".svg",
			wantContentType:  "image/svg+xml",
			wantCacheControl: "public, max-age=31536000",
		},
		{
			name:             "PNG files should be cached for one year",
			ext:              ".png",
			wantContentType:  "image/png",
			wantCacheControl: "public, max-age=31536000",
		},
		{
			name:             "JPG files should be cached for one year",
			ext:              ".jpg",
			wantContentType:  "image/jpeg",
			wantCacheControl: "public, max-age=31536000",
		},
		{
			name:             "JPEG files should be cached for one year",
			ext:              ".jpeg",
			wantContentType:  "image/jpeg",
			wantCacheControl: "public, max-age=31536000",
		},
		{
			name:             "GIF files should be cached for one year",
			ext:              ".gif",
			wantContentType:  "image/gif",
			wantCacheControl: "public, max-age=31536000",
		},
		{
			name:             "WOFF files should be cached for one year",
			ext:              ".woff",
			wantContentType:  "font/woff",
			wantCacheControl: "public, max-age=31536000",
		},
		{
			name:             "WOFF2 files should be cached for one year",
			ext:              ".woff2",
			wantContentType:  "font/woff2",
			wantCacheControl: "public, max-age=31536000",
		},
		{
			name:             "TTF files should be cached for one year",
			ext:              ".ttf",
			wantContentType:  "font/ttf",
			wantCacheControl: "public, max-age=31536000",
		},
		{
			name:             "Unknown extension should not set any headers",
			ext:              ".unknown",
			wantContentType:  "",
			wantCacheControl: "",
		},
		{
			name:             "Empty extension should not set any headers",
			ext:              "",
			wantContentType:  "",
			wantCacheControl: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			setUIContentHeaders(w, tt.ext)

			gotContentType := w.Header().Get("Content-Type")
			gotCacheControl := w.Header().Get("Cache-Control")
			gotPragma := w.Header().Get("Pragma")
			gotExpires := w.Header().Get("Expires")

			if gotContentType != tt.wantContentType {
				t.Errorf("Content-Type = %q, want %q", gotContentType, tt.wantContentType)
			}
			if gotCacheControl != tt.wantCacheControl {
				t.Errorf("Cache-Control = %q, want %q", gotCacheControl, tt.wantCacheControl)
			}
			if tt.wantPragma != "" && gotPragma != tt.wantPragma {
				t.Errorf("Pragma = %q, want %q", gotPragma, tt.wantPragma)
			}
			if tt.wantExpires != "" && gotExpires != tt.wantExpires {
				t.Errorf("Expires = %q, want %q", gotExpires, tt.wantExpires)
			}
		})
	}
}

func TestSetUIContentHeaders_WithRealResponseWriter(t *testing.T) {
	// Test with a real http.ResponseWriter to ensure it works in production
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setUIContentHeaders(w, ".html")
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest("GET", "/test.html", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if got := w.Header().Get("Content-Type"); got != "text/html" {
		t.Errorf("Content-Type = %q, want %q", got, "text/html")
	}
	if got := w.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("Cache-Control = %q, want %q", got, "no-cache")
	}
}
