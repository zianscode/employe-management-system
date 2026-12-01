package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAvatarDataURLAcceptsImages(t *testing.T) {
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "avatar.png")
	if err := os.WriteFile(path, buffer.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := avatarDataURL(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, "data:image/png;base64,") {
		t.Fatalf("unexpected data URL prefix: %.40s", got)
	}
}

func TestAvatarDataURLRejectsOtherFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(path, []byte("bukan gambar"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := avatarDataURL(path); err == nil {
		t.Fatal("expected an error for a text file")
	}
}

func TestAvatarDataURLReportsMissingFile(t *testing.T) {
	if _, err := avatarDataURL(filepath.Join(t.TempDir(), "missing.jpg")); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}
