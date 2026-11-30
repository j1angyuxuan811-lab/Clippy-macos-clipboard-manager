package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTrashRestoreAndRichCapture(t *testing.T) {
	s, e := New(filepath.Join(t.TempDir(), "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	a, e := s.Capture(Item{Content: "  exact\n", ContentType: "text", SourceApp: "app", HTMLContent: "<b>x</b>", FilePaths: []string{"/tmp/x"}}, "")
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Trash(a.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Get(a.ID); e == nil {
		t.Fatal("trash visible")
	}
	if e = s.Restore(a.ID); e != nil {
		t.Fatal(e)
	}
	b, e := s.Get(a.ID)
	if e != nil || b.Content != a.Content || b.HTMLContent != a.HTMLContent {
		t.Fatalf("restore: %+v %v", b, e)
	}
	if e = s.SaveSnippet(a.ID, "Name", "Group"); e != nil {
		t.Fatal(e)
	}
	items, e := s.Filter("Name", "", "app", true, true, 0)
	if e != nil || len(items) != 1 {
		t.Fatalf("filter: %v %v", items, e)
	}
	if _, e = s.DeleteRecent(5); e != nil {
		t.Fatal(e)
	}
	if e = s.Restore(a.ID); e == nil {
		t.Fatal("privacy deletion restored")
	}
}

func TestImageLimitProtectsSharedAndPinnedImages(t *testing.T) {
	dir := t.TempDir()
	s, e := New(filepath.Join(dir, "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	images := filepath.Join(dir, "images")
	if e = os.MkdirAll(images, 0700); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(images, "hash.png")
	if e = os.WriteFile(path, []byte("png"), 0600); e != nil {
		t.Fatal(e)
	}
	a, e := s.CreateWithHash("a", "image", "hash.png", "hash")
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Trash(a.ID); e != nil {
		t.Fatal(e)
	}
	b, e := s.CreateWithHash("a", "image", "hash.png", "hash")
	if e != nil {
		t.Fatal(e)
	}
	if e = s.SaveSnippet(b.ID, "image", "group"); e != nil {
		t.Fatal(e)
	}
	s.EnforceImageLimit(images, 0)
	if _, e = os.Stat(path); e != nil {
		t.Fatalf("shared pinned resource removed %v", e)
	}
	if e = s.Restore(a.ID); e != nil {
		t.Fatal(e)
	}
	restored, e := s.Get(a.ID)
	if e != nil || restored.ImagePath != "hash.png" {
		t.Fatalf("restore %+v %v", restored, e)
	}
}

func TestCaptureCutoffSurvivesStoreReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db")
	s, e := New(path)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.DeleteRecent(5); e != nil {
		t.Fatal(e)
	}
	before, e := s.CaptureCutoff()
	if e != nil || before.IsZero() {
		t.Fatalf("cutoff %v %v", before, e)
	}
	s.Close()
	s, e = New(path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	after, e := s.CaptureCutoff()
	if e != nil || !after.Equal(before) {
		t.Fatalf("persisted cutoff %v %v", after, e)
	}
}
func TestRecaptureRestoresEvictedImage(t *testing.T) {
	dir := t.TempDir()
	s, e := New(filepath.Join(dir, "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	images := filepath.Join(dir, "images")
	if e = os.MkdirAll(images, 0700); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(images, "hash.png")
	if e = os.WriteFile(path, []byte("png"), 0600); e != nil {
		t.Fatal(e)
	}
	a, e := s.CreateWithHash("old OCR", "image", "hash.png", "hash")
	if e != nil {
		t.Fatal(e)
	}
	s.EnforceImageLimit(images, 0)
	if _, e = os.Stat(path); !os.IsNotExist(e) {
		t.Fatalf("image not evicted: %v", e)
	}
	if e = os.WriteFile(path, []byte("png"), 0600); e != nil {
		t.Fatal(e)
	}
	b, e := s.CreateWithHash("new OCR", "image", "hash.png", "hash")
	if e != nil {
		t.Fatal(e)
	}
	if b.ID != a.ID || b.ImagePath != "hash.png" || b.Content != "new OCR" {
		t.Fatalf("recapture %+v", b)
	}
}
