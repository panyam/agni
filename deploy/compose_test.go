// Package deploy holds no code. Its test reads compose.yaml beside the Dockerfile, so a change to
// either that would lose a customer's uploads fails the gate, which never runs Docker (agni issue
// 1698). hack/compose_smoke.sh brings the bundle up for real in the images workflow.
package deploy

import (
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/panyam/agni/internal/grants"
)

type composeFile struct {
	Services map[string]struct {
		Command     []string          `yaml:"command"`
		Volumes     []string          `yaml:"volumes"`
		Secrets     []string          `yaml:"secrets"`
		Environment map[string]string `yaml:"environment"`
	} `yaml:"services"`
	Volumes map[string]any `yaml:"volumes"`
	Secrets map[string]struct {
		File string `yaml:"file"`
	} `yaml:"secrets"`
}

// bundles are the compose files a release attaches: the trial bundle, and the enterprise bundle
// with TLS, tokens and GitHub sign-in (agni issue 1802).
var bundles = []string{"compose.yaml", "enterprise/compose.yaml"}

// writableFlags are the serve flags that name a folder the server writes into, as a file:// URL.
var writableFlags = []string{"--store", "--uploads"}

func readComposeAt(t *testing.T, file string) composeFile {
	t.Helper()
	b, err := os.ReadFile(file) // #nosec G304 -- one of bundles
	if err != nil {
		t.Fatal(err)
	}
	var c composeFile
	if err := yaml.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// namedTargets returns where the service mounts named volumes, as against host folders.
func namedTargets(t *testing.T, c composeFile, service string) []string {
	t.Helper()
	var out []string
	for _, v := range c.Services[service].Volumes {
		parts := strings.Split(v, ":")
		if len(parts) < 2 {
			t.Fatalf("volume %q has no target", v)
		}
		if _, named := c.Volumes[parts[0]]; named {
			out = append(out, parts[1])
		}
	}
	return out
}

func under(p, dir string) bool {
	return p == dir || strings.HasPrefix(p, strings.TrimSuffix(dir, "/")+"/")
}

// A design a customer uploads, a review run and a snapshot's definition each live in a folder a
// serve flag names. Each folder must sit on a named volume, or recreating the container loses it.
func TestServeKeepsItsWritesOnANamedVolume(t *testing.T) {
	for _, file := range bundles {
		c := readComposeAt(t, file)
		targets := namedTargets(t, c, "agni")
		cmd := c.Services["agni"].Command
		for _, flag := range writableFlags {
			v, ok := flagValue(cmd, flag)
			if !ok {
				t.Errorf("%s: the agni service's command has no %s, so the server keeps that state in memory or not at all", file, flag)
				continue
			}
			dir, isFile := strings.CutPrefix(v, "file://")
			if !isFile {
				t.Errorf("%s: %s %s is no file:// URL", file, flag, v)
				continue
			}
			onVolume := false
			for _, target := range targets {
				onVolume = onVolume || under(dir, target)
			}
			if !onVolume {
				t.Errorf("%s: %s %s is on no named volume (the volumes are at %v), so recreating the container loses it", file, flag, dir, targets)
			}
		}
	}
}

// flagValue is the value cmd gives flag, written as "--flag value" or "--flag=value".
func flagValue(cmd []string, flag string) (string, bool) {
	for i, a := range cmd {
		if v, ok := strings.CutPrefix(a, flag+"="); ok {
			return v, true
		}
		if a == flag && i+1 < len(cmd) {
			return cmd[i+1], true
		}
	}
	return "", false
}

// A named volume copies the ownership of the folder it is mounted over, and a folder the image lacks
// comes up owned by root. The server runs as the user agni, so every named volume's target must be a
// folder the Dockerfile makes, or the server cannot write to it.
func TestTheImageMakesEveryNamedVolumesFolder(t *testing.T) {
	b, err := os.ReadFile("../Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	var made []string
	for _, m := range regexp.MustCompile(`mkdir -p ([^\\&\n]+)`).FindAllSubmatch(b, -1) {
		made = append(made, strings.Fields(string(m[1]))...)
	}
	if len(made) == 0 {
		t.Fatal("the Dockerfile has no mkdir -p")
	}
	for _, file := range bundles {
		c := readComposeAt(t, file)
		targets := namedTargets(t, c, "agni")
		if len(targets) == 0 {
			t.Fatalf("%s: the agni service mounts no named volume", file)
		}
		for _, target := range targets {
			ok := false
			for _, dir := range made {
				ok = ok || under(path.Clean(dir), path.Clean(target))
			}
			if !ok {
				t.Errorf("%s: the Dockerfile makes none of %s, so a named volume there is owned by root (it makes %v)", file, target, made)
			}
		}
	}
}

// The workbench serves the mounts the agni service made at runtime by reading agni's records and
// files (agni issue 1735). The agnids image's command names agni's --store and --uploads, so the
// datasheets service must mount agni's named volume there, read-only, since agnids only reads them.
func TestTheWorkbenchReadsTheAgniServicesMounts(t *testing.T) {
	for _, file := range bundles {
		workbenchReadsAgni(t, file, readComposeAt(t, file))
	}
}

func workbenchReadsAgni(t *testing.T, file string, c composeFile) {
	t.Helper()
	b, err := os.ReadFile("../Dockerfile.agnids")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, flag := range []string{"store", "uploads"} {
		m := regexp.MustCompile(`"--` + flag + `", "file://([^"]+)"`).FindSubmatch(b)
		if m == nil {
			t.Fatalf("the agnids image's command names no --%s", flag)
		}
		want = append(want, string(m[1]))
	}
	agni := namedTargets(t, c, "agni")
	for _, dir := range want {
		found := false
		for _, v := range c.Services["datasheets"].Volumes {
			parts := strings.Split(v, ":")
			if _, named := c.Volumes[parts[0]]; !named || len(parts) < 3 || parts[2] != "ro" || !under(dir, parts[1]) {
				continue
			}
			for _, target := range agni {
				found = found || (target == parts[1] && namedVolumeAt(c, "agni", target) == parts[0])
			}
		}
		if !found {
			t.Errorf("%s: the datasheets service mounts no read-only copy of the agni service's volume at %s", file, dir)
		}
	}
}

// namedVolumeAt is the named volume service mounts at target.
func namedVolumeAt(c composeFile, service, target string) string {
	for _, v := range c.Services[service].Volumes {
		parts := strings.Split(v, ":")
		if len(parts) >= 2 && parts[1] == target {
			return parts[0]
		}
	}
	return ""
}

// The enterprise bundle takes every secret from a file the operator's .env names, mounted under
// /run/secrets, and never as a value in compose.yaml or the environment (agni issue 1802). Each flag
// that reads a secret names its file there, and the service mounts that secret.
func TestTheEnterpriseBundleReadsEverySecretFromAFile(t *testing.T) {
	c := readComposeAt(t, "enterprise/compose.yaml")
	secretFlags := map[string][]string{
		"agni":       {"--tls-cert", "--tls-key", "--connections-key", "--github-client-secret", "--github-webhook-secret"},
		"datasheets": {"--tls-cert", "--tls-key", "--connections-key"},
	}
	for service, flags := range secretFlags {
		cmd := c.Services[service].Command
		for _, flag := range flags {
			v, ok := flagValue(cmd, flag)
			if !ok {
				t.Errorf("the %s service's command has no %s", service, flag)
				continue
			}
			name, ok := strings.CutPrefix(strings.TrimPrefix(v, "file:"), "/run/secrets/")
			if !ok {
				t.Errorf("%s %s %s reads no file under /run/secrets", service, flag, v)
				continue
			}
			if !slices.Contains(c.Services[service].Secrets, name) {
				t.Errorf("%s %s reads secret %s, which the service doesn't mount (it mounts %v)", service, flag, name, c.Services[service].Secrets)
			}
			src := c.Secrets[name].File
			if !regexp.MustCompile(`^\$\{AGNI_[A-Z_]+:\?[^}]+\}$`).MatchString(src) {
				t.Errorf("secret %s comes from %q; want a file path the operator's .env must name, as ${AGNI_...:?why}", name, src)
			}
		}
		for _, a := range cmd {
			if strings.Contains(a, "env:") {
				t.Errorf("%s passes %q, a secret from the environment, where compose would hold its value", service, a)
			}
		}
	}
}

// A server connection's token is a file the server reads, so the enterprise bundle mounts a folder of
// them read-only, named by the operator's .env (agni issue 1802).
func TestTheEnterpriseBundleMountsTheServersConnectionSecrets(t *testing.T) {
	c := readComposeAt(t, "enterprise/compose.yaml")
	for _, v := range c.Services["agni"].Volumes {
		// The source can hold a colon of its own, as ${VAR:-default} does, so split from the right.
		rest, mode, _ := cutLast(v, ":")
		src, target, _ := cutLast(rest, ":")
		if target == "/run/agni/connections" {
			if mode != "ro" || !strings.HasPrefix(src, "${AGNI_CONNECTION_SECRETS") {
				t.Errorf("the connection secrets mount is %q; want a read-only folder that AGNI_CONNECTION_SECRETS names", v)
			}
			return
		}
	}
	t.Errorf("the agni service mounts no folder at /run/agni/connections, so a server connection's token has nowhere to live (volumes %v)", c.Services["agni"].Volumes)
}

// cutLast is strings.Cut at the last sep.
func cutLast(s, sep string) (before, after string, found bool) {
	i := strings.LastIndex(s, sep)
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+len(sep):], true
}

// A GitHub Enterprise Server behind the team's own CA needs both servers to trust that CA. The bundle
// mounts a folder of CA certificates and adds it to SSL_CERT_DIR, keeping the system's roots, since
// SSL_CERT_FILE would replace them (agni issue 1802).
func TestTheEnterpriseBundleTrustsATeamsOwnCA(t *testing.T) {
	c := readComposeAt(t, "enterprise/compose.yaml")
	for _, service := range []string{"agni", "datasheets"} {
		svc := c.Services[service]
		dirs := strings.Split(svc.Environment["SSL_CERT_DIR"], ":")
		if !slices.Contains(dirs, "/etc/ssl/certs") || !slices.Contains(dirs, "/etc/agni/ca") {
			t.Errorf("%s's SSL_CERT_DIR = %q; want the system's /etc/ssl/certs and the mounted /etc/agni/ca", service, svc.Environment["SSL_CERT_DIR"])
		}
		if _, ok := svc.Environment["SSL_CERT_FILE"]; ok {
			t.Errorf("%s sets SSL_CERT_FILE, which replaces the system's roots", service)
		}
		mounted := false
		for _, v := range svc.Volumes {
			rest, mode, _ := cutLast(v, ":")
			src, target, _ := cutLast(rest, ":")
			mounted = mounted || target == "/etc/agni/ca" && mode == "ro" && strings.HasPrefix(src, "${AGNI_CA_DIR")
		}
		if !mounted {
			t.Errorf("%s mounts no read-only folder that AGNI_CA_DIR names at /etc/agni/ca (volumes %v)", service, svc.Volumes)
		}
	}
}

// The enterprise bundle passes --local-accounts from AGNI_LOCAL_ACCOUNTS, off unless the operator's
// .env sets it, and env.example names the setting (agni issue 1879).
func TestTheEnterpriseBundleTurnsOnLocalAccountsFromItsEnv(t *testing.T) {
	c := readComposeAt(t, "enterprise/compose.yaml")
	if v, _ := flagValue(c.Services["agni"].Command, "--local-accounts"); v != "${AGNI_LOCAL_ACCOUNTS:-false}" {
		t.Errorf("the agni service's --local-accounts = %q; want ${AGNI_LOCAL_ACCOUNTS:-false}", v)
	}
	b, err := os.ReadFile("enterprise/env.example")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`(?m)^AGNI_LOCAL_ACCOUNTS=false$`).Match(b) {
		t.Error("env.example doesn't set AGNI_LOCAL_ACCOUNTS=false")
	}
}

// agni and the workbench both read the operator's grants from one access.yaml, so a person a grant
// admits on agni sees the same mount on the workbench. The bundle ships the file granting nothing,
// and the release packs it beside compose.yaml (agni issue 1895).
func TestTheEnterpriseBundleGrantsFromOneFileForBothServers(t *testing.T) {
	c := readComposeAt(t, "enterprise/compose.yaml")
	for _, service := range []string{"agni", "datasheets"} {
		svc := c.Services[service]
		if v, _ := flagValue(svc.Command, "--grants-file"); v != "/etc/agni/access.yaml" {
			t.Errorf("%s's --grants-file = %q; want /etc/agni/access.yaml", service, v)
		}
		mounted := false
		for _, v := range svc.Volumes {
			rest, mode, _ := cutLast(v, ":")
			src, target, _ := cutLast(rest, ":")
			mounted = mounted || target == "/etc/agni/access.yaml" && mode == "ro" && src == "${AGNI_ACCESS_FILE:-./access.yaml}"
		}
		if !mounted {
			t.Errorf("%s mounts no read-only access.yaml that AGNI_ACCESS_FILE names (volumes %v)", service, svc.Volumes)
		}
	}
	got, writes, err := grants.ReadFile("enterprise/access.yaml")
	if err != nil || len(got) != 0 || len(writes) != 0 {
		t.Errorf("enterprise/access.yaml = reads %v, writes %v, %v; want a file that grants nothing", got, writes, err)
	}
	mk, err := os.ReadFile("../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mk), "cp deploy/enterprise/access.yaml dist/agni-enterprise/access.yaml") {
		t.Error("make compose-release doesn't pack enterprise/access.yaml beside compose.yaml")
	}
}

// The enterprise bundle passes the brand from its env, empty unless the operator's .env sets it, and
// mounts the folder a logo file sits in (agni issue 1988).
func TestTheEnterpriseBundleBrandsTheServerFromItsEnv(t *testing.T) {
	c := readComposeAt(t, "enterprise/compose.yaml")
	for flag, want := range map[string]string{"--brand-name": "${AGNI_BRAND_NAME:-}", "--brand-note": "${AGNI_BRAND_NOTE:-}", "--brand-logo": "${AGNI_BRAND_LOGO:-}"} {
		if v, _ := flagValue(c.Services["agni"].Command, flag); v != want {
			t.Errorf("the agni service's %s = %q; want %s", flag, v, want)
		}
	}
	b, err := os.ReadFile("enterprise/compose.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "${AGNI_BRAND_DIR:-./brand}:/etc/agni/brand:ro") {
		t.Error("the agni service doesn't mount AGNI_BRAND_DIR at /etc/agni/brand")
	}
	env, err := os.ReadFile("enterprise/env.example")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"AGNI_BRAND_NAME=", "AGNI_BRAND_NOTE=", "AGNI_BRAND_LOGO=", "AGNI_BRAND_DIR=./brand"} {
		if !regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(v) + `$`).Match(env) {
			t.Errorf("env.example doesn't name %s", v)
		}
	}
}

// The enterprise bundle passes --github-allow from its env, and an empty one leaves the App only
// connecting GitHub for an import (agni issue 2071).
func TestTheEnterpriseBundleLetsGitHubSignInBeOff(t *testing.T) {
	c := readComposeAt(t, "enterprise/compose.yaml")
	if v, _ := flagValue(c.Services["agni"].Command, "--github-allow"); v != "${AGNI_GITHUB_ALLOW:-}" {
		t.Errorf("the agni service's --github-allow = %q; want ${AGNI_GITHUB_ALLOW:-}", v)
	}
}

// The enterprise bundle passes --oidc-allow-unverified-email from its env, off unless the
// operator's .env turns it on, and env.example names the setting (agni issue 1992).
func TestTheEnterpriseBundleKeepsUnverifiedEmailOffByDefault(t *testing.T) {
	c := readComposeAt(t, "enterprise/compose.yaml")
	if v, _ := flagValue(c.Services["agni"].Command, "--oidc-allow-unverified-email"); v != "${AGNI_OIDC_ALLOW_UNVERIFIED_EMAIL:-false}" {
		t.Errorf("the agni service's --oidc-allow-unverified-email = %q; want ${AGNI_OIDC_ALLOW_UNVERIFIED_EMAIL:-false}", v)
	}
	b, err := os.ReadFile("enterprise/env.example")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`(?m)^AGNI_OIDC_ALLOW_UNVERIFIED_EMAIL=false$`).Match(b) {
		t.Error("env.example doesn't set AGNI_OIDC_ALLOW_UNVERIFIED_EMAIL=false")
	}
}

// The enterprise bundle passes --design-files-max-bytes from its env, 256 MB unless the operator's
// .env raises it, and env.example names the setting (agni issue 1998).
func TestTheEnterpriseBundleSetsTheDesignFilesCapFromItsEnv(t *testing.T) {
	c := readComposeAt(t, "enterprise/compose.yaml")
	if v, _ := flagValue(c.Services["agni"].Command, "--design-files-max-bytes"); v != "${AGNI_DESIGN_FILES_MAX_BYTES:-268435456}" {
		t.Errorf("the agni service's --design-files-max-bytes = %q; want ${AGNI_DESIGN_FILES_MAX_BYTES:-268435456}", v)
	}
	b, err := os.ReadFile("enterprise/env.example")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`(?m)^AGNI_DESIGN_FILES_MAX_BYTES=268435456$`).Match(b) {
		t.Error("env.example doesn't set AGNI_DESIGN_FILES_MAX_BYTES=268435456")
	}
}

// The enterprise bundle keeps prepared answers in the data volume by default, so a restart restores
// them (agni issues 2045 and 2084). The flag reads AGNI_ANSWERS_STORE with no colon, so compose
// passes an empty value through and an empty --answers-store keeps nothing. env.example names the
// setting.
func TestTheEnterpriseBundleKeepsAnswersFromItsEnv(t *testing.T) {
	const folder = "/var/lib/agni/answers"
	c := readComposeAt(t, "enterprise/compose.yaml")
	v, _ := flagValue(c.Services["agni"].Command, "--answers-store")
	if v != "${AGNI_ANSWERS_STORE-file://"+folder+"}" {
		t.Errorf("the agni service's --answers-store = %q; want ${AGNI_ANSWERS_STORE-file://%s}", v, folder)
	}
	onVolume := false
	for _, target := range namedTargets(t, c, "agni") {
		onVolume = onVolume || under(folder, target)
	}
	if !onVolume {
		t.Errorf("the default answers folder %s is on no named volume, so recreating the container loses it", folder)
	}
	b, err := os.ReadFile("enterprise/env.example")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`(?m)^AGNI_ANSWERS_STORE=file://` + regexp.QuoteMeta(folder) + `$`).Match(b) {
		t.Errorf("env.example doesn't set AGNI_ANSWERS_STORE=file://%s", folder)
	}
}
