{{- define "autonomy.name" -}}
autonomy-engine
{{- end -}}

{{- define "autonomy.labels" -}}
app: {{ include "autonomy.name" . }}
app.kubernetes.io/name: {{ include "autonomy.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}