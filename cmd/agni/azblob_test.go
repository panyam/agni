package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	sdk "github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/container"
	"github.com/panyam/goapplib/storage/connections"
	"github.com/panyam/goapplib/storage/drivers/azblob"

	"github.com/panyam/agni/internal/authgate"
	"github.com/panyam/agni/internal/storeurl"
)

// Azurite's well-known account and key.
const (
	azuriteAccount = "devstoreaccount1"
	azuriteKey     = "Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw=="
)

// azurite returns the endpoint template of the Azurite a test runs against, from AZURITE_BLOB_URL,
// and a client signed with the account's key to seed it. `make test-azurite` starts Azurite and
// sets it, and CI runs that target. Without it the test is skipped.
func azurite(t *testing.T) (string, *sdk.Client) {
	t.Helper()
	endpoint := os.Getenv("AZURITE_BLOB_URL")
	if endpoint == "" {
		t.Skip("AZURITE_BLOB_URL is unset; run make test-azurite")
	}
	c, err := azblob.NewClient(azuriteAccount, azblob.SharedKey{Account: azuriteAccount, Key: azuriteKey}, azblob.WithEndpoint(endpoint))
	if err != nil {
		t.Fatal(err)
	}
	return endpoint, c
}

// newBlobContainer makes a container with a fresh name, public when public is set.
func newBlobContainer(t *testing.T, c *sdk.Client, public bool) string {
	t.Helper()
	raw := make([]byte, 6)
	_, _ = rand.Read(raw)
	name := "c" + hex.EncodeToString(raw)
	opts := &sdk.CreateContainerOptions{}
	if public {
		a := container.PublicAccessTypeContainer
		opts.Access = &a
	}
	if _, err := c.CreateContainer(context.Background(), name, opts); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = c.DeleteContainer(context.Background(), name, nil) })
	return name
}

func putBlob(t *testing.T, c *sdk.Client, containerName, name string, b []byte) {
	t.Helper()
	if _, err := c.UploadBuffer(context.Background(), containerName, name, b, nil); err != nil {
		t.Fatal(err)
	}
}

// A design linked from an Azure Blob Storage container checks as its folder does, and a sync after
// one blob changes fetches that file alone (agni issue 1910). The container has public access, since
// Azurite signs a bearer token only over https. An Entra connection's token is tested in goapplib.
func TestADesignLinkedFromABlobContainerChecksAsItsFolder(t *testing.T) {
	endpoint, c := azurite(t)
	sheets := jetsonSheets(t)
	name := newBlobContainer(t, c, true)
	folder := t.TempDir()
	for n, b := range sheets {
		putBlob(t, c, name, "jetson/"+n, b)
		if err := os.WriteFile(filepath.Join(folder, n), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	url := serveViewer(t, viewerOpts{store: testStore(t, filepath.Join(dir, "store")), uploadsDir: filepath.Join(dir, "uploads"), azblobEndpoint: endpoint})
	must := func(out string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return out
	}
	out := must(runMounts(t, "add", "bb", "azblob://"+azuriteAccount+"/"+name+"/jetson", "--remote", url))
	if !strings.Contains(out, "bb\tazblob\t") {
		t.Fatalf("mounts add = %q; want an azblob mount", out)
	}
	must(runDesigns(t, url, "create", "bb"))
	must(runDesigns(t, url, "link", "bb", "schematic", "bb/jetson-agx-thor-baseboard.kicad_sch"))
	stored := findingKeys(t, "check", "designs/bb", "--remote", url)
	local := findingKeys(t, "check", filepath.Join(folder, "jetson-agx-thor-baseboard.kicad_sch"))
	if len(stored) == 0 || !slices.Equal(stored, local) {
		t.Fatalf("a check on the container-linked design gives %d findings, and the folder %d; want the same, and some", len(stored), len(local))
	}
	putBlob(t, c, name, "jetson/power.kicad_sch", append(sheets["power.kicad_sch"], '\n'))
	out = must(runDesigns(t, url, "sync", "bb"))
	if !strings.Contains(out, "designs/bb/artifacts/schematic\tchanged\t") || !strings.Contains(out, "fetched 1 files") {
		t.Errorf("designs sync after one blob changed = %q; want the schematic changed with one file fetched", out)
	}
}

// Uploads in a Blob Storage container outlive the local copy: a second server with an empty cache
// checks a design the first one stored (agni issue 1910). AZURE_STORAGE_KEY signs, as Azurite needs.
func TestUploadsInABlobContainerOutliveTheLocalCopy(t *testing.T) {
	endpoint, c := azurite(t)
	t.Setenv("AZURE_STORAGE_KEY", azuriteKey)
	name := newBlobContainer(t, c, false)
	folder := filepath.Join(t.TempDir(), "gateway")
	src, err := filepath.Abs(filepath.Join("..", "..", "examples", "tutorial-project", "boards", "gateway", "gateway.kicad_sch"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(folder, 0o750); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(src) // #nosec G304 -- the tutorial's board
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "gateway.kicad_sch"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	remote := "azblob://" + azuriteAccount + "/" + name + "/agni"
	serve := func(cache string) string {
		t.Helper()
		st, up, err := storeurl.Open(testStoreURL(t, filepath.Join(dir, "store")), remote,
			storeurl.WithUploadsCache(cache), storeurl.WithAzBlobEndpoint(endpoint))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { st.Close() })
		return serveViewer(t, viewerOpts{store: st, uploadsDir: up, azblobEndpoint: endpoint, uploadMaxBytes: 1 << 26})
	}
	first := serve(filepath.Join(dir, "cache-1"))
	if out, err := runDesigns(t, first, "create", "gw"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runDesigns(t, first, "replace", "gw", "schematic", folder); err != nil {
		t.Fatalf("designs replace: %v\n%s", err, out)
	}
	want := findingKeys(t, "check", "designs/gw", "--remote", first)
	if len(want) == 0 {
		t.Fatal("the design has no findings to compare")
	}
	pager := c.NewListBlobsFlatPager(name, nil)
	blobs := 0
	for pager.More() {
		page, err := pager.NextPage(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		blobs += len(page.Segment.BlobItems)
	}
	if blobs == 0 {
		t.Fatal("the container holds no blob after the put")
	}
	second := serve(filepath.Join(dir, "cache-2"))
	if got := findingKeys(t, "check", "designs/gw", "--remote", second); !slices.Equal(got, want) {
		t.Fatalf("a server with an empty cache checks designs/gw with %d findings; want the first's %d", len(got), len(want))
	}
}

// --uploads refuses an azblob:// URL that names no container, and takes one that does.
func TestUploadsNamesAContainer(t *testing.T) {
	dir := t.TempDir()
	store := testStoreURL(t, filepath.Join(dir, "store"))
	if _, _, err := storeurl.Open(store, "azblob://acct"); err == nil || !strings.Contains(err.Error(), "names no container") {
		t.Errorf("--uploads azblob://acct = %v; want it refused for naming no container", err)
	}
	cache := filepath.Join(dir, "cache")
	st, up, err := storeurl.Open(store, "azblob://acct/files/agni", storeurl.WithUploadsCache(cache))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if up != cache || st.UploadsRemote != "azblob://acct/files/agni" {
		t.Errorf("--uploads azblob:// = folder %q, remote %q; want %q and the container", up, st.UploadsRemote, cache)
	}
}

// eventGridBody is one Event Grid delivery of a BlobCreated event for blob in containerName.
func eventGridBody(containerName, blob string) []byte {
	return []byte(`[{"topic":"/subscriptions/s/resourceGroups/g/providers/Microsoft.Storage/storageAccounts/` + azuriteAccount +
		`","subject":"/blobServices/default/containers/` + containerName + `/blobs/` + blob +
		`","eventType":"Microsoft.Storage.BlobCreated","data":{"url":"http://127.0.0.1:10000/` + azuriteAccount + `/` + containerName + `/` + blob + `"}}]`)
}

// A design linked from a container moves when Event Grid says a blob under its mount changed, and a
// delivery without the server's secret moves nothing (agni issue 1910). The subscription's
// validation gets its code back.
func TestABlobMountFollowsEventGrid(t *testing.T) {
	endpoint, c := azurite(t)
	name := newBlobContainer(t, c, true)
	putBlob(t, c, name, "hw/bb.kicad_sch", []byte("(kicad_sch)"))
	putBlob(t, c, name, "hw/bb.kicad_pro", []byte("{}"))
	dir := t.TempDir()
	url := serveViewer(t, viewerOpts{store: testStore(t, filepath.Join(dir, "store")), uploadsDir: filepath.Join(dir, "uploads"),
		azblobEndpoint: endpoint, azureEventSecret: []byte("grid-secret")})
	must := func(out string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return out
	}
	must(runMounts(t, "add", "az", "azblob://"+azuriteAccount+"/"+name+"/hw", "--remote", url))
	must(runDesigns(t, url, "create", "bb"))
	must(runDesigns(t, url, "link", "bb", "schematic", "az/bb.kicad_sch"))
	before := must(runDesigns(t, url, "artifacts", "bb"))

	post := func(query string, body []byte) (int, string) {
		t.Helper()
		resp, err := http.Post(url+"/hooks/azure"+query, "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	code, body := post("?key=grid-secret", []byte(`[{"eventType":"Microsoft.EventGrid.SubscriptionValidationEvent","subject":"","data":{"validationCode":"code-123"}}]`))
	if code != http.StatusOK || !strings.Contains(body, `"validationResponse":"code-123"`) {
		t.Fatalf("the validation = %d %q; want 200 with the code", code, body)
	}

	putBlob(t, c, name, "hw/bb.kicad_sch", []byte("(kicad_sch (version 2))"))
	if code, _ := post("", eventGridBody(name, "hw/bb.kicad_sch")); code != http.StatusUnauthorized {
		t.Errorf("a delivery with no secret = %d; want 401", code)
	}
	if code, _ := post("?key=someone-else", eventGridBody(name, "hw/bb.kicad_sch")); code != http.StatusUnauthorized {
		t.Errorf("a delivery with the wrong secret = %d; want 401", code)
	}
	time.Sleep(200 * time.Millisecond)
	if now := must(runDesigns(t, url, "artifacts", "bb")); now != before {
		t.Fatalf("a refused delivery moved the design:\n%s\nwas\n%s", now, before)
	}
	if code, body := post("?key=grid-secret", eventGridBody(name, "hw/bb.kicad_sch")); code != http.StatusOK {
		t.Fatalf("Event Grid's delivery = %d %q; want 200", code, body)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		now := must(runDesigns(t, url, "artifacts", "bb"))
		if now != before {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the design never moved after Event Grid's delivery:\n%s", now)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// A person with a write grant publishes a board into a container through agni, with no role on the
// storage. The blobs land, the design that follows the folder moves, and the write is recorded with
// who made it. Someone without a grant is refused (agni issue 1910).
func TestPublishingIntoAContainerThroughAgni(t *testing.T) {
	endpoint, c := azurite(t)
	t.Setenv("AZURE_STORAGE_KEY", azuriteKey)
	name := newBlobContainer(t, c, true)
	putBlob(t, c, name, "boards/gw/gw.kicad_sch", []byte("(kicad_sch)"))
	dir := t.TempDir()
	store := filepath.Join(dir, "store")
	mint := func(who string) string {
		t.Helper()
		out, err := runCobra(t, tokenCmd(), "create", who, "--store", testStoreURL(t, store))
		if err != nil {
			t.Fatal(err)
		}
		tok, _, _ := strings.Cut(strings.TrimSpace(out), "\n")
		return tok
	}
	alice, mallory := mint("alice"), mint("mallory")
	source := "azblob://" + azuriteAccount + "/" + name + "/boards"
	url := serveViewer(t, viewerOpts{store: testStore(t, store), uploadsDir: filepath.Join(dir, "uploads"), auth: authgate.Tokens,
		azblobEndpoint: endpoint, writeGrants: []connections.SourceGrant{{Source: source, Viewers: []string{"alice"}}}})
	must := func(out string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return out
	}
	t.Setenv(envToken, alice)
	must(runMounts(t, "add", "boards", source, "--remote", url))
	must(runDesigns(t, url, "create", "gw"))
	must(runDesigns(t, url, "link", "gw", "schematic", "boards/gw/gw.kicad_sch"))
	before := must(runDesigns(t, url, "artifacts", "gw"))

	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "gw.kicad_sch"), []byte("(kicad_sch (version 2))"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(envToken, mallory)
	if out, err := runDesigns(t, url, "publish", folder, "--to", "boards/gw"); err == nil || !strings.Contains(err.Error(), "may not publish") {
		t.Fatalf("mallory, with no write grant, published: %q, %v", out, err)
	}
	t.Setenv(envToken, alice)
	out := must(runDesigns(t, url, "publish", folder, "--to", "boards/gw", "--message", "rev 2"))
	if !strings.Contains(out, "published 1 files") || !strings.Contains(out, "moved designs/gw") {
		t.Fatalf("designs publish = %q; want one file written and designs/gw moved", out)
	}
	resp, err := c.DownloadStream(context.Background(), name, "boards/gw/gw.kicad_sch", nil)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(got) != "(kicad_sch (version 2))" {
		t.Errorf("the container holds %q; want the published sheet", got)
	}
	if now := must(runDesigns(t, url, "artifacts", "gw")); now == before {
		t.Errorf("the design that follows the folder didn't move:\n%s", now)
	}
	writes := must(runMounts(t, "writes", "boards", "--remote", url))
	if !strings.Contains(writes, "alice") || !strings.Contains(writes, "rev 2") || !strings.Contains(writes, "designs/gw") || strings.Contains(writes, "mallory") {
		t.Errorf("mounts writes = %q; want alice's write of rev 2 that moved designs/gw, and no refused write", writes)
	}
}
