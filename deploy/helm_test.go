package deploy

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/panyam/agni/internal/azurecfg"
	"github.com/panyam/agni/internal/flagfile"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/service"
)

// The Helm chart's tests render it with the helm CLI, as `helm install` would, and read the
// manifests back (agni issue 1803). The images workflow installs it on a kind cluster and runs the
// enterprise exercise against it.

const chart = "helm/agni"

// required are the values the chart refuses to render without.
var required = []string{
	"publicURL=https://agni.example.com",
	"ingress.host=agni.example.com",
	"github.clientID=Iv1.example",
	"github.allow={org:acme}",
	"trustedProxies={10.244.0.0/16}",
}

type manifest struct {
	Kind     string            `yaml:"kind"`
	Data     map[string]string `yaml:"data"`
	Metadata struct {
		Name        string            `yaml:"name"`
		Annotations map[string]string `yaml:"annotations"`
	} `yaml:"metadata"`
	Spec struct {
		Replicas *int `yaml:"replicas"`
		Strategy struct {
			Type string `yaml:"type"`
		} `yaml:"strategy"`
		TLS []struct {
			Hosts      []string `yaml:"hosts"`
			SecretName string   `yaml:"secretName"`
		} `yaml:"tls"`
		Rules []struct {
			Host string `yaml:"host"`
			HTTP struct {
				Paths []struct {
					Path     string `yaml:"path"`
					PathType string `yaml:"pathType"`
					Backend  struct {
						Service struct {
							Name string `yaml:"name"`
							Port struct {
								Name   string `yaml:"name"`
								Number int    `yaml:"number"`
							} `yaml:"port"`
						} `yaml:"service"`
					} `yaml:"backend"`
				} `yaml:"paths"`
			} `yaml:"http"`
		} `yaml:"rules"`
		Template struct {
			Metadata struct {
				Annotations map[string]string `yaml:"annotations"`
				Labels      map[string]string `yaml:"labels"`
			} `yaml:"metadata"`
			Spec podSpec `yaml:"spec"`
		} `yaml:"template"`
	} `yaml:"spec"`
}

type podSpec struct {
	ServiceAccountName string `yaml:"serviceAccountName"`
	Affinity           *struct {
		PodAffinity any `yaml:"podAffinity"`
	} `yaml:"affinity"`
	SecurityContext map[string]any `yaml:"securityContext"`
	Containers      []struct {
		Name    string   `yaml:"name"`
		Image   string   `yaml:"image"`
		Command []string `yaml:"command"`
		Args    []string `yaml:"args"`
		Ports   []struct {
			Name          string `yaml:"name"`
			ContainerPort int    `yaml:"containerPort"`
		} `yaml:"ports"`
		Env []struct {
			Name      string `yaml:"name"`
			Value     string `yaml:"value"`
			ValueFrom *struct {
				FieldRef *struct {
					FieldPath string `yaml:"fieldPath"`
				} `yaml:"fieldRef"`
			} `yaml:"valueFrom"`
		} `yaml:"env"`
		EnvFrom        []map[string]any `yaml:"envFrom"`
		ReadinessProbe probe            `yaml:"readinessProbe"`
		LivenessProbe  probe            `yaml:"livenessProbe"`
		VolumeMounts   []struct {
			Name      string `yaml:"name"`
			MountPath string `yaml:"mountPath"`
			SubPath   string `yaml:"subPath"`
			ReadOnly  bool   `yaml:"readOnly"`
		} `yaml:"volumeMounts"`
	} `yaml:"containers"`
	Volumes []struct {
		Name   string `yaml:"name"`
		Secret *struct {
			SecretName string `yaml:"secretName"`
			Items      []struct {
				Key string `yaml:"key"`
			} `yaml:"items"`
		} `yaml:"secret"`
		PersistentVolumeClaim *struct {
			ClaimName string `yaml:"claimName"`
		} `yaml:"persistentVolumeClaim"`
		ConfigMap *struct {
			Name string `yaml:"name"`
		} `yaml:"configMap"`
	} `yaml:"volumes"`
}

type probe struct {
	HTTPGet struct {
		Path string `yaml:"path"`
		Port any    `yaml:"port"`
	} `yaml:"httpGet"`
}

// render runs helm template over the chart with the required values and sets, and returns the
// manifests, or helm's error output.
func render(t *testing.T, sets ...string) ([]manifest, error) {
	t.Helper()
	if _, err := exec.LookPath("helm"); err != nil {
		t.Fatal("the chart's tests need the helm CLI on PATH: brew install helm, or https://helm.sh/docs/intro/install/")
	}
	args := []string{"template", "agni", filepath.FromSlash(chart)}
	for _, s := range sets {
		args = append(args, "--set", s)
	}
	cmd := exec.Command("helm", args...) // #nosec G204 -- fixed chart path and the test's own values
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, errors.New(stderr.String())
	}
	var ms []manifest
	dec := yaml.NewDecoder(bytes.NewReader(out))
	for {
		var m manifest
		err := dec.Decode(&m)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if m.Kind != "" {
			ms = append(ms, m)
		}
	}
	return ms, nil
}

func mustRender(t *testing.T, sets ...string) []manifest {
	t.Helper()
	ms, err := render(t, append(slices.Clone(required), sets...)...)
	if err != nil {
		t.Fatalf("helm template: %v", err)
	}
	return ms
}

func find(t *testing.T, ms []manifest, kind, name string) manifest {
	t.Helper()
	for _, m := range ms {
		if m.Kind == kind && m.Metadata.Name == name {
			return m
		}
	}
	t.Fatalf("the chart renders no %s %s", kind, name)
	return manifest{}
}

func argValue(args []string, flag string) (string, bool) {
	for _, a := range args {
		if v, ok := strings.CutPrefix(a, flag+"="); ok {
			return v, true
		}
	}
	return "", false
}

// flagsOf is the flags a Deployment's server runs with. That is its args, plus, for one started
// with --config, the flags its serve.yaml sets, read by the flagfile package agni serve reads it
// with (agni issue 1853). An inline bootstrap reads as --bootstrap=<inline>. An azure: section
// expands as agni serve expands it, and each mount it adds reads as --azure-mount=<id>=<source>.
func flagsOf(t *testing.T, ms []manifest, name string) []string {
	t.Helper()
	args := slices.Clone(find(t, ms, "Deployment", name).Spec.Template.Spec.Containers[0].Args)
	if _, ok := argValue(args, "--config"); !ok {
		return args
	}
	config := ""
	for _, v := range find(t, ms, "Deployment", name).Spec.Template.Spec.Volumes {
		if v.Name == "serve-config" && v.ConfigMap != nil {
			config = v.ConfigMap.Name
		}
	}
	entries, err := flagfile.Parse([]byte(find(t, ms, "ConfigMap", config).Data["serve.yaml"]), "bootstrap", "access", "azure")
	if err != nil {
		t.Fatalf("%s's serve.yaml: %v", name, err)
	}
	entries, mounts, err := azurecfg.Apply(entries)
	if err != nil {
		t.Fatalf("%s's serve.yaml: %v", name, err)
	}
	for _, m := range mounts {
		args = append(args, "--azure-mount="+m.ID+"="+m.Source)
	}
	// A serve pod skips the ingest-only keys of its file, as agni serve --role serve does (agni issue
	// 2374), so these are the flags the process runs with.
	role, _ := argValue(args, "--role")
	for _, e := range entries {
		switch {
		case role == "serve" && slices.Contains(server.IngestOnlyFlags, e.Flag):
		case e.Raw != nil && e.Raw.Kind == yaml.ScalarNode:
			args = append(args, "--"+e.Flag+"="+e.Raw.Value)
		case e.Raw != nil:
			args = append(args, "--"+e.Flag+"=<inline>")
		default:
			args = append(args, "--"+e.Flag+"="+strings.Join(e.Values, ","))
		}
	}
	return args
}

func TestTheChartReadsEverySecretFromASecretItNeverMakes(t *testing.T) {
	ms := mustRender(t, "datasheets.enabled=true", "datasheets.host=ds.example.com")
	for _, m := range ms {
		if m.Kind == "Secret" {
			t.Errorf("the chart makes Secret %s, so a secret would sit in a values file", m.Metadata.Name)
		}
	}
	for _, name := range []string{"agni", "agni-datasheets"} {
		pod := find(t, ms, "Deployment", name).Spec.Template.Spec
		secretAt := map[string]string{}
		for _, v := range pod.Volumes {
			if v.Secret != nil {
				secretAt[v.Name] = v.Secret.SecretName
			}
		}
		c := pod.Containers[0]
		mounted := map[string]string{}
		for _, vm := range c.VolumeMounts {
			if s, ok := secretAt[vm.Name]; ok {
				mounted[vm.MountPath] = s
			}
		}
		flags := []string{"--connections-key"}
		if name == "agni" {
			flags = append(flags, "--github-client-secret", "--github-webhook-secret")
		}
		for _, f := range flags {
			v, ok := argValue(flagsOf(t, ms, name), f)
			if !ok {
				t.Errorf("%s: no %s", name, f)
				continue
			}
			p, ok := strings.CutPrefix(v, "file:")
			if !ok {
				t.Errorf("%s: %s=%s reads no file", name, f, v)
				continue
			}
			if mounted[filepath.ToSlash(filepath.Dir(p))] != "agni" {
				t.Errorf("%s: %s reads %s, which is not in the Secret agni (mounted: %v)", name, f, p, mounted)
			}
		}
	}
}

func TestTheChartServesBehindTheIngressThroughATrustedProxy(t *testing.T) {
	ms := mustRender(t)
	args := flagsOf(t, ms, "agni")
	if v, _ := argValue(args, "--trusted-proxy"); v != "10.244.0.0/16" {
		t.Errorf("--trusted-proxy=%q, want the values' 10.244.0.0/16", v)
	}
	if _, ok := argValue(args, "--tls-cert"); ok {
		t.Error("agni ends TLS itself, though the ingress ends it")
	}
	if v, _ := argValue(args, "--auth"); v != "tokens" {
		t.Errorf("--auth=%q, want tokens", v)
	}
	if v, _ := argValue(args, "--public-url"); v != "https://agni.example.com" {
		t.Errorf("--public-url=%q", v)
	}
	find(t, ms, "Ingress", "agni")

	_, err := render(t, slices.DeleteFunc(slices.Clone(required), func(s string) bool { return strings.HasPrefix(s, "trustedProxies=") })...)
	if err == nil || !strings.Contains(err.Error(), "set trustedProxies") {
		t.Errorf("the chart renders with no trustedProxies, where agni would refuse to start; err=%v", err)
	}
}

func TestTheChartsProbesAskThePortAgniListensOn(t *testing.T) {
	ms := mustRender(t, "datasheets.enabled=true", "datasheets.host=ds.example.com")
	for _, name := range []string{"agni", "agni-datasheets"} {
		c := find(t, ms, "Deployment", name).Spec.Template.Spec.Containers[0]
		addr, _ := argValue(flagsOf(t, ms, name), "--addr")
		if len(c.Ports) != 1 || ":"+strconv.Itoa(c.Ports[0].ContainerPort) != addr {
			t.Errorf("%s: --addr=%s but the container port is %v", name, addr, c.Ports)
		}
		// agni is ready once its bootstrap applied (agni issue 1808), and the workbench has none.
		ready := map[string]string{"agni": "/readyz", "agni-datasheets": "/healthz"}[name]
		for which, p := range map[string]probe{"readiness": c.ReadinessProbe, "liveness": c.LivenessProbe} {
			want := "/healthz"
			if which == "readiness" {
				want = ready
			}
			if p.HTTPGet.Path != want || p.HTTPGet.Port != "http" {
				t.Errorf("%s: the %s probe asks %v %v, want %s on the http port", name, which, p.HTTPGet.Path, p.HTTPGet.Port, want)
			}
		}
	}
}

func TestTheChartKeepsItsWritesOnTheClaimWithOneWriter(t *testing.T) {
	cases := map[string][]string{
		"on the claim":        nil,
		"in a bucket":         {"uploads=s3://bucket/agni"},
		"in a blob container": {"uploads=azblob://contoso/agni/uploads"},
	}
	for name, sets := range cases {
		t.Run(name, func(t *testing.T) {
			ms := mustRender(t, sets...)
			d := find(t, ms, "Deployment", "agni")
			replicas := -1
			if d.Spec.Replicas != nil {
				replicas = *d.Spec.Replicas
			}
			if replicas != 1 || d.Spec.Strategy.Type != "Recreate" {
				t.Errorf("replicas %d, strategy %q: two pods would write one store", replicas, d.Spec.Strategy.Type)
			}
			pod := d.Spec.Template.Spec
			claimed := map[string]bool{}
			for _, v := range pod.Volumes {
				if v.PersistentVolumeClaim != nil {
					claimed[v.Name] = true
				}
			}
			var onClaim []string
			for _, vm := range pod.Containers[0].VolumeMounts {
				if claimed[vm.Name] && !vm.ReadOnly {
					onClaim = append(onClaim, vm.MountPath)
				}
			}
			flags := slices.Clone(writableFlags)
			if sets != nil {
				flags = []string{"--store", "--cache-uploads-dir"}
			}
			checked := 0
			for _, f := range flags {
				v, ok := argValue(flagsOf(t, ms, "agni"), f)
				if !ok {
					t.Errorf("no %s", f)
					continue
				}
				p := strings.TrimPrefix(v, "file://")
				if !slices.ContainsFunc(onClaim, func(dir string) bool { return under(p, dir) }) {
					t.Errorf("%s=%s is not on the claim (claim mounts: %v)", f, v, onClaim)
				}
				checked++
			}
			if checked != len(flags) {
				t.Errorf("checked %d of %d flags", checked, len(flags))
			}
			find(t, ms, "PersistentVolumeClaim", "agni-data")
		})
	}
}

func TestTheChartsWorkbenchReadsAgnisClaimBesideIt(t *testing.T) {
	ms := mustRender(t, "datasheets.enabled=true", "datasheets.host=ds.example.com", "caConfigMap=team-ca")
	agni := find(t, ms, "Deployment", "agni").Spec.Template.Spec
	ds := find(t, ms, "Deployment", "agni-datasheets").Spec.Template.Spec
	for _, f := range writableFlags {
		a, _ := argValue(flagsOf(t, ms, "agni"), f)
		d, _ := argValue(flagsOf(t, ms, "agni-datasheets"), f)
		if a != d {
			t.Errorf("%s: agni %q, the workbench %q", f, a, d)
		}
	}
	var dataRO bool
	for _, vm := range ds.Containers[0].VolumeMounts {
		if vm.MountPath == "/var/lib/agni" {
			dataRO = vm.ReadOnly
		}
	}
	if !dataRO {
		t.Error("the workbench mounts agni's claim writable, or not at all")
	}
	if ds.Affinity == nil || ds.Affinity.PodAffinity == nil {
		t.Error("the workbench can land on another node than agni's ReadWriteOnce claim")
	}
	for name, pod := range map[string]podSpec{"agni": agni, "agni-datasheets": ds} {
		var dir string
		for _, e := range pod.Containers[0].Env {
			if e.Name == "SSL_CERT_DIR" {
				dir = e.Value
			}
		}
		if dir != "/etc/ssl/certs:/etc/agni/ca" {
			t.Errorf("%s: SSL_CERT_DIR=%q, which drops the system's roots or the team's CA", name, dir)
		}
		var fromMap bool
		for _, v := range pod.Volumes {
			if v.Name == "ca" && v.ConfigMap != nil && v.ConfigMap.Name == "team-ca" {
				fromMap = true
			}
		}
		if !fromMap {
			t.Errorf("%s: the CA folder doesn't come from caConfigMap", name)
		}
	}
}

// With oidc.issuer set, the chart passes the OIDC sign-in flags and mounts oidc-client-secret from
// the same Secret. A public client mounts no secret, and an issuer with no allow list fails to
// render, as agni would refuse to start (agni issue 1811).
func TestTheChartSignsInThroughOIDCWhenAsked(t *testing.T) {
	args := func(ms []manifest) []string { return flagsOf(t, ms, "agni") }
	keys := func(ms []manifest) []string {
		var out []string
		for _, v := range find(t, ms, "Deployment", "agni").Spec.Template.Spec.Volumes {
			if v.Secret != nil {
				for _, it := range v.Secret.Items {
					out = append(out, it.Key)
				}
			}
		}
		return out
	}
	off := mustRender(t)
	if _, ok := argValue(args(off), "--oidc-issuer"); ok || slices.Contains(keys(off), "oidc-client-secret") {
		t.Errorf("with no oidc.issuer the chart passes %v and mounts %v; want no OIDC sign-in", args(off), keys(off))
	}
	oidc := []string{"oidc.issuer=https://login.example.com/t/v2.0", "oidc.clientID=agni", "oidc.allow={domain:example.com,group:g-eng}", "oidc.label=Okta"}
	on := mustRender(t, oidc...)
	for flag, want := range map[string]string{
		"--oidc-issuer": "https://login.example.com/t/v2.0", "--oidc-client-id": "agni", "--oidc-allow": "domain:example.com,group:g-eng",
		"--oidc-label": "Okta", "--oidc-client-secret": "file:/run/secrets/agni/oidc-client-secret",
	} {
		if got, _ := argValue(args(on), flag); got != want {
			t.Errorf("with oidc set, %s = %q; want %q", flag, got, want)
		}
	}
	if !slices.Contains(keys(on), "oidc-client-secret") {
		t.Errorf("with oidc set the chart mounts %v; want oidc-client-secret from the Secret", keys(on))
	}
	public := mustRender(t, append(oidc, "oidc.clientSecret=false")...)
	if _, ok := argValue(args(public), "--oidc-client-secret"); ok || slices.Contains(keys(public), "oidc-client-secret") {
		t.Errorf("a public client passes %v and mounts %v; want no client secret", args(public), keys(public))
	}
	if _, err := render(t, append(slices.Clone(required), "oidc.issuer=https://login.example.com", "oidc.clientID=agni")...); err == nil || !strings.Contains(err.Error(), "set oidc.allow") {
		t.Errorf("an issuer with no allow list rendered: %v; want it refused, asking for oidc.allow", err)
	}
}

// The chart hands agni serve one serve.yaml from a ConfigMap, with --config alone on its command
// line (agni issue 1853). The file holds the values' serve section beside the chart's own settings,
// and the chart's win, since the pod is built around them. A changed file restarts the pod.
func TestTheChartHandsTheServerOneServeYAML(t *testing.T) {
	ms := mustRender(t, "serve.poll=5m", "serve.addr=:9999")
	d := find(t, ms, "Deployment", "agni")
	spec := d.Spec.Template.Spec
	if got := spec.Containers[0].Args; !slices.Equal(got, []string{"serve", "--config=/etc/agni/serve.yaml"}) {
		t.Errorf("agni's args = %v; want serve --config=/etc/agni/serve.yaml alone", got)
	}
	var mounted, volume bool
	for _, m := range spec.Containers[0].VolumeMounts {
		mounted = mounted || (m.Name == "serve-config" && m.MountPath == "/etc/agni/serve.yaml" && m.SubPath == "serve.yaml" && m.ReadOnly)
	}
	for _, v := range spec.Volumes {
		volume = volume || (v.Name == "serve-config" && v.ConfigMap != nil && v.ConfigMap.Name == "agni-serve")
	}
	if !mounted || !volume {
		t.Errorf("serve.yaml mounted %v from the ConfigMap %v; want agni-serve's serve.yaml read-only at /etc/agni/serve.yaml", mounted, volume)
	}
	flags := flagsOf(t, ms, "agni")
	if v, _ := argValue(flags, "--poll"); v != "5m" {
		t.Errorf("--poll = %q; want the values' serve.poll 5m", v)
	}
	if v, _ := argValue(flags, "--addr"); v != ":8080" {
		t.Errorf("--addr = %q; want the chart's :8080 over serve.addr, since the port and probes use it", v)
	}
	sum := d.Spec.Template.Metadata.Annotations["agni/serve-sha256"]
	other := find(t, mustRender(t, "serve.poll=10m"), "Deployment", "agni").Spec.Template.Metadata.Annotations["agni/serve-sha256"]
	if sum == "" || sum == other {
		t.Errorf("the pod's serve-sha256 is %q with poll 5m and %q with 10m; want it to change, so a changed file restarts the pod", sum, other)
	}
}

// The chart puts the values' bootstrap in serve.yaml, where it parses as a plan, and puts none
// there without one (agni issue 1808).
func TestTheChartHandsTheServerItsBootstrap(t *testing.T) {
	bootstrapOf := func(ms []manifest) *yaml.Node {
		var doc map[string]yaml.Node
		if err := yaml.Unmarshal([]byte(find(t, ms, "ConfigMap", "agni-serve").Data["serve.yaml"]), &doc); err != nil {
			t.Fatal(err)
		}
		if n, ok := doc["bootstrap"]; ok {
			return &n
		}
		return nil
	}
	if n := bootstrapOf(mustRender(t)); n != nil {
		t.Errorf("with no bootstrap, serve.yaml holds bootstrap: %v; want none", n)
	}
	on := mustRender(t, "bootstrap.mounts[0].id=board", "bootstrap.mounts[0].source=github://hw/baseboard",
		"bootstrap.designs[0].id=bb", "bootstrap.designs[0].link.schematic=board/gateway.kicad_sch@main")
	n := bootstrapOf(on)
	if n == nil {
		t.Fatal("with a bootstrap, serve.yaml holds none")
	}
	b, err := yaml.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := service.ParseBootstrap(b)
	if err != nil || len(plan.Mounts) != 1 || len(plan.Designs) != 1 || plan.Designs[0].Link["schematic"] != "board/gateway.kicad_sch@main" {
		t.Errorf("serve.yaml's bootstrap = %+v, %v; want the values' mount and design", plan, err)
	}
}

// The values' serve.access reaches serve.yaml as the access list agni serve reads as --grant
// (agni issue 1889).
func TestTheChartPassesTheServeAccessList(t *testing.T) {
	var doc struct {
		Access []struct {
			Source string   `yaml:"source"`
			Allow  []string `yaml:"allow"`
		} `yaml:"access"`
	}
	ms := mustRender(t, "serve.access[0].source=github://hw/baseboard", "serve.access[0].allow[0]=local:*", "serve.access[0].allow[1]=oidc:*")
	if err := yaml.Unmarshal([]byte(find(t, ms, "ConfigMap", "agni-serve").Data["serve.yaml"]), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Access) != 1 || doc.Access[0].Source != "github://hw/baseboard" || strings.Join(doc.Access[0].Allow, " ") != "local:* oidc:*" {
		t.Errorf("serve.yaml's access = %+v; want the values' one entry", doc.Access)
	}
}

// The chart signs people in with local accounts only when localAccounts is true, through
// local_accounts in serve.yaml (agni issue 1879).
// With no github.allow the chart renders, and the server's GitHub App only connects GitHub for an
// import, so people sign in with local accounts (agni issue 2071).
func TestTheChartConnectsGitHubWithNoAllowList(t *testing.T) {
	if v, _ := argValue(flagsOf(t, mustRender(t), "agni"), "--github-allow"); v != "org:acme" {
		t.Errorf("with github.allow={org:acme}, --github-allow = %q; want org:acme", v)
	}
	sets := slices.DeleteFunc(slices.Clone(required), func(s string) bool { return strings.HasPrefix(s, "github.allow=") })
	ms, err := render(t, append(sets, "localAccounts=true")...)
	if err != nil {
		t.Fatalf("helm template with no github.allow: %v", err)
	}
	flags := flagsOf(t, ms, "agni")
	if v, ok := argValue(flags, "--github-allow"); ok {
		t.Errorf("with no github.allow the chart passes --github-allow=%s; want none", v)
	}
	if v, _ := argValue(flags, "--github-client-id"); v != "Iv1.example" {
		t.Errorf("with no github.allow, --github-client-id = %q; want the App's, so it still connects", v)
	}
}

func TestTheChartSignsInWithLocalAccountsWhenAsked(t *testing.T) {
	if v, ok := argValue(flagsOf(t, mustRender(t), "agni"), "--local-accounts"); ok {
		t.Errorf("with localAccounts unset the chart passes --local-accounts=%s; want none", v)
	}
	if v, _ := argValue(flagsOf(t, mustRender(t, "localAccounts=true"), "agni"), "--local-accounts"); v != "true" {
		t.Errorf("with localAccounts=true, --local-accounts = %q; want true", v)
	}
}

// The chart names the server through brand in serve.yaml, and a logo ConfigMap is mounted where
// --brand-logo reads it (agni issue 1988). With brand unset the server is agni's own.
func TestTheChartBrandsTheServerWhenAsked(t *testing.T) {
	if v, ok := argValue(flagsOf(t, mustRender(t), "agni"), "--brand-name"); ok {
		t.Errorf("with brand unset the chart passes --brand-name=%s; want none", v)
	}
	ms := mustRender(t, "brand.name=Acme EDA", "brand.note=Ask #eda-help", "brand.logoConfigMap=agni-brand")
	flags := flagsOf(t, ms, "agni")
	for flag, want := range map[string]string{"--brand-name": "Acme EDA", "--brand-note": "Ask #eda-help", "--brand-logo": "/etc/agni/brand/logo"} {
		if v, _ := argValue(flags, flag); v != want {
			t.Errorf("%s = %q; want %q", flag, v, want)
		}
	}
	spec := find(t, ms, "Deployment", "agni").Spec.Template.Spec
	fromMap, mounted := false, false
	for _, v := range spec.Volumes {
		fromMap = fromMap || (v.Name == "brand" && v.ConfigMap != nil && v.ConfigMap.Name == "agni-brand")
	}
	for _, m := range spec.Containers[0].VolumeMounts {
		mounted = mounted || (m.Name == "brand" && m.MountPath == "/etc/agni/brand" && m.ReadOnly)
	}
	if !fromMap || !mounted {
		t.Errorf("the logo ConfigMap is a volume %v and mounted at /etc/agni/brand %v; want both", fromMap, mounted)
	}
	if v, _ := argValue(flagsOf(t, mustRender(t, "brand.logo=https://cdn.example.com/acme.svg"), "agni"), "--brand-logo"); v != "https://cdn.example.com/acme.svg" {
		t.Errorf("a logo URL gave --brand-logo=%q", v)
	}
}

// oidc.allowUnverifiedEmail sets --oidc-allow-unverified-email through serve.yaml, and the chart
// leaves it off by default (agni issue 1992).
func TestTheChartLetsADomainRuleAdmitUnverifiedEmailWhenAsked(t *testing.T) {
	oidc := []string{"oidc.issuer=https://login.microsoftonline.com/t/v2.0", "oidc.clientID=agni", "oidc.allow={domain:example.com}"}
	if v, ok := argValue(flagsOf(t, mustRender(t, oidc...), "agni"), "--oidc-allow-unverified-email"); ok {
		t.Errorf("with allowUnverifiedEmail unset the chart passes --oidc-allow-unverified-email=%s; want none", v)
	}
	if v, _ := argValue(flagsOf(t, mustRender(t, append(oidc, "oidc.allowUnverifiedEmail=true")...), "agni"), "--oidc-allow-unverified-email"); v != "true" {
		t.Errorf("with allowUnverifiedEmail=true, --oidc-allow-unverified-email = %q; want true", v)
	}
}

// azure.workloadIdentity.clientId gives the pod a ServiceAccount annotated with that managed
// identity and labels it for AKS workload identity, so agni signs in to Blob Storage with no key.
// azure.identity.clientId runs the pod as that managed identity through a ServiceAccount, and
// storage.endpoint and storage.eventSecret reach serve.yaml, with the event secret mounted from the
// Secret (agni issues 1910 and 2267). With none set the chart adds nothing.
func TestTheChartRunsAsAnAzureWorkloadIdentityWhenAsked(t *testing.T) {
	off := mustRender(t)
	for _, m := range off {
		if m.Kind == "ServiceAccount" {
			t.Error("with no workload identity the chart makes a ServiceAccount")
		}
	}
	if d := find(t, off, "Deployment", "agni").Spec.Template; d.Spec.ServiceAccountName != "" || d.Metadata.Labels["azure.workload.identity/use"] != "" {
		t.Errorf("with no workload identity the pod runs as %q with labels %v", d.Spec.ServiceAccountName, d.Metadata.Labels)
	}
	ms := mustRender(t, "azure.identity.clientId=11111111-2222-3333-4444-555555555555", "azure.storage.endpoint=https://{account}.blob.core.chinacloudapi.cn", "azure.storage.eventSecret=true")
	sa := find(t, ms, "ServiceAccount", "agni")
	if sa.Metadata.Annotations["azure.workload.identity/client-id"] != "11111111-2222-3333-4444-555555555555" {
		t.Errorf("the ServiceAccount's annotations are %v; want the identity's client id", sa.Metadata.Annotations)
	}
	d := find(t, ms, "Deployment", "agni").Spec.Template
	if d.Spec.ServiceAccountName != "agni" || d.Metadata.Labels["azure.workload.identity/use"] != "true" {
		t.Errorf("the pod runs as %q with labels %v; want the agni ServiceAccount and the workload identity label", d.Spec.ServiceAccountName, d.Metadata.Labels)
	}
	flags := flagsOf(t, ms, "agni")
	for flag, want := range map[string]string{
		"--azure-client-id":    "11111111-2222-3333-4444-555555555555",
		"--azblob-endpoint":    "https://{account}.blob.core.chinacloudapi.cn",
		"--azure-event-secret": "file:/run/secrets/agni/azure-event-secret",
	} {
		if v, _ := argValue(flags, flag); v != want {
			t.Errorf("%s = %q; want %q", flag, v, want)
		}
	}
	if !secretItems(d.Spec)["azure-event-secret"] {
		t.Error("the chart doesn't mount azure-event-secret from the Secret")
	}
}

// secretItems is the keys the pod mounts from secretName.
func secretItems(pod podSpec) map[string]bool {
	items := map[string]bool{}
	for _, v := range pod.Volumes {
		if v.Secret != nil {
			for _, it := range v.Secret.Items {
				items[it.Key] = true
			}
		}
	}
	return items
}

// azureOnly is a customer's whole setup as azure: values, with no store, uploads, oidc or GitHub App.
var azureOnly = []string{
	"publicURL=https://agni.contoso.example",
	"ingress.host=agni.contoso.example",
	"trustedProxies={10.244.0.0/16}",
	"azure.tenant=contoso.onmicrosoft.com",
	"azure.identity.clientId=11111111-2222-3333-4444-555555555555",
	"azure.storage.account=contosoboards",
	"azure.storage.uploads=agni/uploads",
	"azure.storage.answers=agni/answers",
	"azure.storage.designs[0].name=boards",
	"azure.storage.designs[0].container=designs",
	"azure.postgres.host=contoso-pg.postgres.database.azure.com",
	"azure.postgres.database=agni",
	"azure.postgres.role=agni-app",
	"azure.postgres.schema=agni",
	"azure.signin.clientId=app-1",
	"azure.signin.allow={group:g-1}",
}

// A values file with only azure: installs, and the server it starts runs with the flags of the
// flat setup it replaces (agni issue 2267). The workbench takes the same store and uploads.
func TestTheChartWritesACustomersAzureSetup(t *testing.T) {
	ms, err := render(t, append(slices.Clone(azureOnly), "datasheets.enabled=true", "datasheets.host=ds.example.com")...)
	if err != nil {
		t.Fatalf("helm template with azure: values alone: %v", err)
	}
	flags := flagsOf(t, ms, "agni")
	store := "postgres://agni-app@contoso-pg.postgres.database.azure.com/agni?azure_auth=entra&search_path=agni&sslmode=require"
	for flag, want := range map[string]string{
		"--store":              store,
		"--uploads":            "azblob://contosoboards/agni/uploads",
		"--cache-uploads-dir":  "/var/lib/agni/uploads-cache",
		"--answers-store":      "azblob://contosoboards/agni/answers",
		"--cache-parts-dir":    "/var/lib/agni/parts-cache",
		"--ingest-mount":       "boards",
		"--azure-mount":        "boards=azblob://contosoboards/designs",
		"--azure-client-id":    "11111111-2222-3333-4444-555555555555",
		"--oidc-issuer":        "https://login.microsoftonline.com/contoso.onmicrosoft.com/v2.0",
		"--oidc-client-id":     "app-1",
		"--oidc-client-secret": "file:/run/secrets/agni/oidc-client-secret",
		"--oidc-allow":         "group:g-1",
	} {
		if v, _ := argValue(flags, flag); v != want {
			t.Errorf("%s = %q; want %q", flag, v, want)
		}
	}
	if v, ok := argValue(flags, "--github-client-id"); ok {
		t.Errorf("--github-client-id = %q; want no GitHub App", v)
	}
	ds := find(t, ms, "Deployment", "agni-datasheets").Spec.Template.Spec.Containers[0].Args
	if v, _ := argValue(ds, "--store"); v != store {
		t.Errorf("the workbench's --store = %q; want the server's %q", v, store)
	}
	if v, _ := argValue(ds, "--uploads"); v != "azblob://contosoboards/agni/uploads" {
		t.Errorf("the workbench's --uploads = %q", v)
	}
	if got := secretItems(find(t, ms, "Deployment", "agni").Spec.Template.Spec); got["github-client-secret"] || got["github-webhook-secret"] || !got["oidc-client-secret"] {
		t.Errorf("the pod mounts %v from the Secret; want oidc-client-secret and no GitHub secret", got)
	}
}

// The chart refuses the azure keys this replaced, and two values that set one flag, naming them.
func TestTheChartRefusesAzureValuesThatConflict(t *testing.T) {
	for _, tc := range []struct {
		sets []string
		want string
	}{
		{[]string{"azure.workloadIdentity.clientId=x"}, "azure.workloadIdentity.clientId moved to azure.identity.clientId"},
		{[]string{"azure.azblobEndpoint=x"}, "azure.azblobEndpoint moved to azure.storage.endpoint"},
		{[]string{"azure.eventSecret=true"}, "azure.eventSecret moved to azure.storage.eventSecret"},
		{[]string{"store=postgres://agni@db/agni"}, "set store or azure.postgres, not both"},
		{[]string{"uploads=s3://b/agni"}, "set uploads or azure.storage.uploads, not both"},
		{[]string{"serve.answers_store=s3://b/a"}, "set serve.answers_store or azure.storage.answers, not both"},
		{[]string{"oidc.issuer=https://idp.example", "oidc.clientID=c", "oidc.allow={domain:x.com}"}, "set oidc or azure.signin, not both"},
		{[]string{"azure.postgres.auth=key"}, "azure.postgres.auth takes entra or password"},
		{[]string{"github.allow={org:acme}"}, "set github.clientID too"},
	} {
		_, err := render(t, append(slices.Clone(azureOnly), tc.sets...)...)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("with %v: err = %v; want it to say %q", tc.sets, err, tc.want)
		}
	}
}

// The values' serve.answers_store reaches agni as --answers-store through serve.yaml, and the chart
// passes none without it (agni issues 2045 and 2084).
func TestTheChartPassesTheAnswersStore(t *testing.T) {
	if v, ok := argValue(flagsOf(t, mustRender(t), "agni"), "--answers-store"); ok {
		t.Errorf("with serve.answers_store unset the chart passes --answers-store=%s; want none", v)
	}
	if v, _ := argValue(flagsOf(t, mustRender(t, "serve.answers_store=s3://answers/agni"), "agni"), "--answers-store"); v != "s3://answers/agni" {
		t.Errorf("with serve.answers_store=s3://answers/agni, --answers-store = %q; want s3://answers/agni", v)
	}
}

// A bucket serve.answers_store keeps its parts' local copies on the data volume through
// --cache-parts-dir, so a restarted pod sends them from disk, and a folder answers store passes none
// (agni issue 2277). A folder named in serve wins, by the cache: section or the old parts_cache key,
// and the chart then writes no second spelling of the flag.
func TestTheChartKeepsABucketAnswersStoresPartsOnTheDataVolume(t *testing.T) {
	for _, c := range []struct {
		sets       []string
		flag, want string
	}{
		{nil, "--cache-parts-dir", ""},
		{[]string{"serve.answers_store=file:///var/lib/agni/answers"}, "--cache-parts-dir", ""},
		{[]string{"serve.answers_store=azblob://contoso/answers/agni"}, "--cache-parts-dir", "/var/lib/agni/parts-cache"},
		{[]string{"serve.answers_store=s3://answers/agni"}, "--cache-parts-dir", "/var/lib/agni/parts-cache"},
		{[]string{"serve.answers_store=s3://answers/agni", "serve.cache.parts.dir=/mnt/parts"}, "--cache-parts-dir", "/mnt/parts"},
		{[]string{"serve.answers_store=s3://answers/agni", "serve.parts_cache=/mnt/parts"}, "--parts-cache", "/mnt/parts"},
	} {
		flags := flagsOf(t, mustRender(t, c.sets...), "agni")
		v, _ := argValue(flags, c.flag)
		if v != c.want {
			t.Errorf("with %v, %s = %q; want %q", c.sets, c.flag, v, c.want)
		}
		if c.flag == "--parts-cache" {
			if v, ok := argValue(flags, "--cache-parts-dir"); ok {
				t.Errorf("with %v, the chart also writes --cache-parts-dir=%s", c.sets, v)
			}
		}
	}
}

// The chart's pods build a browser-engine seed only when a page asks for one, since its viewers read
// on the server engine, and warmSeeds turns warming back on (agni issue 2122).
func TestTheChartWarmsNoSeedsUnlessAsked(t *testing.T) {
	for _, c := range []struct {
		sets []string
		want string
	}{
		{nil, "false"},
		{[]string{"warmSeeds=true"}, "true"},
	} {
		if v, ok := argValue(flagsOf(t, mustRender(t, c.sets...), "agni"), "--warm-seeds"); !ok || v != c.want {
			t.Errorf("with %v, --warm-seeds = %q (set %v); want %s", c.sets, v, ok, c.want)
		}
	}
}

// The chart's pods write no diagnostics unless asked. diagnostics.enabled writes them to standard
// output, and diagnostics.key keys their design numbers from the Secret, so replicas' lines join
// (agni issue 2123).
func TestTheChartWritesDiagnosticsWhenAsked(t *testing.T) {
	if _, ok := argValue(flagsOf(t, mustRender(t), "agni"), "--diagnostics"); ok {
		t.Error("the chart's default writes diagnostics")
	}
	out := mustRender(t, "diagnostics.enabled=true", "diagnostics.interval=30s", "diagnostics.key=true")
	flags := flagsOf(t, out, "agni")
	for flag, want := range map[string]string{"--diagnostics": "-", "--diagnostics-interval": "30s", "--diagnostics-key-file": "/run/secrets/agni/diagnostics-key"} {
		if v, ok := argValue(flags, flag); !ok || v != want {
			t.Errorf("%s = %q (set %v); want %s", flag, v, ok, want)
		}
	}
	mounted := false
	for _, m := range out {
		for _, v := range m.Spec.Template.Spec.Volumes {
			if v.Secret == nil {
				continue
			}
			for _, it := range v.Secret.Items {
				mounted = mounted || it.Key == "diagnostics-key"
			}
		}
	}
	if !mounted {
		t.Error("the pod mounts no diagnostics-key from the Secret")
	}
	if v, _ := argValue(flagsOf(t, mustRender(t, "diagnostics.enabled=true"), "agni"), "--diagnostics-key-file"); v != "" {
		t.Errorf("without diagnostics.key, --diagnostics-key-file = %q; want none", v)
	}
}

// Several replicas share a store and a bucket, so the chart makes no claim, keeps each pod's uploads
// cache in a folder of its own, and upgrades by starting a new pod before it stops an old one
// (agni issue 1827).
func TestTheChartRunsReplicasOverASharedStoreAndBucket(t *testing.T) {
	ms := mustRender(t, "replicas=3", "store=postgres://agni@db/agni", "uploads=s3://bucket/agni", "diagnostics.key=true")
	d := find(t, ms, "Deployment", "agni")
	replicas := -1
	if d.Spec.Replicas != nil {
		replicas = *d.Spec.Replicas
	}
	if replicas != 3 {
		t.Errorf("replicas %d, want 3", replicas)
	}
	if d.Spec.Strategy.Type != "RollingUpdate" {
		t.Errorf("strategy %q, want RollingUpdate, so an upgrade keeps a pod serving", d.Spec.Strategy.Type)
	}
	for _, m := range ms {
		if m.Kind == "PersistentVolumeClaim" {
			t.Errorf("the chart makes the claim %s, which one pod at a time could mount", m.Metadata.Name)
		}
	}
	for _, v := range d.Spec.Template.Spec.Volumes {
		if v.PersistentVolumeClaim != nil {
			t.Errorf("volume %s is a claim; want each pod's own folder", v.Name)
		}
	}
	for flag, want := range map[string]string{"--store": "postgres://agni@db/agni", "--uploads": "s3://bucket/agni"} {
		if v, ok := argValue(flagsOf(t, ms, "agni"), flag); !ok || v != want {
			t.Errorf("%s=%q, %v; want %s", flag, v, ok, want)
		}
	}
}

// Above one replica the chart refuses a store or uploads that live on one pod's claim, and names
// what to set.
func TestTheChartRefusesReplicasOverOnePodsClaim(t *testing.T) {
	cases := []struct {
		name string
		sets []string
		want string
	}{
		{"the store on the claim", []string{"replicas=2", "uploads=s3://bucket/agni"}, "set store to postgres:// or datastore://"},
		{"a sqlite store", []string{"replicas=2", "store=sqlite:///var/lib/agni/meta.db", "uploads=s3://bucket/agni"}, "set store to postgres:// or datastore://"},
		{"the uploads on the claim", []string{"replicas=2", "store=postgres://agni@db/agni"}, "set uploads to s3://, gs:// or azblob://"},
		{"no shared routing key", []string{"replicas=2", "store=postgres://agni@db/agni", "uploads=s3://bucket/agni"}, "set diagnostics.key to true"},
	}
	checked := 0
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := render(t, append(slices.Clone(required), c.sets...)...)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("rendered %v with %v; want a refusal saying %q", c.sets, err, c.want)
			}
		})
		checked++
	}
	if checked != 4 {
		t.Errorf("checked %d of 4 cases", checked)
	}
}

// Above one replica the ingress hashes each request on its design's routing key, and every pod keys
// that number from the Secret's diagnostics-key, with the diagnostics lines off (agni issue 1827). One
// pod's ingress balances as before.
func TestTheChartRoutesADesignToOnePod(t *testing.T) {
	const hashBy = "nginx.ingress.kubernetes.io/upstream-hash-by"
	ms := mustRender(t, "replicas=3", "store=postgres://agni@db/agni", "uploads=s3://bucket/agni", "diagnostics.key=true")
	if got := find(t, ms, "Ingress", "agni").Metadata.Annotations[hashBy]; got != "$http_x_agni_design" {
		t.Errorf("the ingress's %s is %q; want $http_x_agni_design", hashBy, got)
	}
	flags := flagsOf(t, ms, "agni")
	if v, ok := argValue(flags, "--diagnostics-key-file"); !ok || v != "/run/secrets/agni/diagnostics-key" {
		t.Errorf("--diagnostics-key-file = %q (set %v); want the Secret's key", v, ok)
	}
	if _, ok := argValue(flags, "--diagnostics"); ok {
		t.Error("routing turned the diagnostics lines on")
	}
	mounted := false
	for _, v := range find(t, ms, "Deployment", "agni").Spec.Template.Spec.Volumes {
		if v.Secret != nil {
			for _, it := range v.Secret.Items {
				mounted = mounted || it.Key == "diagnostics-key"
			}
		}
	}
	if !mounted {
		t.Error("the pod mounts no diagnostics-key from the Secret")
	}
	if got, ok := find(t, mustRender(t), "Ingress", "agni").Metadata.Annotations[hashBy]; ok {
		t.Errorf("one pod's ingress hashes on %q", got)
	}
}

// uploadsCache.maxBytes bounds a bucket uploads' local copies through serve.yaml, and the chart
// passes no bound without it, so the server takes its own default (agni issue 2305).
func TestTheChartBoundsTheUploadsCacheWhenAsked(t *testing.T) {
	if v, ok := argValue(flagsOf(t, mustRender(t, "uploads=s3://b/agni"), "agni"), "--cache-uploads-max-bytes"); ok {
		t.Errorf("with the bound unset, --cache-uploads-max-bytes = %s; want none", v)
	}
	for _, set := range []string{"cache.uploads.maxBytes=5368709120", "uploadsCache.maxBytes=5368709120"} {
		if v, _ := argValue(flagsOf(t, mustRender(t, "uploads=s3://b/agni", set), "agni"), "--cache-uploads-max-bytes"); v != "5368709120" {
			t.Errorf("with %s, --cache-uploads-max-bytes = %q; want 5368709120", set, v)
		}
	}
}

// cache.design sets the design cache's budget and each kind's share of it through serve.yaml's cache:
// section, and the chart writes none of them unasked, so the server takes its own defaults (agni
// issue 2334).
func TestTheChartSizesTheDesignCacheWhenAsked(t *testing.T) {
	plain := flagsOf(t, mustRender(t), "agni")
	for _, f := range []string{"--cache-design-bytes", "--cache-design-board-share", "--cache-design-sheets-share"} {
		if v, ok := argValue(plain, f); ok {
			t.Errorf("with cache.design unset, %s = %s; want none", f, v)
		}
	}
	flags := flagsOf(t, mustRender(t, "cache.design.bytes=2147483648", "cache.design.boardShare=0.6", "cache.design.sheetsShare=0.1"), "agni")
	for f, want := range map[string]string{"--cache-design-bytes": "2147483648", "--cache-design-board-share": "0.6", "--cache-design-sheets-share": "0.1"} {
		if v, _ := argValue(flags, f); v != want {
			t.Errorf("%s = %q; want %q", f, v, want)
		}
	}
}

// ingest.enabled runs the writes in pods of their own (agni issue 2331). The agni pods run --role
// serve with none of the settings that start writes, the agni-ingest pods run --role ingest with
// them, and the ingress sends exactly the server's writes and webhooks to agni-ingest.
func TestTheChartSplitsIngestFromServeWhenAsked(t *testing.T) {
	ms := mustRender(t, "ingest.enabled=true", "ingest.replicas=2", "store=postgres://agni@db/agni", "uploads=s3://bucket/agni",
		"serve.answers_store=s3://bucket/answers", "serve.poll=5m")
	serve, ingest := flagsOf(t, ms, "agni"), flagsOf(t, ms, "agni-ingest")
	if v, _ := argValue(serve, "--role"); v != "serve" {
		t.Errorf("agni's --role = %q; want serve", v)
	}
	if v, _ := argValue(ingest, "--role"); v != "ingest" {
		t.Errorf("agni-ingest's --role = %q; want ingest", v)
	}
	for _, f := range []string{"--poll", "--github-webhook-secret"} {
		if v, ok := argValue(serve, f); ok {
			t.Errorf("the serve pods run %s=%s; want it on ingest alone", f, v)
		}
		if _, ok := argValue(ingest, f); !ok {
			t.Errorf("the ingest pods run no %s", f)
		}
	}
	if n := find(t, ms, "Deployment", "agni-ingest").Spec.Replicas; n == nil || *n != 2 {
		t.Errorf("agni-ingest's replicas = %v; want 2", n)
	}
	if sel := find(t, ms, "Deployment", "agni-ingest").Spec.Template.Metadata.Labels["app.kubernetes.io/component"]; sel != "ingest" {
		t.Errorf("agni-ingest's pods are component %q; want ingest, so agni's Service never selects them", sel)
	}
	find(t, ms, "Service", "agni-ingest")
	var routed []string
	for _, r := range find(t, ms, "Ingress", "agni").Spec.Rules {
		for _, p := range r.HTTP.Paths {
			if p.Backend.Service.Name == "agni-ingest" {
				if p.PathType != "Exact" {
					t.Errorf("%s routes to ingest as %s; want Exact", p.Path, p.PathType)
				}
				routed = append(routed, p.Path)
			}
		}
	}
	want := append(slices.Clone(server.WriteProcedures), server.HookPaths...)
	slices.Sort(routed)
	slices.Sort(want)
	if !slices.Equal(routed, want) {
		t.Errorf("the ingress routes %v to agni-ingest; want the server's writes and hooks, %v", routed, want)
	}
	for _, m := range ms {
		if m.Kind == "PersistentVolumeClaim" {
			t.Errorf("the chart makes the claim %s, which the ingest and serve pods can't share", m.Metadata.Name)
		}
	}
	if find(t, mustRender(t), "Ingress", "agni").Spec.Rules[0].HTTP.Paths[0].Path != "/" {
		t.Error("with ingest off the ingress routes something past /")
	}
}

// ingest.enabled shares the store, the uploads and the parts, so the chart refuses any of them on
// one pod's claim.
func TestTheChartRefusesIngestOverOnePodsClaim(t *testing.T) {
	cases := []struct {
		name string
		sets []string
		want string
	}{
		{"the store on the claim", []string{"ingest.enabled=true", "uploads=s3://bucket/agni", "serve.answers_store=s3://bucket/a"}, "ingest.enabled shares one store"},
		{"the uploads on the claim", []string{"ingest.enabled=true", "store=postgres://agni@db/agni", "serve.answers_store=s3://bucket/a"}, "ingest.enabled shares the uploads"},
		{"no answers bucket", []string{"ingest.enabled=true", "store=postgres://agni@db/agni", "uploads=s3://bucket/agni"}, "set serve.answers_store"},
	}
	checked := 0
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := render(t, append(slices.Clone(required), c.sets...)...)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("rendered %v with %v; want a refusal saying %q", c.sets, err, c.want)
			}
		})
		checked++
	}
	if checked != 3 {
		t.Errorf("checked %d of 3 cases", checked)
	}
}

// sharedFiles says file:// paths sit on a volume every pod mounts, such as an RWX volume or a one-node
// cluster's host path (agni issue 2546). With it, two serve pods and an ingest pod keep their uploads
// and answers in a folder, and two read pods read the corpus with no claim. The store still has
// to be Postgres or Datastore, and without the value the chart refuses each folder as before.
func TestSharedFilesLetsEveryPodUseOneFolder(t *testing.T) {
	folders := []string{"replicas=2", "diagnostics.key=true", "ingest.enabled=true", "store=postgres://agni@db/agni",
		"uploads=file:///shared/uploads", "serve.answers_store=file:///shared/answers",
		"datasheets.enabled=true", "datasheets.sameHost=true", "datasheets.corpus=file:///shared/datasheets", "datasheets.params.replicas=2"}
	if _, err := render(t, append(slices.Clone(required), folders...)...); err == nil || !strings.Contains(err.Error(), "shares the uploads") {
		t.Fatalf("folders with no sharedFiles = %v; want the uploads refused (the control)", err)
	}
	ms := mustRender(t, append(slices.Clone(folders), "sharedFiles=true")...)
	// The store is Postgres, so it holds the corpus, and the shared folder is loaded into it once
	// (agni issue 2537).
	if v, _ := argValue(flagsOf(t, ms, "agni-datasheets"), "--import-corpus"); v != "file:///shared/datasheets" {
		t.Errorf("the workbench imports --import-corpus=%q; want the shared folder", v)
	}
	for _, m := range ms {
		if m.Kind == "PersistentVolumeClaim" && strings.HasSuffix(m.Metadata.Name, "-corpus") {
			t.Errorf("the chart makes %s for a corpus in a shared folder", m.Metadata.Name)
		}
	}
	if read := find(t, ms, "Deployment", "agni-params"); read.Spec.Replicas == nil || *read.Spec.Replicas != 2 {
		t.Errorf("the read pods run %v replicas; want 2 over the shared folder", read.Spec.Replicas)
	}
	// The uploads sit in the shared folder, not on agni's claim, so no datasheet pod mounts a claim. A
	// datasheet release in a namespace of its own has none to mount.
	for _, name := range []string{"agni-datasheets", "agni-params"} {
		for _, v := range find(t, ms, "Deployment", name).Spec.Template.Spec.Volumes {
			if v.PersistentVolumeClaim != nil {
				t.Errorf("%s mounts claim %s over a shared folder", name, v.PersistentVolumeClaim.ClaimName)
			}
		}
	}
	store := append(slices.Clone(folders), "sharedFiles=true", "store=file:///shared/meta")
	if _, err := render(t, append(slices.Clone(required), store...)...); err == nil || !strings.Contains(err.Error(), "shares one store") {
		t.Errorf("a file:// store with sharedFiles = %v; want it refused, since a folder store is not safe to share", err)
	}
	noAnswers := append(slices.Clone(folders[:5]), "sharedFiles=true")
	if _, err := render(t, append(slices.Clone(required), noAnswers...)...); err == nil || !strings.Contains(err.Error(), "set serve.answers_store") {
		t.Errorf("ingest with no answers store and sharedFiles = %v; want it refused", err)
	}
}

// The chart's pods export no OpenTelemetry unless asked. otel.enabled turns on --otel, and
// otel.endpoint names the collector in the standard variable (agni issue 2145).
func TestTheChartExportsOTelWhenAsked(t *testing.T) {
	endpointOf := func(ms []manifest) (string, bool) {
		for _, e := range find(t, ms, "Deployment", "agni").Spec.Template.Spec.Containers[0].Env {
			if e.Name == "OTEL_EXPORTER_OTLP_ENDPOINT" {
				return e.Value, true
			}
		}
		return "", false
	}
	def := mustRender(t)
	if _, ok := argValue(flagsOf(t, def, "agni"), "--otel"); ok {
		t.Error("the chart's default exports OpenTelemetry")
	}
	if _, ok := endpointOf(def); ok {
		t.Error("the chart's default sets OTEL_EXPORTER_OTLP_ENDPOINT")
	}
	out := mustRender(t, "otel.enabled=true", "otel.endpoint=http://otel-collector:4318")
	if v, ok := argValue(flagsOf(t, out, "agni"), "--otel"); !ok || v != "true" {
		t.Errorf("--otel = %q (set %v); want true", v, ok)
	}
	if v, ok := endpointOf(out); !ok || v != "http://otel-collector:4318" {
		t.Errorf("OTEL_EXPORTER_OTLP_ENDPOINT = %q (set %v); want the collector", v, ok)
	}
	if _, ok := endpointOf(mustRender(t, "otel.enabled=true")); ok {
		t.Error("with no otel.endpoint the chart sets OTEL_EXPORTER_OTLP_ENDPOINT")
	}
}

// The datasheet pods export spans when agni's pods do, to the endpoint the chart hands them both
// (agni issue 2515).
func TestTheChartsDatasheetPodsExportOTelWithAgnis(t *testing.T) {
	ds := []string{"datasheets.enabled=true", "datasheets.host=ds.example.com"}
	for _, name := range []string{"agni-datasheets", "agni-params"} {
		if _, ok := argValue(flagsOf(t, mustRender(t, ds...), name), "--otel"); ok {
			t.Errorf("%s runs with --otel by default", name)
		}
		for _, on := range []string{"otel.enabled=true", "telemetryHub.enabled=true"} {
			if v, _ := argValue(flagsOf(t, mustRender(t, append(slices.Clone(ds), on)...), name), "--otel"); v != "true" {
				t.Errorf("with %s, %s's --otel = %q; want true", on, name, v)
			}
		}
	}
}

// With otel.enabled each pod names itself in its telemetry, through the downward API, so several
// pods' split by pod. The chart serves no tap on a pod: one tap for a deployment is the hub's (agni
// issues 2352, 2354).
func TestTheChartNamesEachPodInItsTelemetry(t *testing.T) {
	envOf := func(ms []manifest) map[string]string {
		out := map[string]string{}
		for _, e := range find(t, ms, "Deployment", "agni").Spec.Template.Spec.Containers[0].Env {
			out[e.Name] = e.Value
			if e.ValueFrom != nil && e.ValueFrom.FieldRef != nil {
				out[e.Name] = "field:" + e.ValueFrom.FieldRef.FieldPath
			}
		}
		return out
	}
	if _, ok := envOf(mustRender(t))["OTEL_RESOURCE_ATTRIBUTES"]; ok {
		t.Error("the chart's default sets OTEL_RESOURCE_ATTRIBUTES")
	}
	// agni serve names its pod and instance from the host, and its role itself, so the chart sets
	// neither, and a platform's own chart needs no env for them (agni issue 2377).
	out := mustRender(t, "otel.enabled=true")
	env := envOf(out)
	for _, name := range []string{"POD_NAME", "OTEL_RESOURCE_ATTRIBUTES"} {
		if v, ok := env[name]; ok {
			t.Errorf("with otel.enabled the chart sets %s=%s; want agni serve to name the pod itself", name, v)
		}
	}
	if _, ok := argValue(flagsOf(t, out, "agni"), "--telemetry"); ok {
		t.Error("the chart serves a tap on a pod")
	}
}

// telemetryHub.enabled runs goapplib's telemetry hub beside agni, turns on --otel, and points the
// pods at the hub; otel.endpoint with it is refused (agni issue 2356).
func TestTheChartRunsTheTelemetryHubWhenAsked(t *testing.T) {
	endpointOf := func(ms []manifest) string {
		for _, e := range find(t, ms, "Deployment", "agni").Spec.Template.Spec.Containers[0].Env {
			if e.Name == "OTEL_EXPORTER_OTLP_ENDPOINT" {
				return e.Value
			}
		}
		return ""
	}
	hasHub := func(ms []manifest) bool {
		for _, m := range ms {
			if m.Kind == "Deployment" && strings.HasSuffix(m.Metadata.Name, "-telemetry") {
				return true
			}
		}
		return false
	}
	if hasHub(mustRender(t)) {
		t.Error("the chart's default runs a telemetry hub")
	}
	out := mustRender(t, "telemetryHub.enabled=true")
	if !hasHub(out) {
		t.Fatal("telemetryHub.enabled runs no hub Deployment")
	}
	if v, _ := argValue(flagsOf(t, out, "agni"), "--otel"); v != "true" {
		t.Errorf("with the hub, --otel = %q; want true", v)
	}
	if e := endpointOf(out); !strings.HasPrefix(e, "http://") || !strings.HasSuffix(e, "-telemetry:4318") {
		t.Errorf("with the hub, OTEL_EXPORTER_OTLP_ENDPOINT = %q; want the hub's Service on 4318", e)
	}
	if _, err := render(t, append(slices.Clone(required), "telemetryHub.enabled=true", "otel.endpoint=http://elsewhere:4318")...); err == nil {
		t.Error("telemetryHub.enabled with otel.endpoint rendered")
	}
}

// The hub runs from agni's own image as agni telemetry hub, as uid 10001, so a registry that approves
// images one at a time takes one image. Naming another image runs it with its own entrypoint, such
// as goapplib's otelhub (agni issue 2366).
func TestTheTelemetryHubRunsFromAgnisImage(t *testing.T) {
	hubOf := func(ms []manifest) podSpec {
		t.Helper()
		for _, m := range ms {
			if m.Kind == "Deployment" && strings.HasSuffix(m.Metadata.Name, "-telemetry") {
				return m.Spec.Template.Spec
			}
		}
		t.Fatal("no hub Deployment")
		return podSpec{}
	}
	agni := find(t, mustRender(t, "telemetryHub.enabled=true"), "Deployment", "agni").Spec.Template.Spec.Containers[0].Image
	hub := hubOf(mustRender(t, "telemetryHub.enabled=true"))
	c := hub.Containers[0]
	if c.Image != agni {
		t.Errorf("the hub runs %q; want agni's own image %q", c.Image, agni)
	}
	if strings.Join(c.Command, " ") != "agni telemetry hub" {
		t.Errorf("the hub's command is %q; want agni telemetry hub", c.Command)
	}
	if strings.Join(c.Args, " ") != "--listen=:4318 --tap=:9464" {
		t.Errorf("the hub's args are %q", c.Args)
	}
	if hub.SecurityContext["runAsUser"] != 10001 || hub.SecurityContext["runAsNonRoot"] != true {
		t.Errorf("the hub's pod runs as %v; want runAsNonRoot as uid 10001", hub.SecurityContext)
	}

	tagged := hubOf(mustRender(t, "telemetryHub.enabled=true", "image.tag=v9.9.9")).Containers[0]
	if !strings.HasSuffix(tagged.Image, ":v9.9.9") {
		t.Errorf("with image.tag v9.9.9 the hub runs %q", tagged.Image)
	}

	other := hubOf(mustRender(t, "telemetryHub.enabled=true", "telemetryHub.image.repository=ghcr.io/panyam/goapplib-otelhub"))
	if c := other.Containers[0]; !strings.HasPrefix(c.Image, "ghcr.io/panyam/goapplib-otelhub:v") || c.Command != nil {
		t.Errorf("with the otelhub image the hub runs %q with command %q; want its entrypoint", c.Image, c.Command)
	}
	if _, ok := other.SecurityContext["runAsUser"]; ok {
		t.Errorf("with the otelhub image the pod still sets agni's uid: %v", other.SecurityContext)
	}
}

// rolesSets are the values a deployment with ingest pods and a hub sets, for the render.only tests.
var rolesSets = []string{"ingest.enabled=true", "telemetryHub.enabled=true", "store=postgres://agni@db/agni",
	"uploads=s3://bucket/agni", "serve.answers_store=s3://bucket/answers"}

// names lists each manifest as Kind/name, sorted.
func names(ms []manifest) []string {
	var out []string
	for _, m := range ms {
		out = append(out, m.Kind+"/"+m.Metadata.Name)
	}
	slices.Sort(out)
	return out
}

// A platform that deploys through its own chart runs the serve pods itself and takes only the
// ingest and hub pods from this one, pasted into its extra objects (agni issue 2375).
func TestTheChartRendersOnlyTheRolesAskedFor(t *testing.T) {
	got := names(mustRender(t, append(slices.Clone(rolesSets), "render.only={ingest,hub}")...))
	want := []string{"ConfigMap/agni-serve", "Deployment/agni-ingest", "Deployment/agni-telemetry",
		"Service/agni-ingest", "Service/agni-telemetry"}
	if !slices.Equal(got, want) {
		t.Errorf("render.only={ingest,hub} renders %v; want %v", got, want)
	}
	all := names(mustRender(t, rolesSets...))
	for _, n := range []string{"Deployment/agni", "Service/agni", "Ingress/agni", "ConfigMap/agni-serve"} {
		if !slices.Contains(all, n) {
			t.Errorf("with no render.only the chart renders no %s", n)
		}
	}
	if got := names(mustRender(t, append(slices.Clone(rolesSets), "render.only={serve}")...)); slices.Contains(got, "Deployment/agni-ingest") || !slices.Contains(got, "Ingress/agni") {
		t.Errorf("render.only={serve} renders %v; want the serve pods and the Ingress without the ingest pods", got)
	}
}

func TestTheChartRefusesARenderOnlyItCantRender(t *testing.T) {
	for set, want := range map[string]string{
		"render.only={workers}": "render.only takes serve, ingest, hub and datasheets",
		"render.only={hub}":     "render.only names hub, so set telemetryHub.enabled",
	} {
		sets := append(slices.Clone(required), "store=postgres://agni@db/agni", "uploads=s3://bucket/agni", set)
		if _, err := render(t, sets...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: helm template said %v; want an error naming %q", set, err, want)
		}
	}
}

// datasheets.sameHost routes the workbench under /datasheets/ on agni's own host, with agni's
// certificate, so agni's session cookie reaches it and one sign-in covers both (agni issue 2528).
// Without it the workbench keeps a host of its own.
func TestTheWorkbenchCanShareAgnisHost(t *testing.T) {
	route := func(m manifest) string {
		var out []string
		for _, tls := range m.Spec.TLS {
			out = append(out, "tls "+strings.Join(tls.Hosts, ",")+" "+tls.SecretName)
		}
		for _, r := range m.Spec.Rules {
			for _, p := range r.HTTP.Paths {
				out = append(out, r.Host+" "+p.PathType+" "+p.Path+" -> "+p.Backend.Service.Name)
			}
		}
		return strings.Join(out, "; ")
	}
	own := find(t, mustRender(t, "datasheets.enabled=true", "datasheets.host=ds.example.com"), "Ingress", "agni-datasheets")
	if got, want := route(own), "tls ds.example.com agni-datasheets-tls; ds.example.com Prefix / -> agni-datasheets"; got != want {
		t.Errorf("the workbench on a host of its own routes %q; want %q", got, want)
	}
	shared := find(t, mustRender(t, "datasheets.enabled=true", "datasheets.sameHost=true"), "Ingress", "agni-datasheets")
	if got, want := route(shared), "tls agni.example.com agni-tls; agni.example.com Prefix /datasheets -> agni-datasheets"; got != want {
		t.Errorf("the workbench on agni's host routes %q; want %q", got, want)
	}
	if _, err := render(t, "publicURL=https://agni.example.com", "github.clientID=Iv1.example", "github.allow={org:acme}",
		"trustedProxies={10.244.0.0/16}", "datasheets.enabled=true", "datasheets.sameHost=true", "render.only={datasheets}"); err == nil || !strings.Contains(err.Error(), "set ingress.host") {
		t.Errorf("datasheets.sameHost with no ingress.host = %v; want it to ask for ingress.host", err)
	}
}

// telemetryHub.ingress routes the hub's tap and nothing else, for a local or test cluster. The
// OTLP port takes pushes, so a route to it would let anyone write numbers into every dashboard.
func TestTheHubsTapGetsARouteOnlyWhenAsked(t *testing.T) {
	for _, m := range mustRender(t, rolesSets...) {
		if m.Kind == "Ingress" && m.Metadata.Name != "agni" {
			t.Errorf("the chart routes %s without telemetryHub.ingress.enabled", m.Metadata.Name)
		}
	}
	ms := mustRender(t, append(slices.Clone(rolesSets), "render.only={hub}", "telemetryHub.ingress.enabled=true",
		"telemetryHub.ingress.annotations.nginx\\.ingress\\.kubernetes\\.io/auth-type=basic")...)
	ing := find(t, ms, "Ingress", "agni-telemetry")
	var paths []string
	for _, r := range ing.Spec.Rules {
		for _, p := range r.HTTP.Paths {
			paths = append(paths, p.PathType+" "+p.Path+" -> "+p.Backend.Service.Name+":"+p.Backend.Service.Port.Name)
		}
	}
	if want := []string{"Exact /otel/tap -> agni-telemetry:tap"}; !slices.Equal(paths, want) {
		t.Errorf("the hub's Ingress routes %v; want %v", paths, want)
	}
	if ing.Metadata.Annotations["nginx.ingress.kubernetes.io/auth-type"] != "basic" {
		t.Errorf("the hub's Ingress dropped telemetryHub.ingress.annotations: %v", ing.Metadata.Annotations)
	}
}

// A platform's own chart carries the ingest and hub pods into a namespace it already set up, so the
// pods take its ServiceAccount, secrets, env, volumes, labels, image and config file (agni issue
// 2375).
func TestTheChartFitsItsPodsIntoAPlatformsNamespace(t *testing.T) {
	ms := mustRender(t, append(slices.Clone(rolesSets), "render.only={ingest,hub}",
		"serviceAccount.name=platform-sa",
		"envFrom[0].secretRef.name=platform-env",
		"extraVolumes[0].name=platform-certs", "extraVolumes[0].secret.secretName=platform-certs",
		"extraVolumeMounts[0].name=platform-certs", "extraVolumeMounts[0].mountPath=/etc/platform/certs",
		"podLabels.team=hardware",
		"image.full=registry.example.com/hw/agni:v0.18.2-hw",
		"config.existing=/etc/platform/serve.yaml")...)
	if got, want := names(ms), []string{"Deployment/agni-ingest", "Deployment/agni-telemetry", "Service/agni-ingest", "Service/agni-telemetry"}; !slices.Equal(got, want) {
		t.Errorf("renders %v; want %v, with no ConfigMap for a config the image carries", got, want)
	}
	d := find(t, ms, "Deployment", "agni-ingest")
	pod := d.Spec.Template.Spec
	c := pod.Containers[0]
	if pod.ServiceAccountName != "platform-sa" {
		t.Errorf("the ingest pods run as ServiceAccount %q; want platform-sa", pod.ServiceAccountName)
	}
	if c.Image != "registry.example.com/hw/agni:v0.18.2-hw" {
		t.Errorf("the ingest pods run %q; want image.full", c.Image)
	}
	if v, _ := argValue(c.Args, "--config"); v != "/etc/platform/serve.yaml" {
		t.Errorf("the ingest pods read --config=%q; want config.existing", v)
	}
	for _, m := range c.VolumeMounts {
		if m.Name == "serve-config" {
			t.Error("the ingest pods still mount the chart's serve.yaml over config.existing")
		}
	}
	if len(c.EnvFrom) != 1 || fmt.Sprint(c.EnvFrom[0]["secretRef"]) != "map[name:platform-env]" {
		t.Errorf("the ingest pods' envFrom is %v; want platform-env", c.EnvFrom)
	}
	mounted := false
	for _, m := range c.VolumeMounts {
		mounted = mounted || (m.Name == "platform-certs" && m.MountPath == "/etc/platform/certs")
	}
	hasVolume := false
	for _, v := range pod.Volumes {
		hasVolume = hasVolume || v.Name == "platform-certs"
	}
	if !mounted || !hasVolume {
		t.Errorf("the ingest pods mount platform-certs %v and carry its volume %v; want both", mounted, hasVolume)
	}
	if d.Spec.Template.Metadata.Labels["team"] != "hardware" {
		t.Errorf("the ingest pods' labels are %v; want podLabels in them", d.Spec.Template.Metadata.Labels)
	}
	hub := find(t, ms, "Deployment", "agni-telemetry").Spec.Template.Spec.Containers[0]
	if hub.Image != "registry.example.com/hw/agni:v0.18.2-hw" {
		t.Errorf("the hub runs %q; want image.full, as agni's own pods do", hub.Image)
	}
}

func TestTheChartMakesNoServiceAccountForOneThePlatformHas(t *testing.T) {
	ms := mustRender(t, "azure.identity.clientId=abc", "serviceAccount.name=platform-sa")
	for _, m := range ms {
		if m.Kind == "ServiceAccount" {
			t.Errorf("the chart makes ServiceAccount %s beside serviceAccount.name", m.Metadata.Name)
		}
	}
	if sa := find(t, ms, "Deployment", "agni").Spec.Template.Spec.ServiceAccountName; sa != "platform-sa" {
		t.Errorf("the pods run as %q; want platform-sa", sa)
	}
}

// Both roles read one serve.yaml, and each Deployment passes its role as an argument, so a platform
// keeps one config for every pod (agni issue 2374).
func TestTheChartHandsBothRolesOneServeYAML(t *testing.T) {
	ms := mustRender(t, "ingest.enabled=true", "store=postgres://agni@db/agni", "uploads=s3://bucket/agni",
		"serve.answers_store=s3://bucket/answers", "serve.poll=5m")
	for name, role := range map[string]string{"agni": "serve", "agni-ingest": "ingest"} {
		d := find(t, ms, "Deployment", name).Spec.Template.Spec
		if v, _ := argValue(d.Containers[0].Args, "--role"); v != role {
			t.Errorf("%s's args %v pass --role=%q; want %s", name, d.Containers[0].Args, v, role)
		}
		config := ""
		for _, v := range d.Volumes {
			if v.Name == "serve-config" && v.ConfigMap != nil {
				config = v.ConfigMap.Name
			}
		}
		if config != "agni-serve" {
			t.Errorf("%s reads serve.yaml from %q; want agni-serve, the one both roles share", name, config)
		}
	}
	for _, m := range ms {
		if m.Kind == "ConfigMap" && m.Metadata.Name != "agni-serve" {
			t.Errorf("the chart writes a second config, %s", m.Metadata.Name)
		}
	}
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(find(t, ms, "ConfigMap", "agni-serve").Data["serve.yaml"]), &doc); err != nil {
		t.Fatal(err)
	}
	if _, ok := doc["role"]; ok {
		t.Errorf("serve.yaml names role %v; want each Deployment to pass its own", doc["role"])
	}
	if doc["poll"] != "5m" {
		t.Errorf("serve.yaml's poll = %v; want 5m, which the serve pods skip", doc["poll"])
	}
}

// The serve pods pass a write that reaches them on to the ingest Service, so a route that sends every
// path to them still lands writes (agni issue 2372). The ingest pods take writes themselves.
func TestTheChartsServePodsPassWritesOnToIngest(t *testing.T) {
	ms := mustRender(t, "ingest.enabled=true", "store=postgres://agni@db/agni", "uploads=s3://bucket/agni", "serve.answers_store=s3://bucket/answers")
	if v, _ := argValue(find(t, ms, "Deployment", "agni").Spec.Template.Spec.Containers[0].Args, "--ingest-url"); v != "http://agni-ingest:80" {
		t.Errorf("the serve pods' --ingest-url = %q; want the agni-ingest Service", v)
	}
	if v, ok := argValue(find(t, ms, "Deployment", "agni-ingest").Spec.Template.Spec.Containers[0].Args, "--ingest-url"); ok {
		t.Errorf("the ingest pods pass --ingest-url=%s; want none", v)
	}
	if _, ok := argValue(find(t, mustRender(t), "Deployment", "agni").Spec.Template.Spec.Containers[0].Args, "--ingest-url"); ok {
		t.Error("a single pod with ingest off passes --ingest-url")
	}
}

// dsSets run the datasheet pods alone over a bucket corpus, as a platform that deploys the agni pods
// through its own chart pastes them into its extra objects (agni issue 2554).
var dsSets = []string{"datasheets.enabled=true", "datasheets.host=ds.example.com",
	"datasheets.corpus=s3://bucket/corpus", "store=postgres://agni@db/agni", "uploads=s3://bucket/agni",
	"render.only={datasheets}"}

// The datasheet pods take the platform's ServiceAccount, labels, env, image and secrets, as the
// ingest and hub pods do under render.only (agni issue 2554).
func TestTheChartRendersTheDatasheetPodsForAPlatform(t *testing.T) {
	ms := mustRender(t, append(slices.Clone(dsSets),
		"serviceAccount.name=platform-sa", "podLabels.team=boards",
		"datasheets.image.full=registry.example/agnids@sha256:0123",
		"envFrom[0].configMapRef.name=platform-env",
		"datasheets.connectionsKey=file:/mnt/platform/connections-key",
		"datasheets.extraVolumes[0].name=platform-secrets",
		"datasheets.extraVolumes[0].csi.driver=secrets-store.csi.k8s.io",
		"datasheets.extraVolumeMounts[0].name=platform-secrets",
		"datasheets.extraVolumeMounts[0].mountPath=/mnt/platform")...)
	if got := names(ms); slices.Contains(got, "Deployment/agni") || slices.Contains(got, "ServiceAccount/agni") {
		t.Errorf("render.only={datasheets} renders %v; want only the datasheet pieces", got)
	}
	pods := 0
	for _, name := range []string{"agni-datasheets", "agni-params"} {
		d := find(t, ms, "Deployment", name)
		pods++
		pod := d.Spec.Template
		if pod.Spec.ServiceAccountName != "platform-sa" {
			t.Errorf("%s runs as ServiceAccount %q; want platform-sa", name, pod.Spec.ServiceAccountName)
		}
		if pod.Metadata.Labels["team"] != "boards" {
			t.Errorf("%s labels %v; want podLabels' team=boards", name, pod.Metadata.Labels)
		}
		c := pod.Spec.Containers[0]
		if c.Image != "registry.example/agnids@sha256:0123" {
			t.Errorf("%s runs %s; want datasheets.image.full", name, c.Image)
		}
		if len(c.EnvFrom) != 1 {
			t.Errorf("%s envFrom = %v; want the platform's ConfigMap", name, c.EnvFrom)
		}
		mounted := false
		for _, m := range c.VolumeMounts {
			mounted = mounted || m.MountPath == "/mnt/platform"
		}
		if !mounted {
			t.Errorf("%s mounts no /mnt/platform; want the platform's secrets volume", name)
		}
		for _, v := range pod.Spec.Volumes {
			if v.Name == "secrets" {
				t.Errorf("%s mounts the chart's Secret, which a platform with its own key path may not have", name)
			}
		}
		if name == "agni-datasheets" {
			if v, _ := argValue(c.Args, "--connections-key"); v != "file:/mnt/platform/connections-key" {
				t.Errorf("the workbench reads its key from %q; want datasheets.connectionsKey", v)
			}
		}
	}
	if pods != 2 {
		t.Fatalf("checked %d datasheet pods; want the workbench and the read pods", pods)
	}

	// Without those values the pods run the chart's image and read the chart's Secret, as before.
	ms = mustRender(t, dsSets...)
	wb := find(t, ms, "Deployment", "agni-datasheets").Spec.Template.Spec
	if v, _ := argValue(wb.Containers[0].Args, "--connections-key"); v != "file:/run/secrets/agni/connections-key" {
		t.Errorf("with no connectionsKey the workbench reads its key from %q; want the chart's Secret", v)
	}
	if !strings.HasPrefix(wb.Containers[0].Image, "ghcr.io/panyam/agnids:") || wb.ServiceAccountName != "" {
		t.Errorf("with no platform values the workbench runs %s as %q; want the chart's image and the default ServiceAccount",
			wb.Containers[0].Image, wb.ServiceAccountName)
	}
	secret := false
	for _, v := range wb.Volumes {
		secret = secret || v.Name == "secrets"
	}
	if !secret {
		t.Error("with no connectionsKey the workbench mounts no chart Secret")
	}
}

// The workbench keeps pushed datasheets' pages in the parts store beside the designs' parts, so it
// takes agni's answers store when every pod can reach it: a bucket, or a folder sharedFiles mounts
// everywhere. A folder on agni's claim, which the workbench mounts read-only, is left out (agni issue
// 2577).
func TestTheWorkbenchTakesTheAnswersStoreItCanWrite(t *testing.T) {
	answersOf := func(sets ...string) (string, bool) {
		t.Helper()
		ms := mustRender(t, append(slices.Clone(dsSets), sets...)...)
		return argValue(find(t, ms, "Deployment", "agni-datasheets").Spec.Template.Spec.Containers[0].Args, "--answers-store")
	}
	if v, ok := answersOf("serve.answers_store=s3://bucket/answers"); !ok || v != "s3://bucket/answers" {
		t.Errorf("with a bucket answers store the workbench runs --answers-store=%q (%v); want the bucket", v, ok)
	}
	if v, ok := answersOf(); ok {
		t.Errorf("with no answers store the workbench runs --answers-store=%q; want none", v)
	}
	if v, ok := answersOf("serve.answers_store=file:///var/lib/agni/answers"); ok {
		t.Errorf("with the answers store on agni's claim the workbench runs --answers-store=%q; want none, since it mounts the claim read-only", v)
	}
}

// With workload identity and no ServiceAccount of the platform's, render.only={datasheets} makes the
// chart's own ServiceAccount, and the datasheet pods run as it, so a bucket corpus signs in.
func TestTheDatasheetPodsRunAsTheWorkloadIdentity(t *testing.T) {
	ms := mustRender(t, append(slices.Clone(dsSets), "azure.identity.clientId=11111111-2222-3333-4444-555555555555")...)
	find(t, ms, "ServiceAccount", "agni")
	for _, name := range []string{"agni-datasheets", "agni-params"} {
		pod := find(t, ms, "Deployment", name).Spec.Template
		if pod.Spec.ServiceAccountName != "agni" || pod.Metadata.Labels["azure.workload.identity/use"] != "true" {
			t.Errorf("%s runs as %q with labels %v; want ServiceAccount agni and the workload identity label",
				name, pod.Spec.ServiceAccountName, pod.Metadata.Labels)
		}
	}
}

// The chart serves MCP open by default, to the networks it names, and signs clients in when asked.
func TestTheChartServesMCP(t *testing.T) {
	for _, c := range []struct {
		sets               []string
		mcp, auth, network string
	}{
		{nil, "true", "none", "0.0.0.0/0"},
		{[]string{"mcp.trustedNetworks={10.0.0.0/8}"}, "true", "none", "10.0.0.0/8"},
		{[]string{"mcp.auth=oauth"}, "true", "oauth", ""},
		{[]string{"mcp.enabled=false"}, "", "", ""},
	} {
		flags := flagsOf(t, mustRender(t, c.sets...), "agni")
		for flag, want := range map[string]string{"--mcp": c.mcp, "--mcp-auth": c.auth, "--trusted-network": c.network} {
			if v, _ := argValue(flags, flag); v != want {
				t.Errorf("with %v, %s = %q; want %q", c.sets, flag, v, want)
			}
		}
	}
}

// A release that runs the datasheet pods tells agni where the workbench is, so the landing page shows
// its Datasheets card with no workbench_url written by hand (agni issue 2562). The URL is the
// workbench's base, since agnids serves its pages under /datasheets/.
func TestTheChartTellsAgniWhereTheWorkbenchIs(t *testing.T) {
	for _, tc := range []struct {
		sets []string
		want string
	}{
		{[]string{"datasheets.enabled=true", "datasheets.sameHost=true"}, "https://agni.example.com"},
		{[]string{"datasheets.enabled=true", "datasheets.host=ds.example.com"}, "https://ds.example.com"},
		{[]string{"datasheets.enabled=true", "datasheets.sameHost=true", "serve.workbench_url=https://elsewhere.example.com"}, "https://elsewhere.example.com"},
		{[]string{"datasheets.enabled=false"}, ""},
	} {
		v, _ := argValue(flagsOf(t, mustRender(t, tc.sets...), "agni"), "--workbench-url")
		if v != tc.want {
			t.Errorf("%v: --workbench-url = %q; want %q", tc.sets, v, tc.want)
		}
	}
}
