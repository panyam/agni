package deploy

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The team install (agni issue 2467) layers team.sh's values over team/values.yaml. These tests
// render the chart with exactly those two files, so a chart change that breaks the team install
// fails here rather than on kind.

// teamDeployment is the part of a rendered Deployment these tests read.
type teamDeployment struct {
	Kind     string `yaml:"kind"`
	Metadata struct {
		Name string `yaml:"name"`
	} `yaml:"metadata"`
	Spec struct {
		Replicas *int `yaml:"replicas"`
		Template struct {
			Spec struct {
				Containers []struct {
					Command      []string `yaml:"command"`
					Args         []string `yaml:"args"`
					VolumeMounts []struct {
						Name      string `yaml:"name"`
						MountPath string `yaml:"mountPath"`
					} `yaml:"volumeMounts"`
				} `yaml:"containers"`
				Volumes []struct {
					Name     string `yaml:"name"`
					HostPath *struct {
						Path string `yaml:"path"`
					} `yaml:"hostPath"`
				} `yaml:"volumes"`
			} `yaml:"spec"`
		} `yaml:"template"`
	} `yaml:"spec"`
}

// renderTeam renders the chart with the values team-up installs at version, and returns its
// Deployments by name, and every manifest for flagsOf to read.
func renderTeam(t *testing.T, version string) (map[string]teamDeployment, []manifest) {
	t.Helper()
	return renderTeamRelease(t, "values", "agni", version, t.TempDir())
}

// renderTeamRelease renders the chart as release with the values `team.sh <values>` prints, values
// or ds-values, with TEAM_DATA at dir and env added to team.sh's environment.
func renderTeamRelease(t *testing.T, values, release, version, dir string, env ...string) (map[string]teamDeployment, []manifest) {
	t.Helper()
	for _, tool := range []string{"helm", "bash", "openssl"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Fatalf("the team install's tests need %s on PATH", tool)
		}
	}
	team := exec.Command("bash", filepath.Join("team", "team.sh"), values) // #nosec G204 -- the repo's own script
	team.Env = append(append(os.Environ(), "TEAM_DATA="+dir, "AGNI_VERSION="+version, "TEAM_BLOBS="), env...)
	overlay, err := team.Output()
	if err != nil {
		t.Fatalf("team.sh %s: %v", values, err)
	}
	file := filepath.Join(dir, "values.yaml")
	if err := os.WriteFile(file, overlay, 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"template", release, filepath.FromSlash(chart)}
	if values == "values" {
		args = append(args, "-f", filepath.Join("team", "values.yaml"))
	}
	cmd := exec.Command("helm", append(args, "-f", file)...) // #nosec G204 -- fixed chart and the test's own files
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("helm template with the team's values: %v: %s", err, stderr.String())
	}
	deployments := map[string]teamDeployment{}
	var ms []manifest
	dec := yaml.NewDecoder(bytes.NewReader(out))
	for {
		var node yaml.Node
		err := dec.Decode(&node)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		var d teamDeployment
		var m manifest
		if err := node.Decode(&d); err != nil {
			t.Fatal(err)
		}
		if err := node.Decode(&m); err != nil {
			t.Fatal(err)
		}
		if d.Kind == "Deployment" {
			deployments[d.Metadata.Name] = d
		}
		if m.Kind != "" {
			ms = append(ms, m)
		}
	}
	return deployments, ms
}

func TestTheTeamInstallRunsTwoServeReplicasAndAnIngestPodWithLocalAccounts(t *testing.T) {
	ds, ms := renderTeam(t, "dev")
	serve, ok := ds["agni"]
	if !ok {
		t.Fatalf("the team install renders Deployments %v; want agni, the serve pods", keys(ds))
	}
	if serve.Spec.Replicas == nil || *serve.Spec.Replicas != 2 {
		t.Errorf("serve replicas = %v; want 2", serve.Spec.Replicas)
	}
	if _, ok := ds["agni-ingest"]; !ok {
		t.Errorf("the team install renders Deployments %v; want agni-ingest too", keys(ds))
	}
	if v, _ := argValue(flagsOf(t, ms, "agni"), "--local-accounts"); v != "true" {
		t.Errorf("--local-accounts = %q; want true, since the team install signs people in with local accounts", v)
	}
}

// A dev install runs the binary and web assets team-reload builds into /team/dev on the node, in
// every agni pod, so a reload reaches serve and ingest alike. A release runs its image's own.
func TestTheTeamInstallMountsTheDevBuildOnlyAtDev(t *testing.T) {
	ds, _ := renderTeam(t, "dev")
	n := 0
	for name, d := range ds {
		if !strings.HasPrefix(name, "agni") || len(d.Spec.Template.Spec.Containers) == 0 {
			continue
		}
		n++
		hostPaths := map[string]string{}
		for _, v := range d.Spec.Template.Spec.Volumes {
			if v.HostPath != nil {
				hostPaths[v.Name] = v.HostPath.Path
			}
		}
		mounts := map[string]string{}
		for _, m := range d.Spec.Template.Spec.Containers[0].VolumeMounts {
			mounts[m.MountPath] = hostPaths[m.Name]
		}
		if mounts["/usr/local/bin/agni"] != "/team/dev/agni" {
			t.Errorf("%s mounts %q at /usr/local/bin/agni; want /team/dev/agni", name, mounts["/usr/local/bin/agni"])
		}
		if mounts["/srv/agni/web"] != "/team/dev/web" {
			t.Errorf("%s mounts %q at /srv/agni/web; want /team/dev/web", name, mounts["/srv/agni/web"])
		}
	}
	if n != 2 {
		t.Fatalf("checked %d agni Deployments; want 2, serve and ingest", n)
	}

	release, _ := renderTeam(t, "v0.18.3")
	for name, d := range release {
		for _, v := range d.Spec.Template.Spec.Volumes {
			if v.HostPath != nil && strings.HasPrefix(v.HostPath.Path, "/team/dev") {
				t.Errorf("a release install's %s mounts %s; want the image's own build", name, v.HostPath.Path)
			}
		}
	}
}

func keys(ds map[string]teamDeployment) []string {
	var ks []string
	for k := range ds {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	return ks
}

// The datasheet side runs as a release of its own (agni issue 2502): two read pods of agnids params
// serve and the workbench, over the corpus in agni's namespace's Postgres (agni issue 2537). The
// workbench loads the corpus the team kept under its bucket into Postgres at its first start. At dev
// both run the agnids build_dev made, and the release renders no agni pod.
func TestTheTeamDatasheetReleaseRunsReadPodsAndTheWorkbenchOverPostgres(t *testing.T) {
	const pg = "postgres://agni@postgres.agni-team.svc:5432/agni?sslmode=disable"
	ds, _ := renderTeamRelease(t, "ds-values", "agni-ds", "dev", t.TempDir(), "TEAM_BLOBS=s3")
	if _, ok := ds["agni"]; ok {
		t.Error("the datasheet release renders agni's own Deployment")
	}
	read, ok := ds["agni-ds-params"]
	if !ok {
		t.Fatalf("the datasheet release renders no read pods; it renders %v", keys(ds))
	}
	if read.Spec.Replicas == nil || *read.Spec.Replicas != 2 {
		t.Errorf("the read pods run %v replicas; want 2", read.Spec.Replicas)
	}
	c := read.Spec.Template.Spec.Containers[0]
	if !slices.Equal(c.Args[:3], []string{"params", "serve", "--store=" + pg}) {
		t.Errorf("a read pod runs %v; want params serve over agni's Postgres", c.Args)
	}
	if !slices.Equal(c.Command, []string{"/usr/local/bin/agnids"}) || !mountsAt(c.VolumeMounts, "/usr/local/bin/agnids") {
		t.Errorf("a read pod runs %v with mounts %v; want this checkout's agnids", c.Command, c.VolumeMounts)
	}
	wb, ok := ds["agni-ds-datasheets"]
	if !ok {
		t.Fatal("the datasheet release renders no workbench")
	}
	w := wb.Spec.Template.Spec.Containers[0]
	if !slices.Equal(w.Command, []string{"/usr/local/bin/agnids"}) || !mountsAt(w.VolumeMounts, "/usr/local/bin/agnids") {
		t.Errorf("the workbench runs %v with mounts %v; want this checkout's agnids", w.Command, w.VolumeMounts)
	}
	// The agni image holds no workbench page, so at dev the workbench reads this checkout's build at
	// agnids' default --web-dir, datasheet/web under the image's /srv/agni (agni issue 2528).
	if !mountsAt(w.VolumeMounts, "/srv/agni/datasheet/web") {
		t.Errorf("the workbench mounts %v; want this checkout's workbench page at /srv/agni/datasheet/web", w.VolumeMounts)
	}
	if !slices.Contains(w.Args, "--import-corpus=s3://agni/datasheets") || !slices.Contains(w.Args, "--store="+pg) || slices.ContainsFunc(w.Args, func(a string) bool { return strings.HasPrefix(a, "--corpus=") }) {
		t.Errorf("the workbench runs %v; want the corpus in agni's Postgres, loaded once from the team's bucket", w.Args)
	}
}

// The team's workbench answers under /datasheets/ on agni's own host, with agni's certificate, so
// one sign-in at https://localhost:9443 covers both (agni issue 2528).
func TestTheTeamWorkbenchSharesAgnisHost(t *testing.T) {
	_, ms := renderTeamRelease(t, "ds-values", "agni-ds", "dev", t.TempDir())
	ing := find(t, ms, "Ingress", "agni-ds-datasheets")
	var got []string
	for _, tls := range ing.Spec.TLS {
		got = append(got, "tls "+strings.Join(tls.Hosts, ",")+" "+tls.SecretName)
	}
	for _, r := range ing.Spec.Rules {
		for _, p := range r.HTTP.Paths {
			got = append(got, r.Host+" "+p.Path)
		}
	}
	if want := []string{"tls localhost agni-tls", "localhost /datasheets"}; !slices.Equal(got, want) {
		t.Errorf("the team's workbench routes %v; want %v", got, want)
	}
}

// By default the team install keeps its files in /team/blobs on the kind node, which every agni and
// datasheet pod mounts, and runs no SeaweedFS: uploads and ingest's answers are folders, under the
// chart's sharedFiles (agni issue 2546). The corpus lives in Postgres, and the workbench loads the
// folder an earlier install kept it in once (agni issue 2537).
func TestTheTeamInstallKeepsItsFilesInAFolderEveryPodMounts(t *testing.T) {
	agni, ms := renderTeamRelease(t, "values", "agni", "dev", t.TempDir())
	for flag, want := range map[string]string{"--uploads": "file:///team/blobs/uploads", "--answers-store": "file:///team/blobs/answers"} {
		if v, _ := argValue(flagsOf(t, ms, "agni"), flag); v != want {
			t.Errorf("agni runs %s=%q; want %s", flag, v, want)
		}
	}
	if v, ok := argValue(flagsOf(t, ms, "agni"), "--s3-endpoint"); ok {
		t.Errorf("agni runs --s3-endpoint=%q with no bucket", v)
	}
	for _, name := range []string{"agni", "agni-ingest"} {
		if !mountsAt(agni[name].Spec.Template.Spec.Containers[0].VolumeMounts, "/team/blobs") {
			t.Errorf("%s does not mount /team/blobs", name)
		}
	}
	ds, _ := renderTeamRelease(t, "ds-values", "agni-ds", "dev", t.TempDir())
	w := ds["agni-ds-datasheets"].Spec.Template.Spec.Containers[0]
	if !mountsAt(w.VolumeMounts, "/team/blobs") || !slices.Contains(w.Args, "--import-corpus=file:///team/blobs/datasheets") {
		t.Errorf("the workbench runs %v with mounts %v; want /team/blobs mounted and the old corpus folder loaded once", w.Args, w.VolumeMounts)
	}
	if read := ds["agni-ds-params"]; read.Spec.Replicas == nil || *read.Spec.Replicas != 2 {
		t.Errorf("the read pods run %v replicas; want 2", read.Spec.Replicas)
	}
	_, bucket := renderTeamRelease(t, "values", "agni", "dev", t.TempDir(), "TEAM_BLOBS=s3")
	if v, _ := argValue(flagsOf(t, bucket, "agni"), "--uploads"); v != "s3://agni/uploads" {
		t.Errorf("with TEAM_BLOBS=s3 agni runs --uploads=%q; want the bucket (the control)", v)
	}
}

// agni's pods read the datasheet release's corpus once the datasheet side is up, and none before,
// since agni serve refuses to start over a corpus it can't reach.
func TestTheTeamAgniReleaseReadsTheCorpusOnceTheDatasheetSideIsUp(t *testing.T) {
	dir := t.TempDir()
	_, ms := renderTeamRelease(t, "values", "agni", "dev", dir)
	if v, ok := argValue(flagsOf(t, ms, "agni"), "--datasheets"); ok {
		t.Errorf("with no datasheet side agni reads --datasheets=%q; want none", v)
	}
	if err := os.MkdirAll(filepath.Join(dir, "state"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "state", "ds.on"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, ms = renderTeamRelease(t, "values", "agni", "dev", dir)
	if v, _ := argValue(flagsOf(t, ms, "agni"), "--datasheets"); v != "http://agni-ds-params.agni-team-ds.svc:8090" {
		t.Errorf("with the datasheet side up agni reads --datasheets=%q; want the datasheet release's read pods", v)
	}
}

// The landing page's Datasheets card opens the workbench, which the datasheet release runs on agni's
// host, so agni's release names that host once the datasheet side is up, and none before (agni
// issue 2562). Both serve keys print in one serve: section, beside the folder mode's.
func TestTheTeamAgniReleaseLinksTheWorkbenchOnceTheDatasheetSideIsUp(t *testing.T) {
	dir := t.TempDir()
	_, ms := renderTeamRelease(t, "values", "agni", "dev", dir)
	if v, ok := argValue(flagsOf(t, ms, "agni"), "--workbench-url"); ok {
		t.Errorf("with no datasheet side agni links the workbench at %q; want no link", v)
	}
	if err := os.MkdirAll(filepath.Join(dir, "state"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "state", "ds.on"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, ms = renderTeamRelease(t, "values", "agni", "dev", dir, "TEAM_BLOBS=folder")
	flags := flagsOf(t, ms, "agni")
	if v, _ := argValue(flags, "--workbench-url"); v != "https://localhost:9443" {
		t.Errorf("with the datasheet side up agni links the workbench at %q; want https://localhost:9443, agni's own host", v)
	}
	if v, _ := argValue(flags, "--answers-store"); v != "file:///team/blobs/answers" {
		t.Errorf("--answers-store = %q; want file:///team/blobs/answers, so the folder mode's serve keys survive beside the workbench's", v)
	}
}

func mountsAt(mounts []struct {
	Name      string `yaml:"name"`
	MountPath string `yaml:"mountPath"`
}, path string) bool {
	for _, m := range mounts {
		if m.MountPath == path {
			return true
		}
	}
	return false
}

// An install whose database was filled with its files in one place refuses to come up with them in
// the other, before it builds anything, since its designs' files would be missing and every agni pod
// would crash rebuilding them (agni issue 2549). The refusal names both ways out. With the same mode,
// or no record, it goes on, which here stops at a cluster this test does not have.
func TestTeamUpRefusesToSwitchWhereTheFilesLive(t *testing.T) {
	up := func(recorded, blobs string) (string, error) {
		dir := t.TempDir()
		if recorded != "" {
			if err := os.MkdirAll(filepath.Join(dir, "state"), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "state", "blobs.mode"), []byte(recorded+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		// A CI runner has make, docker and go in /usr/bin, so stubs that fail stand first on PATH, and an
		// up that gets past the check stops at once instead of building the image.
		stubs := t.TempDir()
		for _, name := range []string{"make", "docker", "kind", "kubectl", "go", "helm"} {
			if err := os.WriteFile(filepath.Join(stubs, name), []byte("#!/bin/sh\nexit 1\n"), 0o700); err != nil { // #nosec G306 -- a test stub
				t.Fatal(err)
			}
		}
		cmd := exec.Command("bash", filepath.Join("team", "team.sh"), "up") // #nosec G204 -- the repo's own script
		cmd.Env = []string{"HOME=" + t.TempDir(), "PATH=" + stubs + ":/usr/bin:/bin", "TEAM_DATA=" + dir, "TEAM_BLOBS=" + blobs, "TEAM_CLUSTER=agni-team-test-none"}
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	out, err := up("s3", "folder")
	if err == nil || !strings.Contains(out, "make team-reset") || !strings.Contains(out, "TEAM_BLOBS=s3") {
		t.Errorf("up in folder mode over a bucket-filled database = %v:\n%s\nwant a refusal naming team-reset and TEAM_BLOBS=s3", err, out)
	}
	if strings.Contains(out, "== the image") {
		t.Errorf("the refusal came after up started building:\n%s", out)
	}
	for _, c := range []struct{ recorded, blobs string }{{"folder", "folder"}, {"", "folder"}} {
		if out, _ := up(c.recorded, c.blobs); strings.Contains(out, "make team-reset") || !strings.Contains(out, "== the image") {
			t.Errorf("recorded %q, TEAM_BLOBS=%s: up refused or stopped before the image:\n%s", c.recorded, c.blobs, out)
		}
	}
}
