{{/* One agni serve Deployment: .Name, its pods' .Selector helper, .Replicas, and the .Role it runs,
or "" for both (agni issue 2331). The rest of the context is the chart's own. */}}
{{- define "agni.deployment" -}}
{{- $oidc := .Values.oidc | default dict -}}
{{- $azure := .Values.azure | default dict -}}
{{- $wi := ($azure.identity | default dict).clientId -}}
{{- $replicas := int .Replicas -}}
{{- $existing := (.Values.config | default dict).existing -}}
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ .Name }}
  labels:
    {{- include "agni.labels" . | nindent 4 }}
    app.kubernetes.io/component: {{ ternary "ingest" "server" (eq .Role "ingest") }}
spec:
  replicas: {{ $replicas }}
  strategy:
    {{- if not (include "agni.claimed" .) }}
    # The pods share a store and a bucket and take turns polling through a lease, so an upgrade
    # starts each new pod before it stops an old one (agni issue 1827).
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
    {{- else }}
    # One pod writes the store on its claim, so an upgrade stops the old pod before it starts the new
    # one.
    type: Recreate
    {{- end }}
  selector:
    matchLabels:
      {{- include .Selector . | nindent 6 }}
  template:
    metadata:
      labels:
        {{- include .Selector . | nindent 8 }}
        {{- if $wi }}
        azure.workload.identity/use: "true"
        {{- end }}
        {{- with .Values.podLabels }}
        {{- toYaml . | nindent 8 }}
        {{- end }}
      {{- if not $existing }}
      annotations:
        # A changed serve.yaml restarts the pod, so the server reads the new one.
        agni/serve-sha256: {{ include "agni.serveConfig" . | sha256sum }}
      {{- end }}
    spec:
      {{- with ((.Values.serviceAccount | default dict).name) }}
      serviceAccountName: {{ . }}
      {{- else }}
      {{- if $wi }}
      serviceAccountName: {{ include "agni.name" . }}
      {{- end }}
      {{- end }}
      securityContext:
        runAsNonRoot: true
        runAsUser: 10001
        runAsGroup: 10001
        fsGroup: 10001
      containers:
        - name: agni
          image: {{ include "agni.image" . | quote }}
          imagePullPolicy: {{ .Values.image.pullPolicy }}
          args:
            - serve
            - --config={{ $existing | default "/etc/agni/serve.yaml" }}
            {{- with .Role }}
            - --role={{ . }}
            {{- end }}
            {{- if eq .Role "serve" }}
            {{- /* The ingress routes writes to ingest, and a write that reaches a serve pod anyway, such
            as through a route that sends every path here, goes on to ingest (agni issue 2372). */}}
            - --ingest-url=http://{{ include "agni.name" . }}-ingest:80
            {{- end }}
          ports:
            - name: http
              containerPort: 8080
          {{- with .Values.envFrom }}
          envFrom:
            {{- toYaml . | nindent 12 }}
          {{- end }}
          env:
            {{- include "agni.caEnv" . | nindent 12 }}
            {{- if (.Values.telemetryHub | default dict).enabled }}
            {{- /* Every pod pushes to goapplib's telemetry hub, which serves one tap for all of them (agni issue 2356). */}}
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
            {{- if include "agni.otelOn" . }}
            {{- /* Each pod's telemetry carries its name, so several pods' split by pod (agni issue 2352). */}}
            - name: POD_NAME
              valueFrom:
                fieldRef:
                  fieldPath: metadata.name
            - name: OTEL_RESOURCE_ATTRIBUTES
              value: "k8s.pod.name=$(POD_NAME),service.instance.id=$(POD_NAME)"
            {{- end }}
            {{- with .Values.env }}
            {{- toYaml . | nindent 12 }}
            {{- end }}
          # Ready once every entry of the bootstrap applied, and at once without one (agni issue 1808).
          readinessProbe:
            httpGet:
              path: /readyz
              port: http
            periodSeconds: 5
          livenessProbe:
            httpGet:
              path: /healthz
              port: http
            periodSeconds: 30
            timeoutSeconds: 3
          volumeMounts:
            - name: data
              mountPath: /var/lib/agni
            - name: secrets
              mountPath: /run/secrets/agni
              readOnly: true
            - name: ca
              mountPath: /etc/agni/ca
              readOnly: true
            {{- if .Values.connectionSecrets }}
            - name: connections
              mountPath: /run/agni/connections
              readOnly: true
            {{- end }}
            {{- if not $existing }}
            - name: serve-config
              mountPath: /etc/agni/serve.yaml
              subPath: serve.yaml
              readOnly: true
            {{- end }}
            {{- with .Values.extraVolumeMounts }}
            {{- toYaml . | nindent 12 }}
            {{- end }}
            {{- if (.Values.brand | default dict).logoConfigMap }}
            - name: brand
              mountPath: /etc/agni/brand
              readOnly: true
            {{- end }}
          {{- with (eq .Role "ingest" | ternary (.Values.ingest | default dict).resources .Values.resources) }}
          resources:
            {{- toYaml . | nindent 12 }}
          {{- end }}
      volumes:
        {{- with (.Values.brand | default dict).logoConfigMap }}
        - name: brand
          configMap:
            name: {{ . }}
        {{- end }}
        # Several pods keep only their uploads cache here, each its own.
        - name: data
          {{- if include "agni.claimed" . }}
          persistentVolumeClaim:
            claimName: {{ include "agni.claim" . }}
          {{- else }}
          emptyDir: {}
          {{- end }}
        - name: secrets
          secret:
            secretName: {{ .Values.secretName }}
            defaultMode: 0440
            items:
              - key: connections-key
                path: connections-key
              {{- if .Values.github.clientID }}
              - key: github-client-secret
                path: github-client-secret
              - key: github-webhook-secret
                path: github-webhook-secret
              {{- end }}
              {{- if include "agni.oidcSecret" . }}
              - key: oidc-client-secret
                path: oidc-client-secret
              {{- end }}
              {{- if ($azure.storage | default dict).eventSecret }}
              - key: azure-event-secret
                path: azure-event-secret
              {{- end }}
              {{- if and .Values.diagnostics .Values.diagnostics.key }}
              - key: diagnostics-key
                path: diagnostics-key
              {{- end }}
        - name: ca
          {{- if .Values.caConfigMap }}
          configMap:
            name: {{ .Values.caConfigMap }}
          {{- else }}
          emptyDir: {}
          {{- end }}
        {{- if .Values.connectionSecrets }}
        - name: connections
          secret:
            secretName: {{ .Values.connectionSecrets }}
            defaultMode: 0440
        {{- end }}
        {{- if not $existing }}
        - name: serve-config
          configMap:
            name: {{ include "agni.name" . }}-serve
        {{- end }}
        {{- with .Values.extraVolumes }}
        {{- toYaml . | nindent 8 }}
        {{- end }}
      {{- with .Values.nodeSelector }}
      nodeSelector:
        {{- toYaml . | nindent 8 }}
      {{- end }}
      {{- with .Values.tolerations }}
      tolerations:
        {{- toYaml . | nindent 8 }}
      {{- end }}
{{- end -}}
