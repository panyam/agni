---
title: "Deploying"
description: "Take a fresh machine or cluster to a running agni against your own GitHub Enterprise Server, signed in through your GitHub App or your identity provider."
---

Say your team keeps its boards and its house rules in a GitHub Enterprise Server inside the
company network. You want one agni server beside it, where each engineer signs in, links a design
from a repo, and checks it under the team's rules. Someone who can't read the repo on GitHub can't
open the design in agni either. This page takes an admin from a fresh machine to that server, in
the order the work happens (agni issue 1804).

[Running the server](../running-the-server/) is the reference for each flag named here. This page
is the walkthrough.

## Before you start

- A machine with Docker, or a Kubernetes cluster with an ingress controller and Helm.
- A DNS name for the server, such as `agni.example.com`, and a certificate for it. With Kubernetes
  the ingress holds the certificate.
- Admin rights on the GitHub Enterprise Server, to register a GitHub App and install it on the org
  that holds the boards.
- The release to run, such as `v0.11.0`. Each release attaches the compose bundle and publishes the
  chart.

## Register a GitHub App

agni reads repos, signs people in and checks access through one GitHub App. Register it on your
GitHub Enterprise Server under the org's Settings, Developer settings, GitHub Apps.

- The callback URLs are `https://agni.example.com/signin/github/callback/` for sign-in and
  `https://agni.example.com/connect/github/callback` for [importing](#import-a-design-from-github).
  Tick "Enable Device Flow", so `agni login` works from a terminal.
- The webhook URL is `https://agni.example.com/hooks/github`, with a secret you make below. Subscribe
  to the "Push" event, so a push to a branch a design follows moves the design.
- Its permissions are read-only access to Contents and Metadata. agni never writes to a repo.
- Install the App on the org, on the repos people link boards and rules from.

Keep the App's client id, such as `Iv1.0123456789abcdef`, and generate a client secret. A person's
token then reads only repos the App is installed on, and only those the person can see.

## Make the secrets

Each secret is a file on the machine, readable by the server's user, uid 10001.

```bash
mkdir -p secrets/connections ca
openssl rand -hex 32 > secrets/connections.key        # seals each person's GitHub token
openssl rand -hex 32 > secrets/github-webhook-secret  # paste the same value into the App
printf '%s' "$APP_CLIENT_SECRET" > secrets/github-client-secret
cp agni.example.com.crt secrets/tls.crt && cp agni.example.com.key secrets/tls.key
sudo chown -R 10001 secrets && chmod 0400 secrets/*.key secrets/github-* secrets/tls.*
```

- Back up `connections.key` with the server's data. The people's tokens in the store are sealed
  with it, and they can't be read without it.
- When your own CA signed the GitHub Enterprise Server's certificate, copy that CA into `ca/`. Leave
  the folder empty otherwise, but make it.

## Start it with the compose bundle

```bash
tar -xzf agni-enterprise-v0.11.0.tar.gz && cd agni-enterprise
cp env.example .env
docker compose up -d
```

Fill in `.env` before `docker compose up`. The lines every server needs:

- `AGNI_PUBLIC_URL=https://agni.example.com`, the URL people open.
- `AGNI_GITHUB_API=https://github.example.com/api/v3`, your server's REST API.
- `AGNI_GITHUB_CLIENT_ID`, the App's client id, and `AGNI_GITHUB_ALLOW=org:acme`, who may sign in.
  Leave `AGNI_GITHUB_ALLOW` empty to sign people in with local accounts or OIDC alone.
- `AGNI_TLS_CERT`, `AGNI_TLS_KEY`, `AGNI_CONNECTIONS_KEY_FILE`, `AGNI_GITHUB_CLIENT_SECRET_FILE` and
  `AGNI_GITHUB_WEBHOOK_SECRET_FILE`, the files you made above.
- `AGNI_CA_DIR=./ca`, the CA folder.

`docker compose ps` shows the server healthy once it answers. `AGNI_PORT` is 8443 by default, so
forward 443 to it or set `AGNI_PORT=443`.

- The `data` volume holds the store and the uploads.
- The server keeps the answers it prepares for each design in the `data` volume too, under
  `/var/lib/agni/answers`, so the first open after a restart restores them. `AGNI_ANSWERS_STORE`
  sets where. An `s3://`, `gs://` or `azblob://` prefix shares them across servers, and an empty
  value keeps them in a temp folder a stop removes. "Keeping prepared answers in a store" in the server guide says
  what the store holds.
- `docker compose --profile datasheets up -d` adds the datasheet workbench on `AGNI_DATASHEETS_PORT`,
  with the same certificate and tokens.

## Or start it with the Helm chart

```bash
kubectl create secret generic agni \
  --from-file=connections-key=secrets/connections.key \
  --from-file=github-client-secret=secrets/github-client-secret \
  --from-file=github-webhook-secret=secrets/github-webhook-secret
kubectl create secret tls agni-tls --cert=secrets/tls.crt --key=secrets/tls.key
kubectl create configmap agni-ca --from-file=ca/
helm install agni oci://ghcr.io/panyam/charts/agni --version 0.11.0 \
  --set publicURL=https://agni.example.com --set ingress.host=agni.example.com \
  --set github.api=https://github.example.com/api/v3 --set github.clientID=Iv1.0123456789abcdef \
  --set 'github.allow={org:acme}' --set 'trustedProxies={10.244.0.0/16}' --set caConfigMap=agni-ca
```

- `trustedProxies` is your cluster's pod range, where the ingress controller runs. The chart refuses
  to render without it.
- The chart makes no Secret, so no secret sits in a values file or in Helm's release history.
- The store and the uploads live on a PersistentVolumeClaim, which `helm uninstall` keeps.
  `--set store=postgres://agni@db/agni` keeps the records in your database instead, with
  `PGPASSWORD` set through `env` from a Secret. `--set uploads=s3://bucket/agni` keeps the files in
  a bucket, with its cache on the claim.
- The chart keeps prepared answers in memory unless `serve.answers_store` names a store, such as
  `--set serve.answers_store=s3://bucket/answers`.
- With more than one pod, the chart asks for the uploads, the answers and the datasheet corpus in a
  bucket, since a `file://` path sits on one pod's claim. `--set sharedFiles=true` says the `file://`
  paths sit on a volume every pod mounts, such as an RWX volume added through `extraVolumes`, and
  the chart accepts them. Set it only when every pod sees the same folder. The store still has to be
  `postgres://` or `datastore://` (agni issue 2546).
- `cache.design.bytes` sets how much the pod's kept reads may hold, and `cache.design.boardShare` and
  `cache.design.sheetsShare` how much of that one request's board and sheet parts may take. Unset,
  the server takes half the pod's memory limit, a half and a quarter (agni issue 2334). The chart
  writes them into serve.yaml's `cache:` section.
- `connectionSecrets` names a Secret mounted at `/run/agni/connections`, for tokens the server reads
  itself, as the bundle's `AGNI_CONNECTION_SECRETS` folder is.
- `--set datasheets.enabled=true --set datasheets.sameHost=true` adds the datasheet side: the
  workbench under `/datasheets/` on agni's host, and read pods of `agnids params serve` that the agni
  pods read datasheet facts from (agni issue 2481). agni's session reaches the workbench there, so
  one sign-in covers both (agni issue 2528). The chart tells agni where the workbench is, so the landing
  page's Datasheets card opens it (agni issue 2562). `datasheets.host=ds.example.com` gives the workbench a
  host of its own in place of `sameHost`, and then a person signs in there too. `datasheets.corpus` names a bucket prefix, such as
  `s3://datasheets/corpus`, which the workbench writes and the read pods read, and then
  `datasheets.params.replicas` can run more than one read pod. Without it the corpus sits on the
  workbench's claim, which one read pod shares. A release that renders the datasheet piece alone
  (`render.only={datasheets}`) serves several agni releases, each of which sets `datasheets.url` to its
  read Service, `http://<release>-params.<namespace>.svc:8090`.
- `--set replicas=3` runs three agni pods behind the Service. They share the store and the uploads,
  so the chart needs `store` on postgres or Datastore and `uploads` in a bucket, and refuses to render
  without both. It then makes no claim, and each pod keeps its uploads cache in a folder of its own.
  One pod at a time polls the linked sources, through a lease in the store, and an `agni login`
  started on one pod finishes on any other. The ingress sends every request about one design to one
  pod, by a consistent hash on the design's routing key, so a design is read once across the pods.
  The pods share that key through the Secret's `diagnostics-key`, so the chart also needs
  `diagnostics.key: true`, with or without the diagnostics lines.
- `--set ingest.enabled=true` runs the writes in pods of their own, `agni-ingest`, as `agni serve
  --role ingest`, and the `replicas` pods as `--role serve` (agni issue 2331). The ingest pods take
  the writes, the uploads and the webhooks, follow the linked sources and prepare each design into
  parts. The serve pods read those parts and build nothing, so they need less memory, and
  `ingest.resources` sizes the ingest pods apart. The ingress routes each write's path to
  `agni-ingest`. The two share the store, the uploads and the answers store, so the chart also needs
  `serve.answers_store` in a bucket. `make exercise-multi-replica` installs the chart this way on
  kind, two serve pods and one ingest pod, and checks it. A serve pod opens the designs the store keeps,
  from Designs. It doesn't offer Files, since a file opened by its path in a mount is nothing ingest
  prepared (agni issue 2621). `agni designs add` adds a mounted folder's boards as designs. A view
  ingest never prepared, such as an older saved revision, asks "Prepare it?" in the viewer, and the
  serve pod passes the request on to ingest (agni issue 2628).

### Running inside your platform's own chart

Say your platform deploys every app through one chart of its own, with its own Deployment, Service,
route, secret mounts and labels, and that chart can't depend on another. It usually takes extra
objects as written, in a list such as `extraObjects` or `additionalManifests`. Your platform chart
then runs agni's serve pods, and agni's chart renders the ingest and telemetry hub pods for that
list (agni issue 2375):

```bash
helm template agni oci://ghcr.io/panyam/charts/agni --version <release> -f values.yaml \
  --set 'render.only={ingest,hub}' > agni-pieces.yaml
```

`render.only` takes `serve`, `ingest`, `hub` and `datasheets`, and each one it names has to be
enabled. Paste `agni-pieces.yaml` into the platform chart's extra objects again on each upgrade, so
the hub's image and the ingest pods' settings move with the release. These values fit the pods into
a namespace the platform already set up:

- `serviceAccount.name` runs the pods as an existing ServiceAccount, and the chart makes none.
- `envFrom`, `extraVolumes` and `extraVolumeMounts` go into each agni pod as written, and
  `podLabels` joins its labels.
- `image.full` names a whole image reference, such as one in your own registry. The hub runs it
  too, so it needs a tag there, not a digest.
- `config.existing` points `--config` at a `serve.yaml` the image or a volume carries, and the
  chart writes no ConfigMap.

Your platform's serve pods run `agni serve --config /etc/agni/serve.yaml --role=serve`, with the
`agni-serve` ConfigMap from `agni-pieces.yaml` mounted there. The ingest pods read the same file, and
`--role serve` skips its ingest-only keys, such as `poll` and `bootstrap`, with one note (agni issue
2374). What the platform chart sets, which agni's own chart sets for you:

- The route hashes on the `X-Agni-Design` header if it can, such as ingress-nginx's
  `nginx.ingress.kubernetes.io/upstream-hash-by: "$http_x_agni_design"`, so one design's requests
  reach one serve pod and its caches. A route that can't still works: a serve pod answers a board's
  layers and keys from the snapshot another pod stored (agni issue 2382).
- The writes reach the ingest pods. The serve pods pass `--ingest-url=http://agni-ingest:80`, so a
  write or webhook that reaches one goes on to ingest, its body streaming through (agni issue 2372).
  The route can then send every path to the serve pods. Routing each write's path straight to
  `agni-ingest` saves the hop, and the Ingress in `helm template ... --show-only
  templates/service.yaml` lists them.
- The serve pods' readiness probe asks `/readyz`. A serve pod answers 503 until every stored design
  is prepared for its build, so an upgrade keeps the old pods serving meanwhile, and passes after
  `--ready-wait` (10 minutes) at the latest (agni issue 2373).
- `OTEL_EXPORTER_OTLP_ENDPOINT` names the hub, `http://agni-telemetry:4318`, so the serve pods'
  telemetry reaches the same tap.

The datasheet pods paste in the same way (agni issue 2554). `--set datasheets.enabled=true --set
'render.only={datasheets}'` renders two Deployments and their Services:

- `agni-datasheets` is the workbench, on port 80 of its Service.
- `agni-params` holds the read pods, `agnids params serve`, on port 8090.

Without a bucket in `datasheets.corpus`, it also renders the `agni-corpus` claim the two share. The
values above apply to both pods. `serviceAccount.name` and `podLabels` let a workload identity sign
them in to a bucket corpus, as it signs in the agni pods, and `envFrom` goes in as written. Three
values of their own apply to the datasheet pods alone:

- `datasheets.image.full` names the agnids image as written, such as a digest in your own registry.
- `datasheets.extraVolumes` and `datasheets.extraVolumeMounts` add to both pods.
- `datasheets.connectionsKey` names where the workbench reads the key that seals people's
  connections, `file:<path>` or `env:<NAME>`, as `agni serve --connections-key` takes it. With it
  set, the pods mount no chart Secret, so a key your platform's secrets driver mounts can stand in.

Your platform's agni pods then read the read pods and link to the workbench. In `serve.yaml` that is
`datasheets: [http://agni-params:8090]` and `workbench_url:`, the host people open the workbench on,
such as `https://agni.example.com`. agni adds the `/datasheets/` path, and a URL that already ends in
it works too. To serve the workbench on agni's own host, as `datasheets.sameHost` does, route the path prefix
`/datasheets/` to `agni-datasheets` on port 80. agni's session cookie then reaches it, so one
sign-in covers both. A route on a host of its own works too, and then a person signs in there as
well.

The image runs as uid 10001, so a pod that sets only `runAsNonRoot` starts. `make -C exercises
platform-chart` runs this on kind, with a stand-in platform chart. Each step a mission ticket still
has to fix prints `WAIT #N`.

For a local or test cluster, `telemetryHub.ingress.enabled` routes the hub's tap at
`https://<ingress.host>/otel/tap`, so `agni telemetry tap` needs no port-forward. A tap only reads,
but it shows every pod's numbers, traces and log records, so `telemetryHub.ingress.annotations` can
put auth in front of it. The hub's OTLP port takes pushes and never gets a route.

## Sign in

Open `https://agni.example.com` and sign in with GitHub. The App sends you back signed in, and the
server keeps your GitHub token, sealed, as your own connection. From a terminal:

```bash
agni login --remote https://agni.example.com
```

### Signing in through your identity provider instead

When your company signs people in through Entra ID, Okta or Google Workspace, register a client
there with the redirect URI `https://agni.example.com/signin/oidc/callback/`, and turn on its device
flow if it has one.

- With the bundle, fill in `AGNI_OIDC_ISSUER`, `AGNI_OIDC_CLIENT_ID`, `AGNI_OIDC_ALLOW`, such as
  `domain:example.com`, and `AGNI_OIDC_LABEL`. Put the client's secret in a file under
  `secrets/connections/`, and set `AGNI_OIDC_CLIENT_SECRET=file:/run/agni/connections/<file>`.
- With the chart, add `oidc-client-secret` to the `agni` Secret and set `oidc.issuer`,
  `oidc.clientID`, `oidc.allow` and `oidc.label`.

On Entra ID, `domain:` admits a work account only when the app registration adds the `xms_edov`
optional claim, or when `AGNI_OIDC_ALLOW_UNVERIFIED_EMAIL=true` (the chart's
`oidc.allowUnverifiedEmail`) and the issuer is your own single tenant. The server guide's
[Entra ID](../running-the-server/#entra-id) section walks through the registration.

`/signin` then offers both, and `agni login --with oidc` signs in through the provider. Someone
signed in this way holds no GitHub connection, so they add their own before linking from a private
repo:

```bash
agni login --remote https://agni.example.com --with oidc
agni connections add mine --mine --github-token env:GITHUB_TOKEN --remote https://agni.example.com
```

### Signing in with a local account

Say someone on the team has no GitHub account and no login at your identity provider. You can make
them a local account with a username and password (agni issues 1815 and 1879). Turn the form on
first, then make each account where the server runs.

- With the bundle, set `AGNI_LOCAL_ACCOUNTS=true` in `.env` and run `docker compose up -d` again.
  Then pipe the password into the container.
- With the chart, set `localAccounts` to true and upgrade the release. Then pipe the password into the
  pod.

```bash
printf '%s\n' "$CAROL_PASSWORD" | docker compose exec -T agni \
  agni users add carol --store file:///var/lib/agni/meta --password-stdin
printf '%s\n' "$CAROL_PASSWORD" | kubectl exec -i deploy/agni -- \
  agni users add carol --store file:///var/lib/agni/meta --password-stdin
```

With the chart's `store` set to a database, pass that URL to `--store` instead. Carol signs in at
`/signin` with the form. From a terminal she runs this:

```bash
printf '%s\n' "$CAROL_PASSWORD" | agni login --remote https://agni.example.com --with local \
  --user carol --password-stdin
```

She holds no GitHub connection either, so she adds her own with `agni connections add --mine`, as
above. "Signing in with a local account" in the server guide covers `agni users ls`, `rm` and
`passwd`.

### Running on Azure

Say Contoso wants agni on their own Azure. Their boards land in a Blob Storage container, the store
sits on their Azure Database for PostgreSQL, and people sign in through Entra ID. The chart takes all
of that in one `azure:` block of values, and the pod signs in as a managed identity with no key or
password (agni issues 1910 and 2267).

```yaml
publicURL: https://agni.contoso.com
ingress: {host: agni.contoso.com}
trustedProxies: [10.244.0.0/16]
azure:
  tenant: contoso.onmicrosoft.com
  identity: {clientId: <managed identity client id>}
  storage:
    account: contosoboards
    uploads: agni/uploads
    answers: agni/answers
    designs: [{name: boards, container: designs}]
    eventSecret: true
  postgres: {host: contoso-pg.postgres.database.azure.com, database: agni, role: agni-app, schema: agni}
  signin: {clientId: <app registration client id>, allow: ["group:<object id>"], label: Contoso}
```

The chart writes the block into `serve.yaml` as an `azure:` section, and `agni serve` expands it to
its flags.

| Key | What agni serve gets |
|---|---|
| `tenant` | `--oidc-issuer https://login.microsoftonline.com/<tenant>/v2.0` |
| `identity.clientId` | a ServiceAccount annotated with the identity, the pod labelled for workload identity, and `--azure-client-id` |
| `storage.uploads`, `storage.answers` | `--uploads` and `--answers-store`, as `azblob://<account>/<container>/<prefix>` |
| `storage.designs` | a mount for each container, named `name`, and `--ingest-mount` on it, so a board dropped there is prepared before anyone opens it |
| `storage.endpoint` | `--azblob-endpoint`, for a national cloud |
| `storage.eventSecret` | `--azure-event-secret`, read from `azure-event-secret` in the chart's Secret |
| `postgres` | `--store postgres://<role>@<host>/<database>?azure_auth=entra&search_path=<schema>&sslmode=require` |
| `signin` | `--oidc-client-id`, `--oidc-allow` and `--oidc-label`, and `--oidc-client-secret` from `oidc-client-secret` in the Secret |

Leave a key out and its part is left off. A flat value that sets the same flag, such as `store` or
`oidc`, is refused beside it. `postgres.auth: password` reads `PGPASSWORD` from `env` in place of
an Entra token, `postgres.sslmode` overrides `require`, and `signin.issuer` names an issuer other
than the tenant's. The chart needs no GitHub App, so leave `github.clientID` empty, and the Secret
needs only `connections-key`, `oidc-client-secret` and `azure-event-secret`. The chart's older keys
`azure.workloadIdentity.clientId`, `azure.azblobEndpoint` and `azure.eventSecret` moved under
`identity` and `storage`, and the chart names the new key when it meets an old one.

The pod keeps a local copy of each uploaded file it reads on its claim. `cache.uploads.maxBytes`
bounds those copies, and `uploadsCache.maxBytes`, its old name, still works. The server's default is
half the space they can use when the pod starts.
See [the store and the uploads](../running-the-server/#the-store-and-the-uploads) for what a trim
drops (agni issue 2305).

#### What to make in Azure first

1. A user-assigned managed identity, federated with the release's ServiceAccount
   (`system:serviceaccount:<namespace>:<release>`) on the AKS cluster's OIDC issuer.
2. Role assignments for that identity:
   ```bash
   az role assignment create --assignee <identity> --role "Storage Blob Data Contributor" \
     --scope /subscriptions/<sub>/resourceGroups/<rg>/providers/Microsoft.Storage/storageAccounts/contosoboards/blobServices/default/containers/agni
   az role assignment create --assignee <identity> --role "Storage Blob Data Reader" \
     --scope /subscriptions/<sub>/resourceGroups/<rg>/providers/Microsoft.Storage/storageAccounts/contosoboards/blobServices/default/containers/designs
   ```
   agni writes to the container that holds uploads and answers, and only reads the design container.
3. An app registration for sign-in, with the redirect URI `<publicURL>/signin/oidc/callback/`, a
   client secret, and a groups claim in the ID token. Put the secret in the chart's Secret as
   `oidc-client-secret`. An Entra work account carries no `email_verified`, so allow by
   `group:<object id>`, or set `signin.allowUnverifiedEmail: true` for a `domain:` rule on a
   single-tenant app. Turn on "Allow public client flows" too, so `agni login --with oidc` can
   sign in from a terminal through Entra's device flow.
4. The Postgres role, as the next section shows.
5. With `storage.eventSecret: true`, an Event Grid subscription on the storage account for
   `BlobCreated` and `BlobDeleted`, sending to `<publicURL>/hooks/azure?key=<secret>`, and the same
   secret in the chart's Secret as `azure-event-secret`. Without it, set `serve.poll` and the server
   looks at the design containers on that interval.

#### Check the setup before anyone signs in

A missing role or a misspelt container stops nothing at start. The first request that needs it
fails. So run `agni serve --check` in the pod once it starts:

```bash
kubectl exec deploy/agni -- agni serve --config /etc/agni/serve.yaml --check
```

```text
ok    store          postgres://agni-app@contoso-pg.postgres.database.azure.com/agni?azure_auth=entra&search_path=agni&sslmode=require
ok    uploads        azblob://contosoboards/agni/uploads
FAIL  answers        azblob://contosoboards/agni/answers: writing a probe: ... AuthorizationPermissionMismatch
ok    mount boards   azblob://contosoboards/designs
ok    issuer         https://login.microsoftonline.com/contoso.onmicrosoft.com/v2.0
ok    identity       a token for https://storage.azure.com/.default
--check: 1 of 6 checks failed
```

It pings the store, writes and reads a small probe blob where agni writes, lists each design
container, reads the issuer's discovery document, and fetches the identity's token. It reads no
design and exits without listening, and it exits 1 when a check fails (agni issue 2269). The probe
blob is named by its hash, so every run writes the same one.

The compose bundle takes the same settings in `.env` (agni issue 2005). On an Azure VM, agni signs
in as the VM's managed identity, and `AZURE_CLIENT_ID` picks one when the VM has several.
`AGNI_AZBLOB_ENDPOINT` names a national cloud. `AGNI_AZURE_EVENT_SECRET` names a file holding the
Event Grid secret, as `AGNI_OIDC_CLIENT_SECRET` does, and `access.yaml` takes `write:`, which names
who may publish into a source through agni.

The server guide's [Azure Blob Storage](../running-the-server/#azure-blob-storage) section covers
mounts, Event Grid and publishing.

#### Try the whole setup on a sandbox subscription

`make exercise-azure` walks this setup on kind with stand-ins for Azure. `AZURE=live` walks the same
six steps against a real subscription, so you can see a setup work before a customer's (agni issue
2266). It expects the five things above made once in a sandbox, kubectl pointing at the AKS cluster,
an `az login` with Storage Blob Data Contributor on the storage account, and `bin/agni` from `make
agni`. Two test users in the tenant sign in by hand: one in the allowed group and one outside it.

| Variable | What it names |
|---|---|
| `AZURE_TENANT` | the tenant, such as `contoso.onmicrosoft.com` |
| `AZURE_IDENTITY_CLIENT_ID` | the managed identity, federated with the release's ServiceAccount |
| `AZURE_STORAGE_ACCOUNT` | the storage account the run makes its two containers in |
| `AZURE_PG_HOST`, `AZURE_PG_ROLE` | the Postgres server and the identity's role; `AZURE_PG_DATABASE` and `AZURE_PG_SCHEMA` default to `agni` |
| `AZURE_SIGNIN_CLIENT_ID`, `AZURE_SIGNIN_SECRET` | the app registration and its secret |
| `AZURE_GROUP` | the group's object id people must be in |
| `AZURE_PUBLIC_URL`, `AZURE_TLS_CERT`, `AZURE_TLS_KEY` | the address the ingress serves, and its certificate and key files |
| `AZURE_POD_CIDR` | the cluster's pod range, where the ingress controller runs |

```bash
make agni
AZURE=live AGNI_IMAGE=ghcr.io/panyam/agni AGNI_VERSION=<release> make -C exercises azure
```

The run makes two containers, a namespace and a release, all named for the run, and removes them at
the end, with the designs it made, unless `KEEP=1`. `DRY_RUN=1` checks the variables and renders the
chart, and touches no Azure. Steps 3 and 6 print a device code: open the address in a private window
and sign in as the user each step names. The first must sign in, and the second must be refused.

#### A Postgres server that takes Entra ID sign-in only

Many Azure Database for PostgreSQL Flexible Servers turn password sign-in off. agni signs in to one
with an Entra ID access token as its password, fetched as the same workload identity that reaches
Blob Storage (agni issue 2031). `azure.postgres` asks for that. Outside the chart, add
`azure_auth=entra` to the store URL and leave `PGPASSWORD` unset.

The URL's user is the Postgres role the identity signs in as, and agni sends it as written. That
role is often an Entra group with the identity in it. An Entra administrator on the server makes the
role in the `postgres` database, and makes a schema for agni in its own database.

```sql
-- in the postgres database
SELECT * FROM pgaadauth_create_principal('agni-app', false, false);
-- in the agni database
CREATE SCHEMA agni;
GRANT USAGE, CREATE ON SCHEMA agni TO "agni-app";
```

agni creates its tables in the schema `search_path` names, and never creates a schema. So the role
needs `CREATE` on that one schema, and nothing on the database or on `public`.

Each new connection fetches a current token, and the pool retires a connection after 45 minutes,
so a server keeps running past the first token's hour. An operator runs `agni users` or `agni token`
from their own machine with the same URL. With no workload identity there, agni falls back to the
signed-in Azure CLI, so the operator runs `az login` first, as a member of the role's group.

### Calling it by your own name

The pages, the sign-in page and the check report people download can say "Acme EDA" in place of
Agni (agni issue 1986). The `agni` commands people type keep their name.

- With the bundle, set `AGNI_BRAND_NAME`, and optionally `AGNI_BRAND_NOTE`, in `.env`. For a logo,
  put the image in `./brand` and set `AGNI_BRAND_LOGO=/etc/agni/brand/acme.svg`, or set it to an
  `https://` URL.
- With the chart, set `brand.name` and `brand.note`. For a logo, make a ConfigMap holding it under
  the key `logo` and name it in `brand.logoConfigMap`, or set `brand.logo` to an `https://` URL.

```bash
kubectl create configmap agni-brand --from-file=logo=acme.svg
helm upgrade agni deploy/helm/agni --reuse-values \
  --set brand.name="Acme EDA" --set brand.logoConfigMap=agni-brand
```

## Link a design and a rule set

The admin gives the server its own connection, so it can read the team's repos, and mounts the
repo that holds a board. A token for scripts comes from the server's store, with `docker compose
exec agni agni token create admin --store file:///var/lib/agni/meta`, or `kubectl exec deploy/agni
-- agni token create admin --store file:///var/lib/agni/meta` on Kubernetes.

```bash
agni connections add hw --seal --github-token env:HW_TOKEN --remote https://agni.example.com
agni mounts add board github://hw/baseboard --ref main --connection hw --remote https://agni.example.com
agni mounts add packs github://hw/agni-packs --ref main --connection hw --remote https://agni.example.com
```

`--seal` reads the token where the CLI runs and seals it in the store, since the server runs in a
container and can't read your machine's variables. `agni connections rotate hw --github-token
env:HW_TOKEN_NEXT --remote https://agni.example.com` replaces it while mounts read through it.

An engineer then links a design from the mount, links the team's rule set, and checks the design
under it. Each design names the commit it read.

```bash
agni designs create bb --remote https://agni.example.com
agni designs link bb schematic board/hw/bb.kicad_sch@main --remote https://agni.example.com
agni rulesets link house packs@main --remote https://agni.example.com
agni check designs/bb --rule-set house --remote https://agni.example.com
```

No repo to try this with yet? [Try it on a new install](#try-it-on-a-new-install) uses a public
board and agni's sample house rules.

## Import a design from GitHub

Say a new hire signs in with a local account, or through your identity provider, and wants a board
from a private repo. They have no GitHub sign-in on this server, and nobody wants to give them one
(agni issue 2036). They import the board instead. An import copies one commit of the repo into the
server's own storage. Everyone who can open the server then opens the design, and a read of it never
reaches GitHub.

Only the import itself needs GitHub. The server reads the repo through the importer's own GitHub
connection. Someone with none gets a link to `/connect/github`, which runs the GitHub App's web flow
and keeps their GitHub token as their connection. Their sign-in doesn't change. The page's
**New** dialog's **Import from GitHub** form opens that link in a window of its own and imports again once GitHub is
connected. From a terminal:

```bash
agni designs import bb hw/baseboard@rev-b --remote https://agni.example.com
agni designs import bb hw/baseboard@rev-c --remote https://agni.example.com
agni designs revisions bb --remote https://agni.example.com
```

The second import adds a revision to the same design, and the revision diff compares the two. Each
revision names the repo, the ref and the commit it came from. Re-importing the same commit changes
nothing. `--folder` names the folder in the repo that holds the design, when it isn't the root.

The connect page needs the GitHub App's client, `--github-client-id` and `--github-client-secret`,
with `--connections-key`. `--github-allow` is optional. Without it the App only connects GitHub,
and the sign-in page offers no GitHub button, so people sign in with local accounts or your identity
provider. The bundle does this when `.env` leaves `AGNI_GITHUB_ALLOW` empty, and the chart when
`github.allow` is unset (agni issue 2071). A server that signs no one in (`--auth` off) keeps the
first connection someone makes for everyone, so everyone imports through it until its token expires
or is revoked.

An import is a copy, and the importer decides that everyone on the server may read it. A design
whose `design.yaml` extends a `project.yaml` brings the project along as a library and a rule set,
open to everyone too, and each re-import moves both to the commit's project. An operator's grant lets someone read
a repo's mounts, but it holds no token, so their import still asks them to connect GitHub.

A design imported from a branch, or from no ref, notices a push to that branch through the App's
webhook (agni issue 2076). The push names no one, so the server reads nothing. It marks the design
with the new commit, and the design's page and `agni designs artifacts` say a newer commit is
waiting. Someone imports again to read it. A design imported at a tag or a commit follows nothing.

## Try it on a new install

Say you want to see agni review a board before anyone puts a real design in. Antmicro publishes the
baseboard for NVIDIA's Jetson AGX Thor under Apache-2.0, and agni's repo carries house rules for it
in `examples/jetson-project` (agni issue 1805).

Make an empty repo `hw/jetson-agx-thor-baseboard` on your server and install the App on it. Then
copy the board in. Antmicro tags no revisions, so tag the two commits agni's samples name as 1.1.2
and 1.1.3:

```bash
git clone https://github.com/antmicro/jetson-agx-thor-baseboard && cd jetson-agx-thor-baseboard
git tag 1.1.2 3411086e6d6ad2384d0609c53cd6b96323f97c24
git tag 1.1.3 8e087f4f946a925041380699dcde51ae8519f621
git push https://github.example.com/hw/jetson-agx-thor-baseboard.git main --tags
```

Mount it, link the board at 1.1.3, and push the house rules from a checkout of agni's repo:

```bash
agni mounts add jetson github://hw/jetson-agx-thor-baseboard --ref main --connection hw --remote https://agni.example.com
agni designs create jetson --remote https://agni.example.com
agni designs link jetson schematic jetson/jetson-agx-thor-baseboard.kicad_sch@1.1.3 --remote https://agni.example.com
agni designs link jetson board jetson/jetson-agx-thor-baseboard.kicad_pcb@1.1.3 --remote https://agni.example.com
agni rulesets push examples/jetson-project --id jetson-rules --remote https://agni.example.com
agni review designs/jetson --rule-set jetson-rules --remote https://agni.example.com
```

The review is "Jetson baseboard design review", with 15 items in five areas. On 1.1.3 about half
of them fail, and each failure names the nets behind it. "Every rail carries a bulk capacitor"
fails on `VCC_IN`, "every I2C bus has pull-ups" lists the camera buses, and the CAN item reads
not-applicable, since the board has no CAN. `agni diff designs/jetson@1.1.2 designs/jetson@1.1.3
--remote https://agni.example.com` then shows what changed between the two revisions.

To check it from a browser, open `https://agni.example.com/designs/jetson` and expand **Validate
against...** under Reports. Tick the rule set, then press **Run and keep the report**. The server keeps
the report, and each rule's row opens to the nets it names.

![The Jetson design's page after Validate against the jetson-rules rule set, with the bulk-cap row open on VCC_IN]({{.Site.PathPrefix}}/static/images/guide/deploying-try-report.png)

## Declare what the server holds

Say the pod comes back on a new node with an empty volume, or a team wants a second server with the
same boards. The commands above live in someone's shell history. A bootstrap file lists the same
things, and the server makes them at every start (agni issue 1808).

```yaml
connections:
  - id: hw
    kind: github-token
    token: file:/run/agni/connections/hw
mounts:
  - id: jetson
    source: github://hw/jetson-agx-thor-baseboard
    ref: main
    connection: hw
  - id: packs
    source: github://hw/agni-packs
    ref: main
    connection: hw
libraries:
  - id: house
    link: packs@main
rule_sets:
  - id: house
    link: packs@main
designs:
  - id: jetson
    title: Jetson AGX Thor baseboard
    libraries: [house]
    link:
      schematic: jetson/jetson-agx-thor-baseboard.kicad_sch@1.1.3
      board: jetson/jetson-agx-thor-baseboard.kicad_pcb@1.1.3
projects:
  - id: boards
    designs: [jetson]
    rule_sets: [house]
```

Each entry does what the matching command does. A connection names where its secret is, as `env:`
or `file:`, and never holds one, so the file can sit in a ConfigMap or in Git. Its `kind` is
`github-app` with `app_id`, `installation_id` and `key`, or `github-token` with `token`, or `aws`,
`gcp` or `entra`. A link reads `<mount>[/<path>][@<ref>]`, as `agni designs link` takes it. A
branch is followed, and a tag or commit is pinned. When a board's folder has a `design.yaml`, the
link can name its entry alone, as `board: boards/a/a.tgz@main`, and the companions it declares are
linked with it. A design entry's `flatten_hierarchy: true` reads its hierarchical netlist whole, for a
board whose folder has no `design.yaml` saying so. Set on the entry, it wins over what a linked
`design.yaml` declares (agni issue 1887). A project's `designs` moves the series holding each
listed design into that project, since a series names its project (agni issue 2441). A mount whose
folder holds a `project.yaml` serves the project it declares, and that project applies the rule sets
linked from the same folder, at any ref (agni issue 2599). In the file above, a `project.yaml` at
the root of `packs` would apply `rulesets/house` to every design whose series sits in it.

- With the compose bundle, put the file at `bootstrap/bootstrap.yaml` and set
  `AGNI_BOOTSTRAP=/etc/agni/bootstrap/bootstrap.yaml` in `.env`. Secret files go in
  `secrets/connections/`, which the server reads at `/run/agni/connections/`.
- With the chart, put the same YAML under `bootstrap` in your values. The chart writes it into the
  server's `serve.yaml` and restarts the pod when it changes. Secret files come from the Secret that
  `connectionSecrets` names.

At start the server applies the entries in order, connections first, then mounts, libraries, rule sets,
designs and projects. An entry that already matches is left alone, so a restart reads no file again. An entry
whose source changed is linked again. One that fails is logged by name, and the server tries again
after 5 seconds, then 10, and so on up to every 5 minutes. `/readyz` answers 503 with the failed
entries until every one applies, and the chart's readiness probe asks it. A first install often
fails at the mounts until the App is installed on the repo, and then turns ready by itself.

The server keeps what the file doesn't name. Say someone made `designs/alice-test` by hand, and the
team took `psu` out of the file. The log then says

```
bootstrap: designs/alice-test, designs/psu are in the store but not in bootstrap.yaml; set prune: true to delete them
```

With `prune: true` at the top of the file, the next start deletes them. Prune covers designs, their
artifacts, libraries, rule sets and projects, and never a connection or a mount. A companion that a link of a named
entry brought in counts as named, so a prune keeps it. Its source names that entry as
`companion_of` (agni issue 1890). Bootstrap makes no reports, so
`agni reports create` still makes one when someone asks.

## Keep the server's settings in one file

Say you run `agni serve` yourself, outside the bundle and the chart. Its settings then sit on one
long command line. `agni serve --config serve.yaml` reads them from a file instead (agni issue 1853).

```yaml
addr: ":8443"
store: file:///srv/agni/meta
uploads: file:///srv/agni/files
auth: tokens
public_url: https://agni.example.com
connections_key: file:/srv/agni/secrets/connections.key
tls:
  cert: /srv/agni/tls.crt
  key: /srv/agni/tls.key
github:
  api: https://github.example.com/api/v3
  client_id: Iv1.0123456789abcdef
  client_secret: file:/srv/agni/secrets/github-client-secret
  allow: [org:acme]
  webhook_secret: file:/srv/agni/secrets/github-webhook-secret
bootstrap: /srv/agni/bootstrap.yaml
access:
  - source: github://hw/baseboard
    allow: ["local:*", "oidc:*"]
```

Each key names a flag from `agni serve --help`, with underscores for dashes. Sections nest, so
`github: {client_id: ...}` sets `--github-client-id`, as a flat `github_client_id` would. A list
sets a flag that takes several values. `bootstrap` names the file from the section above, or holds
its entries inline. A secret stays an `env:` or `file:` reference. `access` lists the private repos
that people who sign in may read with no GitHub token of their own, as the next section shows.

An `azure:` section holds a customer's whole Azure setup and sets the flags it stands for, as
[Running on Azure](#running-on-azure) shows with the chart's values. In `serve.yaml` its keys are
snake_case, such as `identity: {client_id: ...}` and `storage: {event_secret: file:...}`.

A flag typed on the command line wins over the file. A key that names no flag stops the server
before it listens, so a typo can't slip by. A relative path resolves against the folder the server
starts in, as it does on the command line.

The chart hands the server a file like this one. It writes its values into a `serve.yaml`
ConfigMap and passes `--config` alone. `serve` in the values holds any setting the chart doesn't
make itself, such as `poll: 5m`. The compose bundle still passes flags from `.env`, and reads its
grants from `access.yaml` beside `compose.yaml`.

## Check who can open it

Ask someone who can't read `hw/baseboard` on GitHub to sign in and open `designs/bb`. agni refuses
them as `permission_denied`, naming the repo, whether they ask for the design by name, check it or
fetch one of its files. `agni designs list` leaves it out for them. agni asks GitHub with their own
token each time, and keeps the answer for a minute.

Say the team signs in with local accounts or through Entra, and nobody holds a GitHub token. Each
of them is refused the same way. When you have already chosen who may sign in, let the server's own
access to the repo stand for them (agni issue 1889). Add an `access` list to `serve.yaml`, or pass
`--grant 'github://hw/baseboard=local:*,oidc:*'`:

```yaml
access:
  - source: github://hw/baseboard
    allow: ["local:*", "oidc:*"]
```

A pattern is `*` for anyone signed in, a prefix such as `local:*`, `oidc:*` or `github:*`, one
person such as `local:carol`, or a group. `oidc:group:<id>` follows the OIDC groups claim, and
`github:org:<org>` follows a GitHub org, each as the person's sign-in saw it (agni issue 1896). A person a grant admits opens the repo's designs with no GitHub token.
Anyone else still needs their own. A grant opens only its own repo. The server refuses a pattern it
can't read, and names the entry before it listens. "Opening a private repo to everyone who signs
in" in the server guide has the rest.

The compose bundle keeps its grants in `access.yaml`, next to `compose.yaml`, in the same `access`
shape (agni issue 1895). It ships granting nothing. Both agni and the datasheet workbench read it, so
a person a grant admits sees the repo on both. Edit it, then restart both with
`docker compose restart agni datasheets`. `AGNI_ACCESS_FILE` in `.env` names another file.

### Who can call /mcp

The chart serves MCP at `/mcp` by default, so Claude Code or another MCP client asks the designs
questions (see [Asking through an LLM](../asking-with-an-llm/)). It takes calls with no sign-in, from
`mcp.trustedNetworks`, which is `0.0.0.0/0` until you narrow it. A call acts as `mcp:open`, which
reads every design that no private source guards. A design linked from a private GitHub repo needs
a grant to `mcp:open`, as in the `access` list above. Narrow the networks to your own, or sign each
client in as the viewer signs people in:

```yaml
mcp:
  trustedNetworks: ["10.0.0.0/8"]   # or
  auth: oauth
```

`mcp.enabled: false` turns it off. A client connects by the URL alone, as
[Connecting to a shared server](../asking-with-an-llm/#connecting-to-a-shared-server) shows.

## What leaves the network

The server reads repos, signs people in and checks access through `AGNI_GITHUB_API`, and takes
webhooks from your GitHub Enterprise Server. With OIDC sign-in it also talks to your identity
provider. Pulling the images reaches `ghcr.io`, or the mirror `AGNI_IMAGE` names. The enterprise
exercise below runs the server behind a trap for every other host, and its last step fails if the
server reached one.

## Upgrade and back up

- To upgrade, set `AGNI_VERSION` in `.env` and run `docker compose up -d` again. With the chart, run
  `helm upgrade` with the next `--version` and the values you installed with.
- Back up the `data` volume, or the PersistentVolumeClaim, with `connections.key`. The volume holds
  the store and the uploads. With `store` on postgres or `uploads` in a bucket, back those up as you
  do the rest of your database and buckets. The prepared answers under `answers` can be built
  again, so a backup may skip them.
- With one pod, an upgrade stops the old server before starting the new one, since that server
  writes the store on its claim. With `replicas` above 1, the chart starts each new pod before it
  stops an old one, so the server keeps answering through the upgrade.

## Rehearse it first

`make exercise-enterprise` runs every step of this page against a fake GitHub Enterprise Server on
your own machine, from the App's sign-in to the refused read. `make exercise-enterprise-bundle` runs
the same steps against the compose bundle, and `make kind-up exercise-enterprise-helm` against the
chart on a kind cluster. Each prints PASS or FAIL per step, so a rehearsal shows what a real install
will need before you touch your own GitHub.
