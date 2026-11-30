package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"clippy-backend/internal/config"

	_ "github.com/mattn/go-sqlite3"
)

type Item struct {
	SourceApp     string   `json:"source_app"`
	SourceAppName string   `json:"source_app_name"`
	HTMLContent   string   `json:"html_content"`
	RTFData       string   `json:"rtf_data"`
	FilePaths     []string `json:"file_paths"`
	Title         string   `json:"title"`
	GroupName     string   `json:"group_name"`
	IsSnippet     bool     `json:"is_snippet"`
	ImageAbsPath  string   `json:"image_abs_path,omitempty"`
	ID            int      `json:"id"`
	Content       string   `json:"content"`
	ContentType   string   `json:"content_type"`
	ImagePath     string   `json:"image_path,omitempty"`
	Tags          string   `json:"tags"`
	IsPinned      bool     `json:"pinned"`
	HotCount      int      `json:"hot_count"`
	CreatedAt     string   `json:"created_at"`
}

type Store struct {
	db      *sql.DB
	dataDir string
}

func New(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL")
	if err != nil {
		return nil, err
	}

	s := &Store{db: db, dataDir: filepath.Dir(dbPath)}
	if err := s.init(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) init() error {
	_, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS items (id INTEGER PRIMARY KEY AUTOINCREMENT,content TEXT NOT NULL,content_type TEXT DEFAULT 'text',image_path TEXT DEFAULT '',content_hash TEXT DEFAULT '',tags TEXT DEFAULT '',pinned INTEGER DEFAULT 0,hot_count INTEGER DEFAULT 0,created_at DATETIME DEFAULT CURRENT_TIMESTAMP)`)
	if err != nil {
		return err
	}
	rows, err := s.db.Query("PRAGMA table_info(items)")
	if err != nil {
		return err
	}
	columns := map[string]bool{}
	for rows.Next() {
		var cid, nn, pk int
		var name, kind string
		var def interface{}
		if err = rows.Scan(&cid, &name, &kind, &nn, &def, &pk); err != nil {
			rows.Close()
			return err
		}
		columns[name] = true
	}
	rows.Close()
	if columns["access_count"] && !columns["hot_count"] {
		if _, err = s.db.Exec("ALTER TABLE items RENAME COLUMN access_count TO hot_count"); err != nil {
			return err
		}
		columns["hot_count"] = true
	}
	for name, kind := range map[string]string{"image_path": "TEXT DEFAULT ''", "content_hash": "TEXT DEFAULT ''", "hot_count": "INTEGER DEFAULT 0", "source_app": "TEXT DEFAULT ''", "source_app_name": "TEXT DEFAULT ''", "html_content": "TEXT DEFAULT ''", "rtf_data": "TEXT DEFAULT ''", "file_paths": "TEXT DEFAULT '[]'", "title": "TEXT DEFAULT ''", "group_name": "TEXT DEFAULT ''", "is_snippet": "INTEGER DEFAULT 0", "deleted_at": "DATETIME"} {
		if !columns[name] {
			if _, err = s.db.Exec("ALTER TABLE items ADD COLUMN " + name + " " + kind); err != nil {
				return err
			}
		}
	}
	if _, err = s.db.Exec("CREATE TABLE IF NOT EXISTS metadata (key TEXT PRIMARY KEY,value TEXT NOT NULL)"); err != nil {
		return err
	}
	for _, column := range []string{"created_at", "pinned", "content_hash"} {
		if _, err = s.db.Exec("CREATE INDEX IF NOT EXISTS idx_items_" + column + " ON items(" + column + ")"); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) Create(content string, contentType string, imagePath string) (*Item, error) {
	return s.CreateWithHash(content, contentType, imagePath, "")
}

func (s *Store) CreateWithHash(content string, contentType string, imagePath string, contentHash string) (*Item, error) {
	return s.Capture(Item{Content: content, ContentType: contentType, ImagePath: imagePath}, contentHash)
}

const itemColumns = "id,content,content_type,COALESCE(image_path,''),COALESCE(tags,''),pinned,hot_count,created_at,COALESCE(source_app,''),COALESCE(source_app_name,''),COALESCE(html_content,''),COALESCE(rtf_data,''),COALESCE(file_paths,'[]'),COALESCE(title,''),COALESCE(group_name,''),COALESCE(is_snippet,0)"

type scanner interface{ Scan(...interface{}) error }

func scanItem(row scanner) (*Item, error) {
	a := &Item{}
	var paths string
	err := row.Scan(&a.ID, &a.Content, &a.ContentType, &a.ImagePath, &a.Tags, &a.IsPinned, &a.HotCount, &a.CreatedAt, &a.SourceApp, &a.SourceAppName, &a.HTMLContent, &a.RTFData, &paths, &a.Title, &a.GroupName, &a.IsSnippet)
	if err != nil {
		return nil, err
	}
	a.FilePaths = []string{}
	if err = json.Unmarshal([]byte(paths), &a.FilePaths); err != nil {
		return nil, err
	}
	return a, nil
}
func (s *Store) Capture(a Item, hash string) (*Item, error) {
	paths, err := json.Marshal(a.FilePaths)
	if err != nil {
		return nil, err
	}
	if a.FilePaths == nil {
		paths = []byte("[]")
	}
	var id int
	if hash != "" {
		err = s.db.QueryRow("SELECT id FROM items WHERE content_hash=? AND deleted_at IS NULL LIMIT 1", hash).Scan(&id)
	} else {
		err = s.db.QueryRow("SELECT id FROM items WHERE content=? AND content_type=? AND COALESCE(file_paths,'[]')=? AND deleted_at IS NULL LIMIT 1", a.Content, a.ContentType, string(paths)).Scan(&id)
	}
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	if id > 0 {
		_, err = s.db.Exec("UPDATE items SET created_at=datetime('now'),content=?,image_path=?,source_app=?,source_app_name=?,html_content=?,rtf_data=?,file_paths=? WHERE id=?", a.Content, a.ImagePath, a.SourceApp, a.SourceAppName, a.HTMLContent, a.RTFData, string(paths), id)
	} else {
		var res sql.Result
		res, err = s.db.Exec("INSERT INTO items(content,content_type,image_path,content_hash,source_app,source_app_name,html_content,rtf_data,file_paths) VALUES(?,?,?,?,?,?,?,?,?)", a.Content, a.ContentType, a.ImagePath, hash, a.SourceApp, a.SourceAppName, a.HTMLContent, a.RTFData, string(paths))
		if err == nil {
			var n int64
			n, err = res.LastInsertId()
			id = int(n)
		}
	}
	if err != nil {
		return nil, err
	}
	s.cleanup()
	return s.Get(id)
}
func (s *Store) Get(id int) (*Item, error) {
	return scanItem(s.db.QueryRow("SELECT "+itemColumns+" FROM items WHERE id=? AND deleted_at IS NULL", id))
}
func (s *Store) List(limit int) ([]Item, error) { return s.Filter("", "", "", false, false, limit) }
func (s *Store) Filter(q, kind, source string, snippets, pinned bool, limit int) ([]Item, error) {
	where := "deleted_at IS NULL"
	args := []interface{}{}
	if q != "" {
		q = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(q)
		where += ` AND (content LIKE ? ESCAPE '\' OR title LIKE ? ESCAPE '\' OR group_name LIKE ? ESCAPE '\')`
		args = append(args, "%"+q+"%", "%"+q+"%", "%"+q+"%")
	}
	if kind == "text" {
		where += " AND content_type IN ('text','code','url','link')"
	} else if kind != "" {
		where += " AND content_type=?"
		args = append(args, kind)
	}
	if source != "" {
		where += " AND source_app=?"
		args = append(args, source)
	}
	if snippets {
		where += " AND is_snippet=1"
	}
	if pinned {
		where += " AND pinned=1"
	}
	query := "SELECT " + itemColumns + " FROM items WHERE " + where + " ORDER BY pinned DESC,created_at DESC,id DESC"
	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		a, e := scanItem(rows)
		if e != nil {
			return nil, e
		}
		items = append(items, *a)
	}
	return items, rows.Err()
}
func (s *Store) Trash(id int) error {
	return s.updateExisting("UPDATE items SET deleted_at=datetime('now') WHERE id=? AND deleted_at IS NULL", id)
}
func (s *Store) Restore(id int) error {
	return s.updateExisting("UPDATE items SET deleted_at=NULL WHERE id=? AND deleted_at IS NOT NULL", id)
}
func (s *Store) SaveSnippet(id int, title, group string) error {
	return s.updateExisting("UPDATE items SET title=?,group_name=?,is_snippet=1,pinned=1 WHERE id=? AND deleted_at IS NULL", title, group, id)
}
func (s *Store) updateExisting(query string, args ...interface{}) error {
	res, err := s.db.Exec(query, args...)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

type Source struct {
	BundleID string `json:"bundle_id"`
	Name     string `json:"name"`
}

func (s *Store) Sources() ([]Source, error) {
	rows, err := s.db.Query("SELECT source_app,MAX(source_app_name) FROM items WHERE source_app!='' AND deleted_at IS NULL GROUP BY source_app ORDER BY source_app")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Source{}
	for rows.Next() {
		var a Source
		if err = rows.Scan(&a.BundleID, &a.Name); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) Delete(id int) error {
	var path string
	err := s.db.QueryRow("SELECT COALESCE(image_path,'') FROM items WHERE id=?", id).Scan(&path)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err = s.db.Exec("DELETE FROM items WHERE id=?", id); err != nil {
		return err
	}
	if path != "" {
		var refs int
		if err = s.db.QueryRow("SELECT COUNT(*) FROM items WHERE image_path=?", path).Scan(&refs); err != nil {
			return err
		}
		if refs == 0 {
			if err = os.Remove(s.imageFilePath(path)); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	return nil
}

func (s *Store) TogglePin(id int) error {
	return s.updateExisting("UPDATE items SET pinned = CASE WHEN is_snippet=1 THEN 1 ELSE NOT pinned END WHERE id = ? AND deleted_at IS NULL", id)
}

func (s *Store) IncrementHot(id int) error {
	_, err := s.db.Exec("UPDATE items SET hot_count = hot_count + 1 WHERE id = ?", id)
	return err
}

func (s *Store) Search(query string) ([]Item, error) { return s.Filter(query, "", "", false, false, 0) }

// Cleanup applies configured retention to active unpinned clips and a 24-hour trash limit.
func (s *Store) cleanup() {
	s.CleanupExpired()
	cfg := config.Get()
	if cfg.MaxItems <= 0 {
		return
	}
	var count int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM items WHERE deleted_at IS NULL").Scan(&count); err != nil {
		log.Printf("cleanup count: %v", err)
		return
	}
	if count > cfg.MaxItems {
		s.deleteMatching("SELECT id FROM items WHERE deleted_at IS NULL AND pinned=0 ORDER BY created_at ASC,id ASC LIMIT ?", count-cfg.MaxItems)
	}
}
func (s *Store) CleanupExpired() {
	s.cleanupTrash()
	cfg := config.Get()
	if cfg.RetentionHours > 0 {
		s.deleteMatching("SELECT id FROM items WHERE deleted_at IS NULL AND pinned=0 AND created_at < datetime('now',?)", fmt.Sprintf("-%d hours", cfg.RetentionHours))
	}
}
func (s *Store) deleteMatching(query string, args ...interface{}) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		log.Printf("cleanup query: %v", err)
		return
	}
	var ids []int
	for rows.Next() {
		var id int
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			log.Printf("cleanup scan: %v", err)
			return
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		log.Printf("cleanup rows: %v", err)
		return
	}
	for _, id := range ids {
		if err = s.Delete(id); err != nil {
			log.Printf("cleanup delete: %v", err)
		}
	}
}

// Clean up orphan images (images on disk not referenced in DB)
func (s *Store) CleanupOrphanImages(imagesDir string) {
	if imagesDir == "" {
		return
	}
	entries, err := os.ReadDir(imagesDir)
	if err != nil {
		return
	}

	// Get all referenced image paths
	rows, err := s.db.Query("SELECT DISTINCT image_path FROM items WHERE image_path != ''")
	if err != nil {
		return
	}
	defer rows.Close()

	referenced := make(map[string]bool)
	for rows.Next() {
		var path string
		rows.Scan(&path)
		referenced[path] = true
	}

	cleaned := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		fullPath := filepath.Join(imagesDir, entry.Name())
		relPath := filepath.Join("data", "images", entry.Name())
		if !referenced[relPath] {
			_ = os.Remove(fullPath)
			cleaned++
		}
	}
	if cleaned > 0 {
		log.Printf("🧹 Cleaned %d orphan images", cleaned)
	}
}

// Total image size
func (s *Store) ImageDirSize(imagesDir string) int64 {
	var size int64
	_ = filepath.Walk(imagesDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil {
			return nil
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size
}

// Evict oldest images if total exceeds limit (200MB)
func (s *Store) EnforceImageLimit(imagesDir string, maxBytes int64) {
	size := s.ImageDirSize(imagesDir)
	if size <= maxBytes {
		return
	}

	rows, err := s.db.Query(
		"SELECT id, COALESCE(image_path,'') FROM items WHERE deleted_at IS NULL AND image_path != '' AND pinned = 0 AND NOT EXISTS (SELECT 1 FROM items AS other WHERE other.image_path=items.image_path AND other.id!=items.id) ORDER BY created_at ASC",
	)
	if err != nil {
		return
	}
	defer rows.Close()

	for rows.Next() && size > maxBytes {
		var id int
		var path string
		rows.Scan(&id, &path)
		if path != "" {
			fullPath := s.imageFilePath(path)
			if info, err := os.Stat(fullPath); err == nil {
				_ = os.Remove(fullPath)
				size -= info.Size()
				s.db.Exec("UPDATE items SET image_path = '' WHERE id = ?", id)
				log.Printf("🗑️ Evicted image: %s", filepath.Base(fullPath))
			}
		}
	}
}

func (s *Store) Close() {
	_ = s.db.Close()
}

// DeleteRecent permanently removes recent clips, including pinned clips and trash.
func (s *Store) DeleteRecent(minutes int) (int, error) {
	cutoff := time.Now().UTC()
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	rows, err := tx.Query("SELECT id,COALESCE(image_path,'') FROM items WHERE created_at >= datetime(?,?)", cutoff.Format(time.RFC3339Nano), fmt.Sprintf("-%d minutes", minutes))
	if err != nil {
		return 0, err
	}
	var ids []int
	paths := map[string]bool{}
	for rows.Next() {
		var id int
		var path string
		if err = rows.Scan(&id, &path); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
		if path != "" {
			paths[path] = true
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		if _, err = tx.Exec("DELETE FROM items WHERE id=?", id); err != nil {
			return 0, err
		}
	}
	if _, err = tx.Exec("INSERT INTO metadata(key,value) VALUES('capture_cutoff',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", cutoff.Format(time.RFC3339Nano)); err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	for path := range paths {
		var refs int
		if err = s.db.QueryRow("SELECT COUNT(*) FROM items WHERE image_path=?", path).Scan(&refs); err != nil {
			return len(ids), err
		}
		if refs == 0 {
			if err = os.Remove(s.imageFilePath(path)); err != nil && !os.IsNotExist(err) {
				return len(ids), err
			}
		}
	}
	return len(ids), nil
}
func (s *Store) CaptureCutoff() (time.Time, error) {
	var value string
	err := s.db.QueryRow("SELECT value FROM metadata WHERE key='capture_cutoff'").Scan(&value)
	if err == sql.ErrNoRows {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339Nano, value)
}

func (s *Store) cleanupTrash() {
	rows, err := s.db.Query("SELECT id FROM items WHERE deleted_at < datetime('now','-24 hours')")
	if err != nil {
		return
	}
	var ids []int
	for rows.Next() {
		var id int
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	for _, id := range ids {
		if err = s.Delete(id); err != nil {
			log.Printf("trash cleanup failed: %v", err)
		}
	}
}

func (s *Store) imageFilePath(imagePath string) string {
	if imagePath == "" || filepath.IsAbs(imagePath) {
		return imagePath
	}
	return filepath.Join(s.dataDir, "images", filepath.Base(imagePath))
}
