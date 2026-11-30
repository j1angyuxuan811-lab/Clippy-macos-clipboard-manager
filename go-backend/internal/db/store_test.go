package db

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestDeleteRemovesRelativeImagePathFromDataDir(t *testing.T) {
	dir := t.TempDir()
	imagesDir := filepath.Join(dir, "images")
	if err := os.MkdirAll(imagesDir, 0755); err != nil {
		t.Fatal(err)
	}

	imagePath := filepath.Join(imagesDir, "clip.png")
	if err := os.WriteFile(imagePath, []byte("image"), 0644); err != nil {
		t.Fatal(err)
	}

	store, err := New(filepath.Join(dir, "clippy.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })

	item, err := store.CreateWithHash("[图片]", "image", filepath.Join("data", "images", "clip.png"), "hash")
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Delete(item.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(imagePath); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be removed, stat err=%v", imagePath, err)
	}
}

func TestSearchReturnsAllMatchesAndLiteralWildcards(t *testing.T) {
	store, err := New(filepath.Join(t.TempDir(), "search.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	for i := 0; i < 260; i++ {
		if _, err := store.db.Exec("INSERT INTO items (content, content_type) VALUES (?, 'text')", fmt.Sprintf("needle %d", i)); err != nil {
			t.Fatal(err)
		}
	}
	items, err := store.Search("needle")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 260 {
		t.Fatalf("wanted all 260 matches, got %d", len(items))
	}
	for _, query := range []string{"100%", "a_b", `a\b`} {
		if _, err := store.db.Exec("INSERT INTO items (content, content_type) VALUES (?, 'text')", query); err != nil {
			t.Fatal(err)
		}
		items, err := store.Search(query)
		if err != nil {
			t.Fatal(err)
		}
		if len(items) != 1 || items[0].Content != query {
			t.Fatalf("literal search %q returned %v", query, items)
		}
	}
}
