---
title: "Sharing a server and signing in"
description: "Run one server for a team: TLS, Kubernetes, private repos, and signing in with GitHub, your identity provider or a local account."
---

A server a team shares needs a name, TLS and a way to sign in. This page covers each, and who may open a design linked from a private repo. [Deploying](../deploying/) installs one.

## Running a shared server

Say a team wants one `agni serve` for everyone, with their tools and browsers on other machines. By
default the server asks nobody who they are, so anyone who can reach the port sees every mount. That
suits localhost. A shared server asks every caller for a token instead (agni issue 1627).

The operator makes a token for each person or tool on the server's machine, with the same `--store`
the server uses. `agni token create` prints the token once, and the store keeps only its hash:

```bash
agni token create alice --store file:///srv/agni/meta
```

Then the server starts with `--auth tokens`, and with a certificate so the tokens don't cross the
network in the clear:

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files \
  --auth tokens --tls-cert /etc/agni/cert.pem --tls-key /etc/agni/key.pem
```

- Every call needs `Authorization: Bearer <token>`. A call without a good one is refused as
  `unauthenticated`, in Connect, gRPC or gRPC-Web, whichever it spoke. HTTP/2 comes over TLS, so
  gRPC clients reach the server too.
- The CLI's `--remote` sends the token in `AGNI_TOKEN`. The client libraries take one when they
  connect.
- A browser that opens a page is sent to `/signin`, where its person pastes a token. The server
  keeps it in an HttpOnly session cookie. `/healthz` and the viewer's static files need no token.
- The server records who asked on what it keeps. A review run records the token's name in
  `results.meta.created_by`.
- `GetServerInfo` lists `auth` among its features. `ListMounts` leaves each mount's `root` empty,
  since a caller on another machine has no business with the server's folder layout.
- `agni token ls` lists the tokens, and `agni token revoke <id>` revokes one. The server trusts a
  token it checked for a minute, so a revoked token stops working within a minute.

`--auth tokens` needs `--store`. Without `--tls-cert` and `--tls-key` it starts only on a localhost
address, with a warning, or behind a proxy that ends TLS, as
[Behind a proxy that ends TLS](#behind-a-proxy-that-ends-tls) says. People can also sign in with GitHub, as
[Signing in with GitHub](#signing-in-with-github) says. Per-person viewer tabs are agni issue 1176.

`agnids` takes the same three flags and checks the same tokens, read from the `--store` it shares
with `agni serve` (agni issue 1765). Without them, anyone who can reach it can write through the
datasheets workbench. A browser signs in to it separately, at its own `/signin`. An `agni serve`
with `--datasheets` pointing at an `agnids` that asks for tokens sends the one in its own
`AGNI_TOKEN`, so the operator makes a token for the server too.

A team whose certificate comes from its own CA hands each client the CA's file. The TypeScript client
on Node takes it as `ca`, Rust as `connect_with_ca`, Java as `AgniClient.create`'s `caFile`, and C++
as `agni::Client`'s `ca_file`. Each client's README says more. The CLI reads it from `AGNI_CA_FILE`
for every `--remote` call and for `agni login`, and trusts the system's roots beside it (agni issue
1800). On macOS that's the only way short of the Keychain, since Go there ignores `SSL_CERT_FILE`.

```bash
export AGNI_CA_FILE=/etc/agni/team-ca.pem
agni login --remote https://agni.example.com
```

### The enterprise bundle

Say a team wants that shared server on one machine, against its own GitHub Enterprise Server. Each
release attaches `agni-enterprise-<version>.tar.gz`, which unpacks into a folder holding a
`compose.yaml` and an `env.example` (agni issue 1802). The bundle runs `agni serve` with every flag
this page covers: TLS from your certificate, `--auth tokens`, sign-in through a GitHub App, a
connections key and a webhook secret. [Deploying](../deploying/) walks an admin through it, from
registering the App to checking who can open a design.

### Behind a proxy that ends TLS

Say the team runs agni on Kubernetes. The ingress holds the certificate, takes each browser's HTTPS,
and passes the request on to the pod as plain HTTP. `--auth tokens` refuses to start like that on its
own, since a token would cross the network in the clear. `--trusted-proxy` names the proxy instead
(agni issue 1810):

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files \
  --auth tokens --addr :8080 --trusted-proxy 10.0.0.0/8 \
  --public-url https://agni.example.com
```

- The server serves plain HTTP on any address. Each value is an address or a CIDR range, and the
  flag takes several, comma-separated or repeated.
- A request from a trusted proxy that says `X-Forwarded-Proto: https`, or `Forwarded: proto=https`,
  counts as HTTPS. Its session cookie is marked Secure, so the browser sends it back over HTTPS only.
- The server ignores those headers from any other peer, so a client that reaches the pod directly
  can't claim HTTPS. Its request is served as plain HTTP, and the network policy keeps such clients
  off the port.
- The proxy must set `X-Forwarded-Proto` itself rather than pass on what the client sent. Most
  ingress controllers do this already.
- Signing in with GitHub needs `--public-url`, the URL a browser reaches the proxy at. GitHub sends
  the browser back there, and the server refuses to start without it.

`agnids` takes the same flag.

### Running on Kubernetes

Each release publishes a Helm chart beside the images, as `oci://ghcr.io/panyam/charts/agni` at
the release's version (agni issue 1803). It runs the same server as the enterprise bundle, behind
your ingress controller, which ends TLS. agni trusts it through `--trusted-proxy`.
[Deploying](../deploying/#or-start-it-with-the-helm-chart) covers the Secrets, the values and the
upgrade.

### Who can open a design linked from a private repo

Say alice and bob share a server, and the server reads the team's private board repo through a
connection. Alice can see the repo on GitHub and bob can't. With `--auth tokens`, alice opens the
design and bob is refused, as GitHub would refuse him the repo (agni issue 1728).

The server decides it with each person's own GitHub connection, never with its own. Its own
connection reads the repo for everyone, so it can't tell alice from bob. A person keeps their
connection with `--mine`. The CLI reads their token from the reference on their own machine and
sends it once, and the server seals it under `--connections-key`:

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --connections-key env:AGNI_CONNECTIONS_KEY --tls-cert /etc/agni/cert.pem --tls-key /etc/agni/key.pem
AGNI_TOKEN=... agni connections add alice-gh --mine --github-token env:GITHUB_TOKEN --remote https://agni.example
```

- `--connections-key` names where a key of 64 hex characters is, as `env:NAME` or `file:/abs/path`.
  The sealed tokens live in `usertokens/` under `--store`, and they are useless without the key.
- A design is private when an artifact of it came through a mount that reads with a connection.
  `agni designs get` then says "opens for who can read github://acme/board". The server asks GitHub
  `GET /repos/acme/board` with the caller's own token, and keeps the answer for a minute.
- A design from a public repo, a folder on the server, or an upload opens for every caller.
- Each artifact records the private repo its files came from. The record stays when the artifact
  is unlinked or the mount is deleted, so the files stay private to that repo's readers.
- Bob is refused as `permission_denied`, naming the repo, whether he asks for the design by name,
  checks it, opens a snapshot of it, or fetches one of its files. `agni designs list` leaves it out.
  When GitHub can't answer, the read is `unavailable`, and a listing names the design unreachable.
- Linking an artifact from a private mount needs the same access, so a person can't copy files
  from a repo they can't see into a design of their own.
- Only alice sees her connection. Each person's ids are their own, so bob can keep an `alice-gh`
  too, and neither learns from an error that the other has one (agni issue 1778). An id the
  server's own connections use is refused, and every caller sees those anyway. `connections/<id>`
  names the caller's own connection when they keep one by that id, else the server's.
- `agni connections rm alice-gh` deletes alice's connection and its sealed token.
  The server doesn't ask GitHub to revoke a pasted token, since alice made it there and revokes it
  there.
- A person's connection reads through the server's `--github-api`, so on GitHub Enterprise it needs
  no `--base-url`.
- `agni mounts ls` shows bob the board mount by name, with "a private source you can't read" where
  the repo would be. `ListMounts` sets `source_hidden` and leaves out its source, ref and commit.
- `agnids` with `--auth` and agni serve's `--connections-key` checks each caller's own connection
  the same way, and serves bob the mount by name with nothing under it (agni issue 1778). It reads
  the connection records and sealed tokens in `--store` and writes neither. It never refreshes a
  token either, since GitHub rotates a person's refresh token on each use and agni serve keeps the
  current one. So an expired signed-in token reads as no on agnids until agni serve refreshes it.
  A pasted token doesn't expire. Without `--connections-key`, `agnids --auth` serves no mount that
  reads through a connection.
- Connections saved before agni moved to per-person ids still read back as their owners'. The
  store moves each one to its new place on its next write.

A server without `--auth` checks nothing, since it doesn't know who is asking. It still records the
private repo on each artifact a link reads, so a design linked before `--auth` was on opens only for
the repo's readers once it is (agni issue 1778).

### Opening a private repo to everyone who signs in

Say carol signs in with a local account and ada through Entra. Neither holds a GitHub token, so
neither sees a design linked from `acme/board`. On a team's own server the operator has already
chosen who may sign in. `--grant` lets the server's access to a repo stand for those people (agni
issue 1889):

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --connections-key env:AGNI_CONNECTIONS_KEY --local-accounts \
  --grant 'github://acme/board=local:*,oidc:*'
```

- A grant names a source and the people who may read it. The source is a mount's `github://`
  source, spelt as `agni mounts ls` shows it. It must match byte for byte, so
  `github://Acme/board` names another source.
- A pattern is `*` for anyone signed in, or a prefix and a final `*`, such as `local:*`, `oidc:*` or
  `github:*`. Anything else names one person, such as `local:carol`, or a token's name from
  `agni token create`.
- The server checks the grants first. A caller a grant admits reads the repo's designs, files and
  mount with no call to GitHub. Anyone else goes on to their own connection, as above.
- A grant opens its source alone. A design linked from another private repo stays closed.
- An unlinked design keeps the repo it recorded, so the grant still opens it.
- `--grant` repeats, one source each. A `serve.yaml` gives the same as an `access` list, and a typed
  `--grant` wins over it.
- The server refuses a grant it can't read, such as a `*` in the middle of a pattern, and names it
  before it listens. `--grant` needs `--auth tokens`, since a server without it opens everything.
- `oidc:group:<id>` admits a person whose OIDC sign-in listed `<id>` in the groups claim, as
  `--oidc-allow group:` reads it. `github:org:<org>` admits a person who was a member of `<org>`
  when they signed in with GitHub, as `--github-allow org:` checks it (agni issue 1896). The
  sign-in records these on the person's token, so a token from `agni token create` never matches
  one.
- A person's groups and orgs are as old as their token. Someone added to a group, or a server
  restarted with a new `github:org:` grant, reaches them when they sign in again. Someone removed
  from a group keeps the grant until their token expires, or until `agni token revoke`.
- A `github:org:` grant asks GitHub about the org at sign-in through the App, which needs the
  Members organization permission at Read there. Sign-in asks about no other org, so a person
  `--github-allow` names as `user:` still needs no org check. `github:org:*` names no org, so it
  admits nobody. An identity provider that leaves the groups claim out,
  as Entra does past 200 groups, gives the person no groups.
- `--grants-file` reads the grants from a file holding only an `access` list, the shape below. An
  empty list grants nothing. It refuses to run beside `--grant` or a `serve.yaml`'s `access`.
- `agnids` takes the same `--grant` and `--grants-file` (agni issue 1895). Give it the grants agni
  serve has, or a person opens a mount on the viewer and is refused it on the workbench. On agnids a
  grant needs `--auth tokens` and `--connections-key`, since agnids checks a caller only through
  agni serve's connections.

```yaml
access:
  - source: github://acme/board
    allow: ["local:*", "oidc:group:hw", "github:org:hw"]
```

### Signing in with GitHub

Pasting tokens works, but each person needs a token from the operator and a GitHub token of their
own. With a GitHub App, they sign in with GitHub instead, and the server keeps the GitHub token it
gets as their own connection (agni issue 1772).

The operator registers a GitHub App first. Its callback URLs are the server's
`/signin/github/callback/` and `/connect/github/callback`, and it has "Enable Device Flow" ticked
for `agni login`. The App needs
read access to Contents and Metadata on the repos people link from, and an org installs it there.
A person's token then reads only repos the App is installed on, and only those the person can see.

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --connections-key env:AGNI_CONNECTIONS_KEY --tls-cert /etc/agni/cert.pem --tls-key /etc/agni/key.pem \
  --public-url https://agni.example.com --github-client-id Iv1.0123456789abcdef \
  --github-client-secret env:AGNI_GITHUB_CLIENT_SECRET --github-allow org:acme
agni login --remote https://agni.example.com
```

- `/signin` leads with a "Sign in with GitHub" button that carries the GitHub mark. The token form
  folds under "Sign in with a token" (agni issue 1986). An `--oidc-issuer` button shows Microsoft's
  or Google's mark for those issuers, and a key for any other. GitHub sends the browser back to
  `--public-url`, and the server checks the person against `--github-allow`. It then sets the
  session cookie and goes on to the page they asked for.
- `--github-allow` takes `org:<org>` for an org's members and `user:<login>` for one person, comma
  separated or repeated. Someone it leaves out gets a page saying so, and no session. Without it
  the App signs no one in, and only connects GitHub at `/connect/github` for an import (agni issue
  2036). The [deploying guide](../deploying/#import-a-design-from-github) walks through an import.
- An `org:` entry asks GitHub whether the person is in the org, through the App. That needs the
  App's Members organization permission at Read. Without it GitHub refuses to answer, so the server
  refuses each person the entry would let in, and its message names the permission (agni issue
  1841). A `user:` entry needs no permission.
- `agni login` signs in from a terminal through GitHub's device flow. It prints an address and a
  code, waits while the person types the code there, and keeps the token the server mints in
  `agni/credentials` in their config folder. Every `--remote` call to that server sends it when
  `AGNI_TOKEN` isn't set.
- A server with `--store` keeps each sign-in `agni login` has started in the store until it ends,
  so behind several replicas the CLI's poll for the token can reach any of them (agni issue 1827).
  The record holds GitHub's device code for those few minutes, and the next sign-in sweeps the
  ones that ran out.
- A person signed in as `alice` is the caller `github:alice`. The minted token works for 30 days,
  and `agni token ls` lists it as "github sign-in". The server deletes expired tokens when it starts
  and once a day (agni issue 1778).
- Their GitHub token becomes the connection `github-alice`, owned by `github:alice`, so a design
  linked from a private repo they can read opens for them. The next sign-in replaces the token.
  goapplib refreshes it through the App, since a GitHub App's user token lasts eight hours, and
  `agni connections rm github-alice` revokes it at GitHub.
- The add-mount form on `/mounts/` and on the designs page links a person with no connection to
  sign in, and back to the page they were on. `ListMounts` names the address as `sign_in_url`.
- On localhost `--public-url` can be left out, and the server uses the address it listens on.

### Signing in through your identity provider

Say the team signs in to everything through Entra ID or Okta, and its admins won't install a GitHub
App on the org, or the boards aren't on GitHub at all. The server can sign people in through any
OpenID Connect provider instead, or beside GitHub (agni issue 1811).

The operator registers a client with the provider first. Its redirect URI is the server's
`/signin/oidc/callback/`. Turn on the device flow there too, if the provider has one, for `agni login`.

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --tls-cert /etc/agni/cert.pem --tls-key /etc/agni/key.pem --public-url https://agni.example.com \
  --oidc-issuer https://login.microsoftonline.com/tenant-id/v2.0 --oidc-client-id agni-client \
  --oidc-client-secret env:AGNI_OIDC_SECRET --oidc-allow domain:example.com --oidc-label Entra
agni login --remote https://agni.example.com --with oidc
```

- The server reads the issuer's discovery document when it starts, so a wrong `--oidc-issuer` stops
  the start rather than the first sign-in. The issuer must be https, apart from a provider on
  localhost.
- `/signin` offers "Sign in with Entra", from `--oidc-label`, beside any GitHub button. The person
  signs in at the provider, and the server checks the claims of the verified ID token against
  `--oidc-allow`.
- `--oidc-allow` takes `domain:<domain>` for a verified email in a domain, `group:<id>` for a value
  in the groups claim, `sub:<sub>` for one person and `hd:<domain>` for a Google Workspace domain,
  comma separated or repeated. It can't be empty. Entra leaves the groups out of the token for
  someone in more than 200, and such a person is refused with a page saying their groups couldn't
  be checked.
- A person signed in this way is the caller `oidc:<sub>`. The minted token works for 30 days, and
  `agni token ls` lists it as "oidc sign-in" with their email. The server keeps no connection for
  them. A person who also needs private repos adds their own with `agni connections add --mine`.
- `agni login --with oidc` signs in through the provider's device flow. Without `--with`, it uses the
  server's only sign-in, and a server offering GitHub and OIDC asks which one. A provider with no
  device flow is refused by name, and the person signs in at `/signin` in a browser.
- `--oidc-client-secret` is empty for a public client. The enterprise bundle reads the `AGNI_OIDC_*`
  lines of its `.env`, and the chart its `oidc` values, and both offer GitHub alone while the issuer
  is empty.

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

Entra leaves `email_verified` out of a work account's ID token. So `domain:` admits a person only when
the token carries `xms_edov`, and refuses everyone else with a page saying their email wasn't
verified. A server whose issuer is your own single tenant can pass
`--oidc-allow-unverified-email` instead, since the tenant controls every address in its domains.
Don't use it with a multi-tenant issuer such as `/common/`, where anyone could claim an address.

The other rules each need something of the registration.

- `group:<object-id>` needs a groups claim, added under Token configuration. "Groups assigned to the
  application" lists only the groups assigned to the app, so nobody runs past the 200-group limit.
  Then each group allowed in has to be assigned to the enterprise app.
- `sub:` matches one person, but Entra's `sub` differs for every app, so nobody knows theirs in
  advance. Read it off `agni token ls` after the person's first sign-in under another rule.

### Signing in with a local account

Say the server runs on a network with no way out, or the organisation won't approve an OAuth client,
and the team still wants each person to sign in as themselves. The operator can make local accounts
with a username and password instead (agni issue 1815). Nobody can sign themselves up.

```bash
printf '%s\n' "$ALICE_PASSWORD" | agni users add alice --store file:///srv/agni/meta --password-stdin
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --tls-cert /etc/agni/cert.pem --tls-key /etc/agni/key.pem --local-accounts
```

- `agni users` works on the `--store` directly, like `agni token`, so making an account takes access
  to the server's machine. It takes the same store URLs, and `ls`, `rm` and `passwd` sit beside
  `add`.
- A password comes only through `--password-stdin`, so it stays out of the shell history. It needs at
  least 8 characters, and the store keeps a bcrypt hash of it. A username is 3 to 20 letters, digits,
  dashes or underscores, and case doesn't matter.
- `/signin` shows a username and password form beside any GitHub or OIDC button, and the token form
  stays under it. A person signed in this way is the caller `local:<username>`. The minted token
  works for 30 days, and `agni token ls` lists it as "local sign-in".
- A wrong password and an unknown username get the same answer and take as long, so the form
  doesn't say which accounts exist. After 5 tries for one username, or 20 from one address, the form
  asks the person to wait. The address is the one `--trusted-proxy` reports.
- `agni users passwd` and `agni users rm` stop the next sign-in. A token minted at an earlier sign-in
  keeps working until it expires, and `agni token revoke` ends it sooner.
- `--local-accounts` needs `--auth tokens`, and in a `--config` file it's `local_accounts: true`.
- `agni login --with local --user alice --password-stdin` signs in from a terminal and keeps the
  token, as a GitHub or OIDC login does (agni issue 1879). The password comes on stdin.
- The CLI posts `{"username", "password"}` to `/signin/local` with `Content-Type: application/json`.
  The server answers `{"token", "subject", "expires"}` and sets no cookie. A refusal is
  `{"error"}` with a 401, a 429 or a 400. The JSON path shares the form's limits and its password
  check, and the form's own path is unchanged.

### Your server's own name

A company that runs agni for its people can call it by its own name, say Acme EDA, so nobody wonders
what Agni is (agni issue 1986).

```sh
agni serve --brand-name "Acme EDA" --brand-logo /etc/acme/logo.svg \
  --brand-note "Run by Acme's hardware team. Ask #eda-help for an account."
```

- `--brand-name` replaces Agni in every page title, the landing page's heading, the way home on each
  page, the sign-in page, and the check report the viewer downloads, whose file is then named like
  `board.acme-eda-check.html`.
- `--brand-logo` shows a logo beside the name. An `https://` URL is used as it is. A file of up to
  1 MB is read when the server starts and served at `/brand/logo`, which opens without signing in,
  since the sign-in page shows it. A file that isn't an image stops the server from starting.
- `--brand-note` adds one line under the sign-in page's heading.

The binary, its commands and its messages keep agni's name, so `agni token create` and
`agni login` read the same everywhere. A page the CLI writes for a server's answer carries the
server's name, as `agni check --format html --remote` and `agni query --format html --remote` do. The
same command run on your own machine says agni, since no server named it. The server gives its name
in `GetServerInfo`'s `brand`, so a client of your own can do the same.
