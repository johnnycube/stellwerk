---
title: Install
seoTitle: Install stellwerk with Docker or as a binary
description: Install stellwerk as a container, as a Linux binary with systemd or from source, and verify the signature of what you downloaded.
weight: 20
---

stellwerk is one binary for Linux on amd64 and arm64. It needs a configuration file and, for anything that should
survive a restart, a directory it can write to. [Kubernetes](/docs/kubernetes) has its own page.

## Container

The image is `ghcr.io/johnnycube/stellwerk`, with tags for the release (`{{< version >}}`) and for its minor version,
without the last number. It contains the binary and CA certificates, no shell. The process runs as user 65532.

```sh
mkdir -p stellwerk/config && cd stellwerk
echo "STELLWERK_UI__PASSWORD=$(openssl rand -hex 16)" > .env
```

Put `stellwerk.yaml` into `config`, add the values for its variables to `.env`, and put this next to them:

```yaml
# compose.yaml
services:
  stellwerk:
    image: ghcr.io/johnnycube/stellwerk:{{< version >}}
    restart: unless-stopped
    command: ["-config", "/etc/stellwerk/stellwerk.yaml"]
    env_file: .env               # the values for ${VAR} in stellwerk.yaml
    environment:
      STELLWERK_NODE_ID: a       # a fixed name, or the container ID is used
      STELLWERK_UI__LISTEN: ":8081"
      STELLWERK_UI__PASSWORD: ${STELLWERK_UI__PASSWORD:?set it in .env}
    volumes:
      - ./config:/etc/stellwerk:ro
      - data:/data               # spool, audit file, Matrix keys: back this up
    ports:
      - "127.0.0.1:8080:8080"    # webhooks, behind your TLS proxy
      - "127.0.0.1:8081:8081"    # web UI, reach it with ssh -L

volumes:
  data:
```

The web UI listens on all addresses of the container here, so Compose refuses to start without a password for it.

**The data directory has to belong to the user of the container.** A new named volume does: it takes over user 65532 from
the image. Two cases need a step of yours, or stellwerk stops with
[`unable to open database file`](/docs/troubleshooting#unable-to-open-database-file):

- A directory of the host, such as `./data:/data`. Give it to the container with `sudo chown 65532:65532 data`, or set
  `user: "1000:1000"` in `compose.yaml` to the owner the directory has.
- A volume that holds files of root, from a container that ran as root. Change the owner once, with the name that
  `docker volume ls` shows:

  ```sh
  docker run --rm -v stellwerk_data:/data docker.io/library/alpine chown -R 65532:65532 /data
  ```

On a host with SELinux, such as Fedora, add `:Z` to `./config:/etc/stellwerk:ro`, as `:ro,Z`. Rootless Podman with
directories of your own needs `userns_mode: keep-id`, or `--userns=keep-id` on the command line, so that the container
sees the owner of your files.

The directory `config` is mounted, and not the file in it, so that a
[reload](/docs/operate#in-a-container) finds the file your editor has saved.

Set `STELLWERK_NODE_ID` in a container. The default is the host name, which is new with every container, and the node ID
is part of the name of Matrix databases.

The repository has a [Compose file](https://github.com/johnnycube/stellwerk/blob/v{{< version >}}/deploy/docker-compose.yaml)
that starts from a clone, with an ntfy topic as its only destination. Its first lines say how.

## Binary

```sh
v={{< version >}}; arch=amd64      # or arm64
curl -fLO "https://github.com/johnnycube/stellwerk/releases/download/v$v/stellwerk_${v}_linux_$arch.tar.gz"
tar -xzf "stellwerk_${v}_linux_$arch.tar.gz"
sudo install "stellwerk_${v}_linux_$arch/stellwerk" /usr/local/bin/
stellwerk -version
```

The archive has the example configuration and the changelog as well. A unit for systemd that gives the service its own
user and a data directory in `/var/lib/stellwerk`:

```ini
# /etc/systemd/system/stellwerk.service
[Unit]
Description=stellwerk
Wants=network-online.target
After=network-online.target

[Service]
ExecStart=/usr/local/bin/stellwerk -config /etc/stellwerk/stellwerk.yaml
ExecReload=/bin/kill -HUP $MAINPID
EnvironmentFile=/etc/stellwerk/stellwerk.env
Environment=STELLWERK_DELIVERY__SPOOL=/var/lib/stellwerk/spool.db
DynamicUser=yes
StateDirectory=stellwerk
WorkingDirectory=/var/lib/stellwerk
TimeoutStopSec=40
Restart=on-failure
ProtectSystem=strict
ProtectHome=yes
NoNewPrivileges=yes

[Install]
WantedBy=multi-user.target
```

`TimeoutStopSec` is above the 25 seconds stellwerk takes at most to finish its queue when it is stopped. systemd reads
`EnvironmentFile` as root, so the file can have mode 0600; `stellwerk.yaml` has to be readable for the service.

## From source

You need Go 1.27 and a C compiler for SQLite. `goolm` selects the Go implementation of the Matrix encryption, so no
libolm is needed.

```sh
git clone --branch v{{< version >}} https://github.com/johnnycube/stellwerk
cd stellwerk
CGO_ENABLED=1 go build -tags goolm -o stellwerk ./cmd/stellwerk
```

With `-tags "goolm noha"` the binary has no code for [high availability](/docs/high-availability).

## Verify a download

The release workflow on GitHub signs the image and the checksums with Sigstore. The signature names the workflow, so
there is no key to fetch:

```sh
cosign verify ghcr.io/johnnycube/stellwerk:{{< version >}} \
  --certificate-identity-regexp 'https://github.com/johnnycube/stellwerk/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

For an archive, GitHub's command line tool checks where it was built:

```sh
gh attestation verify "stellwerk_${v}_linux_$arch.tar.gz" -R johnnycube/stellwerk
```

## Reverse proxy

stellwerk speaks plain HTTP. Put a proxy with TLS in front of port 8080 when senders reach it over a network. With
Caddy that is:

```text
stellwerk.example.org {
  reverse_proxy 127.0.0.1:8080
}
```

A request can stay open for as long as the delivery takes, 20 seconds by default (`delivery.timeout`), so the proxy's
own timeout has to be longer. Leave port 8081, the [web UI](/docs/ui), off the proxy or give it a password.
