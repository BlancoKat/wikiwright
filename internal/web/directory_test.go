package web

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BlancoKat/wikiwright/internal/config"
)

func TestDirectoryOmitsOtherSitesWhenEmpty(t *testing.T) {
	body := directoryBody(t, config.OtherSites{})
	if !strings.Contains(body, "<h1>Wikis on this server</h1>") || !strings.Contains(body, "Harbor Atlas") {
		t.Fatalf("wiki list missing: %s", body)
	}
	if strings.Contains(body, "<h2>") || strings.Contains(body, "Other sites on this server") {
		t.Fatalf("empty other sites changed the directory: %s", body)
	}
	if !strings.HasSuffix(body, "</ul></body></html>") {
		t.Fatalf("empty directory markup changed: %s", body)
	}
}

func TestDirectoryListsOtherSites(t *testing.T) {
	body := directoryBody(t, config.OtherSites{
		Links: []config.OtherSite{{
			Name: `Hobby <Logbooks>`,
			URL:  "https://kats-server.tail6ce06b.ts.net:8444/?a=1&b=2",
			Note: `home & server`,
		}},
	})
	for _, want := range []string{
		"<h1>Wikis on this server</h1>",
		"Harbor Atlas",
		"<h2>Other sites on this server</h2>",
		`<ul class="wikiwright-plain">`,
		`<a href="https://kats-server.tail6ce06b.ts.net:8444/?a=1&amp;b=2">Hobby &lt;Logbooks&gt;</a>`,
		`<span class="wikiwright-muted">home &amp; server</span>`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in %s", want, body)
		}
	}
	link := body[strings.Index(body, "Other sites on this server"):]
	if strings.Contains(link, `target=`) || strings.Contains(link, `rel=`) {
		t.Fatalf("extra link attributes: %s", link)
	}
	wikiAt := strings.Index(body, "Harbor Atlas")
	otherAt := strings.Index(body, "Other sites on this server")
	if wikiAt < 0 || otherAt < wikiAt {
		t.Fatalf("other sites are not below the wiki list: %s", body)
	}
}

func TestDirectoryUsesCustomOtherSitesHeading(t *testing.T) {
	body := directoryBody(t, config.OtherSites{
		Heading: "Notes & tools",
		Links:   []config.OtherSite{{Name: "Hobby Logbooks", URL: "https://example.org/"}},
	})
	if !strings.Contains(body, "<h2>Notes &amp; tools</h2>") {
		t.Fatalf("custom heading: %s", body)
	}
	if strings.Contains(body, "wikiwright-muted") {
		t.Fatalf("empty note still rendered: %s", body)
	}
}

func directoryBody(t *testing.T, other config.OtherSites) string {
	t.Helper()
	dir := t.TempDir()
	srv, err := Open(&config.File{
		Wikis: []config.Wiki{{
			ID: "rv", Name: "Harbor Atlas", PathPrefix: "/w", Access: "public",
			MainPage: "Main Page", SQLite: filepath.Join(dir, "rv.db"), Files: filepath.Join(dir, "files"),
			ProjectNS: "Harbor Atlas",
		}},
		OtherSites: other,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.Close() })
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	return readAll(t, get(t, ts.Client(), ts.URL+"/"))
}
