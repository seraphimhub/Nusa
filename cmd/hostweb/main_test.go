package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRenderTemplate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "halaman.nusa")
	isi := "tulis \"Halo \" + nama + \"!\"\n"
	if err := os.WriteFile(path, []byte(isi), 0o600); err != nil {
		t.Fatalf("tulis template: %v", err)
	}

	tpl, err := muatTemplate(path)
	if err != nil {
		t.Fatalf("muatTemplate: %v", err)
	}

	got, err := tpl.render("Budi")
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if want := "Halo Budi!\n"; got != want {
		t.Errorf("render = %q, ingin %q", got, want)
	}
}

func TestTemplateGalat(t *testing.T) {
	_, err := muatTemplate(filepath.Join(t.TempDir(), "tidak-ada.nusa"))
	if err == nil {
		t.Fatal("ingin galat untuk berkas yang tidak ada")
	}
}
