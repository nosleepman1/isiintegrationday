package storage

import (
	"context"
	"io"
	"testing"
)

func TestLocalStorePutGetDelete(t *testing.T) {
	store, err := NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatalf("new local store: %v", err)
	}

	ctx := context.Background()
	payload := []byte("\x89PNG\r\n\x1a\nhello-image")
	if err := store.Put(ctx, "avatars/test.png", "image/png", payload); err != nil {
		t.Fatalf("put: %v", err)
	}

	obj, err := store.Get(ctx, "avatars/test.png")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	got, _ := io.ReadAll(obj.Body)
	_ = obj.Body.Close()
	if string(got) != string(payload) {
		t.Fatalf("payload mismatch")
	}

	if err := store.Delete(ctx, "avatars/test.png"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := store.Get(ctx, "avatars/test.png"); err == nil {
		t.Fatal("expected error after delete")
	}
}

func TestLocalStoreBlocksPathTraversal(t *testing.T) {
	store, err := NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatalf("new local store: %v", err)
	}
	if err := store.Put(context.Background(), "../../etc/passwd", "text/plain", []byte("x")); err == nil {
		t.Fatal("expected path traversal rejection")
	}
}
