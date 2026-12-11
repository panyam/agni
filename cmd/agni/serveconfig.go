package main

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"

	"github.com/panyam/agni/internal/azurecfg"
	"github.com/panyam/agni/internal/flagfile"
	"github.com/panyam/agni/internal/grants"
	"github.com/panyam/agni/service"
)

// applyServeConfig sets serve's flags from the --config file at path (agni issue 1853), and returns
// the bootstrap plan when the file holds one inline. A flag typed on the command line wins. A
// `bootstrap:` that is a string names a file, as --bootstrap does. An unknown key, or a value its
// flag refuses, stops the server before it listens. An `access:` list sets --grant, one value per
// entry, unless --grant was typed (agni issue 1889). An `azure:` section sets the flags it stands
// for, and a key of the file's that sets one of them too is refused (agni issue 2267). On --role
// serve, from the flag or the file, the file's ingest-only keys are skipped with one note, so one
// file starts every role (agni issue 2374). The same settings typed as flags are still refused.
func applyServeConfig(cmd *cobra.Command, path string) (*service.BootstrapPlan, error) {
	if path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(path) // #nosec G304 -- the operator names the file in --config, as they name --tls-cert
	if err != nil {
		return nil, fmt.Errorf("--config: %w", err)
	}
	entries, err := flagfile.Parse(b, "bootstrap", "access", "azure")
	if err != nil {
		return nil, fmt.Errorf("--config %s: %w", path, err)
	}
	entries, azureMounts, err := azurecfg.Apply(entries)
	if err != nil {
		return nil, fmt.Errorf("--config %s: %w", path, err)
	}
	local := cmd.LocalFlags()
	typed := map[string]bool{}
	cmd.Flags().VisitAll(func(f *pflag.Flag) { typed[f.Name] = f.Changed })
	var plan *service.BootstrapPlan
	var access *flagfile.Entry
	for i, e := range entries {
		switch {
		case e.Flag == "access":
			access = &entries[i]
			continue
		case e.Flag == "grant" && slices.ContainsFunc(entries, func(o flagfile.Entry) bool { return o.Flag == "access" }):
			return nil, fmt.Errorf("--config %s: %s and access both set --grant; keep one", path, e.Key)
		case e.Flag == "config" || e.Flag == "help":
			return nil, fmt.Errorf("--config %s: %s: there is no flag --%s", path, e.Key, e.Flag)
		case local.Lookup(e.Flag) == nil && cmd.Flags().Lookup(e.Flag) != nil:
			return nil, fmt.Errorf("--config %s: %s: --%s is read before the file, so give it as a flag or in agni.yaml", path, e.Key, e.Flag)
		case e.Raw == nil || cmd.Flags().Changed(e.Flag):
			continue
		case e.Raw.Kind == yaml.ScalarNode:
			if err := local.Set(e.Flag, e.Raw.Value); err != nil {
				return nil, fmt.Errorf("--config %s: %s: %w", path, e.Key, err)
			}
		default:
			inline, err := yaml.Marshal(e.Raw)
			if err != nil {
				return nil, fmt.Errorf("--config %s: %s: %w", path, e.Key, err)
			}
			if plan, err = service.ParseBootstrap(inline); err != nil {
				return nil, fmt.Errorf("--config %s: %s: %w", path, e.Key, err)
			}
		}
	}
	if access != nil && !cmd.Flags().Changed("grant") && !cmd.Flags().Changed("grant-write") {
		reads, writes, err := grants.Access(access.Raw)
		if err != nil {
			return nil, fmt.Errorf("--config %s: %w", path, err)
		}
		for _, set := range []struct {
			flag string
			vs   []string
		}{{"grant", reads}, {"grant-write", writes}} {
			for _, g := range set.vs {
				if err := local.Set(set.flag, g); err != nil {
					return nil, fmt.Errorf("--config %s: %s: %w", path, access.Key, err)
				}
			}
		}
	}
	entries = slices.DeleteFunc(entries, func(e flagfile.Entry) bool { return e.Flag == "access" })
	if err := flagfile.Apply(local, entries); err != nil {
		return nil, fmt.Errorf("--config %s: %w", path, err)
	}
	if local.Lookup("role").Value.String() == roleServe {
		skipped, err := skipIngestKeys(local, entries, typed)
		if err != nil {
			return nil, fmt.Errorf("--config %s: %w", path, err)
		}
		if len(skipped) > 0 {
			fmt.Fprintf(cmd.ErrOrStderr(), "note: --role serve skips %s from --config %s; they belong on the ingest role\n", strings.Join(skipped, ", "), path)
		}
		return nil, nil
	}
	if plan, err = withMounts(plan, azureMounts); err != nil {
		return nil, fmt.Errorf("--config %s: %w", path, err)
	}
	return plan, nil
}

// withMounts adds the azure: section's design containers to plan, making one if there is none. A
// mount id the plan already holds is refused, since the two would name different sources.
func withMounts(plan *service.BootstrapPlan, mounts []service.BootstrapMount) (*service.BootstrapPlan, error) {
	if len(mounts) == 0 {
		return plan, nil
	}
	if plan == nil {
		plan = &service.BootstrapPlan{}
	}
	for _, m := range mounts {
		if slices.ContainsFunc(plan.Mounts, func(o service.BootstrapMount) bool { return o.ID == m.ID }) {
			return nil, fmt.Errorf("azure.storage.designs names the mount %s, which bootstrap.mounts holds too; keep one", m.ID)
		}
		plan.Mounts = append(plan.Mounts, m)
	}
	return plan, nil
}

// ingestOnly are serve's flags that start writes: following, ingesting, bootstrapping and the
// webhooks. --role serve takes none of them (agni issue 2331).
var ingestOnly = []string{"ingest-mount", "poll", "bootstrap", "github-webhook-secret", "msgraph-client-state", "azure-event-secret"}

// skipIngestKeys puts back each ingest-only flag the file set, skipping one typed on the command
// line, and returns the keys it put back in file order. The file's inline bootstrap and its azure:
// design containers go with them, since the caller drops the plan.
func skipIngestKeys(local *pflag.FlagSet, entries []flagfile.Entry, typed map[string]bool) ([]string, error) {
	var skipped []string
	for _, e := range entries {
		if !slices.Contains(ingestOnly, e.Flag) || typed[e.Flag] {
			continue
		}
		f := local.Lookup(e.Flag)
		if sv, ok := f.Value.(pflag.SliceValue); ok {
			if err := sv.Replace(nil); err != nil {
				return nil, fmt.Errorf("%s: %w", e.Key, err)
			}
		} else if err := f.Value.Set(f.DefValue); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Key, err)
		}
		f.Changed = false
		skipped = append(skipped, e.Key)
	}
	return skipped, nil
}
