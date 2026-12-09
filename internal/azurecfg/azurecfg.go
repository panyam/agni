// Package azurecfg reads serve.yaml's azure: section, a customer's whole Azure setup in one place,
// into the flags it stands for (agni issue 2267). agni serve and the Helm chart's tests both read it
// here, so the chart is held to the expansion the server runs.
package azurecfg

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/panyam/agni/internal/flagfile"
	"github.com/panyam/agni/service"
)

// azureConfig is the azure: section. Expand turns it into the flags it stands for, so nothing past
// the config reads it.
type azureConfig struct {
	// Tenant is the Entra tenant, such as contoso.onmicrosoft.com or its id. Sign-in reads its
	// issuer from it.
	Tenant   string `yaml:"tenant"`
	Identity struct {
		ClientID string `yaml:"client_id"`
	} `yaml:"identity"`
	Storage struct {
		Account     string        `yaml:"account"`
		Endpoint    string        `yaml:"endpoint"`
		Uploads     string        `yaml:"uploads"`
		Answers     string        `yaml:"answers"`
		Designs     []azureDesign `yaml:"designs"`
		EventSecret string        `yaml:"event_secret"`
	} `yaml:"storage"`
	Postgres azurePostgres `yaml:"postgres"`
	Signin   struct {
		Issuer               string   `yaml:"issuer"`
		ClientID             string   `yaml:"client_id"`
		ClientSecret         string   `yaml:"client_secret"`
		Allow                []string `yaml:"allow"`
		Label                string   `yaml:"label"`
		AllowUnverifiedEmail bool     `yaml:"allow_unverified_email"`
	} `yaml:"signin"`
}

// azurePostgres is the Azure Database for PostgreSQL server that holds the store.
type azurePostgres struct {
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	Database string `yaml:"database"`
	Role     string `yaml:"role"`
	Schema   string `yaml:"schema"`
	Auth     string `yaml:"auth"`
	SSLMode  string `yaml:"sslmode"`
}

// azureDesign is a container a customer drops designs into. It becomes a mount named Name, and
// the server ingests what lands in it.
type azureDesign struct {
	Name      string `yaml:"name"`
	Container string `yaml:"container"`
	Prefix    string `yaml:"prefix"`
}

// azureKeys lists the keys the azure: section takes, so a misspelt one is refused by its path. A
// nil value is a leaf. A one-element slice says the key holds a list of sections of that shape.
var azureKeys = keyTree{
	"tenant":   nil,
	"identity": keyTree{"client_id": nil},
	"storage": keyTree{
		"account": nil, "endpoint": nil, "uploads": nil, "answers": nil, "event_secret": nil,
		"designs": []keyTree{{"name": nil, "container": nil, "prefix": nil}},
	},
	"postgres": keyTree{
		"host": nil, "port": nil, "database": nil, "role": nil, "schema": nil, "auth": nil, "sslmode": nil,
	},
	"signin": keyTree{
		"issuer": nil, "client_id": nil, "client_secret": nil, "allow": nil, "label": nil,
		"allow_unverified_email": nil,
	},
}

type keyTree map[string]any

// checkKeys refuses a key in n that tree doesn't name, by its path from the file's top.
func checkKeys(n *yaml.Node, path string, tree keyTree) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("%s: want a section", path)
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		key := path + "." + k.Value
		sub, ok := tree[k.Value]
		if !ok {
			return fmt.Errorf("%s: there is no such key", key)
		}
		switch sub := sub.(type) {
		case keyTree:
			if err := checkKeys(v, key, sub); err != nil {
				return err
			}
		case []keyTree:
			if v.Kind != yaml.SequenceNode {
				return fmt.Errorf("%s: want a list", key)
			}
			for j, it := range v.Content {
				if err := checkKeys(it, fmt.Sprintf("%s[%d]", key, j), sub[0]); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// entraIssuer is the OIDC issuer of an Entra tenant on Azure's public cloud.
const entraIssuer = "https://login.microsoftonline.com/%s/v2.0"

// Expand reads the azure: section in n and returns the flags it stands for, keyed by the
// section's own paths for errors, and a bootstrap mount for each of storage.designs, which
// --ingest-mount names. Each container path is <container>/<prefix> in
// storage.account. postgres signs in with Entra unless auth is password, which reads PGPASSWORD
// as a postgres:// --store does. signin's issuer is the tenant's unless signin.issuer names one.
func Expand(n *yaml.Node) ([]flagfile.Entry, []service.BootstrapMount, error) {
	if err := checkKeys(n, "azure", azureKeys); err != nil {
		return nil, nil, err
	}
	var c azureConfig
	if err := n.Decode(&c); err != nil {
		return nil, nil, fmt.Errorf("azure: %w", err)
	}
	var out []flagfile.Entry
	set := func(key, flag, value string) {
		if value != "" {
			out = append(out, flagfile.Entry{Key: key, Flag: flag, Values: []string{value}})
		}
	}
	set("azure.identity.client_id", "azure-client-id", c.Identity.ClientID)

	s := c.Storage
	set("azure.storage.endpoint", "azblob-endpoint", s.Endpoint)
	set("azure.storage.event_secret", "azure-event-secret", s.EventSecret)
	for _, p := range []struct{ key, flag, path string }{
		{"azure.storage.uploads", "uploads", s.Uploads},
		{"azure.storage.answers", "answers-store", s.Answers},
	} {
		if p.path == "" {
			continue
		}
		u, err := azblobURL(s.Account, p.path)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", p.key, err)
		}
		set(p.key, p.flag, u)
	}

	if pg := c.Postgres; pg != (azurePostgres{}) {
		for _, req := range []struct{ key, v string }{{"host", pg.Host}, {"database", pg.Database}, {"role", pg.Role}} {
			if req.v == "" {
				return nil, nil, fmt.Errorf("azure.postgres.%s: set it, since the store needs it", req.key)
			}
		}
		host := pg.Host
		if pg.Port != "" {
			host += ":" + pg.Port
		}
		q := url.Values{}
		q.Set("sslmode", "require")
		if pg.SSLMode != "" {
			q.Set("sslmode", pg.SSLMode)
		}
		switch pg.Auth {
		case "", "entra":
			q.Set("azure_auth", "entra")
		case "password":
		default:
			return nil, nil, fmt.Errorf("azure.postgres.auth: takes entra or password, not %q", pg.Auth)
		}
		if pg.Schema != "" {
			q.Set("search_path", pg.Schema)
		}
		u := url.URL{Scheme: "postgres", User: url.User(pg.Role), Host: host, Path: "/" + pg.Database, RawQuery: q.Encode()}
		set("azure.postgres", "store", u.String())
	}

	if si := c.Signin; si.ClientID != "" || si.Issuer != "" || len(si.Allow) > 0 {
		issuer := si.Issuer
		if issuer == "" {
			if c.Tenant == "" {
				return nil, nil, fmt.Errorf("azure.signin: set azure.tenant, whose Entra issuer people sign in through, or azure.signin.issuer")
			}
			issuer = fmt.Sprintf(entraIssuer, url.PathEscape(c.Tenant))
		}
		set("azure.signin.issuer", "oidc-issuer", issuer)
		set("azure.signin.client_id", "oidc-client-id", si.ClientID)
		set("azure.signin.client_secret", "oidc-client-secret", si.ClientSecret)
		set("azure.signin.label", "oidc-label", si.Label)
		if len(si.Allow) > 0 {
			out = append(out, flagfile.Entry{Key: "azure.signin.allow", Flag: "oidc-allow", Values: si.Allow, List: true})
		}
		if si.AllowUnverifiedEmail {
			set("azure.signin.allow_unverified_email", "oidc-allow-unverified-email", "true")
		}
	}
	var mounts []service.BootstrapMount
	var names []string
	for i, d := range s.Designs {
		key := fmt.Sprintf("azure.storage.designs[%d]", i)
		if d.Name == "" || d.Container == "" {
			return nil, nil, fmt.Errorf("%s: set name, the mount's id, and container", key)
		}
		src, err := azblobURL(s.Account, d.Container+"/"+strings.Trim(d.Prefix, "/"))
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", key, err)
		}
		mounts = append(mounts, service.BootstrapMount{ID: d.Name, Source: src})
		names = append(names, d.Name)
	}
	if len(names) > 0 {
		out = append(out, flagfile.Entry{Key: "azure.storage.designs", Flag: "ingest-mount", Values: names, List: true})
	}
	return out, mounts, nil
}

// azblobURL is the azblob:// URL of path, <container>/<prefix>, in account.
func azblobURL(account, path string) (string, error) {
	if account == "" {
		return "", fmt.Errorf("set azure.storage.account, the storage account it is in")
	}
	path = strings.Trim(path, "/")
	if cont, _, _ := strings.Cut(path, "/"); cont == "" {
		return "", fmt.Errorf("write it as <container>/<prefix>, such as agni/uploads")
	}
	return "azblob://" + account + "/" + path, nil
}

// Apply replaces the azure: entry in entries with the flags its section stands for. A flag the
// section sets and another key also sets is refused, naming both keys, so the file says one thing. It returns the bootstrap mounts the section adds. Entries with no azure:
// entry come back as they are.
func Apply(entries []flagfile.Entry) ([]flagfile.Entry, []service.BootstrapMount, error) {
	i := slices.IndexFunc(entries, func(e flagfile.Entry) bool { return e.Flag == "azure" })
	if i < 0 {
		return entries, nil, nil
	}
	expanded, mounts, err := Expand(entries[i].Raw)
	if err != nil {
		return nil, nil, err
	}
	rest := slices.Delete(slices.Clone(entries), i, i+1)
	for _, x := range expanded {
		for _, e := range rest {
			if e.Flag == x.Flag {
				return nil, nil, fmt.Errorf("%s and %s both set --%s; keep one", x.Key, e.Key, x.Flag)
			}
		}
	}
	return append(rest, expanded...), mounts, nil
}
