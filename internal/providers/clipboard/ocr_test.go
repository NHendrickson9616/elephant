package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRunOCR(t *testing.T) {
	text := runOCR(filepath.Join("testdata", "ocr.png"))

	if !strings.Contains(strings.ToLower(text), "elephant") {
		t.Errorf("expected OCR to extract 'elephant', got: %q", text)
	}
}

func TestRunOCR_NoFile(t *testing.T) {
	text := runOCR(filepath.Join(t.TempDir(), "nonexistent_ocr_test.png"))
	if text != "" {
		t.Errorf("expected empty string for missing file, got: %q", text)
	}
}
