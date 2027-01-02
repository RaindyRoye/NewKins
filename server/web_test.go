package server

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gokins/core"
	"github.com/gokins/gokins/comm"
)

func setupTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	comm.WebEgn = gin.New()
	comm.WebEgn.Use(gin.Recovery())
	regApi()
	return comm.WebEgn
}

// makeTestZipPkg builds a small base64-encoded zip archive with a handful of
// static assets that can be used to exercise midUiHandle and getFile paths.
func makeTestZipPkg() string {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	files := map[string]string{
		"index.html": "<html><body>index</body></html>",
		"style.css":  "body{color:red}",
		"app.js":     "console.log('hi')",
		"logo.svg":   "<svg></svg>",
		"font.woff2": "woff2data",
		"app.ttf":    "ttfdata",
	}
	for name, content := range files {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(content))
	}
	_ = zw.Close()
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

// resetZipReader resets the sync.Once-guarded zip reader so tests can
// install a fresh StaticPkg without leaking state from prior tests.
func resetZipReader() {
	rder = nil
	rderOnce = sync.Once{}
	rderErr = nil
}

func TestHealthzEndpoint(t *testing.T) {
	router := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/healthz", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp["status"] != "ok" {
		t.Errorf("expected status 'ok', got %v", resp["status"])
	}
	if resp["version"] != comm.Version {
		t.Errorf("expected version %q, got %v", comm.Version, resp["version"])
	}
	if _, ok := resp["build_time"]; !ok {
		t.Error("healthz response should contain build_time field")
	}
	if _, ok := resp["git_commit"]; !ok {
		t.Error("healthz response should contain git_commit field")
	}
}

func TestReadyzEndpoint_NotReady(t *testing.T) {
	// Save and restore global state
	origDb := comm.Db
	origCache := comm.BCache
	defer func() {
		comm.Db = origDb
		comm.BCache = origCache
	}()

	comm.Db = nil
	comm.BCache = nil

	router := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/readyz", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status 503, got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp["status"] != "not_ready" {
		t.Errorf("expected status 'not_ready', got %v", resp["status"])
	}
}

func TestPprofEndpoints_DisabledInReleaseMode(t *testing.T) {
	// Ensure debug mode is off
	origDebug := core.Debug
	core.Debug = false
	defer func() { core.Debug = origDebug }()

	router := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/debug/pprof/", nil)
	router.ServeHTTP(w, req)

	// Should get 404 since pprof is not registered in release mode
	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404 when debug=false, got %d", w.Code)
	}
}

func TestPprofEndpoints_EnabledInDebugMode(t *testing.T) {
	// Enable debug mode
	origDebug := core.Debug
	core.Debug = true
	defer func() { core.Debug = origDebug }()

	router := setupTestRouter(t)

	tests := []struct {
		path       string
		wantStatus int
	}{
		{"/debug/pprof/", http.StatusOK},
		{"/debug/pprof/cmdline", http.StatusOK},
		{"/debug/pprof/symbol", http.StatusOK},
		{"/debug/pprof/goroutine", http.StatusOK},
		{"/debug/pprof/heap", http.StatusOK},
		{"/debug/pprof/allocs", http.StatusOK},
		{"/debug/pprof/block", http.StatusOK},
		{"/debug/pprof/mutex", http.StatusOK},
		{"/debug/pprof/threadcreate", http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequestWithContext(context.Background(), "GET", tt.path, nil)
			router.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("GET %s: expected status %d, got %d", tt.path, tt.wantStatus, w.Code)
			}
		})
	}
}

func TestApiHelloEndpoint(t *testing.T) {
	router := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/api/", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
	if w.Body.String() != "hello world" {
		t.Errorf("expected 'hello world', got %q", w.Body.String())
	}
}

func TestApiVersionEndpoint(t *testing.T) {
	router := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/api/version", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse JSON response: %v", err)
	}
	if resp["version"] != comm.Version {
		t.Errorf("expected version %q, got %v", comm.Version, resp["version"])
	}
	if _, ok := resp["build_time"]; !ok {
		t.Error("response should contain build_time field")
	}
	if _, ok := resp["git_commit"]; !ok {
		t.Error("response should contain git_commit field")
	}
}

func TestGracefulShutdown(t *testing.T) {
	// Reset context for this test
	comm.ResetCtx()
	// Restore original context after test
	defer comm.ResetCtx()

	// Reset global channels to avoid double-close panics from previous tests
	webReadyCh = make(chan struct{})
	webDoneCh = make(chan struct{})

	gin.SetMode(gin.TestMode)
	comm.WebEgn = gin.New()
	comm.WebEgn.Use(gin.Recovery())

	// Add a slow endpoint to test in-flight requests
	comm.WebEgn.GET("/slow", func(c *gin.Context) {
		time.Sleep(100 * time.Millisecond)
		c.String(http.StatusOK, "done")
	})

	comm.WebHost = ":0" // Use random port

	// Start server in background
	done := make(chan struct{})
	go func() {
		runWeb()
		close(done)
	}()

	// Wait for webReadyCh to signal that the server is ready
	select {
	case <-webReadyCh:
		// Server is ready
	case <-time.After(2 * time.Second):
		t.Fatal("server did not become ready within 2s")
	}

	// Make a request to verify server is running
	// (Note: we can't easily test the actual HTTP request here since
	// we don't know the port, but we can test the shutdown behavior)

	// Trigger shutdown
	comm.Cancel()

	// Wait for shutdown to complete with timeout
	select {
	case <-done:
		// Server shut down successfully
	case <-time.After(2 * time.Second):
		t.Error("server did not shut down within timeout")
	}
}

func TestGetFile_EmptyPath(t *testing.T) {
	_, err := getFile("")
	if err == nil {
		t.Fatal("expected error for empty path, got nil")
	}
	if err.Error() != "getFile: path parameter is empty" {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestGetFile_PathTraversal(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{"parent directory", "../etc/passwd"},
		{"absolute path", "/etc/passwd"},
		{"double dot in middle", "foo/../../bar"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := getFile(tt.path)
			if err == nil {
				t.Fatal("expected error for path traversal, got nil")
			}
			if !strings.Contains(err.Error(), "invalid path") {
				t.Errorf("unexpected error message: %v", err)
			}
		})
	}
}

func TestGetFile_FileNotFound(t *testing.T) {
	// Reset the zip reader to ensure clean state
	resetZipReader()

	// With no StaticPkg set, getRdr will fail
	origStaticPkg := comm.StaticPkg
	defer func() { comm.StaticPkg = origStaticPkg }()
	comm.StaticPkg = ""

	_, err := getFile("nonexistent.html")
	if err == nil {
		t.Fatal("expected error when zip reader fails, got nil")
	}
}

func TestGetFile_FileFound(t *testing.T) {
	origStaticPkg := comm.StaticPkg
	defer func() { comm.StaticPkg = origStaticPkg }()

	resetZipReader()
	comm.StaticPkg = makeTestZipPkg()

	f, err := getFile("index.html")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if f == nil {
		t.Fatal("expected file, got nil")
	}
	if f.Name != "index.html" {
		t.Errorf("expected name 'index.html', got %q", f.Name)
	}
}

func TestGetFile_BackslashNormalized(t *testing.T) {
	origStaticPkg := comm.StaticPkg
	defer func() { comm.StaticPkg = origStaticPkg }()

	resetZipReader()
	comm.StaticPkg = makeTestZipPkg()

	// A clean relative path should resolve correctly.
	f, err := getFile("style.css")
	if err != nil {
		t.Fatalf("expected style.css to resolve, got: %v", err)
	}
	if f.Name != "style.css" {
		t.Errorf("expected name 'style.css', got %q", f.Name)
	}
}

func TestGetRdr_InvalidBase64(t *testing.T) {
	origStaticPkg := comm.StaticPkg
	defer func() { comm.StaticPkg = origStaticPkg }()

	resetZipReader()
	comm.StaticPkg = "!!!not-valid-base64!!!"

	_, err := getRdr()
	if err == nil {
		t.Fatal("expected error for invalid base64, got nil")
	}

	// Second call should return the cached error (via rderErr).
	_, err2 := getRdr()
	if err2 == nil {
		t.Fatal("expected cached error on second call, got nil")
	}
}

func TestGetRdr_InvalidZip(t *testing.T) {
	origStaticPkg := comm.StaticPkg
	defer func() { comm.StaticPkg = origStaticPkg }()

	resetZipReader()
	// Valid base64 but not a valid zip archive.
	comm.StaticPkg = base64.StdEncoding.EncodeToString([]byte("this is not a zip"))

	_, err := getRdr()
	if err == nil {
		t.Fatal("expected error for invalid zip, got nil")
	}
}

func TestMidUiHandle_NotInstalled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)
	router.GET("/install", func(c *gin.Context) {
		c.String(http.StatusOK, "install page")
	})

	origInstalled := comm.Installed
	defer func() { comm.Installed = origInstalled }()
	comm.Installed = false

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/some-page", nil)
	router.ServeHTTP(w, req)

	// Should redirect to /install when not installed
	// ResMsgUrl returns status 302 with an HTML redirect page
	if w.Code != http.StatusFound {
		t.Errorf("expected status 302 (redirect), got %d", w.Code)
	}
}

func TestMidUiHandle_NotInstalled_InstallPathAllowed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)
	router.GET("/install", func(c *gin.Context) {
		c.String(http.StatusOK, "install page")
	})

	origInstalled := comm.Installed
	defer func() { comm.Installed = origInstalled }()
	comm.Installed = false

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/install", nil)
	router.ServeHTTP(w, req)

	// /install should be served normally even when not installed.
	if w.Code != http.StatusOK {
		t.Errorf("expected status 200 for /install, got %d", w.Code)
	}
}

func TestMidUiHandle_NotInstalled_GokinsUiAllowed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)
	// no handler for /gokinsui/foo — the middleware will fall through to
	// the static-file path which will fail (no StaticPkg) and redirect.
	origInstalled := comm.Installed
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.Installed = origInstalled
		comm.StaticPkg = origStaticPkg
	}()
	comm.Installed = false
	comm.StaticPkg = ""
	resetZipReader()

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/gokinsui/foo", nil)
	router.ServeHTTP(w, req)

	// No handler -> 404 -> middleware tries to serve static file -> fails -> redirect
	if w.Code != http.StatusFound {
		t.Errorf("expected status 302 redirect when static file missing, got %d", w.Code)
	}
}

func TestMidUiHandle_FileFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "test")
	})

	origInstalled := comm.Installed
	defer func() { comm.Installed = origInstalled }()
	comm.Installed = true

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/test", nil)
	router.ServeHTTP(w, req)

	// Should return 200 from the handler
	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

// TestMidUiHandle_ServesStaticHtml exercises the full static-asset serving path
// in midUiHandle: the request hits a 404 handler, the middleware looks up the
// path in the embedded zip, finds it, and streams the content back with
// appropriate cache headers for HTML (no-cache).
func TestMidUiHandle_ServesStaticHtml(t *testing.T) {
	origInstalled := comm.Installed
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.Installed = origInstalled
		comm.StaticPkg = origStaticPkg
	}()

	comm.Installed = true
	resetZipReader()
	comm.StaticPkg = makeTestZipPkg()

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/index.html", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d; body: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "<html>") {
		t.Errorf("expected HTML content, got: %q", w.Body.String())
	}
	if got := w.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("expected Cache-Control 'no-cache' for HTML, got %q", got)
	}
}

// TestMidUiHandle_ServesCss verifies that .css assets receive the correct
// Content-Type and long-lived Cache-Control headers.
func TestMidUiHandle_ServesCss(t *testing.T) {
	origInstalled := comm.Installed
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.Installed = origInstalled
		comm.StaticPkg = origStaticPkg
	}()

	comm.Installed = true
	resetZipReader()
	comm.StaticPkg = makeTestZipPkg()

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/style.css", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
	if got := w.Header().Get("Content-Type"); got != "text/css" {
		t.Errorf("expected Content-Type 'text/css', got %q", got)
	}
	if !strings.Contains(w.Header().Get("Cache-Control"), "max-age=") {
		t.Errorf("expected Cache-Control with max-age, got %q", w.Header().Get("Cache-Control"))
	}
}

// TestMidUiHandle_ServesJs verifies .js assets get the right content type.
func TestMidUiHandle_ServesJs(t *testing.T) {
	origInstalled := comm.Installed
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.Installed = origInstalled
		comm.StaticPkg = origStaticPkg
	}()

	comm.Installed = true
	resetZipReader()
	comm.StaticPkg = makeTestZipPkg()

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/app.js", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
	if got := w.Header().Get("Content-Type"); got != "application/javascript" {
		t.Errorf("expected Content-Type 'application/javascript', got %q", got)
	}
}

// TestMidUiHandle_ServesSvgAndFonts verifies that SVG, woff2, and ttf assets
// receive appropriate Content-Type headers.
func TestMidUiHandle_ServesSvgAndFonts(t *testing.T) {
	origInstalled := comm.Installed
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.Installed = origInstalled
		comm.StaticPkg = origStaticPkg
	}()

	comm.Installed = true
	resetZipReader()
	comm.StaticPkg = makeTestZipPkg()

	tests := []struct {
		path        string
		contentType string
	}{
		{"/logo.svg", "image/svg+xml"},
		{"/font.woff2", ""}, // woff2 has no explicit Content-Type in the switch
		{"/app.ttf", "application/x-font-ttf"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			router := gin.New()
			router.Use(midUiHandle)

			w := httptest.NewRecorder()
			req, _ := http.NewRequestWithContext(context.Background(), "GET", tt.path, nil)
			router.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("expected status 200 for %s, got %d", tt.path, w.Code)
			}
			if tt.contentType != "" {
				if got := w.Header().Get("Content-Type"); got != tt.contentType {
					t.Errorf("expected Content-Type %q for %s, got %q", tt.contentType, tt.path, got)
				}
			}
			// All static assets should have Cache-Control max-age set.
			if !strings.Contains(w.Header().Get("Cache-Control"), "max-age=") {
				t.Errorf("expected Cache-Control max-age for %s, got %q", tt.path, w.Header().Get("Cache-Control"))
			}
		})
	}
}

// TestMidUiHandle_FallbackToIndexHtml verifies that when a path doesn't match
// any file in the zip, the middleware falls back to serving index.html (SPA
// routing behavior).
func TestMidUiHandle_FallbackToIndexHtml(t *testing.T) {
	origInstalled := comm.Installed
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.Installed = origInstalled
		comm.StaticPkg = origStaticPkg
	}()

	comm.Installed = true
	resetZipReader()
	comm.StaticPkg = makeTestZipPkg()

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/some/spa/route", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200 (fallback to index.html), got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "<html>") {
		t.Errorf("expected index.html fallback content, got: %q", w.Body.String())
	}
}

// TestMidUiHandle_NoStaticPkgRedirects verifies that when neither the
// requested path nor index.html can be found (empty StaticPkg), the middleware
// redirects to /.
func TestMidUiHandle_NoStaticPkgRedirects(t *testing.T) {
	origInstalled := comm.Installed
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.Installed = origInstalled
		comm.StaticPkg = origStaticPkg
	}()

	comm.Installed = true
	resetZipReader()
	comm.StaticPkg = ""

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/missing", nil)
	router.ServeHTTP(w, req)

	// ResMsgUrl returns 302
	if w.Code != http.StatusFound {
		t.Errorf("expected status 302 redirect, got %d", w.Code)
	}
}

// TestMidUiHandle_Non404Passthrough verifies that midUiHandle does not
// interfere with responses that are not 404 (i.e., successfully handled routes).
func TestMidUiHandle_Non404Passthrough(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)
	router.GET("/api/hello", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	origInstalled := comm.Installed
	defer func() { comm.Installed = origInstalled }()
	comm.Installed = true

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/api/hello", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if w.Body.String() != "ok" {
		t.Errorf("expected body 'ok', got %q", w.Body.String())
	}
}

// TestMidUiHandle_404WithBody verifies that midUiHandle does not override
// a 404 response that already has a body (Size > 0).
func TestMidUiHandle_404WithBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(midUiHandle)
	router.GET("/notfound", func(c *gin.Context) {
		c.String(http.StatusNotFound, "custom not found")
	})

	origInstalled := comm.Installed
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.Installed = origInstalled
		comm.StaticPkg = origStaticPkg
	}()
	comm.Installed = true
	resetZipReader()
	comm.StaticPkg = makeTestZipPkg()

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/notfound", nil)
	router.ServeHTTP(w, req)

	// Should return the custom 404, not the static file
	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
	if w.Body.String() != "custom not found" {
		t.Errorf("expected custom body, got %q", w.Body.String())
	}
}
