package main

import (
	"strings"
	"testing"
)

// azureFlags lists the flags an azure: section can set, read back after a config is applied.
var azureFlags = []string{
	"azure-client-id", "azblob-endpoint", "azure-event-secret", "uploads", "answers-store", "store",
	"oidc-issuer", "oidc-client-id", "oidc-client-secret", "oidc-allow", "oidc-label",
	"oidc-allow-unverified-email",
}

func flagsOf(t *testing.T, yml string) map[string]string {
	t.Helper()
	cmd, _, err := configured(t, yml)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range azureFlags {
		got[f] = flagString(t, cmd, f)
	}
	return got
}

// An azure: section sets the same flags as the flat config it stands for (agni issue 2267).
func TestAnAzureSectionSetsTheFlagsOfItsFlatConfig(t *testing.T) {
	for _, tc := range []struct{ name, azure, flat string }{
		{"entra", `
azure:
  tenant: contoso.onmicrosoft.com
  identity: {client_id: 11111111-2222-3333-4444-555555555555}
  storage:
    account: contosoboards
    uploads: agni/uploads
    answers: agni/answers
    event_secret: file:/run/secrets/agni/azure-event-secret
  postgres: {host: contoso-pg.postgres.database.azure.com, database: agni, role: agni-app, schema: agni}
  signin: {client_id: app-1, client_secret: env:AGNI_OIDC_SECRET, allow: [group:g-1, domain:contoso.com], label: Contoso}
`, `
azure_client_id: 11111111-2222-3333-4444-555555555555
uploads: azblob://contosoboards/agni/uploads
answers_store: azblob://contosoboards/agni/answers
azure_event_secret: file:/run/secrets/agni/azure-event-secret
store: postgres://agni-app@contoso-pg.postgres.database.azure.com/agni?azure_auth=entra&search_path=agni&sslmode=require
oidc:
  issuer: https://login.microsoftonline.com/contoso.onmicrosoft.com/v2.0
  client_id: app-1
  client_secret: env:AGNI_OIDC_SECRET
  allow: [group:g-1, domain:contoso.com]
  label: Contoso
`},
		{"a local stand-in", `
azure:
  storage: {account: devstoreaccount1, endpoint: "http://azurite:10000/{account}", uploads: agni/uploads}
  postgres: {host: postgres, port: "5432", database: agni, role: agni, auth: password, sslmode: disable}
  signin: {issuer: "https://entra.test/t1/v2.0", client_id: agni-exercise, allow: [group:g-1], allow_unverified_email: true}
`, `
azblob_endpoint: "http://azurite:10000/{account}"
uploads: azblob://devstoreaccount1/agni/uploads
store: postgres://agni@postgres:5432/agni?sslmode=disable
oidc_issuer: https://entra.test/t1/v2.0
oidc_client_id: agni-exercise
oidc_allow: [group:g-1]
oidc_allow_unverified_email: true
`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, want := flagsOf(t, tc.azure), flagsOf(t, tc.flat)
			for _, f := range azureFlags {
				if got[f] != want[f] {
					t.Errorf("--%s = %q; the flat config sets %q", f, got[f], want[f])
				}
			}
			if want["uploads"] == "" {
				t.Fatal("the flat config set no --uploads, so the comparison checks nothing")
			}
		})
	}
}

// A mistake in an azure: section is refused before the server listens, by the key's path.
func TestAnAzureSectionRefusesByTheKeysPath(t *testing.T) {
	for _, tc := range []struct{ yml, want string }{
		{"azure:\n  storage: {account: a, answer: agni/answers}\n", "azure.storage.answer: there is no such key"},
		{"azure:\n  storage: {account: a, designs: [{name: b, contianer: d}]}\n", "azure.storage.designs[0].contianer"},
		{"azure:\n  storage: {uploads: agni/uploads}\n", "azure.storage.uploads: set azure.storage.account"},
		{"azure:\n  storage: {account: a, answers: /}\n", "azure.storage.answers: write it as <container>/<prefix>"},
		{"azure:\n  postgres: {host: h, database: agni}\n", "azure.postgres.role"},
		{"azure:\n  postgres: {host: h, database: agni, role: r, auth: key}\n", "azure.postgres.auth"},
		{"azure:\n  signin: {client_id: app, allow: [group:g]}\n", "set azure.tenant"},
		{"uploads: file:///srv/files\nazure:\n  storage: {account: a, uploads: agni/uploads}\n", "azure.storage.uploads and uploads both set --uploads"},
	} {
		_, _, err := configured(t, tc.yml)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: err = %v; want it to say %q", tc.yml, err, tc.want)
		}
	}
}

// A typed flag still wins over what the azure: section sets.
func TestAnAzureSectionLosesToATypedFlag(t *testing.T) {
	cmd, _, err := configured(t, "azure:\n  storage: {account: a, uploads: agni/uploads}\n", "--uploads", "file:///typed")
	if err != nil {
		t.Fatal(err)
	}
	if got := flagString(t, cmd, "uploads"); got != "file:///typed" {
		t.Errorf("--uploads = %q; want the typed file:///typed", got)
	}
}

// --azure-client-id sets AZURE_CLIENT_ID, and refuses one the environment already set otherwise.
func TestAzureClientIDSetsTheEnvironmentOrRefusesAnother(t *testing.T) {
	t.Setenv("AZURE_CLIENT_ID", "")
	if err := useAzureClientID("id-1"); err != nil {
		t.Fatal(err)
	}
	if err := useAzureClientID("id-1"); err != nil {
		t.Errorf("the same id again: %v", err)
	}
	if err := useAzureClientID("id-2"); err == nil || !strings.Contains(err.Error(), "already id-1") {
		t.Errorf("a different id: err = %v; want it refused", err)
	}
}

// Each of storage.designs becomes a bootstrap mount over its container, beside any the file's
// bootstrap: holds, and the server ingests what lands in it.
func TestAnAzureSectionMountsAndIngestsEachDesignContainer(t *testing.T) {
	cmd, plan, err := configured(t, `
azure:
  storage:
    account: contosoboards
    uploads: agni/uploads
    designs:
      - {name: boards, container: designs}
      - {name: archive, container: designs, prefix: /old/}
bootstrap:
  mounts:
    - {id: lib, source: azblob://contosoboards/lib}
`)
	if err != nil {
		t.Fatal(err)
	}
	if got := flagString(t, cmd, "ingest-mount"); got != "[boards,archive]" {
		t.Errorf("--ingest-mount = %s; want [boards,archive]", got)
	}
	var got []string
	for _, m := range plan.Mounts {
		got = append(got, m.ID+"="+m.Source)
	}
	want := "lib=azblob://contosoboards/lib boards=azblob://contosoboards/designs archive=azblob://contosoboards/designs/old"
	if strings.Join(got, " ") != want {
		t.Errorf("mounts = %s; want %s", strings.Join(got, " "), want)
	}

	for _, tc := range []struct{ yml, want string }{
		{"ingest_mount: [x]\nazure:\n  storage: {account: a, designs: [{name: b, container: d}]}\n", "azure.storage.designs and ingest_mount both set --ingest-mount"},
		{"azure:\n  storage: {account: a, designs: [{name: b, container: d}]}\nbootstrap:\n  mounts: [{id: b, source: azblob://a/e}]\n", "names the mount b, which bootstrap.mounts holds too"},
		{"azure:\n  storage: {account: a, designs: [{name: b}]}\n", "azure.storage.designs[0]: set name"},
	} {
		if _, _, err := configured(t, tc.yml); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: err = %v; want it to say %q", tc.yml, err, tc.want)
		}
	}
}
