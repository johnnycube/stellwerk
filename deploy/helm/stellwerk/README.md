# Helm chart

```sh
helm install stellwerk oci://ghcr.io/johnnycube/charts/stellwerk -f my-values.yaml
```

`config` is the stellwerk configuration without secrets. `secrets` holds one
key per secret value, named by its config path, or point `existingSecret` at
a Secret you manage. The chart adds what belongs to Kubernetes: listen
addresses, the data volume, the spool and audit file, JSON logs, node IDs
from the pod names, the HA peer list when `ha.replicas` is above 1, and a
reload when the ConfigMap or Secret changes.

`config` is empty by default and has to be set, so nothing but your own
entries is in it. The chart refuses a value in `secrets` that is empty or no
text. It writes them into the Secret `<name>-secrets`. Helm creates and deletes
that one, so a Secret of your own for `existingSecret` needs another name.

```yaml
# my-values.yaml
config:
  sources:
    alertmanager: { kind: alertmanager }
  targets:
    matrix:
      type: matrix
      settings: { homeserver: https://matrix.example.org, allowed_inviters: ["@me:example.org"] }
      accounts:
        alerts: { user_id: "@stellwerk:example.org", commands: true }
  destinations:
    alerts: { target: matrix, account: alerts, address: "!aaaa:example.org" }
  routes:
    - { name: everything, to: alerts }
secrets:
  sources.alertmanager.token: change-me
  targets.matrix.accounts.alerts.password: change-me
  targets.matrix.accounts.alerts.pickle_key: a-long-random-string-never-change-it
```

## Image

| Values | Image |
|---|---|
| none | `ghcr.io/johnnycube/stellwerk:<chart version>` |
| `image.tag: 0.1.3` | `ghcr.io/johnnycube/stellwerk:0.1.3` |
| `image.digest: sha256:...` | `ghcr.io/johnnycube/stellwerk@sha256:...` |
| both | `ghcr.io/johnnycube/stellwerk:0.1.3@sha256:...` |

Image tags have no `v`.

## Web UI

The UI shows every message, sends them again and silences alerts. By default
it listens on the loopback address of the pod, and only
`kubectl port-forward stellwerk-0 8081` reaches it.

`ui.expose: true` makes it port 8081 of the pod and the Service, for an
Ingress or a Gateway. The chart refuses that without protection:

```yaml
ui:
  expose: true
secrets:
  ui.password: change-me
```

With `existingSecret`, or a proxy that does the login, the chart sees no
password. The same goes for a password in `config`, which can be an empty
`${VAR}`. Say what protects the UI:

```yaml
ui:
  expose: true
  protectedBy: ui.password in existingSecret
```

More about it: [Kubernetes](https://stellwerk.johanneskueber.com/docs/kubernetes/) and the
[configuration reference](https://stellwerk.johanneskueber.com/docs/reference/).
