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

{{- define "agni.dsSelector" -}}
app.kubernetes.io/name: agni
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/component: datasheets
{{- end -}}

{{- define "agni.claim" -}}
{{- .Values.persistence.existingClaim | default (printf "%s-data" (include "agni.name" .)) -}}
{{- end -}}

{{/* The store and uploads URLs, on the claim unless the values name another. */}}
{{- define "agni.store" -}}
{{- .Values.store | default "file:///var/lib/agni/meta" -}}
{{- end -}}
{{- define "agni.uploads" -}}
{{- .Values.uploads | default "file:///var/lib/agni/files" -}}
{{- end -}}

{{/* The replica count. Above 1 every pod shares the store and the uploads, so both must live
outside any one pod (agni issue 1827). A file:// or sqlite:// store and file:// uploads sit on one
pod's claim. */}}
{{- define "agni.replicas" -}}
{{- $n := int (.Values.replicas | default 1) -}}
{{- if gt $n 1 -}}
{{- if not (regexMatch "^(postgres|datastore)://" (include "agni.store" .)) -}}
{{- fail "replicas above 1 share one store: set store to postgres:// or datastore://, since a file:// or sqlite:// store lives on one pod's claim" -}}
{{- end -}}
{{- if not (regexMatch "^(s3|gs|azblob)://" (include "agni.uploads" .)) -}}
{{- fail "replicas above 1 share the uploads: set uploads to s3://, gs:// or azblob://, since file:// uploads live on one pod's claim" -}}
{{- end -}}
{{- if not (.Values.diagnostics | default dict).key -}}
{{- fail "replicas above 1 route each design to one pod by a key every pod shares: set diagnostics.key to true and put diagnostics-key in the Secret" -}}
{{- end -}}
{{- end -}}
{{- $n -}}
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
{{- $clientID := required "set github.clientID, the GitHub App's client id" .Values.github.clientID -}}
{{- /* With no github.allow the App signs no one in and only connects GitHub for an import (agni issue
2036), so people sign in with local accounts or OIDC. */ -}}
{{- $allow := .Values.github.allow | default list -}}
{{- $github := dict "client_id" $clientID "client_secret" "file:/run/secrets/agni/github-client-secret" "webhook_secret" "file:/run/secrets/agni/github-webhook-secret" -}}
{{- if $allow }}{{ $_ := set $github "allow" $allow }}{{ end -}}
{{- with .Values.github.api }}{{ $_ := set $github "api" . }}{{ end -}}
{{- $cfg := dict "addr" ":8080" "store" (include "agni.store" .) "uploads" (include "agni.uploads" .) "auth" "tokens" "trusted_proxy" (splitList "," (include "agni.proxies" .)) "connections_key" "file:/run/secrets/agni/connections-key" "public_url" $publicURL "github" $github -}}
{{- if regexMatch "^(s3|gs|azblob)://" (include "agni.uploads" .) }}{{ $_ := set $cfg "uploads_cache" "/var/lib/agni/uploads-cache" }}{{ end -}}
{{- $oidc := .Values.oidc | default dict -}}
{{- if $oidc.issuer -}}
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
{{- $diag := .Values.diagnostics | default dict -}}
{{- if $diag.enabled -}}
{{- $_ := set $cfg "diagnostics" "-" -}}
{{- $_ := set $cfg "diagnostics_interval" ($diag.interval | default "1m") -}}
{{- end -}}
{{- /* The key numbers designs for the lines and for the routing key each answer carries, so it
keys routing with the lines off too (agni issue 1827). */ -}}
{{- if $diag.key }}{{ $_ := set $cfg "diagnostics_key_file" "/run/secrets/agni/diagnostics-key" }}{{ end -}}
{{- $azure := .Values.azure | default dict -}}
{{- with $azure.azblobEndpoint }}{{ $_ := set $cfg "azblob_endpoint" . }}{{ end -}}
{{- if $azure.eventSecret }}{{ $_ := set $cfg "azure_event_secret" "file:/run/secrets/agni/azure-event-secret" }}{{ end -}}
{{- $brand := .Values.brand | default dict -}}
{{- $b := dict -}}
{{- with $brand.name }}{{ $_ := set $b "name" . }}{{ end -}}
{{- with $brand.note }}{{ $_ := set $b "note" . }}{{ end -}}
{{- if $brand.logoConfigMap }}{{ $_ := set $b "logo" "/etc/agni/brand/logo" }}{{ else if $brand.logo }}{{ $_ := set $b "logo" $brand.logo }}{{ end -}}
{{- if $b }}{{ $_ := set $cfg "brand" $b }}{{ end -}}
{{- $cfg = merge $cfg (deepCopy (.Values.serve | default dict)) -}}
{{- /* A bucket answers store keeps its parts' local copies on the data volume, so a restart sends
them from disk with no bucket read (agni issue 2277). That volume is the claim with one pod, and an
emptyDir that outlives a container restart with several. */ -}}
{{- if and (regexMatch "^(s3|gs|azblob)://" (toString $cfg.answers_store)) (not (hasKey $cfg "parts_cache")) }}{{ $_ := set $cfg "parts_cache" "/var/lib/agni/parts-cache" }}{{ end -}}
{{- with .Values.bootstrap }}{{ $_ := set $cfg "bootstrap" . }}{{ end -}}
{{- toYaml $cfg -}}
{{- end -}}
