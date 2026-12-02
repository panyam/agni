package authgate

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/oauth2"
)

// ConnectPath is where a browser connects GitHub without signing in through it (agni issue 2036). A
// page opens it with ?next= naming where to land after, usually in a window of its own.
const ConnectPath = "/connect/github"

// connectCookie keeps the flow's state, PKCE verifier and next page across GitHub's round trip.
const connectCookie = "agni_connect"

// GitHubConnect lets a person connect their GitHub account to the server through a GitHub App's web
// flow, and keeps the token as a connection, without signing them in (agni issue 2036). A server
// that signs people in serves it behind the gate, so the caller is known when Save runs. A server
// that signs no one in serves it to everyone, and Save keeps one connection they all share.
type GitHubConnect struct {
	// ClientID and ClientSecret are the GitHub App's OAuth client.
	ClientID, ClientSecret string
	// API is the GitHub REST API the server reads through, the server's --github-api. Empty is
	// api.github.com.
	API string
	// PublicURL is the server's URL as a browser reaches it. GitHub sends the browser back to
	// PublicURL + ConnectPath + "/callback".
	PublicURL string
	// Save keeps tok, issued to the GitHub user login, as a connection for the request's caller.
	Save func(ctx context.Context, login string, tok *oauth2.Token) error
	// HTTPS reports whether a request reached the server over HTTPS, so the flow's cookie is
	// marked Secure. Nil marks it Secure when r.TLS is set.
	HTTPS func(r *http.Request) bool
	// HTTPClient makes the calls to GitHub. Nil is http.DefaultClient.
	HTTPClient *http.Client
}

// Handler serves ConnectPath and its callback. It refuses a GitHubConnect with no client, no Save
// or no public URL.
func (c GitHubConnect) Handler() (http.Handler, error) {
	if c.ClientID == "" || c.ClientSecret == "" || c.Save == nil {
		return nil, errors.New("connecting GitHub needs the GitHub App's client id and secret")
	}
	pub, err := url.Parse(c.PublicURL)
	if err != nil || pub.Host == "" || pub.Scheme != "https" && pub.Scheme != "http" {
		return nil, fmt.Errorf("connecting GitHub needs the server's public URL, such as https://agni.example.com; got %q", c.PublicURL)
	}
	api := strings.TrimSuffix(c.API, "/")
	if api == "" {
		api = "https://api.github.com"
	}
	h := &connectHandler{cfg: c, api: api, app: oauth2.Config{
		ClientID: c.ClientID, ClientSecret: c.ClientSecret, Endpoint: GitHubEndpoint(c.API),
		RedirectURL: strings.TrimSuffix(c.PublicURL, "/") + ConnectPath + "/callback",
	}}
	return h, nil
}

type connectHandler struct {
	cfg GitHubConnect
	api string
	app oauth2.Config
}

func (h *connectHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case ConnectPath:
		h.start(w, r)
	case ConnectPath + "/callback":
		h.callback(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (h *connectHandler) https(r *http.Request) bool {
	if h.cfg.HTTPS != nil {
		return h.cfg.HTTPS(r)
	}
	return r.TLS != nil
}

// start sends the browser to GitHub with a fresh state and PKCE verifier, kept in a cookie.
func (h *connectHandler) start(w http.ResponseWriter, r *http.Request) {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	state := hex.EncodeToString(b)
	verifier := oauth2.GenerateVerifier()
	next := base64.RawURLEncoding.EncodeToString([]byte(safeNext(r.URL.Query().Get("next"))))
	http.SetCookie(w, &http.Cookie{Name: connectCookie, Value: state + "." + verifier + "." + next, Path: ConnectPath, MaxAge: 600, HttpOnly: true, Secure: h.https(r), SameSite: http.SameSiteLaxMode}) // #nosec G124 -- Secure follows HTTPS
	http.Redirect(w, r, h.app.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)), http.StatusFound)
}

// callback checks the state, trades the code for a token, reads the GitHub login and saves it.
func (h *connectHandler) callback(w http.ResponseWriter, r *http.Request) {
	ck, err := r.Cookie(connectCookie)
	parts := []string{}
	if err == nil {
		parts = strings.SplitN(ck.Value, ".", 3)
	}
	http.SetCookie(w, &http.Cookie{Name: connectCookie, Path: ConnectPath, MaxAge: -1, HttpOnly: true, Secure: h.https(r), SameSite: http.SameSiteLaxMode}) // #nosec G124 -- Secure follows HTTPS
	if len(parts) != 3 || parts[0] == "" || r.URL.Query().Get("state") != parts[0] {
		connectPage(w, http.StatusBadRequest, connectView{Error: "This GitHub connection didn't start here, or took longer than ten minutes. Close this window and try again."})
		return
	}
	nb, _ := base64.RawURLEncoding.DecodeString(parts[2])
	next := safeNext(string(nb))
	if e := r.URL.Query().Get("error"); e != "" {
		connectPage(w, http.StatusOK, connectView{Next: next, Error: "GitHub didn't connect (" + e + "). Close this window and try again."})
		return
	}
	ctx := r.Context()
	if h.cfg.HTTPClient != nil {
		ctx = context.WithValue(ctx, oauth2.HTTPClient, h.cfg.HTTPClient)
	}
	tok, err := h.app.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(parts[1]))
	if err != nil {
		connectPage(w, http.StatusBadGateway, connectView{Next: next, Error: "GitHub refused the connection: " + err.Error()})
		return
	}
	login, err := h.login(ctx, tok)
	if err != nil {
		connectPage(w, http.StatusBadGateway, connectView{Next: next, Error: "GitHub didn't say who you are: " + err.Error()})
		return
	}
	if err := h.cfg.Save(r.Context(), login, tok); err != nil {
		connectPage(w, http.StatusInternalServerError, connectView{Next: next, Error: "The server couldn't keep your GitHub connection: " + err.Error()})
		return
	}
	connectPage(w, http.StatusOK, connectView{Next: next, Login: login})
}

// login reads the GitHub login tok belongs to.
func (h *connectHandler) login(ctx context.Context, tok *oauth2.Token) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.api+"/user", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	client := h.cfg.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := h.app.Client(context.WithValue(ctx, oauth2.HTTPClient, client), tok).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s answered %s", h.api+"/user", resp.Status)
	}
	var u struct {
		Login string `json:"login"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil || u.Login == "" {
		return "", fmt.Errorf("%s named no login", h.api+"/user")
	}
	return u.Login, nil
}

// ConnectedMessage is the message the connect page posts to the window that opened it, as
// {"agni": ConnectedMessage, "login": "<login>"}, before it closes.
const ConnectedMessage = "github-connected"

type connectView struct {
	Next, Login, Error string
	Message            string
}

var connectTmpl = template.Must(template.New("connect").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Connect GitHub</title></head>
<body style="font-family: system-ui, sans-serif; max-width: 36rem; margin: 3rem auto; line-height: 1.5">
{{if .Error}}<p role="alert">{{.Error}}</p>
{{else}}<p>GitHub is connected as <strong>{{.Login}}</strong>. You can close this window.</p>
<script>
if (window.opener) {
  window.opener.postMessage({agni: {{.Message}}, login: {{.Login}}}, location.origin);
  window.close();
} else {
  location.replace({{.Next}});
}
</script>{{end}}
<p><a href="{{.Next}}">Back to agni</a></p>
</body></html>
`))

func connectPage(w http.ResponseWriter, status int, v connectView) {
	if v.Next == "" {
		v.Next = "/"
	}
	v.Message = ConnectedMessage
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = connectTmpl.Execute(w, v)
}
