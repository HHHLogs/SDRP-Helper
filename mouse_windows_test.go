package main

import (
	"os"
	"testing"
)

func TestWindowsClick(t *testing.T) {
	if os.Getenv("SD_CLICK_TEST") != "1" {
		t.Skip("requires an interactive desktop")
	}
	result := probeClick(0)
	if result != "Кнопка Windows получила клик" {
		t.Fatal(result)
	}
	t.Log(result)
}
