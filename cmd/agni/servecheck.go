package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"

	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/service"
)

// serveCheck is what agni serve --check reaches: the settings serve would open at start, after
// the --config file and any azure: section are applied.
type serveCheck struct {
	store, uploads, answers string
	mounts                  []service.BootstrapMount
	issuer                  string
	opts                    []storeurl.Option
	client                  *http.Client
	// warnings are what the settings themselves say, such as a deprecated key, ahead of the checks
	// (agni issue 2376). strict fails the check on any.
	warnings []string
	strict   bool
}

// configWarnings names each deprecated flag set, by the command line or the --config file, with its
// replacement, and each key the --config file set that the role skips (agni issue 2376).
func configWarnings(cmd *cobra.Command, skipped []string) []string {
	var out []string
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		if f.Changed && f.Deprecated != "" {
			out = append(out, fmt.Sprintf("--%s is deprecated: %s", f.Name, f.Deprecated))
		}
	})
	for _, k := range skipped {
		out = append(out, fmt.Sprintf("--role serve skips %s from --config; it belongs on the ingest role", k))
	}
	return out
}

// checkTimeout bounds each check, so an unreachable host fails its line rather than hanging.
const checkTimeout = 20 * time.Second

// run reaches each thing c names and writes a line for each to w: ok, FAIL with the error, or skip
// when there is nothing to reach. It returns an error naming how many failed, so the command exits
// 1, and reads no design (agni issue 2269).
func (c serveCheck) run(ctx context.Context, w io.Writer) error {
	type check struct {
		name, what string
		do         func(context.Context) error
	}
	var checks []check
	if c.store != "" {
		checks = append(checks, check{"store", redactURL(c.store), func(ctx context.Context) error {
			return storeurl.PingStore(ctx, c.store, c.opts...)
		}})
	}
	for _, b := range []struct{ name, flag, url string }{{"uploads", "--uploads", c.uploads}, {"answers", "--answers-store", c.answers}} {
		if b.url != "" {
			checks = append(checks, check{b.name, b.url, func(ctx context.Context) error {
				return storeurl.ProbeBucket(ctx, b.flag, b.url, c.opts...)
			}})
		}
	}
	if dir, held, max, free, err := storeurl.UploadsCacheUse(c.uploads, c.opts...); c.uploads != "" && !errors.Is(err, storeurl.ErrNotChecked) {
		what := fmt.Sprintf("%s: %s held, %s", dir, bytesOf(held), limitOf(max))
		if free >= 0 {
			what += fmt.Sprintf(", %s free", bytesOf(free))
		}
		checks = append(checks, check{"uploads cache", what, func(context.Context) error {
			switch {
			case err != nil:
				return err
			case max > 0 && free >= 0 && free < max-held:
				return fmt.Errorf("the volume has %s free, less than the %s the cache may still grow by; lower --cache-uploads-max-bytes or grow the volume", bytesOf(free), bytesOf(max-held))
			}
			return nil
		}})
	}
	for _, m := range c.mounts {
		checks = append(checks, check{"mount " + m.ID, m.Source, func(ctx context.Context) error {
			if m.Connection != "" {
				return storeurl.NotChecked("it signs as the connection " + m.Connection + ", which the server reads from its store at start")
			}
			return storeurl.CheckSource(ctx, m.Source, c.opts...)
		}})
	}
	if c.issuer != "" {
		checks = append(checks, check{"issuer", c.issuer, func(ctx context.Context) error {
			return checkIssuer(ctx, c.client, c.issuer)
		}})
	}
	if scope := c.identityScope(); scope != "" {
		checks = append(checks, check{"identity", "a token for " + scope, func(ctx context.Context) error {
			cred, err := azidentity.NewDefaultAzureCredential(nil)
			if err != nil {
				return err
			}
			_, err = cred.GetToken(ctx, policy.TokenRequestOptions{Scopes: []string{scope}})
			return err
		}})
	}
	for _, msg := range c.warnings {
		fmt.Fprintf(w, "WARN  %s\n", msg)
	}
	failed := 0
	for _, ch := range checks {
		cctx, cancel := context.WithTimeout(ctx, checkTimeout)
		err := ch.do(cctx)
		cancel()
		switch {
		case errors.Is(err, storeurl.ErrNotChecked):
			fmt.Fprintf(w, "skip  %-14s %s: %v\n", ch.name, ch.what, err)
		case err != nil:
			failed++
			fmt.Fprintf(w, "FAIL  %-14s %s: %v\n", ch.name, ch.what, err)
		default:
			fmt.Fprintf(w, "ok    %-14s %s\n", ch.name, ch.what)
		}
	}
	if failed > 0 {
		return fmt.Errorf("--check: %d of %d checks failed", failed, len(checks))
	}
	if c.strict && len(c.warnings) > 0 {
		return fmt.Errorf("--check --strict: the settings gave %d warnings", len(c.warnings))
	}
	fmt.Fprintf(w, "--check: all %d checks passed\n", len(checks))
	return nil
}

// identityScope is the scope to fetch a token for when the server signs in to Azure as its
// identity: Blob Storage when a container is azblob:// and no AZURE_STORAGE_KEY signs it, else the
// Postgres scope when the store signs in with Entra. "" needs no identity.
func (c serveCheck) identityScope() string {
	azblob := strings.HasPrefix(c.uploads, "azblob://") || strings.HasPrefix(c.answers, "azblob://")
	for _, m := range c.mounts {
		azblob = azblob || strings.HasPrefix(m.Source, "azblob://")
	}
	if azblob && os.Getenv("AZURE_STORAGE_KEY") == "" {
		return "https://storage.azure.com/.default"
	}
	if strings.Contains(c.store, "azure_auth=entra") {
		return "https://ossrdbms-aad.database.windows.net/.default"
	}
	return ""
}

// checkIssuer reads issuer's discovery document and checks that it names issuer, as sign-in does
// at start.
func checkIssuer(ctx context.Context, client *http.Client, issuer string) error {
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(issuer, "/")+"/.well-known/openid-configuration", nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("discovery answered %s", resp.Status)
	}
	var doc struct {
		Issuer string `json:"issuer"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&doc); err != nil {
		return fmt.Errorf("discovery: %w", err)
	}
	if strings.TrimSuffix(doc.Issuer, "/") != strings.TrimSuffix(issuer, "/") {
		return fmt.Errorf("discovery names the issuer %q", doc.Issuer)
	}
	return nil
}

// redactURL is u with any password replaced, for a check's line.
func redactURL(u string) string {
	if p, err := url.Parse(u); err == nil {
		return p.Redacted()
	}
	return u
}

// bytesOf is n bytes as a reader would write it, such as 1.5 GiB.
func bytesOf(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

// limitOf says the cache's bound, or that it has none.
func limitOf(max int64) string {
	if max <= 0 {
		return "no limit"
	}
	return "limit " + bytesOf(max)
}
