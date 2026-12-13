{{- define "stellwerk.fullname" -}}
{{- if contains .Chart.Name .Release.Name -}}{{ .Release.Name | trunc 63 | trimSuffix "-" }}{{- else -}}{{ printf "%s-%s" .Release.Name .Chart.Name | trunc 63 | trimSuffix "-" }}{{- end -}}
{{- end -}}

{{- define "stellwerk.labels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version }}
{{- end -}}

{{- define "stellwerk.selector" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{/* Not the plain fullname: charts up to 0.1.3 wrote a Secret of that name through stringData, and the API server keeps its old keys on an upgrade. */}}
{{- define "stellwerk.secretName" -}}
{{- if eq (toString .Values.existingSecret) (printf "%s-secrets" (include "stellwerk.fullname" .)) -}}{{- fail (printf "existingSecret: %s is the name of the chart's own Secret, which Helm creates and deletes. Give yours another name" .Values.existingSecret) -}}{{- end -}}
{{- if .Values.existingSecret -}}{{ .Values.existingSecret }}{{- else -}}{{ include "stellwerk.fullname" . }}-secrets{{- end -}}
{{- end -}}

{{/* A secret value as Base64. list "name in the values" value. Numbers are refused because Helm rewrites them: 12345678 becomes 1.2345678e+07. */}}
{{- define "stellwerk.secretValue" -}}
{{- $name := index . 0 -}}{{- $value := index . 1 -}}
{{- if kindIs "invalid" $value -}}{{- $value = "" -}}{{- end -}}
{{- if not (kindIs "string" $value) -}}{{- fail (printf "%s is no text: write one key per path, such as sources.app.token, with the value in quotes (--set-string on the command line)" $name) -}}{{- end -}}
{{- if not (trim $value) -}}{{- fail (printf "%s is empty: set a value, or remove the key" $name) -}}{{- end -}}
{{- b64enc $value -}}
{{- end -}}

{{/* repository[:tag][@digest]. The release workflow pushes image tags without the v of the Git tag. */}}
{{- define "stellwerk.image" -}}
{{- $tag := toString (default "" .Values.image.tag) -}}
{{- $digest := default "" .Values.image.digest -}}
{{- if and $digest (not (hasPrefix "sha256:" $digest)) -}}
{{- fail (printf "image.digest must start with sha256:, got %q" $digest) -}}
{{- end -}}
{{- if or (hasPrefix "@" $tag) (and $digest (contains "@" $tag)) -}}
{{- fail (printf "image.tag is %q: put the digest into image.digest" $tag) -}}
{{- end -}}
{{- if not (or $tag $digest) -}}{{- $tag = trimPrefix "v" .Chart.AppVersion -}}{{- end -}}
{{- .Values.image.repository -}}
{{- with $tag -}}:{{ . }}{{- end -}}
{{- with $digest -}}@{{ . }}{{- end -}}
{{- end -}}

{{/* Removes what is null from a map, at any depth. Values files set something to null to drop an example older charts had in their defaults. */}}
{{- define "stellwerk.dropNull" -}}
{{- range $k, $v := . -}}
{{- if kindIs "invalid" $v -}}{{- $_ := unset $ $k -}}
{{- else if kindIs "map" $v -}}{{- include "stellwerk.dropNull" $v -}}
{{- else if kindIs "slice" $v -}}
{{- range $v -}}{{- if kindIs "map" . -}}{{- include "stellwerk.dropNull" . -}}{{- end -}}{{- end -}}
{{- end -}}
{{- end -}}
{{- end -}}

{{/* "true" if the UI is a port of the pod and the Service. Fails without protection. A password in config does not count: "${VAR}" may be empty, which nobody sees here. */}}
{{- define "stellwerk.uiExposed" -}}
{{- if and .Values.ui.enabled .Values.ui.expose -}}
{{- $password := get (default (dict) .Values.secrets) "ui.password" -}}
{{- if .Values.existingSecret -}}{{- $password = "" -}}{{- end -}}
{{- if not (or $password .Values.ui.protectedBy) -}}
{{- fail "ui.expose opens the web UI to the whole cluster: set ui.password in secrets, or say in ui.protectedBy what protects it (a ui.password in existingSecret, a proxy with a login)" -}}
{{- end -}}
true
{{- end -}}
{{- end -}}

{{/* The config as stellwerk sees it: the user's config plus what the chart decides. */}}
{{- define "stellwerk.config" -}}
{{- $c := deepCopy (default (dict) .Values.config) -}}
{{- include "stellwerk.dropNull" $c -}}
{{- if not (or $c.sources $c.targets $c.routes) -}}
{{- fail "config is empty: set sources, targets, destinations and routes, values.yaml has an example" -}}
{{- end -}}
{{- $_ := set $c "listen" ":8080" -}}
{{- $listen := "" -}}
{{- if include "stellwerk.uiExposed" . -}}{{- $listen = ":8081" -}}{{- else if .Values.ui.enabled -}}{{- $listen = "127.0.0.1:8081" -}}{{- end -}}
{{- $_ := set $c "ui" (set (default (dict) $c.ui) "listen" $listen) -}}
{{- if .Values.metrics.enabled -}}{{- $_ := set $c "metrics" (dict "listen" ":9090") -}}{{- end -}}
{{- $_ := set $c "log" (dict "format" .Values.log.format "level" .Values.log.level) -}}
{{- $delivery := default (dict) $c.delivery -}}
{{- $_ := set $delivery "spool" (default "/data/spool.db" $delivery.spool) -}}
{{- $_ := set $c "delivery" $delivery -}}
{{- $audit := default (dict) $c.audit -}}
{{- $_ := set $audit "file" (default "/data/audit.jsonl" $audit.file) -}}
{{- $_ := set $c "audit" $audit -}}
{{- range $name, $t := $c.targets -}}
{{- if eq $t.type "matrix" -}}
{{- $s := default (dict) $t.settings -}}
{{- $_ := set $s "database" (default "/data/{target}-{account}-{node}.db" $s.database) -}}
{{- $_ := set $t "settings" $s -}}
{{- end -}}
{{- end -}}
{{- if gt (int .Values.ha.replicas) 1 -}}
{{- $fn := include "stellwerk.fullname" . -}}
{{- $peers := list -}}
{{- range $i := until (int .Values.ha.replicas) -}}
{{- $peers = append $peers (dict "id" (printf "%s-%d" $fn $i) "url" (printf "http://%s-%d.%s-peers:8080" $fn $i $fn)) -}}
{{- end -}}
{{- $_ := set $c "ha" (dict "enabled" true "peers" $peers) -}}
{{- end -}}
{{- toYaml $c -}}
{{- end -}}
