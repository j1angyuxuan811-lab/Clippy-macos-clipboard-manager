package api

import (
	"clippy-backend/internal/config"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"clippy-backend/internal/buildinfo"
	"clippy-backend/internal/db"
)

func setupTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	store, err := db.New(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })

	imagesDir := filepath.Join(dir, "images")
	_ = os.MkdirAll(imagesDir, 0755)

	token := "test-token-abc123"
	srv := New(store, "", imagesDir, dir, token)
	return srv, token
}

func TestHealthNoTokenRequired(t *testing.T) {
	srv, _ := setupTestServer(t)

	req := httptest.NewRequest("GET", "/api/health", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["version"] != buildinfo.Version {
		t.Errorf("expected version %s, got %v", buildinfo.Version, resp["version"])
	}
}

func TestAPIRequiresToken(t *testing.T) {
	srv, _ := setupTestServer(t)

	endpoints := []struct {
		method string
		path   string
	}{
		{"GET", "/api/clips"},
		{"POST", "/api/clips"},
		{"POST", "/api/clips/image"},
		{"DELETE", "/api/clips/1"},
		{"PUT", "/api/clips/1/pin"},
		{"POST", "/api/clips/1/copy"},
		{"DELETE", "/api/clips/recent"},
		{"GET", "/api/clips/export"},
		{"GET", "/api/settings"},
		{"PUT", "/api/settings"},
		{"POST", "/api/pause"},
		{"POST", "/api/resume"},
		{"GET", "/api/privacy/status"},
		{"GET", "/images/test.png"},
	}

	for _, ep := range endpoints {
		req := httptest.NewRequest(ep.method, ep.path, nil)
		w := httptest.NewRecorder()
		srv.router.ServeHTTP(w, req)

		if w.Code != 401 {
			t.Errorf("%s %s: expected 401 without token, got %d", ep.method, ep.path, w.Code)
		}
	}
}

func TestImagesRequireToken(t *testing.T) {
	srv, token := setupTestServer(t)

	req := httptest.NewRequest("GET", "/images/test.png", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatalf("expected image request without token to return 401, got %d", w.Code)
	}

	req = httptest.NewRequest("GET", "/images/test.png", nil)
	req.Header.Set("X-Clippy-Token", token)
	w = httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)
	if w.Code != 404 {
		t.Fatalf("expected authorized missing image to return 404, got %d", w.Code)
	}
}

func TestAPIAcceptsValidToken(t *testing.T) {
	srv, token := setupTestServer(t)

	req := httptest.NewRequest("GET", "/api/clips", nil)
	req.Header.Set("X-Clippy-Token", token)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("expected 200 with valid token, got %d", w.Code)
	}
}

func TestAPIRejectsTokenInQuery(t *testing.T) {
	srv, token := setupTestServer(t)

	req := httptest.NewRequest("GET", "/api/clips?token="+token, nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != 401 {
		t.Errorf("expected 401 with token in query, got %d", w.Code)
	}
}

func TestAPIRejectsInvalidToken(t *testing.T) {
	srv, _ := setupTestServer(t)

	req := httptest.NewRequest("GET", "/api/clips", nil)
	req.Header.Set("X-Clippy-Token", "wrong-token")
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != 401 {
		t.Errorf("expected 401 with invalid token, got %d", w.Code)
	}
}

func TestCORSOnlyAllowsLocalOrigins(t *testing.T) {
	srv, token := setupTestServer(t)

	tests := []struct {
		origin        string
		expectAllowed bool
	}{
		{"http://localhost:5100", true},
		{"http://127.0.0.1:5100", true},
		{"file://", true},
		{"null", true}, // WKWebView file:// pages send Origin: null
		{"", true},
		{"http://evil.com", false},
		{"http://localhost.evil.com", false},
	}

	for _, tc := range tests {
		req := httptest.NewRequest("GET", "/api/health", nil)
		req.Header.Set("X-Clippy-Token", token)
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		w := httptest.NewRecorder()
		srv.router.ServeHTTP(w, req)

		acao := w.Header().Get("Access-Control-Allow-Origin")
		if tc.expectAllowed && acao == "" && tc.origin != "" {
			t.Errorf("origin %q should be allowed but got empty ACAO", tc.origin)
		}
		if !tc.expectAllowed && acao != "" {
			t.Errorf("origin %q should NOT be allowed but got ACAO=%q", tc.origin, acao)
		}
	}
}

func TestSettingsEndpoint(t *testing.T) {
	srv, token := setupTestServer(t)

	// GET settings
	req := httptest.NewRequest("GET", "/api/settings", nil)
	req.Header.Set("X-Clippy-Token", token)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("GET /api/settings: expected 200, got %d", w.Code)
	}

	var settings map[string]interface{}
	json.NewDecoder(w.Body).Decode(&settings)
	if settings["paste_directly"] != true {
		t.Errorf("expected paste_directly true, got %v", settings["paste_directly"])
	}

	// PUT settings
	body := `{"retention_hours":24,"ignored_apps":["com.test"],"max_items":500,"paste_directly":false}`
	req = httptest.NewRequest("PUT", "/api/settings", strings.NewReader(body))
	req.Header.Set("X-Clippy-Token", token)
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("PUT /api/settings: expected 200, got %d", w.Code)
	}
}

func TestPauseResumeEndpoint(t *testing.T) {
	srv, token := setupTestServer(t)

	// Pause
	body := `{"minutes":5}`
	req := httptest.NewRequest("POST", "/api/pause", strings.NewReader(body))
	req.Header.Set("X-Clippy-Token", token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("POST /api/pause: expected 200, got %d", w.Code)
	}

	var pauseResp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&pauseResp)
	if pauseResp["status"] != "paused" {
		t.Errorf("expected status 'paused', got %v", pauseResp["status"])
	}

	// Resume
	req = httptest.NewRequest("POST", "/api/resume", nil)
	req.Header.Set("X-Clippy-Token", token)
	w = httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("POST /api/resume: expected 200, got %d", w.Code)
	}
}

func TestDeleteRecentRequiresMinutes(t *testing.T) {
	srv, token := setupTestServer(t)

	req := httptest.NewRequest("DELETE", "/api/clips/recent", nil)
	req.Header.Set("X-Clippy-Token", token)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)

	if w.Code != 400 {
		t.Errorf("expected 400 without minutes param, got %d", w.Code)
	}
}

func TestSearchIncludesAllRetainedMatches(t *testing.T) {
	srv, token := setupTestServer(t)
	for i := 0; i < 260; i++ {
		if _, err := srv.store.Create(fmt.Sprintf("search-history-%03d", i), "text", ""); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest("GET", "/api/clips?q=search-history-", nil)
	req.Header.Set("X-Clippy-Token", token)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("search status %d", w.Code)
	}
	var result struct {
		Clips []db.Item `json:"clips"`
	}
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if len(result.Clips) != 260 {
		t.Fatalf("wanted all 260 retained matches, got %d", len(result.Clips))
	}
}

func TestNativeCaptureAndTrash(t *testing.T) {
	s, token := setupTestServer(t)
	call := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("X-Clippy-Token", token)
		w := httptest.NewRecorder()
		s.router.ServeHTTP(w, r)
		return w
	}
	w := call("POST", "/api/capture", `{"content":"  exact\n","content_type":"text","source_app":"app","html_content":"<b>x</b>"}`)
	if w.Code != 200 {
		t.Fatalf("capture: %d %s", w.Code, w.Body)
	}
	var a db.Item
	if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if a.Content != "  exact\n" || a.SourceApp != "app" {
		t.Fatalf("capture lost data: %+v", a)
	}
	path := fmt.Sprintf("/api/clips/%d", a.ID)
	if w = call("DELETE", path, ""); w.Code != 200 {
		t.Fatal(w.Body)
	}
	if w = call("POST", path+"/copy", ""); w.Code != 404 {
		t.Fatal("trash copied")
	}
	if w = call("POST", path+"/restore", ""); w.Code != 200 {
		t.Fatal(w.Body)
	}
	if w = call("PUT", path+"/snippet", `{"title":"Name","group_name":"Group"}`); w.Code != 200 {
		t.Fatal(w.Body)
	}
	w = call("GET", "/api/clips?snippets=1&source=app&q=Name", "")
	var out struct{ Clips []db.Item }
	json.Unmarshal(w.Body.Bytes(), &out)
	if len(out.Clips) != 1 || !out.Clips[0].IsSnippet {
		t.Fatalf("filter: %s", w.Body)
	}
}

func TestCaptureRespectsPrivacyState(t *testing.T) {
	s, token := setupTestServer(t)
	call := func(body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/capture", strings.NewReader(body))
		r.Header.Set("X-Clippy-Token", token)
		w := httptest.NewRecorder()
		s.router.ServeHTTP(w, r)
		return w
	}
	config.Pause(time.Minute)
	defer config.Resume()
	w := call(`{"content":"secret","content_type":"text"}`)
	if !strings.Contains(w.Body.String(), `"reason":"paused"`) {
		t.Fatal(w.Body)
	}
	config.Resume()
	cfg := config.Get()
	cfg.IgnoredApps = []string{"ignored.app"}
	if err := config.Update(cfg); err != nil {
		t.Fatal(err)
	}
	w = call(`{"content":"secret","content_type":"text","source_app":"ignored.app"}`)
	if !strings.Contains(w.Body.String(), `"reason":"ignored"`) {
		t.Fatal(w.Body)
	}
	a, e := s.store.List(200)
	if e != nil || len(a) != 0 {
		t.Fatalf("privacy capture stored: %v %v", a, e)
	}
}

func TestPrivacyClearRejectsPendingCaptureAfterRestart(t *testing.T) {
	s, token := setupTestServer(t)
	old := time.Now().Add(-time.Minute).UTC().Format(time.RFC3339Nano)
	call := func(s *Server, method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("X-Clippy-Token", token)
		w := httptest.NewRecorder()
		s.router.ServeHTTP(w, r)
		return w
	}
	if w := call(s, "DELETE", "/api/clips/recent?minutes=5", ""); w.Code != 200 {
		t.Fatalf("clear %d %s", w.Code, w.Body)
	}
	body := fmt.Sprintf(`{"content":"delayed OCR","content_type":"text","captured_at":%q}`, old)
	for _, server := range []*Server{s, New(s.store, "", s.imagesDir, filepath.Dir(s.imagesDir), token)} {
		w := call(server, "POST", "/api/capture", body)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"reason":"privacy_cleared"`) {
			t.Fatalf("pending accepted: %d %s", w.Code, w.Body)
		}
	}
	clips, e := s.store.List(200)
	if e != nil || len(clips) != 0 {
		t.Fatalf("pending persisted %v %v", clips, e)
	}
}
