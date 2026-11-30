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
	rder = nil
	rderOnce = sync.Once{}
	rderErr = nil

	// With no StaticPkg set, getRdr will fail
	origStaticPkg := comm.StaticPkg
	defer func() { comm.StaticPkg = origStaticPkg }()
	comm.StaticPkg = ""

	_, err := getFile("nonexistent.html")
	if err == nil {
		t.Fatal("expected error when zip reader fails, got nil")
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

func TestMidUiHandle_FileFound(t *testing.T) {
	// This test would require setting up a valid StaticPkg with actual zip content
	// For now, we just verify the middleware doesn't panic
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

// createTestZip builds a base64-encoded zip containing the given files.
func createTestZip(t *testing.T, files map[string][]byte) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		f, err := zw.Create(name)
		if err != nil {
			t.Fatalf("create zip entry %q: %v", name, err)
		}
		if _, err := f.Write(content); err != nil {
			t.Fatalf("write zip entry %q: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip writer: %v", err)
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestMidUiHandle_ServesHtmlFromZip(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Reset the zip reader to ensure clean state
	rder = nil
	rderOnce = sync.Once{}
	rderErr = nil

	origInstalled := comm.Installed
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.Installed = origInstalled
		comm.StaticPkg = origStaticPkg
		rder = nil
		rderOnce = sync.Once{}
		rderErr = nil
	}()

	htmlContent := []byte("<html><body>hello</body></html>")
	comm.StaticPkg = createTestZip(t, map[string][]byte{
		"index.html": htmlContent,
	})
	comm.Installed = true

	router := gin.New()
	router.Use(midUiHandle)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/index.html", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "text/html" {
		t.Errorf("Content-Type = %q, want text/html", ct)
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Errorf("Cache-Control = %q, want no-cache", cc)
	}
	if !strings.Contains(w.Body.String(), "hello") {
		t.Errorf("body should contain 'hello', got %q", w.Body.String())
	}
}

func TestMidUiHandle_ServesCssWithCacheHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rder = nil
	rderOnce = sync.Once{}
	rderErr = nil

	origInstalled := comm.Installed
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.Installed = origInstalled
		comm.StaticPkg = origStaticPkg
		rder = nil
		rderOnce = sync.Once{}
		rderErr = nil
	}()

	cssContent := []byte("body { color: red; }")
	comm.StaticPkg = createTestZip(t, map[string][]byte{
		"style.css": cssContent,
	})
	comm.Installed = true

	router := gin.New()
	router.Use(midUiHandle)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/style.css", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "text/css" {
		t.Errorf("Content-Type = %q, want text/css", ct)
	}
	// CSS should have aggressive caching
	if cc := w.Header().Get("Cache-Control"); !strings.Contains(cc, "max-age") {
		t.Errorf("Cache-Control = %q, should contain max-age", cc)
	}
}

func TestMidUiHandle_FallsBackToIndex(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rder = nil
	rderOnce = sync.Once{}
	rderErr = nil

	origInstalled := comm.Installed
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.Installed = origInstalled
		comm.StaticPkg = origStaticPkg
		rder = nil
		rderOnce = sync.Once{}
		rderErr = nil
	}()

	htmlContent := []byte("<html>SPA fallback</html>")
	comm.StaticPkg = createTestZip(t, map[string][]byte{
		"index.html": htmlContent,
	})
	comm.Installed = true

	router := gin.New()
	router.Use(midUiHandle)

	// Request a non-existent path — should fall back to index.html
	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/nonexistent/route", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "SPA fallback") {
		t.Errorf("body should contain 'SPA fallback', got %q", w.Body.String())
	}
}

func TestMidUiHandle_InstalledUiPrefix(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rder = nil
	rderOnce = sync.Once{}
	rderErr = nil

	origInstalled := comm.Installed
	origStaticPkg := comm.StaticPkg
	defer func() {
		comm.Installed = origInstalled
		comm.StaticPkg = origStaticPkg
		rder = nil
		rderOnce = sync.Once{}
		rderErr = nil
	}()

	// No StaticPkg set — getFile will fail
	comm.StaticPkg = ""
	comm.Installed = false // not installed, and path starts with /gokinsui/

	router := gin.New()
	router.Use(midUiHandle)

	// When not installed AND path starts with /gokinsui/, it should NOT redirect to /install
	// but should fall through to getFile (which will fail) and then redirect to /
	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "/gokinsui/something", nil)
	router.ServeHTTP(w, req)

	// Should redirect to "/" because getFile fails
	if w.Code != http.StatusFound {
		t.Errorf("expected status 302, got %d", w.Code)
	}
}
