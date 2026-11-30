package api

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"clippy-backend/internal/buildinfo"
	"clippy-backend/internal/clipboard"
	"clippy-backend/internal/config"
	"clippy-backend/internal/db"

	"github.com/gorilla/mux"
)

type Server struct {
	captureMu sync.Mutex
	store     *db.Store
	router    *mux.Router
	imagesDir string
	apiToken  string
}

func New(store *db.Store, staticDir string, imagesDir string, dataDir string, apiToken string) *Server {
	config.Load(dataDir)

	s := &Server{
		store:     store,
		router:    mux.NewRouter(),
		imagesDir: imagesDir,
		apiToken:  apiToken,
	}
	s.routes(staticDir)
	return s
}

func (s *Server) routes(staticDir string) {
	// Auth + CORS middleware
	s.router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Allow static UI files and images without token (served to local WebView)
			path := r.URL.Path
			isAPI := strings.HasPrefix(path, "/api/")
			isSensitiveAsset := strings.HasPrefix(path, "/images/")

			// Tighten CORS — only allow local origins
			origin := r.Header.Get("Origin")
			allowedOrigin := false
			if origin == "" || origin == "null" || origin == "file://" {
				allowedOrigin = true
			} else if origin == "http://localhost" || strings.HasPrefix(origin, "http://localhost:") {
				allowedOrigin = true
			} else if origin == "http://127.0.0.1" || strings.HasPrefix(origin, "http://127.0.0.1:") {
				allowedOrigin = true
			}
			if allowedOrigin {
				if origin == "null" || origin == "" {
					w.Header().Set("Access-Control-Allow-Origin", "null")
				} else {
					w.Header().Set("Access-Control-Allow-Origin", origin)
				}
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Clippy-Token")
			if r.Method == "OPTIONS" {
				w.WriteHeader(200)
				return
			}

			// Token validation for API routes (except /api/health for liveness check)
			if (isAPI && path != "/api/health") || isSensitiveAsset {
				token := r.Header.Get("X-Clippy-Token")
				if token != s.apiToken {
					http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	})

	// API routes
	api := s.router.PathPrefix("/api").Subrouter()
	api.HandleFunc("/capture", s.handleCapture).Methods("POST")
	api.HandleFunc("/clips/sources", s.handleSources).Methods("GET")
	api.HandleFunc("/clips/{id}/restore", s.handleRestore).Methods("POST")
	api.HandleFunc("/clips/{id}/snippet", s.handleSnippet).Methods("PUT")
	api.HandleFunc("/clips", s.handleList).Methods("GET")
	api.HandleFunc("/clips", s.handleCreate).Methods("POST")
	api.HandleFunc("/clips/image", s.handleImageUpload).Methods("POST")
	api.HandleFunc("/clips/recent", s.handleDeleteRecent).Methods("DELETE")
	api.HandleFunc("/clips/export", s.handleExport).Methods("GET")
	api.HandleFunc("/clips/{id}", s.handleDelete).Methods("DELETE")
	api.HandleFunc("/clips/{id}/pin", s.handlePin).Methods("PUT")
	api.HandleFunc("/clips/{id}/copy", s.handleCopy).Methods("POST")
	api.HandleFunc("/health", s.handleHealth).Methods("GET")
	api.HandleFunc("/settings", s.handleGetSettings).Methods("GET")
	api.HandleFunc("/settings", s.handleUpdateSettings).Methods("PUT")
	api.HandleFunc("/pause", s.handlePause).Methods("POST")
	api.HandleFunc("/resume", s.handleResume).Methods("POST")
	api.HandleFunc("/privacy/status", s.handlePrivacyStatus).Methods("GET")

	// Image serving
	s.router.HandleFunc("/images/{filename}", s.handleImage).Methods("GET")

	// Static UI files
	if staticDir != "" {
		s.router.PathPrefix("/").Handler(http.FileServer(http.Dir(staticDir)))
	}
}

func (s *Server) ListenAndServe(addr string) error {
	log.Printf("🌐 API server at %s", addr)
	return http.ListenAndServe(addr, s.router)
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := 0
	if q.Get("q") == "" && q.Get("type") == "" && q.Get("source") == "" && q.Get("snippets") == "" && q.Get("pinned") == "" {
		limit = 200
	}
	clips, err := s.store.Filter(q.Get("q"), q.Get("type"), q.Get("source"), q.Get("snippets") == "1", q.Get("pinned") == "1", limit)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if clips == nil {
		clips = []db.Item{}
	}

	result := make([]db.Item, 0, len(clips))
	for _, c := range clips {
		if c.ImagePath != "" {
			c.ImageAbsPath = filepath.Join(s.imagesDir, filepath.Base(c.ImagePath))
		}
		result = append(result, c)
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"clips": result,
		"count": len(result),
	})
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", 400)
		return
	}

	contentType := detectType(req.Content)
	item, err := s.store.Create(req.Content, contentType, "")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if item == nil {
		json.NewEncoder(w).Encode(map[string]string{"status": "duplicate"})
		return
	}
	json.NewEncoder(w).Encode(item)
}

func (s *Server) handleImageUpload(w http.ResponseWriter, r *http.Request) {
	// Max 10MB
	r.ParseMultipartForm(10 << 20)

	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "missing image file", 400)
		return
	}
	defer file.Close()

	// Validate extension
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".png" && ext != ".jpg" && ext != ".jpeg" && ext != ".gif" && ext != ".webp" {
		http.Error(w, "unsupported image type", 400)
		return
	}

	// Save with unique name
	filename := fmt.Sprintf("clip_%d%s", time.Now().UnixNano(), ext)
	dst := filepath.Join(s.imagesDir, filename)

	out, err := os.Create(dst)
	if err != nil {
		http.Error(w, "failed to save image", 500)
		return
	}
	if _, err = io.Copy(out, file); err != nil {
		out.Close()
		os.Remove(dst)
		http.Error(w, "failed to save image", 500)
		return
	}
	if err = out.Close(); err != nil {
		os.Remove(dst)
		http.Error(w, "failed to save image", 500)
		return
	}

	// Get file size for logging
	info, _ := os.Stat(dst)
	sizeKB := float64(info.Size()) / 1024

	// Store in DB
	content := "[图片]"
	item, err := s.store.Create(content, "image", filename)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if item == nil {
		json.NewEncoder(w).Encode(map[string]string{"status": "duplicate"})
		return
	}

	log.Printf("🖼️ Image received: %s (%.1f KB)", filename, sizeKB)
	json.NewEncoder(w).Encode(item)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	err := s.store.Trash(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
}

func (s *Server) handlePin(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	err := s.store.TogglePin(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"status": "toggled"})
}

// handleCopy - returns clip data. For images, also returns the full image path
// so Swift can read it and put it on the system clipboard via NSPasteboard.
func (s *Server) handleCopy(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	item, err := s.store.Get(id)
	if err != nil {
		http.Error(w, err.Error(), 404)
		return
	}

	if item.ImagePath != "" {
		item.ImageAbsPath = filepath.Join(s.imagesDir, filepath.Base(item.ImagePath))
	}
	json.NewEncoder(w).Encode(item)
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	clips, err := s.store.List(200)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if clips == nil {
		clips = []db.Item{}
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=clippy-export.json")
	json.NewEncoder(w).Encode(clips)
}

func (s *Server) handleImage(w http.ResponseWriter, r *http.Request) {
	filename := mux.Vars(r)["filename"]
	// Strip any directory prefix (e.g., "data/images/xxx.png" -> "xxx.png")
	filename = filepath.Base(filename)
	path := filepath.Join(s.imagesDir, filename)

	if _, err := os.Stat(path); os.IsNotExist(err) {
		http.Error(w, "not found", 404)
		return
	}

	http.ServeFile(w, r, path)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	paused := config.IsPaused()
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"version": buildinfo.Version,
		"paused":  paused,
	})
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	cfg := config.Get()
	response := map[string]interface{}{
		"retention_hours": cfg.RetentionHours,
		"ignored_apps":    cfg.IgnoredApps,
		"max_items":       cfg.MaxItems,
		"paste_directly":  cfg.PasteDirectly,
		"paused_until":    cfg.PausedUntil,
		"is_paused":       config.IsPaused(),
		"hotkey_combo":    cfg.HotkeyCombo,
	}
	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var newCfg config.Config
	if err := json.NewDecoder(r.Body).Decode(&newCfg); err != nil {
		http.Error(w, "invalid body", 400)
		return
	}
	if err := config.Update(&newCfg); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	log.Printf("⚙️ Settings updated: retention=%dh, ignored=%v, paste_directly=%v",
		newCfg.RetentionHours, newCfg.IgnoredApps, newCfg.PasteDirectly)
	json.NewEncoder(w).Encode(config.Get())
}

func (s *Server) handlePause(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Minutes int `json:"minutes"` // 5, 15, 30, 60
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Minutes <= 0 {
		http.Error(w, "invalid body: need {\"minutes\": N}", 400)
		return
	}
	if req.Minutes > 1440 { // max 24h
		req.Minutes = 1440
	}
	config.Pause(time.Duration(req.Minutes) * time.Minute)
	log.Printf("⏸️ Recording paused for %d minutes", req.Minutes)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":       "paused",
		"minutes":      req.Minutes,
		"paused_until": config.Get().PausedUntil,
	})
}

func (s *Server) handleResume(w http.ResponseWriter, r *http.Request) {
	config.Resume()
	log.Printf("▶️ Recording resumed")
	json.NewEncoder(w).Encode(map[string]string{"status": "resumed"})
}

func (s *Server) handlePrivacyStatus(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(clipboard.CurrentStatus())
}

func (s *Server) handleDeleteRecent(w http.ResponseWriter, r *http.Request) {
	s.captureMu.Lock()
	defer s.captureMu.Unlock()
	minutesStr := r.URL.Query().Get("minutes")
	minutes, err := strconv.Atoi(minutesStr)
	if err != nil || minutes <= 0 {
		http.Error(w, "need ?minutes=N (5, 15, 30)", 400)
		return
	}
	if minutes > 1440 {
		minutes = 1440
	}
	count, err := s.store.DeleteRecent(minutes)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	log.Printf("🗑️ Cleared %d clips from last %d minutes", count, minutes)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "cleared",
		"deleted": count,
		"minutes": minutes,
	})
}

func detectType(content string) string {
	lower := strings.ToLower(strings.TrimSpace(content))

	// URL
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return "url"
	}

	// Code indicators
	codeIndicators := []string{"func ", "function ", "def ", "class ", "import ", "package ",
		"const ", "let ", "var ", "{", "}", "//", "/*", "*/", "=>"}
	for _, ind := range codeIndicators {
		if strings.Contains(lower, ind) {
			return "code"
		}
	}

	return "text"
}

func writeStoreError(w http.ResponseWriter, err error) {
	status := 500
	if errors.Is(err, sql.ErrNoRows) {
		status = 404
	}
	http.Error(w, err.Error(), status)
}
func (s *Server) handleRestore(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	if err := s.store.Restore(id); err != nil {
		writeStoreError(w, err)
		return
	}
	item, err := s.store.Get(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	json.NewEncoder(w).Encode(item)
}
func (s *Server) handleSnippet(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var req struct {
		Title     string `json:"title"`
		GroupName string `json:"group_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", 400)
		return
	}
	if err := s.store.SaveSnippet(id, req.Title, req.GroupName); err != nil {
		writeStoreError(w, err)
		return
	}
	item, err := s.store.Get(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	json.NewEncoder(w).Encode(item)
}
func (s *Server) handleSources(w http.ResponseWriter, r *http.Request) {
	a, err := s.store.Sources()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"sources": a})
}
func (s *Server) handleCapture(w http.ResponseWriter, r *http.Request) {
	var req struct {
		db.Item
		ImageData  string `json:"image_data"`
		CapturedAt string `json:"captured_at"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<20)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", 400)
		return
	}
	s.captureMu.Lock()
	defer s.captureMu.Unlock()
	capturedAt := time.Now().UTC()
	if req.CapturedAt != "" {
		var err error
		capturedAt, err = time.Parse(time.RFC3339Nano, req.CapturedAt)
		if err != nil {
			http.Error(w, "invalid captured_at", 400)
			return
		}
	}
	cutoff, err := s.store.CaptureCutoff()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if !cutoff.IsZero() && !capturedAt.After(cutoff) {
		json.NewEncoder(w).Encode(map[string]interface{}{"skipped": true, "reason": "privacy_cleared"})
		return
	}
	reason := ""
	if config.IsPaused() {
		reason = "paused"
	} else if config.IsAppIgnored(req.SourceApp) {
		reason = "ignored"
	}
	if reason != "" {
		json.NewEncoder(w).Encode(map[string]interface{}{"skipped": true, "reason": reason})
		return
	}
	switch req.ContentType {
	case "text", "code", "url", "image", "file":
	default:
		http.Error(w, "invalid content_type", 400)
		return
	}
	if req.RTFData != "" {
		if _, err := base64.StdEncoding.DecodeString(req.RTFData); err != nil {
			http.Error(w, "invalid rtf_data", 400)
			return
		}
	}
	if req.ContentType == "text" {
		req.ContentType = detectType(req.Content)
	}
	hash := ""
	req.Item.ImagePath = ""
	if req.ContentType == "image" {
		data, err := base64.StdEncoding.DecodeString(req.ImageData)
		if err != nil {
			http.Error(w, "invalid image_data", 400)
			return
		}
		if _, err = png.DecodeConfig(bytes.NewReader(data)); err != nil {
			http.Error(w, "image_data must be PNG", 400)
			return
		}
		hash = fmt.Sprintf("%x", sha256.Sum256(data))
		req.Item.ImagePath = hash + ".png"
		if err = os.MkdirAll(s.imagesDir, 0700); err != nil {
			http.Error(w, "failed to create images directory", 500)
			return
		}
		if err = os.WriteFile(filepath.Join(s.imagesDir, req.Item.ImagePath), data, 0600); err != nil {
			http.Error(w, "failed to save image", 500)
			return
		}
	}
	item, err := s.store.Capture(req.Item, hash)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if item.ImagePath != "" {
		item.ImageAbsPath = filepath.Join(s.imagesDir, filepath.Base(item.ImagePath))
	}
	json.NewEncoder(w).Encode(item)
}
