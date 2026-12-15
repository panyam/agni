---
title: "Sharing a server and signing in"
description: "Run one server for a team: TLS, Kubernetes, private repos, and signing in with GitHub, your identity provider or a local account."
---

A server a team shares needs a name, TLS and a way to sign in. This page covers each, and who may
open a design linked from a private repo. [Deploying](../deploying/) installs one.

People reach a shared server in one of four ways. Each needs `--auth tokens` and a `--store`:

| Route | Suits | Server flags | Caller | Keeps a GitHub connection | From a terminal |
|---|---|---|---|---|---|
| [A pasted token](#running-a-shared-server) | a few people, or a tool | none more | the token's name | no | `AGNI_TOKEN` |
| [GitHub](#signing-in-with-github) | boards on GitHub | `--github-client-id`, `--github-allow` | `github:<login>` | yes | `agni login` |
| [An identity provider](#signing-in-through-your-identity-provider) | Entra ID, Okta, any OpenID Connect | `--oidc-issuer`, `--oidc-allow` | `oidc:<sub>` | no | `agni login --with oidc` |
| [A local account](#signing-in-with-a-local-account) | no way out of the network | `--local-accounts` | `local:<username>` | no | `agni login --with local` |

The last three mint a token that works for 30 days.

## Running a shared server

By default the server asks nobody who they are, so anyone who can reach the port sees every mount. A
shared server asks every caller for a token (agni issue 1627). The operator makes one per person or
tool, on the server's machine and `--store`. `agni token create` prints it once, and the store keeps
only its hash:

```bash
agni token create alice --store file:///srv/agni/meta
```

Then the server starts with `--auth tokens` and a certificate:

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files \
  --auth tokens --tls-cert /etc/agni/cert.pem --tls-key /etc/agni/key.pem
```

- Every call needs `Authorization: Bearer <token>`, or it is refused as `unauthenticated` in Connect,
  gRPC or gRPC-Web. HTTP/2 comes over TLS, so gRPC clients work too.
- The CLI's `--remote` sends `AGNI_TOKEN`. The client libraries take a token when they connect.
- A browser goes to `/signin` to paste a token, and the server keeps it in an HttpOnly session
  cookie. `/healthz` and the viewer's static files need no token.
- A review run records the token's name in `results.meta.created_by`.
- `GetServerInfo` lists `auth` among its features. `ListMounts` leaves each mount's `root` empty.
- `agni token ls` lists tokens, and `agni token revoke <id>` revokes one within a minute.
- Without `--tls-cert` and `--tls-key` the server starts only on localhost, with a warning, or
  [behind a proxy that ends TLS](#behind-a-proxy-that-ends-tls).

`agnids` takes the same three flags and checks the same tokens through the shared `--store` (agni
issue 1765). Without them, anyone who reaches it can write through the workbench. A browser signs in
to it at its own `/signin`. An `agni serve` whose `--datasheets` names such an `agnids` sends its own
`AGNI_TOKEN`, so make a token for the server too.

A team with its own CA hands each client the CA's file:

| Client | Takes the CA as |
|---|---|
| TypeScript on Node | `ca` |
| Rust | `connect_with_ca` |
| Java | `AgniClient.create`'s `caFile` |
| C++ | `agni::Client`'s `ca_file` |
| the CLI | `AGNI_CA_FILE`, beside the system's roots (agni issue 1800) |

On macOS `AGNI_CA_FILE` is the only way short of the Keychain, since Go there ignores `SSL_CERT_FILE`.

```bash
export AGNI_CA_FILE=/etc/agni/team-ca.pem
agni login --remote https://agni.example.com
```

### The enterprise bundle

Each release attaches `agni-enterprise-<version>.tar.gz`, a `compose.yaml` and an `env.example` that
run the shared server on one machine against your GitHub Enterprise Server (agni issue 1802). It sets
up TLS, `--auth tokens`, GitHub App sign-in, a connections key and a webhook secret.
[Deploying](../deploying/) walks an admin through it.

### Behind a proxy that ends TLS

On Kubernetes the ingress holds the certificate and passes each request to the pod as plain HTTP.
`--auth tokens` refuses to start that way, since tokens would cross the network in the clear.
`--trusted-proxy` names the proxy (agni issue 1810):

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files \
  --auth tokens --addr :8080 --trusted-proxy 10.0.0.0/8 \
  --public-url https://agni.example.com
```

- Each value is an address or a CIDR range, comma-separated or repeated.
- A request from a trusted proxy with `X-Forwarded-Proto: https`, or `Forwarded: proto=https`, counts
  as HTTPS, and its session cookie is marked Secure.
- The server ignores those headers from any other peer. The proxy must set `X-Forwarded-Proto`
  itself, as most ingress controllers do.
- Signing in with GitHub needs `--public-url`, the URL a browser reaches the proxy at.
- `agnids` takes the same flag.

### Running on Kubernetes

Each release publishes a Helm chart, `oci://ghcr.io/panyam/charts/agni` (agni issue 1803). It runs the
enterprise bundle's server behind your ingress controller and trusts it through `--trusted-proxy`.
[Deploying](../deploying/#or-start-it-with-the-helm-chart) covers the Secrets, the values and the
upgrade.

### Who can open a design linked from a private repo

Say alice and bob share a server, and the server reads the team's private board repo through a
connection. Alice can see the repo on GitHub and bob can't. With `--auth tokens`, alice opens the
design and bob is refused (agni issue 1728).

```mermaid
flowchart TB
    Q["a caller asks for a design"] --> P{"did an artifact come<br/>through a mount that<br/>reads with a connection?"}
    P -->|"no, a public repo,<br/>a server folder, an upload"| O["opens"]
    P -->|yes| A{"--auth on?"}
    A -->|no| O
    A -->|yes| G{"a --grant<br/>admits the caller?"}
    G -->|yes| O
    G -->|no| C{"GET /repos/acme/board<br/>with the caller's<br/>own connection"}
    C -->|"can read"| O
    C -->|"can't read, or<br/>no connection"| D["permission_denied"]
    C -->|"GitHub can't answer"| U["unavailable"]
```

The server asks GitHub with each person's own connection, since its own reads the repo for everyone.
A person keeps one with `--mine`. The CLI sends their token once, and the server seals it under
`--connections-key`:

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --connections-key env:AGNI_CONNECTIONS_KEY --tls-cert /etc/agni/cert.pem --tls-key /etc/agni/key.pem
AGNI_TOKEN=... agni connections add alice-gh --mine --github-token env:GITHUB_TOKEN --remote https://agni.example
```

- `--connections-key` names a 64-hex-character key, as `env:NAME` or `file:/abs/path`. The sealed
  tokens live in `usertokens/` under `--store`.
- `agni designs get` says "opens for who can read github://acme/board". GitHub's answer is kept for a
  minute.
- Each artifact records its private repo, and the record stays after an unlink or a mount delete.
- Bob gets `permission_denied`, naming the repo, for the design, a check, a snapshot or a file.
  `agni designs list` leaves it out.
- Linking an artifact from a private mount needs the same access.
- `agni mounts ls` shows bob the mount with "a private source you can't read". `ListMounts` sets
  `source_hidden` and leaves out the source, ref and commit.
- A connection reads through the server's `--github-api`, so GitHub Enterprise needs no `--base-url`.
- `agni connections rm alice-gh` deletes the connection. It doesn't revoke a pasted token at GitHub.
- Only alice sees her connection, and bob can keep an `alice-gh` too (agni issue 1778). An id the
  server's own connections use is refused. `connections/<id>` names the caller's own, else the
  server's.

`agnids` with `--auth` and agni serve's `--connections-key` checks callers the same way, and shows bob
the mount empty (agni issue 1778). It only reads the connections and never refreshes a token, so an
expired signed-in token reads as no until agni serve refreshes it. Without `--connections-key` it
serves no mount that reads through a connection.

A server without `--auth` checks nothing. It still records the private repo on each artifact, so the
check starts once `--auth` is on.

### Opening a private repo to everyone who signs in

Say carol signs in with a local account and ada through Entra. Neither holds a GitHub token, so
neither sees a design from `acme/board`. `--grant` lets the server's access to a repo stand for people
who sign in (agni issue 1889):

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --connections-key env:AGNI_CONNECTIONS_KEY --local-accounts \
  --grant 'github://acme/board=local:*,oidc:*'
```

The source is a mount's `github://` source as `agni mounts ls` spells it, matched byte for byte.

| Pattern | Admits |
|---|---|
| `*` | anyone signed in |
| `local:*`, `oidc:*`, `github:*` | anyone signed in that way |
| `local:carol`, or a name from `agni token create` | one person or token |
| `oidc:group:<id>` | a person whose OIDC groups claim listed `<id>` |
| `github:org:<org>` | a member of `<org>` at GitHub sign-in (agni issue 1896) |

- Grants are checked first. A caller a grant admits reads the repo with no call to GitHub. Anyone
  else goes on to their own connection.
- A grant opens its source alone, and still opens an unlinked design that recorded it.
- `--grant` repeats, one source each. A `serve.yaml` `access` list does the same, and `--grant` wins.
  `--grants-file` reads a file holding only an `access` list, and refuses to run beside either.
- A grant the server can't read stops the start. `--grant` needs `--auth tokens`.
- Groups and orgs are recorded on the token at sign-in. A change reaches a person at their next
  sign-in, and a removal at token expiry or `agni token revoke`. A token from `agni token create`
  matches none.
- A `github:org:` grant needs the App's Members organization permission at Read. `github:org:*`
  admits nobody. Entra sends no groups past 200.
- `agnids` takes the same `--grant` and `--grants-file` (agni issue 1895), with `--auth tokens` and
  `--connections-key`. Give it agni serve's grants, or the workbench refuses what the viewer opens.

```yaml
access:
  - source: github://acme/board
    allow: ["local:*", "oidc:group:hw", "github:org:hw"]
```

### Signing in with GitHub

With a GitHub App, people sign in with GitHub, and the server keeps their GitHub token as their own
connection (agni issue 1772). The operator registers the App first:

1. Set its callback URLs to `/signin/github/callback/` and `/connect/github/callback`.
2. Tick "Enable Device Flow" for `agni login`.
3. Give it read access to Contents and Metadata, and install it on the org's repos. A person's token
   then reads only those repos, and only the ones the person can see.

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --connections-key env:AGNI_CONNECTIONS_KEY --tls-cert /etc/agni/cert.pem --tls-key /etc/agni/key.pem \
  --public-url https://agni.example.com --github-client-id Iv1.0123456789abcdef \
  --github-client-secret env:AGNI_GITHUB_CLIENT_SECRET --github-allow org:acme
agni login --remote https://agni.example.com
```

- `/signin` leads with "Sign in with GitHub", and the token form folds under "Sign in with a token"
  (agni issue 1986).
- GitHub sends the browser back to `--public-url`, which localhost can leave out. The server checks
  `--github-allow` and sets the session cookie.
- `--github-allow` takes `org:<org>` and `user:<login>`, comma separated or repeated. Without it the
  App signs no one in and only connects GitHub for an
  [import](../deploying/#import-a-design-from-github) (agni issue 2036).
- An `org:` entry needs the App's Members organization permission at Read. Without it the server
  refuses those people and names the permission (agni issue 1841).
- `agni login` uses GitHub's device flow and keeps the token in `agni/credentials` in the config
  folder. `--remote` calls send it when `AGNI_TOKEN` isn't set.
- A pending `agni login` lives in `--store`, so any replica can finish it (agni issue 1827).
- `agni token ls` lists the token as "github sign-in". Expired tokens are deleted at start and daily.
- The GitHub token becomes the connection `github-alice`. Each sign-in replaces it, goapplib refreshes
  it through the App, and `agni connections rm github-alice` revokes it at GitHub.
- The add-mount form links a person with no connection to sign in. `ListMounts` gives that address as
  `sign_in_url`.

### Signing in through your identity provider

Say the team signs in through Entra ID or Okta, and won't install a GitHub App, or its boards aren't
on GitHub. The server signs people in through any OpenID Connect provider, alone or beside GitHub
(agni issue 1811). Register a client with redirect URI `/signin/oidc/callback/`, and turn on its
device flow if it has one.

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --tls-cert /etc/agni/cert.pem --tls-key /etc/agni/key.pem --public-url https://agni.example.com \
  --oidc-issuer https://login.microsoftonline.com/tenant-id/v2.0 --oidc-client-id agni-client \
  --oidc-client-secret env:AGNI_OIDC_SECRET --oidc-allow domain:example.com --oidc-label Entra
agni login --remote https://agni.example.com --with oidc
```

`--oidc-allow` checks the verified ID token's claims. It can't be empty:

| Rule | Admits |
|---|---|
| `domain:<domain>` | a verified email in the domain |
| `group:<id>` | a value in the groups claim |
| `sub:<sub>` | one person |
| `hd:<domain>` | a Google Workspace domain |

- A wrong `--oidc-issuer` stops the start. The issuer must be https unless it is on localhost.
- `--oidc-label` names the `/signin` button, "Sign in with Entra" here. The button shows Microsoft's
  or Google's mark for those issuers.
- `--oidc-client-secret` is empty for a public client.
- `agni token ls` lists the token as "oidc sign-in" with the email. No connection is kept, so a
  person who needs private repos adds one with `agni connections add --mine`.
- `agni login` without `--with` uses the server's only sign-in, or asks. A provider with no device
  flow is refused, and the person signs in through a browser.
- The enterprise bundle reads `AGNI_OIDC_*` from its `.env`, and the chart its `oidc` values.

#### Entra ID

Entra ID needs a few choices in the app registration that other providers make for you (agni issue
1992). In the Entra admin center, under App registrations:

1. **Register the app** for "Accounts in this organizational directory only". The issuer is then
   `https://login.microsoftonline.com/<tenant-id>/v2.0`, which is `--oidc-issuer`, and the
   Application (client) ID is `--oidc-client-id`.
2. **Add the redirect URI** as a Web platform URI, `https://agni.example.com/signin/oidc/callback/`.
   Keep the trailing slash, since Entra matches the URI exactly.
3. **Make a client secret** under Certificates & secrets, and pass its Value, not its Secret ID,
   through `--oidc-client-secret env:AGNI_OIDC_SECRET`.
4. **Allow public client flows** under Authentication, so `agni login --with oidc` can use the device
   flow.
5. **Add the optional claims** under Token configuration, for the ID token: `email`, and `xms_edov`,
   which says the tenant has verified the email's domain.

Entra leaves `email_verified` out of a work account's ID token, so `domain:` admits a person only when
the token carries `xms_edov`. A single-tenant issuer can pass `--oidc-allow-unverified-email` instead.
Never use it with a multi-tenant issuer such as `/common/`.

- `group:<object-id>` needs a groups claim under Token configuration. Pick "Groups assigned to the
  application" to stay under the 200-group limit, and assign each allowed group to the enterprise app.
  A person past 200 groups is refused.
- Entra's `sub` differs per app. Read it off `agni token ls` after the person's first sign-in under
  another rule.

### Signing in with a local account

Say the server has no way out of its network, or no OAuth client is approved. The operator makes
local accounts with a username and password (agni issue 1815). Nobody signs themselves up.

```bash
printf '%s\n' "$ALICE_PASSWORD" | agni users add alice --store file:///srv/agni/meta --password-stdin
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --tls-cert /etc/agni/cert.pem --tls-key /etc/agni/key.pem --local-accounts
```

- `agni users` (`add`, `ls`, `rm`, `passwd`) works on the `--store` directly, like `agni token`.
- A password comes only on `--password-stdin`, needs 8 characters, and is kept as a bcrypt hash. A
  username is 3 to 20 letters, digits, dashes or underscores, in any case.
- `/signin` shows a username and password form. `agni token ls` lists the token as "local sign-in".
- A wrong password and an unknown username answer alike, in the same time. After 5 tries for one
  username, or 20 from one address, the form asks the person to wait. `--trusted-proxy` gives the
  address.
- `passwd` and `rm` stop the next sign-in. An earlier token works until it expires or is revoked.
- In a `--config` file, `--local-accounts` is `local_accounts: true`.
- `agni login --with local --user alice --password-stdin` signs in from a terminal (agni issue 1879).
  It posts `{"username", "password"}` as JSON to `/signin/local`, which answers
  `{"token", "subject", "expires"}` with no cookie, or `{"error"}` with a 401, 429 or 400.

### Your server's own name

A company that runs agni for its people can call it by its own name, say Acme EDA (agni issue 1986).

```sh
agni serve --brand-name "Acme EDA" --brand-logo /etc/acme/logo.svg \
  --brand-note "Run by Acme's hardware team. Ask #eda-help for an account."
```

- `--brand-name` replaces Agni in page titles, headings, the sign-in page and the downloaded check
  report, which is then named like `board.acme-eda-check.html`.
- `--brand-logo` takes an `https://` URL, or an image file of up to 1 MB read at startup and served
  without sign-in at `/brand/logo`.
- `--brand-note` adds one line under the sign-in page's heading.

The binary and its messages keep agni's name. A page the CLI writes from a `--remote` answer, such as
`agni check --format html --remote`, carries the server's name. Your own client reads it from
`GetServerInfo`'s `brand`.
