apiVersion: operators.coreos.com/v1alpha1
kind: Subscription
metadata:
  name:  {{ .NAME }}
  namespace: {{ .NS }}
spec:
  channel: {{ .CHANNEL }}
  installPlanApproval: {{ if .APPROVAL }}{{ .APPROVAL }}{{ else }}Automatic{{ end }}
  name: policy-controller-operator
  source: {{ .SOURCE }}
  sourceNamespace: {{ .SOURCE_NAMESPACE }}
{{- if .STARTING_CSV }}
  startingCSV: {{ .STARTING_CSV }}
{{- end }}
