{{- define "fleet.name" -}}
fleet-service
{{- end -}}

{{- define "fleet.labels" -}}
app: {{ include "fleet.name" . }}
app.kubernetes.io/name: {{ include "fleet.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}