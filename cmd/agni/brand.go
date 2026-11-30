package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/panyam/agni/internal/authgate"
)

// defaultBrand is the name the web pages and reports carry when a deployment names none.
const defaultBrand = "Agni"

// brandLogoMaxBytes bounds a logo read from a file, which the server holds in memory.
const brandLogoMaxBytes = 1 << 20

// brand is what a deployment calls its server on the web pages and in reports (--brand-name,
// --brand-logo, --brand-note, agni issue 1986). An enterprise running agni as "Acme EDA" shows its
// own name and logo to its people. The binary, the CLI and its commands keep agni's name.
type brand struct {
	name, note string
	// logo is the logo's URL: one the operator gave, or BrandLogoPath when the logo is a file.
	logo string
	// logoBytes and logoType are a file logo, which the server serves itself.
	logoBytes []byte
	logoType  string
}

// loadBrand reads the brand flags. A logo starting http:// or https:// is used as a URL. Anything
// else is a file the server reads now and serves at authgate.BrandLogoPath, and it must be an image.
func loadBrand(name, logo, note string) (brand, error) {
	b := brand{name: strings.TrimSpace(name), note: strings.TrimSpace(note)}
	switch {
	case logo == "":
	case strings.HasPrefix(logo, "http://") || strings.HasPrefix(logo, "https://"):
		b.logo = logo
	default:
		data, err := os.ReadFile(logo) // #nosec G304 -- a path the operator named with --brand-logo
		if err != nil {
			return brand{}, fmt.Errorf("--brand-logo: %w", err)
		}
		if len(data) > brandLogoMaxBytes {
			return brand{}, fmt.Errorf("--brand-logo: %s is %d bytes, over the %d a logo may be", logo, len(data), brandLogoMaxBytes)
		}
		ct := http.DetectContentType(data)
		// The sniffer reads an SVG as XML or text. A file named .svg, or one that opens an <svg>
		// element, is one, as the chart's logo mounted with no extension is.
		if strings.HasSuffix(strings.ToLower(logo), ".svg") || (strings.HasPrefix(ct, "text/") && isSVG(data)) {
			ct = "image/svg+xml"
		}
		if !strings.HasPrefix(ct, "image/") {
			return brand{}, fmt.Errorf("--brand-logo: %s reads as %s, not an image", logo, ct)
		}
		b.logo, b.logoBytes, b.logoType = authgate.BrandLogoPath, data, ct
	}
	return b, nil
}

// isSVG reports whether data opens an <svg> element within its first 1 KB, after any XML prologue.
func isSVG(data []byte) bool {
	head := strings.ToLower(string(data[:min(len(data), 1024)]))
	return strings.Contains(head, "<svg")
}

// Name is the brand's name, or agni's own.
func (b brand) Name() string {
	if b.name == "" {
		return defaultBrand
	}
	return b.name
}

// gate is the brand as the sign-in page shows it.
func (b brand) gate() authgate.Brand {
	return authgate.Brand{Name: b.name, Logo: b.logo, Note: b.note}
}

// logoHandler serves a file logo. A logo given as a URL, or none, answers 404.
func (b brand) logoHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if b.logoBytes == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", b.logoType)
		w.Header().Set("Cache-Control", "public, max-age=3600")
		// An SVG logo may carry script, so it is served as an image that runs none.
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(b.logoBytes)
	})
}

// Branding is the brand as a page template reads it. Every page embeds it, since BasePage names
// .BrandName in its title.
type Branding struct {
	BrandName string
	BrandLogo string
}

// branding is a's brand for a page.
func (a *serveApp) branding() Branding {
	return Branding{BrandName: a.brand.Name(), BrandLogo: a.brand.logo}
}
