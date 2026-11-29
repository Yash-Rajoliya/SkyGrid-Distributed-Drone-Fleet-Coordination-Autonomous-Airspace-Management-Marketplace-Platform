{{- define "telemetry.name" -}}
telemetry-gateway
{{- end -}}

{{- define "telemetry.labels" -}}
app: {{ include "telemetry.name" . }}
app.kubernetes.io/name: {{ include "telemetry.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}