package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/panyam/agni/internal/authgate"
)

// pngLogo is the smallest PNG http.DetectContentType names as one.
var pngLogo = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x02\x00\x00\x00")

// Every page a deployment serves carries its brand in place of Agni, in the title, the way home and
// the meta tag the bundles read, and the logo it names is served (agni issue 1986).
func TestEveryPageCarriesTheDeploymentsBrand(t *testing.T) {
	logo := filepath.Join(t.TempDir(), "acme.png")
	if err := os.WriteFile(logo, pngLogo, 0o600); err != nil {
		t.Fatal(err)
	}
	b, err := loadBrand("Acme EDA", logo, "")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{brand: b}), mux)
	mux.Handle("GET "+authgate.BrandLogoPath, b.logoHandler())
	for _, path := range []string{"/", "/mounts/", "/mounts/m/boards/b.kicad_sch/view", "/mounts/m/boards/b.kicad_sch/load", "/designs/", "/projects/"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		page := rec.Body.String()
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d", path, rec.Code)
		}
		for _, want := range []string{"<title>Acme EDA", `<meta name="agni-brand" content="Acme EDA"`, `src="/brand/logo"`} {
			if !strings.Contains(page, want) {
				t.Errorf("GET %s lacks %s", path, want)
			}
		}
		if strings.Contains(page, ">Agni<") || strings.Contains(page, "<title>Agni") {
			t.Errorf("GET %s still names Agni", path)
		}
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, authgate.BrandLogoPath, nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" || rec.Body.Len() != len(pngLogo) {
		t.Errorf("GET %s = %d %s, %d bytes; want the PNG", authgate.BrandLogoPath, rec.Code, rec.Header().Get("Content-Type"), rec.Body.Len())
	}
}

// A server that names no brand is agni's own, and a logo that is not an image is refused at start.
func TestAnUnbrandedServerIsAgnisOwn(t *testing.T) {
	mux := http.NewServeMux()
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{}), mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if page := rec.Body.String(); !strings.Contains(page, "<title>Agni</title>") || strings.Contains(page, "brand-logo\" src") {
		t.Errorf("the unbranded landing page lost Agni's title or shows a logo")
	}
	text := filepath.Join(t.TempDir(), "logo.png")
	if err := os.WriteFile(text, []byte("not an image"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadBrand("Acme", text, ""); err == nil {
		t.Error("a text file was taken as a logo")
	}
	svg := filepath.Join(t.TempDir(), "logo")
	if err := os.WriteFile(svg, []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"/>`), 0o600); err != nil {
		t.Fatal(err)
	}
	if b, err := loadBrand("Acme", svg, ""); err != nil || b.logoType != "image/svg+xml" {
		t.Errorf("an SVG with no extension gave %q, %v; want image/svg+xml", b.logoType, err)
	}
	if b, err := loadBrand("", "https://cdn.example.com/acme.svg", ""); err != nil || b.logo != "https://cdn.example.com/acme.svg" {
		t.Errorf("a logo URL gave %q, %v", b.logo, err)
	}
}
