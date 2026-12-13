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
config:
  sources:
    alertmanager: { kind: alertmanager }
  targets:
    push: { type: ntfy, settings: { url: https://ntfy.sh } }
  destinations:
    phone: { target: push, address: choose-an-unguessable-topic }
  routes:
    - { name: everything, to: phone }
  heartbeats:
    - { name: watchdog, source: alertmanager, labels: { alertname: Watchdog }, timeout: 10m, to: phone }

secrets:
  sources.alertmanager.token: change-me
```

```sh
helm install stellwerk oci://ghcr.io/johnnycube/charts/stellwerk --version {{< version >}} -f my-values.yaml
```

`config` is empty by default and has to be set. Nothing is in it but your own entries: the chart does not come with a
source, a target or a rule.

Coming from 0.1.3 or an older chart? Read [what changes](#upgrade-from-013) first.

## Where the configuration goes

`config` is the configuration from the [reference](/docs/reference) and ends up in a ConfigMap. Leave secrets out of
it. `secrets` has one entry per secret value, named by its path in the configuration, and becomes a Secret that is laid
over the ConfigMap. In such a name `_any` stands for the source `"*"`:

```yaml
secrets:
  sources._any.token: change-me
  targets.matrix.accounts.alerts.password: change-me
```

Every value has to be a text with something in it. The chart refuses an empty one, which would become an empty token, and
a number without quotes, since Helm rewrites long ones: `12345678` becomes `1.2345678e+07`.

The chart writes `secrets` into a Secret called `<name>-secrets`, where `<name>` is that of the StatefulSet. Helm creates
and deletes it. To manage the Secret yourself, with External Secrets, Sealed Secrets or SOPS, set `existingSecret` to the
name of yours, which has to be another one, and use the same paths as keys. The chart then ignores `secrets`.
[Where configuration comes from](/docs/configuration) has the details.

The chart adds what belongs to Kubernetes: the listeners, `/data/spool.db`, `/data/audit.jsonl`, the pod name as node
ID, JSON logs and, with more than one replica, the peer list.

## Values

| Value | Default | Effect |
|---|---|---|
| `image.repository` | `ghcr.io/johnnycube/stellwerk` | |
| `image.tag` | the version of the chart | image tags have no `v`: `{{< version >}}` |
| `image.digest` | empty | pins the image, `sha256:…`, alone or next to `image.tag` |
| `image.pullPolicy` | `IfNotPresent` | |
| `config` | `{}` | the configuration without secrets, required |
| `secrets` | `{}` | secret values by configuration path |
| `existingSecret` | empty | a Secret to use in place of `secrets` |
| `watch` | `30s` | how often to look for changes of the ConfigMap and the Secret, and [reload](/docs/operate#reload-the-configuration) |
| `persistence.size` | `1Gi` | volume of each pod, for Matrix keys, spool and audit file |
| `persistence.storageClassName` | empty | empty takes the cluster's default |
| `ha.replicas` | `1` | 2 or more turn on [high availability](/docs/high-availability) |
| `ha.secret` | empty | shared secret of the nodes, required with more than one replica |
| `log.level`, `log.format` | `info`, `json` | |
| `service.type`, `service.port` | `ClusterIP`, `8080` | the Service for webhooks |
| `ui.enabled` | `true` | the web UI, on the loopback address of the pod |
| `ui.expose` | `false` | [open the web UI](#open-the-web-ui) to the cluster, on port 8081 of the pod and the Service |
| `ui.protectedBy` | empty | what protects the exposed web UI when there is no `ui.password` in `secrets` |
| `metrics.enabled` | `true` | [metrics](/docs/metrics) on port 9090, with `prometheus.io` annotations |
| `serviceMonitor.enabled`, `serviceMonitor.interval` | `false`, `30s` | a ServiceMonitor for the Prometheus Operator |
| `resources` | requests 20m CPU and 64Mi, limit 256Mi | |
| `podSecurityContext`, `securityContext` | user 65532, read-only root, no capabilities | fits the `restricted` Pod Security Standard |
| `nodeSelector`, `tolerations`, `affinity` | empty | |

The chart has no Ingress. Route your Ingress or Gateway to the Service `stellwerk`, port 8080.

## Open the web UI

The [web UI](/docs/ui) shows every message, sends them again and mutes alerts. By default it listens inside the pod only,
and `kubectl` can forward its port:

```sh
kubectl port-forward stellwerk-0 8081:8081
```

To reach it through an Ingress or a Gateway, or from another pod, set `ui.expose`. Port 8081 is then part of the Service
`stellwerk`, and the chart asks for a password:

```yaml
ui:
  expose: true
secrets:
  ui.password: change-me
```

The login takes that password with any user name. The chart sees no password when it is in `existingSecret`, or when a
proxy does the login. It does not count one in `config` either, which can be an empty `${VAR}`. Say in your own words
what protects the UI:

```yaml
ui:
  expose: true
  protectedBy: ui.password in existingSecret
```

Without one of the two the chart stops with `ui.expose opens the web UI to the whole cluster`.

## Without Helm

[`deploy/kubernetes/stellwerk.yaml`](https://github.com/johnnycube/stellwerk/blob/v{{< version >}}/deploy/kubernetes/stellwerk.yaml)
has the same objects as plain manifests: ConfigMap, Secret, StatefulSet and two Services. Fill in the Secret before you
apply it. The web UI listens inside the pod there too.

## Upgrade from 0.1.3

The chart 0.1.3 had an example in `config`, an image tag that does not exist and the web UI open to the cluster. Look at
what your release uses, then go through the list:

```sh
helm get values stellwerk --all
```

- **`config`**: write down everything you use. If your values relied on the example, these parts are gone: the source
  `alertmanager`, the target `matrix`, the destination `alerts`, the route `everything` and the heartbeat `watchdog`. The
  heartbeat was part of every release that set no `heartbeats` of its own. Lines such as `matrix: null`, which removed the
  example, do no harm and can go.
- **`image.tag`**: a tag that was set only to get rid of the `v` can go.
- **`secrets`**: the Secret is now called `<name>-secrets`, and Helm deletes the old one, `<name>`. Adjust what refers to
  it by name, and add keys you put there by hand to `secrets`. Remove empty values and put numbers in quotes.
  `existingSecret` stays as it is, unless it names a Secret called `<name>-secrets`.
- **Web UI**: if an Ingress, a Gateway or another pod reaches port 8081, set `ui.expose: true` and a password as
  [above](#open-the-web-ui). `kubectl port-forward` needs no change.

Do not use `helm upgrade --reuse-values`, which keeps the old defaults and with them the example. Pass your file with
`-f`, or use `--reset-then-reuse-values`.

The changes of stellwerk itself are under [Operate](/docs/operate#from-013-or-older).
