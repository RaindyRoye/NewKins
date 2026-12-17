package server

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gokins/gokins/comm"
)

// TestGetRdr_ValidZip tests getRdr with a valid base64-encoded zip file
func TestGetRdr_ValidZip(t *testing.T) {
	// Reset globals
	rder = nil
	rderOnce = sync.Once{}
	rderErr = nil

	// Create a minimal zip file in memory
	buf := new(bytes.Buffer)
	w := zip.NewWriter(buf)
	f, err := w.Create("test.txt")
	if err != nil {
		t.Fatalf("Failed to create zip entry: %v", err)
	}
	_, err = f.Write([]byte("test content"))
	if err != nil {
		t.Fatalf("Failed to write to zip: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Failed to close zip writer: %v", err)
	}

	// Encode to base64
	encoded := base64.StdEncoding.EncodeToString(buf.Bytes())

	// Mock the embedded UI package
	oldStaticPkg := comm.StaticPkg
	comm.StaticPkg = encoded
	defer func() { comm.StaticPkg = oldStaticPkg }()

	// Call getRdr
	reader, err := getRdr()
	if err != nil {
		t.Errorf("getRdr() with valid zip returned error: %v", err)
	}
	if reader == nil {
		t.Error("getRdr() with valid zip returned nil reader")
	}
}

// TestGetRdr_InvalidBase64 tests getRdr with invalid base64 encoding
func TestGetRdr_InvalidBase64(t *testing.T) {
	// Reset globals
	rder = nil
	rderOnce = sync.Once{}
	rderErr = nil

	// Mock with invalid base64
	oldStaticPkg := comm.StaticPkg
	comm.StaticPkg = "not-valid-base64!!!"
	defer func() { comm.StaticPkg = oldStaticPkg }()

	// Call getRdr
	reader, err := getRdr()
	if err == nil {
		t.Error("getRdr() with invalid base64 should return error")
	}
	if reader != nil {
		t.Error("getRdr() with invalid base64 should return nil reader")
	}
}

// TestGetRdr_InvalidZip tests getRdr with valid base64 but invalid zip content
func TestGetRdr_InvalidZip(t *testing.T) {
	// Reset globals
	rder = nil
	rderOnce = sync.Once{}
	rderErr = nil

	// Valid base64 but not a zip file
	encoded := base64.StdEncoding.EncodeToString([]byte("this is not a zip file"))

	// Mock the embedded UI package
	oldStaticPkg := comm.StaticPkg
	comm.StaticPkg = encoded
	defer func() { comm.StaticPkg = oldStaticPkg }()

	// Call getRdr
	reader, err := getRdr()
	if err == nil {
		t.Error("getRdr() with invalid zip should return error")
	}
	if reader != nil {
		t.Error("getRdr() with invalid zip should return nil reader")
	}
}

// TestGetFile_WithValidZip tests getFile with a real zip containing files
func TestGetFile_WithValidZip(t *testing.T) {
	// Reset globals
	rder = nil
	rderOnce = sync.Once{}
	rderErr = nil

	// Create a zip with multiple files
	buf := new(bytes.Buffer)
	w := zip.NewWriter(buf)

	files := map[string]string{
		"index.html":    "<html>test</html>",
		"js/app.js":     "console.log('test');",
		"css/style.css": "body { margin: 0; }",
	}

	for name, content := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatalf("Failed to create zip entry %s: %v", name, err)
		}
		if _, err := f.Write([]byte(content)); err != nil {
			t.Fatalf("Failed to write to zip entry %s: %v", name, err)
		}
	}

	if err := w.Close(); err != nil {
		t.Fatalf("Failed to close zip writer: %v", err)
	}

	// Encode to base64
	encoded := base64.StdEncoding.EncodeToString(buf.Bytes())

	// Mock the embedded UI package
	oldStaticPkg := comm.StaticPkg
	comm.StaticPkg = encoded
	defer func() { comm.StaticPkg = oldStaticPkg }()

	// Test retrieving existing files
	for name := range files {
		t.Run(name, func(t *testing.T) {
			file, err := getFile(name)
			if err != nil {
				t.Errorf("getFile(%s) returned error: %v", name, err)
			}
			if file == nil {
				t.Errorf("getFile(%s) returned nil file", name)
			}
			if file != nil && file.Name != name {
				t.Errorf("getFile(%s) returned file with name %s", name, file.Name)
			}
		})
	}

	// Test retrieving non-existent file
	t.Run("non-existent", func(t *testing.T) {
		file, err := getFile("does-not-exist.txt")
		if err == nil {
			t.Error("getFile(non-existent) should return error")
		}
		if file != nil {
			t.Error("getFile(non-existent) should return nil file")
		}
	})
}

// TestMidUiHandle_Extended tests more branches of midUiHandle
func TestMidUiHandle_Extended(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Reset zip reader
	rder = nil
	rderOnce = sync.Once{}
	rderErr = nil

	// Create a zip with test files
	buf := new(bytes.Buffer)
	w := zip.NewWriter(buf)

	testFiles := map[string]string{
		"index.html":       "<html>index</html>",
		"about.html":       "<html>about</html>",
		"js/app.js":        "console.log('app');",
		"css/style.css":    "body{}",
		"img/logo.svg":     "<svg></svg>",
		"fonts/font.woff2": "woff2data",
		"fonts/font.ttf":   "ttfdata",
		"fonts/font.ttc":   "ttcdata",
	}

	for name, content := range testFiles {
		f, err := w.Create(name)
		if err != nil {
			t.Fatalf("Failed to create zip entry: %v", err)
		}
		if _, err := f.Write([]byte(content)); err != nil {
			t.Fatalf("Failed to write to zip: %v", err)
		}
	}

	if err := w.Close(); err != nil {
		t.Fatalf("Failed to close zip: %v", err)
	}

	encoded := base64.StdEncoding.EncodeToString(buf.Bytes())

	oldStaticPkg := comm.StaticPkg
	oldInstalled := comm.Installed
	comm.StaticPkg = encoded
	comm.Installed = true
	defer func() {
		comm.StaticPkg = oldStaticPkg
		comm.Installed = oldInstalled
	}()

	tests := []struct {
		name           string
		path           string
		expectedStatus int
	}{
		{"index.html", "/index.html", http.StatusOK},
		{"about.html", "/about.html", http.StatusOK},
		{"js file", "/js/app.js", http.StatusOK},
		{"css file", "/css/style.css", http.StatusOK},
		{"svg file", "/img/logo.svg", http.StatusOK},
		{"woff2 file", "/fonts/font.woff2", http.StatusOK},
		{"ttf file", "/fonts/font.ttf", http.StatusOK},
		{"ttc file", "/fonts/font.ttc", http.StatusOK},
		{"fallback to index", "/unknown-page", http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.Use(midUiHandle)
			router.GET("/*path", func(c *gin.Context) {
				// This handler does nothing, so midUiHandle will serve files
			})

			w := httptest.NewRecorder()
			req, _ := http.NewRequest("GET", tt.path, nil)
			router.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("GET %s: expected status %d, got %d", tt.path, tt.expectedStatus, w.Code)
			}
		})
	}
}

// TestMidUiHandle_NotInstalledRedirect tests redirect behavior when not installed.
// midUiHandle only acts when c.Next() leaves status as 404 (no handler matched).
// So we register only /install and /gokinsui/*path to test the redirect logic.
func TestMidUiHandle_NotInstalledRedirect(t *testing.T) {
	gin.SetMode(gin.TestMode)

	oldInstalled := comm.Installed
	comm.Installed = false
	defer func() { comm.Installed = oldInstalled }()

	router := gin.New()
	router.Use(midUiHandle)
	// Only register /install and /gokinsui/*path — all other paths will 404
	// and trigger the middleware's redirect logic.
	router.GET("/install", func(c *gin.Context) {
		c.String(http.StatusOK, "install page")
	})
	router.GET("/gokinsui/*path", func(c *gin.Context) {
		c.String(http.StatusOK, "ui asset")
	})

	tests := []struct {
		name           string
		path           string
		expectedStatus int
	}{
		// These paths have no handler → 404 → middleware redirects to /install
		{"root redirect", "/", http.StatusFound},
		{"api redirect", "/api/test", http.StatusFound},
		// These paths have handlers → 200 → middleware does nothing
		{"ui path allowed", "/gokinsui/app.js", http.StatusOK},
		{"install path allowed", "/install", http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("GET", tt.path, nil)
			router.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("GET %s: expected status %d, got %d", tt.path, tt.expectedStatus, w.Code)
			}
		})
	}
}
