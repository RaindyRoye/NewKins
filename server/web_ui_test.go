package server

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gokins/gokins/comm"
)

// createTestZip creates a base64-encoded zip archive containing the given files.
func createTestZip(t *testing.T, files map[string]string) string {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, content := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatalf("create zip entry %s: %v", name, err)
		}
		if _, err := f.Write([]byte(content)); err != nil {
			t.Fatalf("write zip entry %s: %v", name, err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close zip writer: %v", err)
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func resetZipReader() {
	rder = nil
	rderOnce = sync.Once{}
	rderErr = nil
}

func TestGetRdr_ValidStaticPkg(t *testing.T) {
	resetZipReader()
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.StaticPkg = origStaticPkg
		resetZipReader()
	}()

	comm.StaticPkg = createTestZip(t, map[string]string{
		"index.html": "<html>test</html>",
		"style.css":  "body {}",
	})

	r, err := getRdr()
	if err != nil {
		t.Fatalf("getRdr failed: %v", err)
	}
	if r == nil {
		t.Fatal("expected non-nil zip.Reader")
	}
	if len(r.File) != 2 {
		t.Errorf("expected 2 files in zip, got %d", len(r.File))
	}
}

func TestGetRdr_InvalidBase64(t *testing.T) {
	resetZipReader()
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.StaticPkg = origStaticPkg
		resetZipReader()
	}()

	comm.StaticPkg = "not-valid-base64!!!"

	_, err := getRdr()
	if err == nil {
		t.Fatal("expected error for invalid base64, got nil")
	}
}

func TestGetRdr_InvalidZip(t *testing.T) {
	resetZipReader()
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.StaticPkg = origStaticPkg
		resetZipReader()
	}()

	// Valid base64 but not a valid zip
	comm.StaticPkg = base64.StdEncoding.EncodeToString([]byte("this is not a zip file"))

	_, err := getRdr()
	if err == nil {
		t.Fatal("expected error for invalid zip, got nil")
	}
}

func TestGetFile_FindsFile(t *testing.T) {
	resetZipReader()
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.StaticPkg = origStaticPkg
		resetZipReader()
	}()

	comm.StaticPkg = createTestZip(t, map[string]string{
		"index.html":    "<html>hello</html>",
		"css/app.css":   "body { color: red; }",
		"js/app.js":     "console.log('hi')",
	})

	tests := []struct {
		path string
		want bool
	}{
		{"index.html", true},
		{"css/app.css", true},
		{"js/app.js", true},
		{"nonexistent.txt", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			f, err := getFile(tt.path)
			if tt.want {
				if err != nil {
					t.Fatalf("expected to find %s, got error: %v", tt.path, err)
				}
				if f == nil {
					t.Fatalf("expected to find %s, got nil", tt.path)
				}
			} else {
				if err == nil {
					t.Fatal("expected error for nonexistent file, got nil")
				}
			}
		})
	}
}

func TestMidUiHandle_ServesStaticFile(t *testing.T) {
	resetZipReader()
	origStaticPkg := comm.StaticPkg
	origInstalled := comm.Installed
	defer func() {
		comm.StaticPkg = origStaticPkg
		comm.Installed = origInstalled
		resetZipReader()
	}()

	comm.Installed = true
	comm.StaticPkg = createTestZip(t, map[string]string{
		"index.html": "<html>hello world</html>",
	})

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)
	// No explicit route — midUiHandle should serve the file when 404

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/index.html", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestMidUiHandle_FallsBackToIndex(t *testing.T) {
	resetZipReader()
	origStaticPkg := comm.StaticPkg
	origInstalled := comm.Installed
	defer func() {
		comm.StaticPkg = origStaticPkg
		comm.Installed = origInstalled
		resetZipReader()
	}()

	comm.Installed = true
	comm.StaticPkg = createTestZip(t, map[string]string{
		"index.html": "<html>SPA fallback</html>",
	})

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)

	// Request a path that doesn't exist — should fall back to index.html
	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/some/spa/route", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200 (fallback to index.html), got %d", w.Code)
	}
}

func TestMidUiHandle_CssContentType(t *testing.T) {
	resetZipReader()
	origStaticPkg := comm.StaticPkg
	origInstalled := comm.Installed
	defer func() {
		comm.StaticPkg = origStaticPkg
		comm.Installed = origInstalled
		resetZipReader()
	}()

	comm.Installed = true
	comm.StaticPkg = createTestZip(t, map[string]string{
		"app.css": "body { margin: 0; }",
	})

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/app.css", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
	ct := w.Header().Get("Content-Type")
	if ct != "text/css" {
		t.Errorf("expected Content-Type 'text/css', got %q", ct)
	}
	cache := w.Header().Get("Cache-Control")
	if cache == "" {
		t.Error("expected Cache-Control header for CSS")
	}
}

func TestMidUiHandle_JsContentType(t *testing.T) {
	resetZipReader()
	origStaticPkg := comm.StaticPkg
	origInstalled := comm.Installed
	defer func() {
		comm.StaticPkg = origStaticPkg
		comm.Installed = origInstalled
		resetZipReader()
	}()

	comm.Installed = true
	comm.StaticPkg = createTestZip(t, map[string]string{
		"app.js": "console.log('hello')",
	})

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/app.js", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
	ct := w.Header().Get("Content-Type")
	if ct != "application/javascript" {
		t.Errorf("expected Content-Type 'application/javascript', got %q", ct)
	}
}

func TestMidUiHandle_HtmlNoCache(t *testing.T) {
	resetZipReader()
	origStaticPkg := comm.StaticPkg
	origInstalled := comm.Installed
	defer func() {
		comm.StaticPkg = origStaticPkg
		comm.Installed = origInstalled
		resetZipReader()
	}()

	comm.Installed = true
	comm.StaticPkg = createTestZip(t, map[string]string{
		"index.html": "<html>no cache</html>",
	})

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/index.html", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
	cc := w.Header().Get("Cache-Control")
	if cc != "no-cache" {
		t.Errorf("expected Cache-Control 'no-cache' for HTML, got %q", cc)
	}
}

func TestMidUiHandle_SvgContentType(t *testing.T) {
	resetZipReader()
	origStaticPkg := comm.StaticPkg
	origInstalled := comm.Installed
	defer func() {
		comm.StaticPkg = origStaticPkg
		comm.Installed = origInstalled
		resetZipReader()
	}()

	comm.Installed = true
	comm.StaticPkg = createTestZip(t, map[string]string{
		"logo.svg": "<svg></svg>",
	})

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/logo.svg", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
	ct := w.Header().Get("Content-Type")
	if ct != "image/svg+xml" {
		t.Errorf("expected Content-Type 'image/svg+xml', got %q", ct)
	}
}

func TestMidUiHandle_FontTypes(t *testing.T) {
	resetZipReader()
	origStaticPkg := comm.StaticPkg
	origInstalled := comm.Installed
	defer func() {
		comm.StaticPkg = origStaticPkg
		comm.Installed = origInstalled
		resetZipReader()
	}()

	comm.Installed = true
	comm.StaticPkg = createTestZip(t, map[string]string{
		"font.woff2": "fake-woff2-data",
		"font.ttf":   "fake-ttf-data",
	})

	gin.SetMode(gin.TestMode)

	t.Run("woff2", func(t *testing.T) {
		router := gin.New()
		router.Use(midUiHandle)
		w := httptest.NewRecorder()
		req, _ := http.NewRequestWithContext(context.Background(), "GET", "/font.woff2", nil)
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", w.Code)
		}
		cache := w.Header().Get("Cache-Control")
		if cache == "" {
			t.Error("expected Cache-Control for woff2")
		}
	})

	t.Run("ttf", func(t *testing.T) {
		router := gin.New()
		router.Use(midUiHandle)
		w := httptest.NewRecorder()
		req, _ := http.NewRequestWithContext(context.Background(), "GET", "/font.ttf", nil)
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", w.Code)
		}
		ct := w.Header().Get("Content-Type")
		if ct != "application/x-font-ttf" {
			t.Errorf("expected Content-Type 'application/x-font-ttf', got %q", ct)
		}
	})
}

func TestMidUiHandle_NoRedirectWhenInstalled(t *testing.T) {
	resetZipReader()
	origStaticPkg := comm.StaticPkg
	origInstalled := comm.Installed
	defer func() {
		comm.StaticPkg = origStaticPkg
		comm.Installed = origInstalled
		resetZipReader()
	}()

	comm.Installed = true
	// Empty StaticPkg — no files available, should redirect to /
	comm.StaticPkg = ""

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/some-page", nil)
	router.ServeHTTP(w, req)

	// Should redirect to / when no files found
	if w.Code != http.StatusFound {
		t.Errorf("expected redirect (302), got %d", w.Code)
	}
}

func TestMidUiHandle_InstallPageWhenNotInstalled(t *testing.T) {
	origInstalled := comm.Installed
	defer func() { comm.Installed = origInstalled }()
	comm.Installed = false

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)
	router.GET("/install", func(c *gin.Context) {
		c.String(http.StatusOK, "install page")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/anything", nil)
	router.ServeHTTP(w, req)

	// Should redirect to /install when not installed
	if w.Code != http.StatusFound {
		t.Errorf("expected redirect (302) to install, got %d", w.Code)
	}
}

func TestMidUiHandle_InstallPathAllowedWhenNotInstalled(t *testing.T) {
	resetZipReader()
	origStaticPkg := comm.StaticPkg
	origInstalled := comm.Installed
	defer func() {
		comm.StaticPkg = origStaticPkg
		comm.Installed = origInstalled
		resetZipReader()
	}()

	comm.Installed = false
	comm.StaticPkg = createTestZip(t, map[string]string{
		"gokinsui/css/install.css": "body {}",
	})

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/gokinsui/css/install.css", nil)
	router.ServeHTTP(w, req)

	// /gokinsui/ paths should be allowed even when not installed
	if w.Code != http.StatusOK {
		t.Errorf("expected 200 for gokinsui path when not installed, got %d", w.Code)
	}
}

func TestMidUiHandle_ExistingRouteSkipsFallback(t *testing.T) {
	origInstalled := comm.Installed
	defer func() { comm.Installed = origInstalled }()
	comm.Installed = true

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)
	router.GET("/api/test", func(c *gin.Context) {
		c.String(http.StatusOK, "api response")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/api/test", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if w.Body.String() != "api response" {
		t.Errorf("expected 'api response', got %q", w.Body.String())
	}
}
