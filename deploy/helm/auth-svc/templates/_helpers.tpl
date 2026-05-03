{{/*
Common name + label helpers shared across the chart's templates.
*/}}

{{- define "chart.fullname" -}}
{{ .Release.Name }}
{{- end -}}

{{- define "chart.labels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ .Chart.Name }}-{{ .Chart.Version }}
{{- end -}}

{{- define "chart.selectorLabels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{- define "chart.secretName" -}}
{{- if .Values.secret.name -}}
{{ .Values.secret.name }}
{{- else -}}
{{ .Release.Name }}-secrets
{{- end -}}
{{- end -}}
