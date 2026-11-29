{{- define "mission.name" -}}
mission-orchestrator
{{- end -}}

{{- define "mission.labels" -}}
app: {{ include "mission.name" . }}
app.kubernetes.io/name: {{ include "mission.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}