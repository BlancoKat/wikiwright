package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestUploadDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wikiwright.yaml")
	body := "wikis:\n  - id: rv\n    name: Harbor Atlas\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	w := f.Wikis[0]
	if w.MaxUpload != 20<<20 {
		t.Fatalf("max %d", w.MaxUpload)
	}
	want := []string{"png", "jpg", "jpeg", "gif", "webp", "pdf"}
	if !reflect.DeepEqual(w.UploadTypes, want) {
		t.Fatalf("types %#v", w.UploadTypes)
	}
}

func TestAccentNormalized(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wikiwright.yaml")
	body := "wikis:\n  - id: rv\n    name: Harbor Atlas\n    accent: \"#ABC\"\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Wikis[0].Accent != "#aabbcc" {
		t.Fatal(f.Wikis[0].Accent)
	}
	body = "wikis:\n  - id: rv\n    name: Harbor Atlas\n    accent: green\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected invalid accent")
	}
}

func TestOtherSitesOptional(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wikiwright.yaml")
	body := "wikis:\n  - id: rv\n    name: Harbor Atlas\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.OtherSites.Heading != "" || len(f.OtherSites.Links) != 0 {
		t.Fatalf("other sites %#v", f.OtherSites)
	}
}

func TestOtherSitesLoaded(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wikiwright.yaml")
	body := `wikis:
  - id: rv
    name: Harbor Atlas
other_sites:
  heading: "  Extra pages  "
  links:
    - name: "  Hobby Logbooks  "
      url: "  https://kats-server.tail6ce06b.ts.net:8444/  "
      note: "  home server  "
    - name: Notes
      url: http://127.0.0.1:8080/notes
`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.OtherSites.Heading != "Extra pages" {
		t.Fatalf("heading %q", f.OtherSites.Heading)
	}
	if len(f.OtherSites.Links) != 2 {
		t.Fatalf("links %#v", f.OtherSites.Links)
	}
	got := f.OtherSites.Links[0]
	if got.Name != "Hobby Logbooks" || got.URL != "https://kats-server.tail6ce06b.ts.net:8444/" || got.Note != "home server" {
		t.Fatalf("first %#v", got)
	}
	if f.OtherSites.Links[1].Note != "" {
		t.Fatalf("second %#v", f.OtherSites.Links[1])
	}
}

func TestOtherSitesRejectsBadURL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wikiwright.yaml")
	for _, raw := range []string{
		"javascript:alert(1)",
		"/relative",
		"ftp://example.org/",
		"https://",
		"",
	} {
		body := "wikis:\n  - id: rv\n    name: Harbor Atlas\nother_sites:\n  links:\n    - name: Bad\n      url: " + raw + "\n"
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Fatalf("expected invalid url %q", raw)
		}
	}
	body := "wikis:\n  - id: rv\n    name: Harbor Atlas\nother_sites:\n  links:\n    - url: https://example.org/\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected missing name")
	}
}

func TestUploadTypesNormalized(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wikiwright.yaml")
	body := "wikis:\n  - id: rv\n    name: Harbor Atlas\n    max_upload: 1234\n    upload_types: [PNG, \".SVG\", jpeg]\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	w := f.Wikis[0]
	if w.MaxUpload != 1234 {
		t.Fatalf("max %d", w.MaxUpload)
	}
	want := []string{"png", "svg", "jpeg"}
	if !reflect.DeepEqual(w.UploadTypes, want) {
		t.Fatalf("types %#v", w.UploadTypes)
	}
}
