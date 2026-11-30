package authgate

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func renderSignIn(t *testing.T, v signInView) string {
	t.Helper()
	var b strings.Builder
	if err := signInPage.Execute(&b, v); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// The provider buttons come before the username form and the token form, the GitHub button carries
// the GitHub mark on GitHub's dark button, and the token form folds into a <details> (agni issue 1986).
func TestTheSignInPageLeadsWithAMarkedGitHubButton(t *testing.T) {
	page := renderSignIn(t, signInView{Next: "/", GitHub: true, Local: true})
	gh := strings.Index(page, `<a class="provider github"`)
	user := strings.Index(page, `name="username"`)
	token := strings.Index(page, `name="token"`)
	if gh < 0 || user < 0 || token < 0 {
		t.Fatalf("the page lacks a part: github %d, username %d, token %d", gh, user, token)
	}
	if gh >= user || user >= token {
		t.Errorf("the order is github %d, username %d, token %d; want the GitHub button first and the token form last", gh, user, token)
	}
	button := page[gh : strings.Index(page[gh:], "</a>")+gh]
	if !strings.Contains(button, "<svg") || !strings.Contains(button, "M8 0C3.58 0 0 3.58 0 8") {
		t.Errorf("the GitHub button carries no GitHub mark: %s", button)
	}
	if !strings.Contains(button, "Sign in with GitHub") {
		t.Errorf("the GitHub button does not say Sign in with GitHub: %s", button)
	}
	if !strings.Contains(page, "a.github { background: #24292f") {
		t.Error("the GitHub button lost GitHub's dark styling")
	}
	details := strings.Index(page, "<details>")
	if details < 0 || details > token || !strings.Contains(page[token:], "</details>") {
		t.Errorf("the token form is not inside a <details> when a provider is offered")
	}
}

// With no other way to sign in, the token form is the page, so it stays open and takes the focus.
func TestTheTokenFormStaysOpenWhenItIsTheOnlyWay(t *testing.T) {
	page := renderSignIn(t, signInView{Next: "/"})
	if strings.Contains(page, "<details>") {
		t.Error("the token form folded away on a page that offers nothing else")
	}
	if !regexp.MustCompile(`name="token"[^>]*autofocus`).MatchString(page) {
		t.Error("the only form on the page does not take the focus")
	}
}

// The OIDC button shows the provider's mark for Microsoft Entra ID and Google, and a neutral key for
// any other issuer.
func TestTheOIDCButtonShowsTheIssuersMark(t *testing.T) {
	for _, tc := range []struct{ issuer, mark, fill string }{
		{"https://login.microsoftonline.com/0000/v2.0", "microsoft", `fill="#f25022"`},
		{"https://accounts.google.com", "google", `fill="#4285F4"`},
		{"https://sso.example.com/realms/eng", "", `<circle cx="5"`},
	} {
		if got := issuerMark(tc.issuer); got != tc.mark {
			t.Errorf("issuerMark(%q) = %q; want %q", tc.issuer, got, tc.mark)
		}
		page := renderSignIn(t, signInView{Next: "/", OIDC: "Acme", OIDCMark: tc.mark})
		at := strings.Index(page, `<a class="provider oidc"`)
		if at < 0 {
			t.Fatalf("%s: no OIDC button", tc.issuer)
		}
		button := page[at : strings.Index(page[at:], "</a>")+at]
		if !strings.Contains(button, tc.fill) || !strings.Contains(button, "Sign in with Acme") {
			t.Errorf("%s: the OIDC button is %s; want %s and the label", tc.issuer, button, tc.fill)
		}
	}
}

// The page loads nothing from another origin, so it renders on a server with no way out.
func TestTheSignInPageLoadsNothingFromElsewhere(t *testing.T) {
	page := renderSignIn(t, signInView{Next: "/", GitHub: true, OIDC: "Acme", Local: true})
	if m := regexp.MustCompile(`(?i)(src|href)="(https?:)?//`).FindString(page); m != "" {
		t.Errorf("the page reaches another origin: %s", m)
	}
}

// A deployment's brand replaces agni's name on the sign-in page, with its logo and its line of text,
// and the logo's path opens without a token (agni issue 1986).
func TestTheSignInPageCarriesTheDeploymentsBrand(t *testing.T) {
	g := New(nil, nil).WithBrand(Brand{Name: "Acme EDA", Logo: BrandLogoPath, Note: "Run by Acme's hardware team."})
	page := renderSignIn(t, g.signInView("/"))
	for _, want := range []string{"<title>Sign in to Acme EDA</title>", "<h1>Sign in to Acme EDA</h1>", `src="/brand/logo"`, "Run by Acme&#39;s hardware team."} {
		if !strings.Contains(page, want) {
			t.Errorf("the branded page lacks %s", want)
		}
	}
	if strings.Contains(page, "Agni") {
		t.Error("the branded page still says Agni")
	}
	if plain := renderSignIn(t, signInView{Next: "/"}); !strings.Contains(plain, "<h1>Sign in to Agni</h1>") || strings.Contains(plain, "brand-logo\" src") {
		t.Error("control: an unbranded page lost agni's own heading or shows a logo")
	}
	served := false
	h := g.Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { served = true }))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, BrandLogoPath, nil))
	if !served {
		t.Error("the logo's path asked for a token")
	}
}
