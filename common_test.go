package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPage(t *testing.T) {
	p := page()
	if len(p) > 2e6 || strings.Contains(p, "<script src=") || !strings.Contains(p, "data:image/webp;base64,") || !strings.Contains(p, "class Engine") {
		t.Fatal("invalid embedded page")
	}
	if f := os.Getenv("EXPORT_PAGE"); f != "" {
		if err := os.WriteFile(f, []byte(p), 0644); err != nil {
			t.Fatal(err)
		}
	}
}
func TestSave(t *testing.T) {
	f := filepath.Join(t.TempDir(), "prefs.json")
	for _, s := range []string{`{}`, `{"free":{"enabled":true}}`} {
		if e := writeSettings(f, s); e != nil {
			t.Fatal(e)
		}
	}
	if writeSettings(f, "{") == nil {
		t.Fatal("invalid accepted")
	}
	if b, e := os.ReadFile(f); e != nil || string(b) != `{"free":{"enabled":true}}` {
		t.Fatal("lost settings")
	}
}
func TestCodes(t *testing.T) {
	for _, v := range []struct {
		k    string
		m, c uintptr
	}{{"Ctrl+Shift+X", 0x4006, 88}, {"F6", 0x4000, 117}, {"Alt+Home", 0x4001, 36}, {"F12", 0x4000, 0}} {
		if m, c := keyCode(v.k); m != v.m || c != v.c {
			t.Error(v.k)
		}
	}
}
