---
title: "Deploying"
description: "Take a fresh machine or cluster to a running agni against your own GitHub Enterprise Server, signed in through your GitHub App or your identity provider."
---

Say your team keeps its boards and house rules in a GitHub Enterprise Server. You want one agni
server beside it, where each engineer signs in, links a design from a repo, and checks it under the
team's rules. Someone who can't read the repo on GitHub can't open the design in agni either. This
page takes an admin from a fresh machine to that server (agni issue 1804).
[Running the server](../running-the-server/) is the reference for each flag.

{{ includeFile "figures/deploying-bundle.svg" }}

## Before you start

- A machine with Docker, or a Kubernetes cluster with an ingress controller and Helm.
- A DNS name for the server, such as `agni.example.com`, and a certificate for it. On Kubernetes the
  ingress holds the certificate.
- Admin rights on the GitHub Enterprise Server, to register a GitHub App and install it on the org
  that holds the boards.
- The release to run, such as `v0.11.0`. Each release attaches the compose bundle and publishes the
  chart.

## Register a GitHub App

agni reads repos, signs people in and checks access through one GitHub App. Register it under the
org's Settings, Developer settings, GitHub Apps.

| Setting | Value |
|---|---|
| Callback URLs | `https://agni.example.com/signin/github/callback/` for sign-in, and `https://agni.example.com/connect/github/callback` for [importing](#import-a-design-from-github) |
| Device Flow | on, so `agni login` works from a terminal |
| Webhook URL | `https://agni.example.com/hooks/github`, with the secret you make below |
| Events | "Push", so a push to a followed branch moves the design |
| Permissions | read-only Contents and Metadata. agni never writes to a repo |

Install the App on the org, on the repos people link boards and rules from. Keep its client id, such
as `Iv1.0123456789abcdef`, and generate a client secret. A person's token then reads only repos the
App is installed on, and only those the person can see.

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

- Back up `connections.key` with the server's data. People's tokens in the store are sealed with it.
- If your own CA signed the GitHub Enterprise Server's certificate, copy that CA into `ca/`.
  Otherwise leave the folder empty, but make it.

## Start it with the compose bundle

```bash
tar -xzf agni-enterprise-v0.11.0.tar.gz && cd agni-enterprise
cp env.example .env
docker compose up -d
```

Fill in `.env` before `docker compose up`. Every server needs these lines:

| Line | Value |
|---|---|
| `AGNI_PUBLIC_URL` | `https://agni.example.com`, the URL people open |
| `AGNI_GITHUB_API` | `https://github.example.com/api/v3`, your server's REST API |
| `AGNI_GITHUB_CLIENT_ID` | the App's client id |
| `AGNI_GITHUB_ALLOW` | who may sign in, such as `org:acme`. Leave it empty to sign people in with local accounts or OIDC alone |
| `AGNI_TLS_CERT`, `AGNI_TLS_KEY`, `AGNI_CONNECTIONS_KEY_FILE`, `AGNI_GITHUB_CLIENT_SECRET_FILE`, `AGNI_GITHUB_WEBHOOK_SECRET_FILE` | the files you made above |
| `AGNI_CA_DIR` | `./ca`, the CA folder |

- `docker compose ps` shows the server healthy once it answers.
- `AGNI_PORT` is 8443 by default. Forward 443 to it, or set `AGNI_PORT=443`.
- The `data` volume holds the store, the uploads, and the prepared answers under
  `/var/lib/agni/answers`. The first open after a restart restores them.
- `AGNI_ANSWERS_STORE` moves the answers. An `s3://`, `gs://` or `azblob://` prefix shares them
  across servers, and an empty value keeps them in a temp folder. "Keeping prepared answers in a
  store" in the server guide says more.
- `docker compose --profile datasheets up -d` adds the datasheet workbench on
  `AGNI_DATASHEETS_PORT`, with the same certificate and tokens.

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
- `connectionSecrets` names a Secret mounted at `/run/agni/connections`, for tokens the server reads
  itself. The bundle's `AGNI_CONNECTION_SECRETS` folder does the same.

### Where the chart keeps data

- The store and the uploads live on a PersistentVolumeClaim, which `helm uninstall` keeps.
- `--set store=postgres://agni@db/agni` keeps the records in your database, with `PGPASSWORD` set
  through `env` from a Secret.
- `--set uploads=s3://bucket/agni` keeps the files in a bucket, with its cache on the claim.
- Prepared answers stay in memory unless `serve.answers_store` names a store, such as
  `--set serve.answers_store=s3://bucket/answers`.
- `cache.design.bytes` caps the pod's kept reads, by default half its memory limit.
  `cache.design.boardShare` and `cache.design.sheetsShare` cap one request's board and sheet parts
  within that, by default a half and a quarter (agni issue 2334).

### More than one pod

{{ includeFile "figures/deploying-helm.svg" }}

`--set replicas=3` runs three agni pods behind the Service.

- The chart needs `store` on postgres or Datastore, and `uploads`, the answers and the datasheet
  corpus in a bucket. It makes no claim, and each pod caches uploads in its own folder.
- `--set sharedFiles=true` accepts `file://` paths on a volume every pod mounts, such as an RWX
  volume from `extraVolumes`. The store still has to be `postgres://` or `datastore://` (agni issue
  2546).
- One pod at a time polls the linked sources, through a lease in the store. An `agni login` started
  on one pod finishes on any other.
- The ingress sends each design's requests to one pod, by a hash on the design's routing key. The
  pods share that key through the Secret's `diagnostics-key`, so the chart needs
  `diagnostics.key: true`.

`--set ingest.enabled=true` splits the writes off (agni issue 2331).

- The `agni-ingest` pods run `agni serve --role ingest`. The ingress routes writes, uploads and
  webhooks to them. They follow the linked sources and prepare each design into parts.
- The `replicas` pods run `--role serve`, read those parts and build nothing. They need less memory,
  and `ingest.resources` sizes the ingest pods apart.
- The chart needs `serve.answers_store` in a bucket, since both share it.
- A serve pod opens the designs the store keeps, from Designs, and offers no Files, since ingest
  prepared nothing a mount's path opens (agni issue 2621). `agni designs add` adds a mounted folder's
  boards as designs.
- A view ingest never prepared, such as an older saved revision, asks "Prepare it?" in the viewer,
  and the serve pod passes the request on to ingest (agni issue 2628).
- `make exercise-multi-replica` installs and checks this on kind, with two serve pods and one ingest
  pod.

### The datasheet side

`--set datasheets.enabled=true --set datasheets.sameHost=true` adds the workbench under
`/datasheets/` on agni's host, and read pods of `agnids params serve` for datasheet facts (agni issue
2481). One sign-in covers both (agni issue 2528), and the landing page's Datasheets card opens the
workbench (agni issue 2562).

- `datasheets.host=ds.example.com` gives the workbench its own host, with its own sign-in.
- With `store` on postgres or Datastore, the store holds the corpus, and any number of read pods
  read it (agni issue 2537). The workbench loads `datasheets.corpus`, or an earlier release's corpus
  claim, into the store once.
- With a file or sqlite store, `datasheets.corpus` names a bucket prefix, such as
  `s3://datasheets/corpus`, so `datasheets.params.replicas` can run several read pods. Without it the
  corpus sits on the workbench's claim, with one read pod.
- A release that renders only the datasheet piece, `render.only={datasheets}`, serves several agni
  releases. Each sets `datasheets.url` to its read Service,
  `http://<release>-params.<namespace>.svc:8090`.

### Running inside your platform's own chart

Say your platform deploys every app through its own chart, which can't depend on another chart. It
takes extra objects as written, in a list such as `extraObjects`. Your platform chart then runs
agni's serve pods, and agni's chart renders the ingest and hub pods for that list (agni issue 2375):

```bash
helm template agni oci://ghcr.io/panyam/charts/agni --version <release> -f values.yaml \
  --set 'render.only={ingest,hub}' > agni-pieces.yaml
```

`render.only` takes `serve`, `ingest`, `hub` and `datasheets`, each enabled. Paste
`agni-pieces.yaml` in again on each upgrade. These values fit the pods into the platform's
namespace:

| Value | Effect |
|---|---|
| `serviceAccount.name` | runs the pods as an existing ServiceAccount. The chart makes none |
| `envFrom`, `extraVolumes`, `extraVolumeMounts` | go into each agni pod as written |
| `podLabels` | joins the pod's labels |
| `image.full` | a whole image reference, such as one in your registry. The hub runs it too, so it needs a tag, not a digest |
| `config.existing` | points `--config` at a `serve.yaml` the image or a volume carries. The chart writes no ConfigMap |

Your platform's serve pods run `agni serve --config /etc/agni/serve.yaml --role=serve`, with the
`agni-serve` ConfigMap from `agni-pieces.yaml` mounted there. `--role serve` skips ingest-only keys
such as `poll` and `bootstrap` (agni issue 2374). The platform chart also has to set these:

- The route hashes on the `X-Agni-Design` header if it can, such as ingress-nginx's
  `nginx.ingress.kubernetes.io/upstream-hash-by: "$http_x_agni_design"`. A route that can't still
  works, since a serve pod reads another pod's stored snapshot (agni issue 2382).
- The serve pods pass `--ingest-url=http://agni-ingest:80`, so a write that reaches one streams on to
  ingest (agni issue 2372). Routing writes straight to `agni-ingest` saves the hop. The Ingress
  that `helm template` renders from `templates/service.yaml` lists those paths.
- The readiness probe asks `/readyz`. A serve pod answers 503 until every stored design is prepared
  for its build, or `--ready-wait` (10 minutes) passes (agni issue 2373). An upgrade keeps the old
  pods serving meanwhile.
- `OTEL_EXPORTER_OTLP_ENDPOINT` names the hub, `http://agni-telemetry:4318`, so the serve pods'
  telemetry reaches the same tap.

The datasheet pods paste in the same way (agni issue 2554). `--set datasheets.enabled=true --set
'render.only={datasheets}'` renders two Deployments and their Services:

- `agni-datasheets` is the workbench, on port 80.
- `agni-params` holds the read pods, `agnids params serve`, on port 8090.
- Without a bucket in `datasheets.corpus`, it also renders the `agni-corpus` claim the two share.

The table's values apply to both pods, so a workload identity can sign them in to a bucket corpus.
Three values apply to the datasheet pods alone:

- `datasheets.image.full` names the agnids image as written, such as a digest in your registry.
- `datasheets.extraVolumes` and `datasheets.extraVolumeMounts` add to both pods.
- `datasheets.connectionsKey` names the workbench's sealing key, `file:<path>` or `env:<NAME>`, as
  `agni serve --connections-key` takes it. The pods then mount no chart Secret.

Your agni pods' `serve.yaml` sets `datasheets: [http://agni-params:8090]` and `workbench_url:`, the
host people open the workbench on, such as `https://agni.example.com`. agni adds the `/datasheets/`
path. For one sign-in, route the prefix `/datasheets/` on agni's host to `agni-datasheets` on port
80.

The image runs as uid 10001, so a pod that sets only `runAsNonRoot` starts. `make -C exercises
platform-chart` runs this on kind with a stand-in platform chart, and prints `WAIT #N` for each step
a mission ticket still has to fix.

On a test cluster, `telemetryHub.ingress.enabled` routes the hub's tap at
`https://<ingress.host>/otel/tap`, so `agni telemetry tap` needs no port-forward. The tap shows every
pod's numbers, traces and logs, so `telemetryHub.ingress.annotations` can put auth in front of it.
The hub's OTLP port never gets a route.

## Sign in

Open `https://agni.example.com` and sign in with GitHub. The server keeps your GitHub token, sealed,
as your own connection. From a terminal:

```bash
agni login --remote https://agni.example.com
```

### Signing in through your identity provider instead

For Entra ID, Okta or Google Workspace, register a client there with the redirect URI
`https://agni.example.com/signin/oidc/callback/`. Turn on its device flow if it has one.

- With the bundle, fill in `AGNI_OIDC_ISSUER`, `AGNI_OIDC_CLIENT_ID`, `AGNI_OIDC_ALLOW`, such as
  `domain:example.com`, and `AGNI_OIDC_LABEL`. Put the client's secret in a file under
  `secrets/connections/`, and set `AGNI_OIDC_CLIENT_SECRET=file:/run/agni/connections/<file>`.
- With the chart, add `oidc-client-secret` to the `agni` Secret and set `oidc.issuer`,
  `oidc.clientID`, `oidc.allow` and `oidc.label`.

On Entra ID, `domain:` admits a work account only with the `xms_edov` optional claim, or with
`AGNI_OIDC_ALLOW_UNVERIFIED_EMAIL=true` (the chart's `oidc.allowUnverifiedEmail`) on your own single
tenant. The server guide's [Entra ID](../server-sign-in/#entra-id) section walks through it.

`/signin` then offers both. Someone who signs in through the provider holds no GitHub connection, and
adds their own before linking from a private repo:

```bash
agni login --remote https://agni.example.com --with oidc
agni connections add mine --mine --github-token env:GITHUB_TOKEN --remote https://agni.example.com
```

### Signing in with a local account

Say someone has no GitHub account and no login at your identity provider. Make them a local account
with a username and password (agni issues 1815 and 1879).

1. Turn the form on. With the bundle, set `AGNI_LOCAL_ACCOUNTS=true` in `.env` and run
   `docker compose up -d` again. With the chart, set `localAccounts` to true and upgrade.
2. Make the account where the server runs, piping the password into the container or the pod:

```bash
printf '%s\n' "$CAROL_PASSWORD" | docker compose exec -T agni \
  agni users add carol --store file:///var/lib/agni/meta --password-stdin
printf '%s\n' "$CAROL_PASSWORD" | kubectl exec -i deploy/agni -- \
  agni users add carol --store file:///var/lib/agni/meta --password-stdin
```

With the chart's `store` set to a database, pass that URL to `--store`. Carol signs in at `/signin`
with the form, or from a terminal:

```bash
printf '%s\n' "$CAROL_PASSWORD" | agni login --remote https://agni.example.com --with local \
  --user carol --password-stdin
```

She adds her own GitHub connection with `agni connections add --mine`, as above. "Signing in with a
local account" in the server guide covers `agni users ls`, `rm` and `passwd`.

### Running on Azure

Say Contoso wants agni on their own Azure. Their boards go into a Blob Storage container, the store
sits on Azure Database for PostgreSQL, and people sign in through Entra ID. The chart takes all of
that in one `azure:` block. The pod signs in as a managed identity with no key or password (agni
issues 1910 and 2267).

{{ includeFile "figures/deploying-azure.svg" }}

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
its flags:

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

- A key left out leaves its part off. A flat value for the same flag, such as `store`, is refused.
- `postgres.auth: password` reads `PGPASSWORD` from `env` instead. `postgres.sslmode` overrides
  `require`, and `signin.issuer` overrides the tenant's issuer.
- Leave `github.clientID` empty. The Secret needs only `connections-key`, `oidc-client-secret` and
  `azure-event-secret`.
- The chart names the new key for the old `azure.workloadIdentity.clientId`, `azure.azblobEndpoint`
  and `azure.eventSecret`.
- `cache.uploads.maxBytes`, once `uploadsCache.maxBytes`, bounds the pod's local copies of uploads,
  by default half the free space at start
  ([the store and the uploads](../server-designs/#the-store-and-the-uploads), agni issue 2305).

#### What to make in Azure first

1. A user-assigned managed identity, federated with the release's ServiceAccount
   (`system:serviceaccount:<namespace>:<release>`) on the AKS cluster's OIDC issuer.
2. Role assignments for that identity. agni writes to the container that holds uploads and answers,
   and only reads the design container.
   ```bash
   az role assignment create --assignee <identity> --role "Storage Blob Data Contributor" \
     --scope /subscriptions/<sub>/resourceGroups/<rg>/providers/Microsoft.Storage/storageAccounts/contosoboards/blobServices/default/containers/agni
   az role assignment create --assignee <identity> --role "Storage Blob Data Reader" \
     --scope /subscriptions/<sub>/resourceGroups/<rg>/providers/Microsoft.Storage/storageAccounts/contosoboards/blobServices/default/containers/designs
   ```
3. An app registration for sign-in.
   - The redirect URI is `<publicURL>/signin/oidc/callback/`.
   - Make a client secret, and put it in the chart's Secret as `oidc-client-secret`.
   - Add a groups claim to the ID token. An Entra work account carries no `email_verified`, so allow
     by `group:<object id>`. Or set `signin.allowUnverifiedEmail: true` for a `domain:` rule on a
     single-tenant app.
   - Turn on "Allow public client flows", so `agni login --with oidc` signs in from a terminal
     through Entra's device flow.
4. The Postgres role, as [the section below](#a-postgres-server-that-takes-entra-id-sign-in-only)
   shows.
5. With `storage.eventSecret: true`, an Event Grid subscription on the storage account. It sends
   `BlobCreated` and `BlobDeleted` to `<publicURL>/hooks/azure?key=<secret>`. Put the same secret in
   the chart's Secret as `azure-event-secret`. Without it, set `serve.poll`, and the server looks at
   the design containers on that interval.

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

It pings the store, writes and reads one probe blob, lists each design container, reads the issuer's
discovery document, and fetches the identity's token. It reads no design, never listens, and exits 1
when a check fails (agni issue 2269).

The compose bundle takes the same settings in `.env` (agni issue 2005). On an Azure VM agni signs in
as the VM's managed identity, and `AZURE_CLIENT_ID` picks one of several. `AGNI_AZBLOB_ENDPOINT`
names a national cloud. `AGNI_AZURE_EVENT_SECRET` names a file holding the Event Grid secret.
`access.yaml` takes `write:`, naming who may publish into a source. The server guide's
[Azure Blob Storage](../server-designs/#azure-blob-storage) section has more.

#### Try the whole setup on a sandbox subscription

`make exercise-azure` walks this setup on kind with stand-ins for Azure. `AZURE=live` walks the same
six steps against a real subscription (agni issue 2266). It needs the five things above in a
sandbox, kubectl on the AKS cluster, an `az login` with Storage Blob Data Contributor, `bin/agni`,
and two test users, one in the allowed group and one outside it.

| Variable | What it names |
|---|---|
| `AZURE_TENANT` | the tenant, such as `contoso.onmicrosoft.com` |
| `AZURE_IDENTITY_CLIENT_ID` | the managed identity, federated with the release's ServiceAccount |
| `AZURE_STORAGE_ACCOUNT` | the storage account the run makes its two containers in |
| `AZURE_PG_HOST`, `AZURE_PG_ROLE` | the Postgres server and the identity's role. `AZURE_PG_DATABASE` and `AZURE_PG_SCHEMA` default to `agni` |
| `AZURE_SIGNIN_CLIENT_ID`, `AZURE_SIGNIN_SECRET` | the app registration and its secret |
| `AZURE_GROUP` | the object id of the group people must be in |
| `AZURE_PUBLIC_URL`, `AZURE_TLS_CERT`, `AZURE_TLS_KEY` | the address the ingress serves, and its certificate and key files |
| `AZURE_POD_CIDR` | the cluster's pod range, where the ingress controller runs |

```bash
make agni
AZURE=live AGNI_IMAGE=ghcr.io/panyam/agni AGNI_VERSION=<release> make -C exercises azure
```

The run makes two containers, a namespace and a release, and removes them unless `KEEP=1`.
`DRY_RUN=1` only checks the variables and renders the chart. Steps 3 and 6 print a device code. Sign
in as the named user in a private window. The first must get in, and the second must be refused.

#### A Postgres server that takes Entra ID sign-in only

Many Azure Database for PostgreSQL Flexible Servers turn password sign-in off. agni then signs in
with an Entra ID access token, fetched as the workload identity that reaches Blob Storage (agni issue
2031). `azure.postgres` asks for that. Outside the chart, add `azure_auth=entra` to the store URL and
leave `PGPASSWORD` unset.

The URL's user is the Postgres role, often an Entra group holding the identity. An Entra
administrator makes the role in the `postgres` database, and a schema in agni's database:

```sql
-- in the postgres database
SELECT * FROM pgaadauth_create_principal('agni-app', false, false);
-- in the agni database
CREATE SCHEMA agni;
GRANT USAGE, CREATE ON SCHEMA agni TO "agni-app";
```

- agni creates its tables in the schema `search_path` names, and never creates a schema. The role
  needs `CREATE` on that one schema, and nothing on the database or on `public`.
- Each new connection fetches a current token, and the pool retires a connection after 45 minutes.
- An operator runs `agni users` or `agni token` from their machine with the same URL. With no
  workload identity there, agni uses the Azure CLI, so `az login` first, as a member of the role's
  group.

### Calling it by your own name

The pages, the sign-in page and the downloaded check report can say "Acme EDA" in place of Agni
(agni issue 1986). The `agni` commands keep their name.

- With the bundle, set `AGNI_BRAND_NAME`, and optionally `AGNI_BRAND_NOTE`, in `.env`. For a logo,
  put the image in `./brand` and set `AGNI_BRAND_LOGO=/etc/agni/brand/acme.svg`, or an `https://`
  URL.
- With the chart, set `brand.name` and `brand.note`. For a logo, make a ConfigMap holding it under
  the key `logo` and name it in `brand.logoConfigMap`, or set `brand.logo` to an `https://` URL.

```bash
kubectl create configmap agni-brand --from-file=logo=acme.svg
helm upgrade agni deploy/helm/agni --reuse-values \
  --set brand.name="Acme EDA" --set brand.logoConfigMap=agni-brand
```

## Link a design and a rule set

The admin gives the server its own connection to the team's repos, and mounts the repo that holds a
board. A token for scripts comes from `docker compose exec agni agni token create admin --store
file:///var/lib/agni/meta`, or the same command through `kubectl exec deploy/agni --`.

```bash
agni connections add hw --seal --github-token env:HW_TOKEN --remote https://agni.example.com
agni mounts add board github://hw/baseboard --ref main --connection hw --remote https://agni.example.com
agni mounts add packs github://hw/agni-packs --ref main --connection hw --remote https://agni.example.com
```

`--seal` reads the token where the CLI runs and seals it in the store. `agni connections rotate hw
--github-token env:HW_TOKEN_NEXT --remote https://agni.example.com` replaces it in place.

An engineer then links a design and the team's rule set, and checks one under the other. Each design
names the commit it read.

```bash
agni designs create bb --remote https://agni.example.com
agni designs link bb schematic board/hw/bb.kicad_sch@main --remote https://agni.example.com
agni rulesets link house packs@main --remote https://agni.example.com
agni check designs/bb --rule-set house --remote https://agni.example.com
```

No repo to try this with yet? [Try it on a new install](#try-it-on-a-new-install) uses a public
board and agni's sample house rules.

## Import a design from GitHub

Say a new hire signs in with a local account and wants a board from a private repo (agni issue
2036). They import it. An import copies one commit into the server's storage. Everyone on the server
then opens the design, and reading it never reaches GitHub.

```mermaid
flowchart LR
    P["the importer"] -->|"their own GitHub connection,<br/>or /connect/github to make one"| G["the repo, one commit"]
    G -->|"a copy"| S["the server's storage"]
    S --> E["everyone on the server"]
```

The import reads GitHub through the importer's own connection. Someone with none gets a link to
`/connect/github`, which runs the App's web flow and keeps their token, leaving their sign-in alone.
The **New** dialog's **Import from GitHub** form opens that link in a window, then imports. From a
terminal:

```bash
agni designs import bb hw/baseboard@rev-b --remote https://agni.example.com
agni designs import bb hw/baseboard@rev-c --remote https://agni.example.com
agni designs revisions bb --remote https://agni.example.com
```

- The second import adds a revision to the same design, and the revision diff compares the two.
- Each revision names the repo, the ref and the commit it came from.
- Re-importing the same commit changes nothing.
- `--folder` names the folder in the repo that holds the design, when it isn't the root.

The connect page needs `--github-client-id`, `--github-client-secret` and `--connections-key`.
Without `--github-allow`, the App only connects GitHub and the sign-in page has no GitHub button.
That is the bundle with `AGNI_GITHUB_ALLOW` empty, and the chart with `github.allow` unset (agni issue
2071). A server with `--auth` off shares the first connection anyone makes, until its token expires
or is revoked.

An import is a copy, and the importer decides that everyone on the server may read it.

- A design whose `design.yaml` extends a `project.yaml` brings the project's sections along as
  resources and a rule set, open to everyone too. Each re-import replaces them with the commit's
  project.
- An operator's grant lets someone read a repo's mounts, but holds no token. Their import still asks
  them to connect GitHub.
- A design imported from a branch, or from no ref, notices a push through the App's webhook (agni
  issue 2076). It reads nothing, since the push names no one. The design's page and
  `agni designs artifacts` say a newer commit is waiting, and someone imports again.
- A design imported at a tag or a commit follows nothing.

## Try it on a new install

Say you want to see a review before anyone adds a real design. Antmicro publishes NVIDIA's Jetson AGX
Thor baseboard under Apache-2.0, and `examples/jetson-project` holds house rules for it (agni issue
1805). Make an empty repo `hw/jetson-agx-thor-baseboard`, install the App on it, and copy the board
in. Antmicro tags no revisions, so tag the two commits agni's samples use:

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
fail, and each failure names the nets behind it.

- "Every rail carries a bulk capacitor" fails on `VCC_IN`.
- "Every I2C bus has pull-ups" lists the camera buses.
- The CAN item reads not-applicable, since the board has no CAN.

`agni diff designs/jetson@1.1.2 designs/jetson@1.1.3 --remote https://agni.example.com` shows what
changed between the two revisions.

In a browser, open `https://agni.example.com/designs/jetson`, expand **Validate against...** under
Reports, tick the rule set, and press **Run and keep the report**. Each rule's row opens to its nets.

![The Jetson design's page after Validate against the jetson-rules rule set, with the bulk-cap row open on VCC_IN]({{.Site.PathPrefix}}/static/images/guide/deploying-try-report.png)

## Declare what the server holds

Say the pod comes back on a new node with an empty volume. The commands above live in someone's
shell history. A bootstrap file lists the same things, and the server makes them at every start
(agni issue 1808).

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

Each entry does what the matching command does.

- A `libraries:` entry reads the `project.yaml` in its linked folder. It keeps the reading sections
  as resources under the entry's id, `lexicons/house`, `bomMappings/house`, `partLists/house`,
  `symbolPacks/house` and a module per `lib:` module, as `agni config push` makes them (agni issue
  2692). A start after the folder changed replaces each resource whose content differs.
- A design's `libraries:` names the plan's entries in order. The design's read config names what
  they keep, and a later entry's lexicon, BOM mapping or part list replaces an earlier one's.
- A connection names where its secret is, as `env:` or `file:`, and never holds one. The file can
  sit in a ConfigMap or in Git.
- A connection's `kind` is `github-app` with `app_id`, `installation_id` and `key`, or
  `github-token` with `token`, or `aws`, `gcp` or `entra`.
- A link reads `<mount>[/<path>][@<ref>]`, as `agni designs link` takes it. A branch is followed,
  and a tag or commit is pinned.
- When a board's folder has a `design.yaml`, the link can name its entry alone, as
  `board: boards/a/a.tgz@main`. The companions it declares are linked with it.
- A design entry's `flatten_hierarchy: true` reads its hierarchical netlist whole, for a board whose
  folder has no `design.yaml` saying so. It wins over a linked `design.yaml` (agni issue 1887).
- A project's `designs` moves the series holding each listed design into that project, since a
  series names its project (agni issue 2441).
- A mount whose folder holds a `project.yaml` serves the project it declares. That project applies
  the rule sets linked from the same folder, at any ref (agni issue 2599). Above, a `project.yaml`
  at the root of `packs` would apply `rulesets/house` to every design whose series sits in it.

Where the file goes:

- With the compose bundle, put it at `bootstrap/bootstrap.yaml` and set
  `AGNI_BOOTSTRAP=/etc/agni/bootstrap/bootstrap.yaml` in `.env`. Secret files go in
  `secrets/connections/`, which the server reads at `/run/agni/connections/`.
- With the chart, put the same YAML under `bootstrap` in your values. The chart writes it into the
  server's `serve.yaml`, and restarts the pod when it changes. Secret files come from the Secret
  `connectionSecrets` names.

```mermaid
flowchart LR
    C["connections"] --> M["mounts"] --> L["libraries"] --> R["rule sets"] --> D["designs"] --> P["projects"]
```

At start the server applies the entries in that order.

- An entry that already matches is left alone, so a restart reads no file again.
- An entry whose source changed is linked again.
- A failed entry is logged by name. The server retries after 5 seconds, then 10, and so on up to
  every 5 minutes.
- `/readyz` answers 503 with the failed entries until every one applies, and the chart's readiness
  probe asks it. A first install often fails at the mounts until the App is installed on the repo,
  and then turns ready by itself.

The server keeps what the file doesn't name. Say someone made `designs/alice-test` by hand, and the
team took `psu` out of the file. The log then says:

```
bootstrap: designs/alice-test, designs/psu are in the store but not in bootstrap.yaml; set prune: true to delete them
```

With `prune: true` at the top of the file, the next start deletes them.

- Prune covers designs, their artifacts, rule sets and projects. It never deletes a connection, a
  mount, or a resource a `libraries:` entry kept.
- A companion that a named entry's link brought in counts as named, so a prune keeps it. Its source
  names that entry as `companion_of` (agni issue 1890).
- Bootstrap makes no reports. `agni reports create` still makes one when someone asks.

## Keep the server's settings in one file

Say you run `agni serve` yourself, outside the bundle and the chart. Its settings then sit on one
long command line. `agni serve --config serve.yaml` reads them from a file instead
(agni issue 1853).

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

- Each key names a flag from `agni serve --help`, with underscores for dashes.
- Sections nest, so `github: {client_id: ...}` sets `--github-client-id`, as a flat
  `github_client_id` would.
- A list sets a flag that takes several values.
- `bootstrap` names the file from the section above, or holds its entries inline.
- A secret is an `env:` or `file:` reference.
- `access` lists private repos that signed-in people may read with no GitHub token of their own, as
  the next section shows.
- An `azure:` section sets the flags it stands for, as [Running on Azure](#running-on-azure) shows
  with the chart's values. In `serve.yaml` its keys are snake_case, such as
  `identity: {client_id: ...}` and `storage: {event_secret: file:...}`.

A flag on the command line wins over the file. A key that names no flag stops the server before it
listens, so a typo can't slip by. A relative path resolves against the folder the server starts in.

The chart writes its values into a `serve.yaml` ConfigMap and passes `--config` alone. `serve` in
the values holds any setting the chart doesn't make itself, such as `poll: 5m`. The compose bundle
still passes flags from `.env`, and reads its grants from `access.yaml` beside `compose.yaml`.

## Check who can open it

Ask someone who can't read `hw/baseboard` on GitHub to open `designs/bb`. agni refuses them as
`permission_denied`, naming the repo, for a check or a file fetch too. `agni designs list` leaves it
out. agni asks GitHub with their token, and keeps the answer for a minute.

A team that signs in through local accounts or Entra holds no GitHub tokens, so all are refused. A
grant lets the server's own access stand for them (agni issue 1889). Add an `access` list to
`serve.yaml`, or pass `--grant 'github://hw/baseboard=local:*,oidc:*'`:

```yaml
access:
  - source: github://hw/baseboard
    allow: ["local:*", "oidc:*"]
```

| Pattern | Admits |
|---|---|
| `*` | anyone signed in |
| `local:*`, `oidc:*`, `github:*` | anyone signed in that way |
| `local:carol` | one person |
| `oidc:group:<id>` | members of an OIDC group, from the groups claim |
| `github:org:<org>` | members of a GitHub org |

- Group and org membership is what the person's sign-in saw (agni issue 1896).
- A person a grant admits opens the repo's designs with no GitHub token. Anyone else still needs
  their own.
- A grant opens only its own repo.
- The server refuses a pattern it can't read, and names the entry before it listens.

"Opening a private repo to everyone who signs in" in the server guide has the rest.

The bundle keeps its grants in `access.yaml` beside `compose.yaml`, granting nothing at first (agni
issue 1895). agni and the datasheet workbench both read it. Edit it, then run `docker compose
restart agni datasheets`. `AGNI_ACCESS_FILE` names another file.

### Who can call /mcp

The chart serves MCP at `/mcp` by default, so Claude Code or another MCP client can ask the designs
questions (see [Asking through an LLM](../asking-with-an-llm/)).

- It takes calls with no sign-in from `mcp.trustedNetworks`, which is `0.0.0.0/0` until you narrow
  it.
- A call acts as `mcp:open`, which reads every design that no private source guards.
- A design from a private GitHub repo needs a grant to `mcp:open`, in the `access` list above.

Narrow the networks to your own, or sign each client in as the viewer signs people in:

```yaml
mcp:
  trustedNetworks: ["10.0.0.0/8"]   # or
  auth: oauth
```

`mcp.enabled: false` turns it off. A client connects by the URL alone, as
[Connecting to a shared server](../asking-with-an-llm/#connecting-to-a-shared-server) shows.

## What leaves the network

- The server reads repos, signs people in and checks access through `AGNI_GITHUB_API`.
- It takes webhooks from your GitHub Enterprise Server.
- With OIDC sign-in it talks to your identity provider.
- Pulling the images reaches `ghcr.io`, or the mirror `AGNI_IMAGE` names.

The enterprise exercise below runs the server behind a trap for every other host. Its last step
fails if the server reached one.

## Upgrade and back up

- To upgrade, set `AGNI_VERSION` in `.env` and run `docker compose up -d` again. With the chart, run
  `helm upgrade` with the next `--version` and the values you installed with.
- Back up the `data` volume, or the PersistentVolumeClaim, with `connections.key`. The volume holds
  the store and the uploads. With `store` on postgres or `uploads` in a bucket, back those up with
  your other databases and buckets. The prepared answers under `answers` can be built again, so a
  backup may skip them.
- With one pod, an upgrade stops the old server before starting the new one, since that server
  writes the store on its claim. With `replicas` above 1, the chart starts each new pod before it
  stops an old one, so the server keeps answering through the upgrade.

## Rehearse it first

`make exercise-enterprise` runs every step of this page against a fake GitHub Enterprise Server on
your machine. `make exercise-enterprise-bundle` runs them against the compose bundle, and
`make kind-up exercise-enterprise-helm` against the chart on kind. Each prints PASS or FAIL per
step.
