---
title: Kubernetes
seoTitle: Install stellwerk on Kubernetes with Helm
description: Install the stellwerk Helm chart, pass configuration and secrets, and know what the chart sets for you, from node IDs to data volumes.
weight: 30
---

The Helm chart runs stellwerk as a StatefulSet with one volume per pod. Run it in another cluster than the one it
watches, or give its destinations a [fallback](/docs/destinations#fallbacks) and a [self ping](/docs/canary) outside:
an alerting path that stops together with the cluster cannot report it.

## Install the chart

```yaml
# my-values.yaml
image:
  tag: "{{< version >}}"

config:
  sources:
    alertmanager: { kind: alertmanager }
  targets:
    matrix: null      # removes the chart's example
    push: { type: ntfy, settings: { url: https://ntfy.sh } }
  destinations:
    alerts: null      # this one too
    phone: { target: push, address: choose-an-unguessable-topic }
  routes:
    - { name: everything, to: phone }
  heartbeats:
    - { name: watchdog, source: alertmanager, labels: { alertname: Watchdog }, timeout: 10m, to: phone }

secrets:
  sources.alertmanager.token: change-me
  ui.password: change-me-too
```

```sh
helm install stellwerk -f my-values.yaml \
  https://github.com/johnnycube/stellwerk/releases/download/v{{< version >}}/stellwerk-{{< version >}}.tgz
```

**Set `image.tag`.** Without it the chart {{< version >}} asks for the image tag `v{{< version >}}`, which does not
exist, and the pod stays in `ImagePullBackOff`. The images are tagged without the `v`.

**Take the example out of `config`.** The chart's own values describe a Matrix target, and Helm merges maps: without
the two `null` lines that target stays in the configuration next to yours, and stellwerk stops with
`homeserver, user_id and pickle_key are required`. Lists are replaced, so `routes` and `heartbeats` need nothing. If you
do use Matrix, call your target `matrix` and your destination `alerts`, and set what is missing.

`ui.password` protects the [web UI](/docs/ui). If you do not need it, set `ui.enabled: false` in place of the password.

## Where the configuration goes

`config` is the configuration from the [reference](/docs/reference) and ends up in a ConfigMap. Leave secrets out of
it. `secrets` has one entry per secret value, named by its path in the configuration, and becomes a Secret that is laid
over the ConfigMap. In such a name `_any` stands for the source `"*"`:

```yaml
secrets:
  sources._any.token: change-me
  targets.matrix.accounts.alerts.password: change-me
```

To manage the Secret yourself, with External Secrets, Sealed Secrets or SOPS, set `existingSecret` to its name and use
the same paths as keys. [Where configuration comes from](/docs/configuration) has the details.

The chart adds what belongs to Kubernetes: the listeners, `/data/spool.db`, `/data/audit.jsonl`, the pod name as node
ID, JSON logs and, with more than one replica, the peer list.

## Values

| Value | Default | Effect |
|---|---|---|
| `image.repository` | `ghcr.io/johnnycube/stellwerk` | |
| `image.tag` | the chart's `appVersion` | set it, see above |
| `image.pullPolicy` | `IfNotPresent` | |
| `config` | an example for Matrix | the configuration without secrets |
| `secrets` | `{}` | secret values by configuration path |
| `existingSecret` | empty | a Secret to use in place of `secrets` |
| `watch` | `30s` | how often to look for changes of the ConfigMap and the Secret, and [reload](/docs/operate#reload-the-configuration) |
| `persistence.size` | `1Gi` | volume of each pod, for Matrix keys, spool and audit file |
| `persistence.storageClassName` | empty | empty takes the cluster's default |
| `ha.replicas` | `1` | 2 or more turn on [high availability](/docs/high-availability) |
| `ha.secret` | empty | shared secret of the nodes, required with more than one replica |
| `log.level`, `log.format` | `info`, `json` | |
| `service.type`, `service.port` | `ClusterIP`, `8080` | the Service for webhooks |
| `ui.enabled` | `true` | the web UI on port 8081 of the pod. Set `ui.password` in `secrets` with it |
| `metrics.enabled` | `true` | [metrics](/docs/metrics) on port 9090, with `prometheus.io` annotations |
| `serviceMonitor.enabled`, `serviceMonitor.interval` | `false`, `30s` | a ServiceMonitor for the Prometheus Operator |
| `resources` | requests 20m CPU and 64Mi, limit 256Mi | |
| `podSecurityContext`, `securityContext` | user 65532, read-only root, no capabilities | fits the `restricted` Pod Security Standard |
| `nodeSelector`, `tolerations`, `affinity` | empty | |

The chart has no Ingress. Route your Ingress or Gateway to the Service `stellwerk`, port 8080.

## Open the web UI

The UI is not part of the Service. Forward the port of a pod:

```sh
kubectl port-forward statefulset/stellwerk 8081:8081
```

It asks for `ui.password`, with any user name.

## Without Helm

[`deploy/kubernetes/stellwerk.yaml`](https://github.com/johnnycube/stellwerk/blob/v{{< version >}}/deploy/kubernetes/stellwerk.yaml)
has the same objects as plain manifests: ConfigMap, Secret, StatefulSet and two Services. Fill in the Secret before you
apply it.
