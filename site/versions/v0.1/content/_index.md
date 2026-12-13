---
title: stellwerk
statement: stellwerk receives the webhooks of your systems, decides by rules where each one goes, and delivers it to Matrix, mail or ntfy.
lede: >-
  *Stellwerk* is German for signal box, the building from which a railway station sets its points and signals. You run
  it yourself, as one binary or container. Messages to Matrix are end-to-end encrypted.
hero:
  choose: Pick what happens
  config: The whole configuration of this example
sections:
  - title: Run it
    text: |
      This sends everything to the [ntfy](https://ntfy.sh) app on your phone. The name of the topic is random, because
      everyone who knows it can read along.

      ```sh
      mkdir stellwerk && cd stellwerk
      cat > stellwerk.yaml <<'EOF'
      sources:      { "*": { kind: generic, token: "${TOKEN}" } }
      targets:      { push: { type: ntfy } }
      destinations: { phone: { target: push, address: "${TOPIC}" } }
      routes:       [ { name: everything, to: phone } ]
      EOF
      export TOKEN=$(openssl rand -hex 16) TOPIC=stellwerk-$(openssl rand -hex 6)
      docker run -d --name stellwerk --user "$(id -u):$(id -g)" -e TOKEN -e TOPIC -p 8080:8080 \
        -v "$PWD/stellwerk.yaml:/etc/stellwerk.yaml:ro,Z" \
        ghcr.io/johnnycube/stellwerk:{{< version >}} -config /etc/stellwerk.yaml
      echo $TOPIC
      ```

      Subscribe to that topic in the app, then send something. The answer `200` says that it was delivered.

      ```sh
      curl -i -H "Authorization: Bearer $TOKEN" -d 'hello from stellwerk' http://localhost:8080/in/test
      ```

      [Getting started](/docs/getting-started) goes on from here with rules for alerts and tests for the rules.
      [Matrix](/docs/matrix) takes one more command, `stellwerk init`, which creates the bot's identity and an
      encrypted room. There are also [binaries](/docs/install) and a [Helm chart](/docs/kubernetes).
  - title: What can send to it
    text: |
      Anything that can call a URL. stellwerk reads the webhooks of Alertmanager, any JSON, CloudEvents and plain text,
      and it answers like an ntfy or a Gotify server for applications that only know those.

      There are recipes for [Alertmanager](/docs/recipes/alertmanager), [Grafana](/docs/recipes/grafana),
      [Uptime Kuma](/docs/recipes/uptime-kuma), [Sonarr and Radarr](/docs/recipes/arr),
      [Proxmox VE](/docs/recipes/proxmox), [TrueNAS](/docs/recipes/truenas),
      [Home Assistant](/docs/recipes/home-assistant), [Watchtower](/docs/recipes/watchtower),
      [Diun](/docs/recipes/diun), [GitHub, Gitea, Forgejo and GitLab](/docs/recipes/git),
      [cron jobs](/docs/recipes/cron) and [Kubernetes events](/docs/recipes/kubernetes-events).
  - title: When a delivery fails
    text: |
      A lost alert looks the same as no alert. So stellwerk reports its own failures:

      - The sender gets `200` after the message is delivered, or collected for a digest. If it is not delivered, the
        sender gets an error and can try again.
      - Failed deliveries are repeated, then the [fallback](/docs/destinations#fallbacks) takes over. A server that
        refuses connections costs 15 seconds, one that [does not answer](/docs/delivery#attempts) costs minutes.
      - An accepted message survives a restart in the [spool](/docs/delivery#the-spool).
      - A [heartbeat](/docs/heartbeats) turns silence into an alert: the backup that did not report, the Alertmanager
        that went quiet.
      - The [canary](/docs/canary) sends a test message every day, and a second Matrix account checks that it can be
        decrypted.
      - A [self ping](/docs/canary#self-ping) tells a service outside your network that stellwerk is alive.
  - title: Why a message arrived
    text: |
      The [web UI](/docs/ui) has an entry for every request: what came in, which rule decided and why, and each attempt
      to deliver. An old request can be sent through the current rules again, as a dry run.

      {{< screenshot "ui-try" "The web UI shows the message a disk alert becomes, its destination critical, and the reason for every rule" >}}

      The rules are text in a file, so `stellwerk -test` can [check them](/docs/test-rules) in a pipeline with the
      payloads you care about.
  - title: What it does not do
    text: |
      - It does not look at metrics and does not decide when something is wrong. That is the job of Prometheus, Grafana
        or Uptime Kuma, and their alerts come here.
      - It has no on-call schedule, no acknowledgement and no escalation to the next person. For a team that shares
        duty, use a service made for it.
      - It cannot treat the night differently from the day. Quiet hours are a setting of the phone or the chat client.
      - It reads messages from a chat only for a few [commands](/docs/silences#in-the-chat), such as muting an alert.

      If one application sends to one phone, you do not need a signal box. Point it at ntfy directly.
---
