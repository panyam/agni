{{- define "agni.name" -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "agni.labels" -}}
app.kubernetes.io/name: agni
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version }}
{{- end -}}

{{- define "agni.selector" -}}
app.kubernetes.io/name: agni
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/component: server
{{- end -}}

{{- define "agni.ingestSelector" -}}
app.kubernetes.io/name: agni
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/component: ingest
{{- end -}}

{{/* The rpcs and paths the ingress sends to the ingest pods with ingest.enabled (agni issue 2331):
every write, the blob uploads a write reads, and the webhooks that start syncs. They match
server.WriteProcedures and server.HookPaths, which deploy/helm_test.go holds them to. */}}
{{- define "agni.ingestPaths" -}}
- /agni.v1.webapi.DesignService/CreateDesign
- /agni.v1.webapi.DesignService/UpdateDesign
- /agni.v1.webapi.DesignService/FreezeDesign
- /agni.v1.webapi.DesignService/DeleteDesign
- /agni.v1.webapi.DesignService/UpdateArtifact
- /agni.v1.webapi.DesignService/BatchUpdateArtifacts
- /agni.v1.webapi.DesignService/ImportDesignFiles
- /agni.v1.webapi.DesignService/AddDesigns
- /agni.v1.webapi.DesignService/DeleteArtifact
- /agni.v1.webapi.DesignService/LinkArtifact
- /agni.v1.webapi.DesignService/UnlinkArtifact
- /agni.v1.webapi.DesignService/SyncDesign
- /agni.v1.webapi.DesignService/ImportDesign
- /agni.v1.webapi.LibraryService/CreateLibrary
- /agni.v1.webapi.LibraryService/UpdateLibrary
- /agni.v1.webapi.LibraryService/DeleteLibrary
- /agni.v1.webapi.LibraryService/ImportLibraryFiles
- /agni.v1.webapi.LibraryService/LinkLibrary
- /agni.v1.webapi.LibraryService/UnlinkLibrary
- /agni.v1.webapi.LibraryService/SyncLibrary
- /agni.v1.webapi.RuleSetService/CreateRuleSet
- /agni.v1.webapi.RuleSetService/UpdateRuleSet
- /agni.v1.webapi.RuleSetService/DeleteRuleSet
- /agni.v1.webapi.RuleSetService/ImportRuleSetFiles
- /agni.v1.webapi.RuleSetService/LinkRuleSet
- /agni.v1.webapi.RuleSetService/UnlinkRuleSet
- /agni.v1.webapi.RuleSetService/SyncRuleSet
- /agni.v1.webapi.PackDraftService/CreatePackDraft
- /agni.v1.webapi.PackDraftService/UpdatePackDraft
- /agni.v1.webapi.PackDraftService/DeletePackDraft
- /agni.v1.webapi.PackDraftService/TryPackDraft
- /agni.v1.webapi.PackDraftService/CommitPackDraft
- /agni.v1.webapi.LexiconService/CreateLexicon
- /agni.v1.webapi.LexiconService/UpdateLexicon
- /agni.v1.webapi.LexiconService/DeleteLexicon
- /agni.v1.webapi.LexiconService/CreateLexiconAssignment
- /agni.v1.webapi.LexiconService/UpdateLexiconAssignment
- /agni.v1.webapi.LexiconService/DeleteLexiconAssignment
- /agni.v1.webapi.LexiconService/BatchUpdateLexiconAssignments
- /agni.v1.webapi.LexiconService/CreateLexiconKey
- /agni.v1.webapi.LexiconService/UpdateLexiconKey
- /agni.v1.webapi.LexiconService/DeleteLexiconKey
- /agni.v1.webapi.LexiconService/BatchUpdateLexiconKeys
- /agni.v1.webapi.BomMappingService/CreateBomMapping
- /agni.v1.webapi.BomMappingService/UpdateBomMapping
- /agni.v1.webapi.BomMappingService/DeleteBomMapping
- /agni.v1.webapi.PartListService/CreatePartList
- /agni.v1.webapi.PartListService/DeletePartList
- /agni.v1.webapi.PartListService/CreateApprovedPart
- /agni.v1.webapi.PartListService/UpdateApprovedPart
- /agni.v1.webapi.PartListService/DeleteApprovedPart
- /agni.v1.webapi.PartListService/BatchUpdateApprovedParts
- /agni.v1.webapi.SymbolPackService/CreateSymbolPack
- /agni.v1.webapi.SymbolPackService/UpdateSymbolPack
- /agni.v1.webapi.SymbolPackService/DeleteSymbolPack
- /agni.v1.webapi.SymbolPackService/ImportSymbolPackFiles
- /agni.v1.webapi.SymbolPackService/CreateSymbol
- /agni.v1.webapi.SymbolPackService/UpdateSymbol
- /agni.v1.webapi.SymbolPackService/DeleteSymbol
- /agni.v1.webapi.SymbolPackService/BatchUpdateSymbols
- /agni.v1.webapi.ModuleService/CreateModule
- /agni.v1.webapi.ModuleService/UpdateModule
- /agni.v1.webapi.ModuleService/DeleteModule
- /agni.v1.webapi.RuleSetEdgeClassService/CreateRuleSetEdgeClass
- /agni.v1.webapi.RuleSetEdgeClassService/UpdateRuleSetEdgeClass
- /agni.v1.webapi.RuleSetEdgeClassService/DeleteRuleSetEdgeClass
- /agni.v1.webapi.RuleSetEdgeClassService/BatchUpdateRuleSetEdgeClasses
- /agni.v1.webapi.RuleSetGroupKindService/CreateRuleSetGroupKind
- /agni.v1.webapi.RuleSetGroupKindService/UpdateRuleSetGroupKind
- /agni.v1.webapi.RuleSetGroupKindService/DeleteRuleSetGroupKind
- /agni.v1.webapi.RuleSetGroupKindService/BatchUpdateRuleSetGroupKinds
- /agni.v1.webapi.RuleSetAssertService/CreateRuleSetAssert
- /agni.v1.webapi.RuleSetAssertService/UpdateRuleSetAssert
- /agni.v1.webapi.RuleSetAssertService/DeleteRuleSetAssert
- /agni.v1.webapi.RuleSetAssertService/BatchUpdateRuleSetAsserts
- /agni.v1.webapi.WorkspaceService/CreateMount
- /agni.v1.webapi.WorkspaceService/DeleteMount
- /agni.v1.webapi.WorkspaceService/CreateMountWebhook
- /agni.v1.webapi.WorkspaceService/WriteMountFiles
- /agni.v1.webapi.ConnectionService/CreateConnection
- /agni.v1.webapi.ConnectionService/DeleteConnection
- /agni.v1.webapi.ConnectionService/RotateConnection
- /agni.v1.webapi.ProjectService/CreateProject
- /agni.v1.webapi.ProjectService/UpdateProject
- /agni.v1.webapi.ProjectService/DeleteProject
- /agni.v1.webapi.ProjectService/CreateSeries
- /agni.v1.webapi.ProjectService/UpdateSeries
- /agni.v1.webapi.ProjectService/DeleteSeries
- /agni.v1.webapi.SnapshotService/UploadBlobs
- /agni.v1.webapi.SnapshotService/UpdateSnapshot
- /agni.v1.webapi.SnapshotService/DeleteSnapshot
- /agni.v1.webapi.SnapshotService/PrepareSnapshot
- /hooks/github
- /hooks/msgraph
- /hooks/azure
{{- end -}}

{{- define "agni.dsSelector" -}}
app.kubernetes.io/name: agni
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/component: datasheets
{{- end -}}

{{- define "agni.paramsSelector" -}}
app.kubernetes.io/name: agni
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/component: params
{{- end -}}

{{/* agni.dsCorpus is where the datasheet corpus lives: datasheets.corpus, a bucket prefix, or the
workbench's claim (agni issue 2481). */}}
{{- define "agni.dsCorpus" -}}
{{- .Values.datasheets.corpus | default "file:///corpus" -}}
{{- end -}}

{{/* agni.dsEndpoints are the bucket API flags the read pods and the workbench take, from the same
serve settings the agni pods read a bucket through. */}}
{{/* agni.dsAnswers is the answers store the workbench keeps pushed datasheets' pages in, beside the
designs' parts (agni issue 2577): serve.answers_store when it is a bucket, or a folder sharedFiles
puts on every pod. A folder on agni's claim is left out, since the workbench mounts the claim
read-only, and a push then says the workbench keeps no pushed datasheets. */}}
{{- define "agni.dsAnswers" -}}
{{- $answers := toString ((.Values.serve | default dict).answers_store | default "") -}}
{{- if or (regexMatch "^(s3|gs|azblob)://" $answers) (and .Values.sharedFiles (hasPrefix "file://" $answers)) -}}
{{- $answers -}}
{{- end -}}
{{- end -}}

{{- define "agni.dsEndpoints" -}}
{{- $serve := .Values.serve | default dict -}}
{{- with $serve.s3_endpoint }}
- --s3-endpoint={{ . }}
{{- end }}
{{- with $serve.gcs_endpoint }}
- --gcs-endpoint={{ . }}
{{- end }}
{{- with $serve.azblob_endpoint }}
- --azblob-endpoint={{ . }}
{{- end }}
{{- end -}}

{{/* agni.otelEnv points a pod's OpenTelemetry exporter where the agni pods push: the telemetry hub,
or otel.endpoint (agni issue 2356). */}}
{{- define "agni.otelEnv" -}}
{{- if (.Values.telemetryHub | default dict).enabled }}
- name: OTEL_EXPORTER_OTLP_ENDPOINT
  value: {{ include "telemetry-hub.endpoint" . | quote }}
{{- else }}
{{- with (.Values.otel | default dict) }}
{{- if and .enabled .endpoint }}
- name: OTEL_EXPORTER_OTLP_ENDPOINT
  value: {{ .endpoint | quote }}
{{- end }}
{{- end }}
{{- end }}
{{- end -}}

{{/* agni.paramsURL is the PartSpecService the agni pods read datasheet facts from: datasheets.url, or
params.url, its old name (agni issue 2536), or this release's read pods when it runs the datasheet
piece (agni issue 2481), or "" for none. */}}
{{- define "agni.paramsURL" -}}
{{- with (.Values.datasheets.url | default (.Values.params | default dict).url) -}}
{{- . -}}
{{- else -}}
{{- if .Values.datasheets.enabled -}}
http://{{ include "agni.name" . }}-params:8090
{{- end -}}
{{- end -}}
{{- end -}}

{{- define "agni.claim" -}}
{{- .Values.persistence.existingClaim | default (printf "%s-data" (include "agni.name" .)) -}}
{{- end -}}

{{/* The store and uploads URLs, on the claim unless the values name another. An azure.postgres or
azure.storage.uploads gives the URL serve.yaml's azure: section expands to, as agni serve writes it
(agni issue 2267), for the workbench and the notes, which take the flags. */}}
{{- define "agni.store" -}}
{{- $pg := (.Values.azure | default dict).postgres | default dict -}}
{{- if $pg.host -}}
{{- if .Values.store }}{{ fail "set store or azure.postgres, not both" }}{{ end -}}
{{- $auth := $pg.auth | default "entra" -}}
{{- if not (has $auth (list "entra" "password")) }}{{ fail (printf "azure.postgres.auth takes entra or password, not %s" $auth) }}{{ end -}}
{{- $q := list -}}
{{- if eq $auth "entra" }}{{ $q = append $q "azure_auth=entra" }}{{ end -}}
{{- with $pg.schema }}{{ $q = append $q (printf "search_path=%s" (urlquery .)) }}{{ end -}}
{{- $q = append $q (printf "sslmode=%s" (urlquery ($pg.sslmode | default "require"))) -}}
{{- printf "postgres://%s@%s%s/%s?%s" (required "set azure.postgres.role, the Postgres role agni signs in as" $pg.role) $pg.host (ternary (printf ":%v" $pg.port) "" (ne (toString ($pg.port | default "")) "")) (required "set azure.postgres.database" $pg.database) (join "&" $q) -}}
{{- else -}}
{{- .Values.store | default "file:///var/lib/agni/meta" -}}
{{- end -}}
{{- end -}}
{{- define "agni.uploads" -}}
{{- $st := (.Values.azure | default dict).storage | default dict -}}
{{- if $st.uploads -}}
{{- if .Values.uploads }}{{ fail "set uploads or azure.storage.uploads, not both" }}{{ end -}}
{{- printf "azblob://%s/%s" (required "set azure.storage.account, the storage account azure.storage.uploads is in" $st.account) (trimAll "/" $st.uploads) -}}
{{- else -}}
{{- .Values.uploads | default "file:///var/lib/agni/files" -}}
{{- end -}}
{{- end -}}

{{/* serve.yaml's azure: section, from the values' azure (agni issue 2267). Each key the values leave
empty is left out, and a secret is the file: reference to its key in secretName. */}}
{{- define "agni.azureSection" -}}
{{- $az := .Values.azure | default dict -}}
{{- if hasKey $az "workloadIdentity" }}{{ fail "azure.workloadIdentity.clientId moved to azure.identity.clientId" }}{{ end -}}
{{- if hasKey $az "azblobEndpoint" }}{{ fail "azure.azblobEndpoint moved to azure.storage.endpoint" }}{{ end -}}
{{- if hasKey $az "eventSecret" }}{{ fail "azure.eventSecret moved to azure.storage.eventSecret" }}{{ end -}}
{{- $sec := dict -}}
{{- with $az.tenant }}{{ $_ := set $sec "tenant" . }}{{ end -}}
{{- with ($az.identity | default dict).clientId }}{{ $_ := set $sec "identity" (dict "client_id" .) }}{{ end -}}
{{- $st := $az.storage | default dict -}}
{{- $s := dict -}}
{{- range $k := list "account" "endpoint" "uploads" "answers" }}{{ with index $st $k }}{{ $_ := set $s $k . }}{{ end }}{{ end -}}
{{- with $st.designs }}{{ $_ := set $s "designs" . }}{{ end -}}
{{- if $st.eventSecret }}{{ $_ := set $s "event_secret" "file:/run/secrets/agni/azure-event-secret" }}{{ end -}}
{{- if $s }}{{ $_ := set $sec "storage" $s }}{{ end -}}
{{- $pg := $az.postgres | default dict -}}
{{- if $pg.host -}}
{{- $p := dict -}}
{{- range $k := list "host" "port" "database" "role" "schema" "auth" "sslmode" }}{{ with index $pg $k }}{{ $_ := set $p $k (toString .) }}{{ end }}{{ end -}}
{{- $_ := set $sec "postgres" $p -}}
{{- end -}}
{{- $si := $az.signin | default dict -}}
{{- if $si.clientId -}}
{{- if not $si.allow }}{{ fail "set azure.signin.allow, such as [group:<object id>]" }}{{ end -}}
{{- $o := dict "client_id" $si.clientId "allow" $si.allow -}}
{{- if or (not (hasKey $si "clientSecret")) $si.clientSecret }}{{ $_ := set $o "client_secret" "file:/run/secrets/agni/oidc-client-secret" }}{{ end -}}
{{- with $si.label }}{{ $_ := set $o "label" . }}{{ end -}}
{{- with $si.issuer }}{{ $_ := set $o "issuer" . }}{{ end -}}
{{- if $si.allowUnverifiedEmail }}{{ $_ := set $o "allow_unverified_email" true }}{{ end -}}
{{- $_ := set $sec "signin" $o -}}
{{- end -}}
{{- if $sec }}{{ toYaml $sec }}{{ end -}}
{{- end -}}

{{/* Whether secretName holds oidc-client-secret, for oidc or azure.signin. */}}
{{- define "agni.oidcSecret" -}}
{{- $oidc := .Values.oidc | default dict -}}
{{- $si := (.Values.azure | default dict).signin | default dict -}}
{{- if or (and $oidc.issuer $oidc.clientSecret) (and $si.clientId (or (not (hasKey $si "clientSecret")) $si.clientSecret)) }}true{{ end -}}
{{- end -}}

{{/* The replica count. Above 1 every pod shares the store and the uploads, so both must live
outside any one pod (agni issue 1827). A file:// or sqlite:// store and file:// uploads sit on one
pod's claim, unless sharedFiles says file:// paths sit on a volume every pod mounts (agni issue
2546). The store is never shared as a folder. */}}
{{- define "agni.replicas" -}}
{{- $n := int (.Values.replicas | default 1) -}}
{{- $ingest := (.Values.ingest | default dict).enabled -}}
{{- $who := ternary "ingest.enabled" "replicas above 1" (and $ingest (le $n 1)) -}}
{{- if or (gt $n 1) $ingest -}}
{{- if not (regexMatch "^(postgres|datastore)://" (include "agni.store" .)) -}}
{{- fail (printf "%s shares one store: set store to postgres:// or datastore://, since a file:// or sqlite:// store lives on one pod's claim" $who) -}}
{{- end -}}
{{- if not (or .Values.sharedFiles (regexMatch "^(s3|gs|azblob)://" (include "agni.uploads" .))) -}}
{{- fail (printf "%s shares the uploads: set uploads to s3://, gs:// or azblob://, since file:// uploads live on one pod's claim, or set sharedFiles when every pod mounts the folder" $who) -}}
{{- end -}}
{{- end -}}
{{- if $ingest -}}
{{- $answers := toString ((.Values.serve | default dict).answers_store) -}}
{{- if not (or (regexMatch "^(s3|gs|azblob)://" $answers) (and .Values.sharedFiles (hasPrefix "file://" $answers)) (((.Values.azure | default dict).storage | default dict).answers)) -}}
{{- fail "ingest.enabled shares the parts ingest makes: set serve.answers_store to s3://, gs:// or azblob://, or azure.storage.answers" -}}
{{- end -}}
{{- end -}}
{{- if gt $n 1 -}}
{{- if not (.Values.diagnostics | default dict).key -}}
{{- fail "replicas above 1 route each design to one pod by a key every pod shares: set diagnostics.key to true and put diagnostics-key in the Secret" -}}
{{- end -}}
{{- end -}}
{{- $n -}}
{{- end -}}

{{/* Whether the server keeps its store and uploads on the claim: one pod, and no ingest pods beside
it. */}}
{{- define "agni.claimed" -}}
{{- if and .Values.persistence.enabled (eq (int (include "agni.replicas" .)) 1) (not (.Values.ingest | default dict).enabled) }}true{{ end -}}
{{- end -}}

{{/* The proxies, required, since agni refuses --auth over plain HTTP without them. */}}
{{- define "agni.proxies" -}}
{{- $p := .Values.trustedProxies | default list -}}
{{- if not $p -}}
{{- fail "set trustedProxies to your cluster's pod CIDR, where the ingress controller runs, such as 10.244.0.0/16" -}}
{{- end -}}
{{- join "," $p -}}
{{- end -}}

{{/* agni and agnids trust the CA folder beside the system's roots. */}}
{{- define "agni.caEnv" -}}
- name: SSL_CERT_DIR
  value: /etc/ssl/certs:/etc/agni/ca
{{- end -}}

{{/* The serve.yaml agni serve --config reads (agni issue 1853). It holds the chart's settings, then
the values' serve section for the rest, then the bootstrap. A key the chart sets wins over the same
key in serve, since the pod's ports, mounts and Secret are built around it. */}}
{{- define "agni.serveConfig" -}}
{{- $publicURL := required "set publicURL, the URL people open, such as https://agni.example.com" .Values.publicURL -}}
{{- $az := .Values.azure | default dict -}}
{{- $azure := include "agni.azureSection" . | fromYaml -}}
{{- /* With no github.allow the App signs no one in and only connects GitHub for an import (agni issue
2036), so people sign in with local accounts or OIDC. With no github.clientID there is no App
(agni issue 2293). */ -}}
{{- $allow := .Values.github.allow | default list -}}
{{- $cfg := dict "addr" ":8080" "auth" "tokens" "trusted_proxy" (splitList "," (include "agni.proxies" .)) "connections_key" "file:/run/secrets/agni/connections-key" "public_url" $publicURL -}}
{{- if .Values.github.clientID -}}
{{- $github := dict "client_id" .Values.github.clientID "client_secret" "file:/run/secrets/agni/github-client-secret" "webhook_secret" "file:/run/secrets/agni/github-webhook-secret" -}}
{{- if $allow }}{{ $_ := set $github "allow" $allow }}{{ end -}}
{{- with .Values.github.api }}{{ $_ := set $github "api" . }}{{ end -}}
{{- $_ := set $cfg "github" $github -}}
{{- else if $allow -}}
{{- fail "github.allow signs people in through a GitHub App: set github.clientID too" -}}
{{- end -}}
{{- /* The azure: section names the store and the uploads itself, and the server refuses a second
key for one flag. */ -}}
{{- if not $azure.postgres }}{{ $_ := set $cfg "store" (include "agni.store" .) }}{{ end -}}
{{- if not ($azure.storage | default dict).uploads }}{{ $_ := set $cfg "uploads" (include "agni.uploads" .) }}{{ end -}}
{{- if $azure }}{{ $_ := set $cfg "azure" $azure }}{{ end -}}
{{- /* The caches are one cache: section (agni issue 2334). cache.uploads.maxBytes takes over from
uploadsCache.maxBytes, which still applies when it is unset. */ -}}
{{- $cv := .Values.cache | default dict -}}
{{- $cache := dict -}}
{{- $up := dict -}}
{{- if regexMatch "^(s3|gs|azblob)://" (include "agni.uploads" .) }}{{ $_ := set $up "dir" "/var/lib/agni/uploads-cache" }}{{ end -}}
{{- with (($cv.uploads | default dict).maxBytes | default (.Values.uploadsCache | default dict).maxBytes) }}{{ $_ := set $up "max_bytes" (int64 .) }}{{ end -}}
{{- if $up }}{{ $_ := set $cache "uploads" $up }}{{ end -}}
{{- $dv := $cv.design | default dict -}}
{{- $design := dict -}}
{{- with $dv.bytes }}{{ $_ := set $design "bytes" (int64 .) }}{{ end -}}
{{- with $dv.entries }}{{ $_ := set $design "entries" (int64 .) }}{{ end -}}
{{- with $dv.boardShare }}{{ $_ := set $design "board_share" . }}{{ end -}}
{{- with $dv.sheetsShare }}{{ $_ := set $design "sheets_share" . }}{{ end -}}
{{- if $design }}{{ $_ := set $cache "design" $design }}{{ end -}}
{{- if $cache }}{{ $_ := set $cfg "cache" $cache }}{{ end -}}
{{- $oidc := .Values.oidc | default dict -}}
{{- if $oidc.issuer -}}
{{- if $azure.signin }}{{ fail "set oidc or azure.signin, not both" }}{{ end -}}
{{- if not $oidc.clientID }}{{ fail "set oidc.clientID, the client registered with oidc.issuer" }}{{ end -}}
{{- if not $oidc.allow }}{{ fail "set oidc.allow, such as [domain:example.com]" }}{{ end -}}
{{- $o := dict "issuer" $oidc.issuer "client_id" $oidc.clientID "allow" $oidc.allow -}}
{{- if $oidc.clientSecret }}{{ $_ := set $o "client_secret" "file:/run/secrets/agni/oidc-client-secret" }}{{ end -}}
{{- with $oidc.label }}{{ $_ := set $o "label" . }}{{ end -}}
{{- if $oidc.allowUnverifiedEmail }}{{ $_ := set $o "allow_unverified_email" true }}{{ end -}}
{{- $_ := set $cfg "oidc" $o -}}
{{- end -}}
{{- if .Values.localAccounts }}{{ $_ := set $cfg "local_accounts" true }}{{ end -}}
{{- /* A pod's viewers read on the server engine, so it builds a browser-engine seed only when a page
asks for one (agni issue 2122). warmSeeds: true warms one for every design a request names. */ -}}
{{- $_ := set $cfg "warm_seeds" (.Values.warmSeeds | default false) -}}
{{- $mcp := .Values.mcp | default dict -}}
{{- if $mcp.enabled -}}
{{- $_ := set $cfg "mcp" true -}}
{{- $_ := set $cfg "mcp_auth" ($mcp.auth | default "none") -}}
{{- if eq ($mcp.auth | default "none") "none" -}}
{{- $_ := set $cfg "trusted_network" (required "mcp.auth none needs mcp.trustedNetworks, the networks that may call /mcp, such as [10.0.0.0/8]" $mcp.trustedNetworks) -}}
{{- end -}}
{{- end -}}
{{- $diag := .Values.diagnostics | default dict -}}
{{- if $diag.enabled -}}
{{- $_ := set $cfg "diagnostics" "-" -}}
{{- $_ := set $cfg "diagnostics_interval" ($diag.interval | default "1m") -}}
{{- end -}}
{{- /* The key numbers designs for the lines and for the routing key each answer carries, so it
keys routing with the lines off too (agni issue 1827). */ -}}
{{- if $diag.key }}{{ $_ := set $cfg "diagnostics_key_file" "/run/secrets/agni/diagnostics-key" }}{{ end -}}
{{- if include "agni.otelOn" . }}{{ $_ := set $cfg "otel" true }}{{ end -}}
{{- with include "agni.paramsURL" . }}{{ $_ := set $cfg "datasheets" (list .) }}{{ end -}}
{{- /* The workbench the landing page's Datasheets card opens, when this release runs it: agni's own
host with sameHost, else the workbench's host. agnids serves its pages under /datasheets/, which
agni appends (agni issue 2562). serve.workbench_url overrides it. */ -}}
{{- if and .Values.datasheets.enabled (not (hasKey (.Values.serve | default dict) "workbench_url")) -}}
{{- if .Values.datasheets.sameHost -}}
{{- $_ := set $cfg "workbench_url" (trimSuffix "/" .Values.publicURL) -}}
{{- else if .Values.datasheets.host -}}
{{- $_ := set $cfg "workbench_url" (printf "https://%s" .Values.datasheets.host) -}}
{{- end -}}
{{- end -}}
{{- $brand := .Values.brand | default dict -}}
{{- $b := dict -}}
{{- with $brand.name }}{{ $_ := set $b "name" . }}{{ end -}}
{{- with $brand.note }}{{ $_ := set $b "note" . }}{{ end -}}
{{- if $brand.logoConfigMap }}{{ $_ := set $b "logo" "/etc/agni/brand/logo" }}{{ else if $brand.logo }}{{ $_ := set $b "logo" $brand.logo }}{{ end -}}
{{- if $b }}{{ $_ := set $cfg "brand" $b }}{{ end -}}
{{- if and ($azure.storage | default dict).answers (hasKey (.Values.serve | default dict) "answers_store") }}{{ fail "set serve.answers_store or azure.storage.answers, not both" }}{{ end -}}
{{- $cfg = merge $cfg (deepCopy (.Values.serve | default dict)) -}}
{{- /* A bucket answers store keeps its parts' local copies on the data volume, so a restart sends
them from disk with no bucket read (agni issue 2277). That volume is the claim with one pod, and an
emptyDir that outlives a container restart with several. */ -}}
{{- $partsSet := or (hasKey $cfg "parts_cache") (hasKey (($cfg.cache | default dict).parts | default dict) "dir") -}}
{{- if and (or (regexMatch "^(s3|gs|azblob)://" (toString $cfg.answers_store)) ($azure.storage | default dict).answers) (not $partsSet) -}}
{{- $c := $cfg.cache | default dict -}}
{{- $_ := set $c "parts" (dict "dir" "/var/lib/agni/parts-cache") -}}
{{- $_ := set $cfg "cache" $c -}}
{{- end -}}
{{- with .Values.bootstrap }}{{ $_ := set $cfg "bootstrap" . }}{{ end -}}
{{- /* With ingest.enabled each pod runs one role (agni issue 2331), and both read this one file
(agni issue 2374). Each Deployment passes its --role as an argument. agni serve --role serve skips
the settings that start writes, the bootstrap, the poll, the mounts ingested and the webhooks'
secrets, and reads the mounts ingest made from the store. */ -}}
{{- toYaml $cfg -}}
{{- end -}}

{{/* agni.otelOn is "true" when the pods run with --otel: otel.enabled, or a telemetry hub to push to
(agni issue 2356). The hub names the endpoint, so otel.endpoint with it is refused. */}}
{{- define "agni.otelOn" -}}
{{- $hub := (.Values.telemetryHub | default dict).enabled -}}
{{- if and $hub (.Values.otel | default dict).endpoint -}}
{{- fail "set telemetryHub.enabled or otel.endpoint, not both: the hub is where the pods push" -}}
{{- end -}}
{{- if or $hub (.Values.otel | default dict).enabled }}true{{ end -}}
{{- end -}}

{{/* "true" when the chart renders .Piece: serve, ingest, hub or datasheets. With render.only empty
it renders every piece. A platform that deploys through its own chart lists the pieces it takes from
this one, such as [ingest, hub], and runs the rest itself (agni issue 2375). */}}
{{- define "agni.renders" -}}
{{- $only := (.Values.render | default dict).only | default list -}}
{{- range $only }}
{{- if not (has . (list "serve" "ingest" "hub" "datasheets")) }}
{{- fail (printf "render.only takes serve, ingest, hub and datasheets, not %q" .) }}
{{- end }}
{{- end }}
{{- if and (has "hub" $only) (not (.Values.telemetryHub | default dict).enabled) }}
{{- fail "render.only names hub, so set telemetryHub.enabled" }}
{{- end }}
{{- if and (has "ingest" $only) (not (.Values.ingest | default dict).enabled) }}
{{- fail "render.only names ingest, so set ingest.enabled" }}
{{- end }}
{{- if or (not $only) (has .Piece $only) }}true{{ end }}
{{- end -}}

{{/* The image the datasheet pods run: datasheets.image.full as written, such as a digest in a
platform's own registry, or the repository at the tag (agni issue 2554). */}}
{{- define "agni.dsImage" -}}
{{- .Values.datasheets.image.full | default (printf "%s:%s" .Values.datasheets.image.repository (.Values.datasheets.image.tag | default .Chart.AppVersion)) -}}
{{- end }}

{{/* The datasheet pods' labels beyond their selector: workload identity's, and podLabels, as the agni
pods take them, so a platform's identity signs them in to a bucket corpus too (agni issue 2554). */}}
{{- define "agni.dsPodLabels" -}}
{{- if ((.Values.azure | default dict).identity | default dict).clientId }}
azure.workload.identity/use: "true"
{{- end }}
{{- with .Values.podLabels }}
{{ toYaml . }}
{{- end }}
{{- end }}

{{/* The datasheet pods' ServiceAccount: serviceAccount.name, else the chart's own when it makes one
for workload identity, as the agni pods run (agni issue 2554). */}}
{{- define "agni.dsServiceAccount" -}}
{{- with ((.Values.serviceAccount | default dict).name) }}
serviceAccountName: {{ . }}
{{- else }}
{{- if ((.Values.azure | default dict).identity | default dict).clientId }}
serviceAccountName: {{ include "agni.name" . }}
{{- end }}
{{- end }}
{{- end }}

{{/* The image agni's pods run: image.full as written, such as a digest in a platform's own
registry (agni issue 2375), or image.repository at image.tag, the chart's appVersion by default. */}}
{{- define "agni.image" -}}
{{- .Values.image.full | default (printf "%s:%s" .Values.image.repository (.Values.image.tag | default .Chart.AppVersion)) -}}
{{- end -}}
