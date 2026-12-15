package deploy

import (
	"slices"
	"strings"
	"testing"
)

// The datasheet piece runs read pods of agnids params serve beside the workbench, over one corpus in a
// bucket (agni issue 2481). The workbench writes the corpus and keeps what it derives from a PDF in
// it too, so no pod holds a claim for it (agni issue 2516), and the agni pods read the read pods'
// Service.
func TestTheDatasheetPieceRunsReadPodsOverABucketCorpus(t *testing.T) {
	ms := mustRender(t, "datasheets.enabled=true", "datasheets.host=ds.example.com", "datasheets.corpus=s3://datasheets/corpus", "datasheets.params.replicas=2")
	read := find(t, ms, "Deployment", "agni-params")
	if read.Spec.Replicas == nil || *read.Spec.Replicas != 2 {
		t.Errorf("the read pods run %v replicas; want 2", read.Spec.Replicas)
	}
	args := read.Spec.Template.Spec.Containers[0].Args
	if !slices.Equal(args[:3], []string{"params", "serve", "s3://datasheets/corpus"}) {
		t.Errorf("a read pod runs %v; want agnids params serve over the bucket", args)
	}
	if img := read.Spec.Template.Spec.Containers[0].Image; !strings.Contains(img, "agnids") {
		t.Errorf("a read pod runs %s; want the datasheet image, since the datasheet service is agnids", img)
	}
	find(t, ms, "Service", "agni-params")
	ds := flagsOf(t, ms, "agni-datasheets")
	if v, _ := argValue(ds, "--corpus"); v != "s3://datasheets/corpus" {
		t.Errorf("the workbench writes --corpus=%q; want the bucket the read pods read", v)
	}
	if slices.Contains(names(ms), "PersistentVolumeClaim/agni-corpus") {
		t.Errorf("a bucket corpus still makes the corpus claim: %v", names(ms))
	}
	for _, v := range find(t, ms, "Deployment", "agni-datasheets").Spec.Template.Spec.Volumes {
		if v.Name == "corpus" {
			t.Error("the workbench mounts a corpus claim beside its bucket corpus")
		}
	}
	for _, name := range []string{"agni"} {
		if v, _ := argValue(flagsOf(t, ms, name), "--datasheets"); v != "http://agni-params:8090" {
			t.Errorf("%s reads --datasheets=%q; want the read pods' Service", name, v)
		}
	}
}

// Without a bucket the corpus sits on the workbench's ReadWriteOnce claim, which one node mounts, so
// one read pod shares it beside the workbench, and two are refused.
func TestOneReadPodSharesTheCorpusClaimAndTwoAreRefused(t *testing.T) {
	ms := mustRender(t, "datasheets.enabled=true", "datasheets.host=ds.example.com")
	find(t, ms, "PersistentVolumeClaim", "agni-corpus")
	read := find(t, ms, "Deployment", "agni-params").Spec.Template.Spec
	if args := read.Containers[0].Args; len(args) < 3 || args[2] != "file:///corpus" {
		t.Errorf("a read pod reads %v; want the claim's folder", args)
	}
	if read.Affinity == nil || read.Affinity.PodAffinity == nil {
		t.Error("the read pod can land on another node than the workbench's claim")
	}
	_, err := render(t, append(slices.Clone(required), "datasheets.enabled=true", "datasheets.host=ds.example.com", "datasheets.params.replicas=2")...)
	if err == nil || !strings.Contains(err.Error(), "datasheets.corpus") {
		t.Errorf("two read pods over the claim = %v; want a refusal naming datasheets.corpus", err)
	}
}

// A database store holds the corpus as records (agni issue 2537). The workbench reads and writes it
// there, and loads datasheets.corpus into it once at its first start, so an install's existing corpus
// moves with it. The read pods read the store, any number of them, and no pod holds a corpus claim.
func TestADatabaseStoreHoldsTheCorpus(t *testing.T) {
	const store = "postgres://agni@db.example.com/agni"
	ms := mustRender(t, "store="+store, "datasheets.enabled=true", "datasheets.host=ds.example.com", "datasheets.corpus=s3://datasheets/corpus", "datasheets.params.replicas=3")
	ds := flagsOf(t, ms, "agni-datasheets")
	if v, ok := argValue(ds, "--corpus"); ok {
		t.Errorf("the workbench names --corpus=%q; want the store to hold the corpus", v)
	}
	if v, _ := argValue(ds, "--store"); v != store {
		t.Errorf("the workbench reads --store=%q; want %s", v, store)
	}
	if v, _ := argValue(ds, "--import-corpus"); v != "s3://datasheets/corpus" {
		t.Errorf("the workbench imports --import-corpus=%q; want the bucket corpus it kept before", v)
	}
	read := find(t, ms, "Deployment", "agni-params")
	if args := read.Spec.Template.Spec.Containers[0].Args; !slices.Equal(args[:3], []string{"params", "serve", "--store=" + store}) {
		t.Errorf("a read pod runs %v; want agnids params serve over the store", args)
	}
	if read.Spec.Replicas == nil || *read.Spec.Replicas != 3 {
		t.Errorf("the read pods run %v replicas; want 3", read.Spec.Replicas)
	}
	if slices.Contains(names(ms), "PersistentVolumeClaim/agni-corpus") {
		t.Errorf("a store corpus still makes the corpus claim: %v", names(ms))
	}

	// With no datasheets.corpus there is nothing to import, and three read pods need no bucket.
	ms = mustRender(t, "store="+store, "datasheets.enabled=true", "datasheets.host=ds.example.com", "datasheets.params.replicas=3")
	if v, ok := argValue(flagsOf(t, ms, "agni-datasheets"), "--import-corpus"); ok {
		t.Errorf("with no corpus to move the workbench imports --import-corpus=%q", v)
	}
}

// A release that runs agni alone reads another release's read service, named by datasheets.url, as a
// team that runs one datasheet service for several installs does. params.url, the value's old name,
// still works, and datasheets.url wins when both are set (agni issue 2536). With neither, the agni
// pods read no corpus.
func TestDatasheetsURLNamesAnotherReleasesReadService(t *testing.T) {
	const there = "http://ds-params.datasheets.svc:8090"
	for name, sets := range map[string][]string{
		"datasheets.url":           {"datasheets.url=" + there},
		"params.url, the old name": {"params.url=" + there},
		"both, the new name wins":  {"datasheets.url=" + there, "params.url=http://old:8090"},
	} {
		ms := mustRender(t, sets...)
		if v, _ := argValue(flagsOf(t, ms, "agni"), "--datasheets"); v != there {
			t.Errorf("%s: agni reads --datasheets=%q; want %s", name, v, there)
		}
	}
	ms := mustRender(t)
	if v, ok := argValue(flagsOf(t, ms, "agni"), "--datasheets"); ok {
		t.Errorf("with no datasheet piece and no datasheets.url, agni reads --datasheets=%q; want none", v)
	}
	for _, m := range ms {
		if m.Metadata.Name == "agni-params" {
			t.Errorf("the chart renders %s %s with no datasheet piece", m.Kind, m.Metadata.Name)
		}
	}
}

// The read pods and the workbench push to the telemetry hub as the agni pods do (agni issue 2356).
func TestTheDatasheetPodsPushToTheTelemetryHub(t *testing.T) {
	ms := mustRender(t, "datasheets.enabled=true", "datasheets.host=ds.example.com", "telemetryHub.enabled=true")
	want := ""
	for _, e := range find(t, ms, "Deployment", "agni").Spec.Template.Spec.Containers[0].Env {
		if e.Name == "OTEL_EXPORTER_OTLP_ENDPOINT" {
			want = e.Value
		}
	}
	if want == "" {
		t.Fatal("the agni pods push to no hub, so the test shows nothing")
	}
	for _, name := range []string{"agni-params", "agni-datasheets"} {
		got := ""
		for _, e := range find(t, ms, "Deployment", name).Spec.Template.Spec.Containers[0].Env {
			if e.Name == "OTEL_EXPORTER_OTLP_ENDPOINT" {
				got = e.Value
			}
		}
		if got != want {
			t.Errorf("%s pushes to %q; want the hub, %q", name, got, want)
		}
	}
}
