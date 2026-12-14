---
title: High availability
seoTitle: Run stellwerk on two or three nodes
description: Run stellwerk on several nodes behind a load balancer without extra infrastructure, and know what is shared between them and what is not.
weight: 220
---

A single node is enough for most setups, and with a [spool](/docs/delivery#the-spool) it loses nothing over a restart.
Several nodes help when alerts have to get through while a machine is down. They need no database or message queue,
only to reach each other by HTTP.

```yaml
# stellwerk.yaml, the same file on every node
ha:
  enabled: true
  secret: "${HA_SECRET}"
  peers:
    - { id: a, url: "https://a.internal:8080" }
    - { id: b, url: "https://b.internal:8080" }
    - { id: c, url: "https://c.internal:8080" }

delivery:
  mode: sync
  dedupe_window: 2m
  spool: /data/spool-{node}.db
```

Only the node ID differs: `STELLWERK_NODE_ID=a` on the first node, and so on. It has to be one of the `peers`.

## The load balancer

Senders use one address in front of all nodes. `/readyz` says which node can take a request. A Caddyfile for it:

```text
stellwerk.example.org {
  reverse_proxy a.internal:8080 b.internal:8080 c.internal:8080 {
    lb_policy first
    health_uri /readyz
    health_interval 5s
  }
}
```

Keep `/cluster/` away from the outside, and use TLS or a private network between the nodes: the secret travels as a
token. The `url` of a peer has to lead to the node itself, since a node does not follow a
[redirect](/docs/destinations#redirects) to another host name.

On Kubernetes, `ha.replicas: 2` in the [Helm chart](/docs/kubernetes) sets up the peers.

## What the nodes share

| | |
|---|---|
| time of the last heartbeat | shared. Only the leader, the living node with the lowest ID, sends the alert |
| delivered bodies for `dedupe_window` | shared |
| silences from the chat | every node reads the command and applies it, the leader answers |
| silences from the web UI or the API | **only on the node that got the request** |
| spool, digests, audit log, counters | each node has its own |
| canary | every node sends its own and checks it |
| self ping | every node sends its own |
| a job that reports `/fail` | only on the node that got the request |

Give each node its own address for the self ping, with `STELLWERK_SELF_PING__URL`. With one for all, a living node hides
that another has stopped. After a `/fail`, the message "succeeded again" comes only if the next ping reaches the same
node.

With `mode: sync` a sender gets its answer after the delivery. If a node dies in between, the sender gets an error and
repeats the request, and the load balancer gives it to another node.

When the nodes cannot reach each other, each side has a leader, and heartbeat alerts can arrive twice. stellwerk
prefers that to none.

## Matrix

Every node is a session of its own for each bot. `database` needs `{node}` in its name, and `recovery_key` has to be
set, so that all sessions are verified.

Keep the clocks of the nodes in sync. The time of a heartbeat is passed on as a timestamp.
