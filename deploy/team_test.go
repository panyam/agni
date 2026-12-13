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
	for _, tool := range []string{"helm", "bash", "openssl"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Fatalf("the team install's tests need %s on PATH", tool)
		}
	}
	dir := t.TempDir()
	team := exec.Command("bash", filepath.Join("team", "team.sh"), "values") // #nosec G204 -- the repo's own script
	team.Env = append(os.Environ(), "TEAM_DATA="+dir, "AGNI_VERSION="+version)
	overlay, err := team.Output()
	if err != nil {
		t.Fatalf("team.sh values: %v", err)
	}
	file := filepath.Join(dir, "values.yaml")
	if err := os.WriteFile(file, overlay, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("helm", "template", "agni", filepath.FromSlash(chart), // #nosec G204 -- fixed chart and the test's own files
		"-f", filepath.Join("team", "values.yaml"), "-f", file)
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
