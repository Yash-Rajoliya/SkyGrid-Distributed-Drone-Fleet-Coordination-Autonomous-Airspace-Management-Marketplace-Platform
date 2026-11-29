{{- define "safety.name" -}}
safety-engine
{{- end -}}

{{- define "safety.labels" -}}
app: {{ include "safety.name" . }}
app.kubernetes.io/name: {{ include "safety.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}