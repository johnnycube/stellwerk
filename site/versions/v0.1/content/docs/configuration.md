---
title: Where configuration comes from
seoTitle: Configuration from files, variables and secrets
description: Set any stellwerk key in a YAML file, an environment variable or a mounted secret file, and know which one wins when several set it.
weight: 160
---

Every key of the [configuration](/docs/reference) can come from three places. Each one overrides those before it, so a
file can hold the rules, the environment adjusts them, and mounted secrets always win. `audit.file` is the one key that
cannot come from the environment, since `_FILE` has a meaning of its own there.

1. YAML files
2. environment variables that start with `STELLWERK_`
3. files with one value each, such as a mounted Kubernetes Secret

`stellwerk -print-config` prints the merged result, with
[secrets hidden](/docs/operate#what--print-config-hides).

## Files

`-config` or `STELLWERK_CONFIG` names the file. The default is `stellwerk.yaml` in the working directory, and that one
may be missing. `${NAME}` and `$NAME` in it are replaced by environment variables before the YAML is read, so a value
with a dollar sign of its own does not survive. A variable that is not set becomes empty.

The value is put in as text, and the YAML around it has to stay valid: inside `"…"`, a `"` in the value ends the text
and a `\` starts an escape; without quotes, ` #` starts a comment. Use random tokens of letters and digits, or hand such
a value over as an [environment variable](#environment-variables) or a [file](#one-value-per-file) of its own, where
nothing is special.

`-config-dir` or `STELLWERK_CONFIG_DIR` names one or several directories, separated by commas. Their `*.yaml` files are
laid over the file in the order of their names. Maps are merged, a list replaces the whole list: two files with `routes`
do not add up. No variables are expanded in these files.

YAML anchors, aliases and merge keys work within a file. Two mail targets that share a server:

```yaml
# stellwerk.yaml
targets:
  mail:
    type: email
    settings: &smtp { host: smtp.example.org, from: alerts@example.org, username: alerts@example.org, password: "${SMTP_PASSWORD}" }
  family:
    type: email
    settings: { <<: *smtp, subject_prefix: "[home] " }
```

The shorter `settings: *smtp` takes over everything as it is. Environment variables and secret files cannot change a key
in it: stellwerk stops with `cannot set "targets.family.settings.…"`. With the merge key `<<` they can.

## Environment variables

The name is `STELLWERK_` and the path of the key, with two underscores between the levels:

```sh
STELLWERK_DELIVERY__MODE=async
STELLWERK_TARGETS__MATRIX__ACCOUNTS__ALERTS__PASSWORD=…
STELLWERK_SOURCES__K8S_EVENTS__TOKEN=…            # sources.k8s-events.token
STELLWERK_SOURCES___ANY__TOKEN=…                  # sources."*".token
STELLWERK_ROUTES__0__TO=phone                     # the first rule
STELLWERK_HA__PEERS='[{id: a, url: "http://a:8080"}, {id: b, url: "http://b:8080"}]'
```

- Upper and lower case do not matter, and `_` fits a `-` in a key that exists.
- `_any` stands for the source `"*"`.
- A value that starts with `[` or `{` is read as YAML.
- With `_FILE` at the end, the value is the path of a file to read:
  `STELLWERK_SOURCES__ALERTMANAGER__TOKEN_FILE=/run/secrets/token`. It wins over the variable without `_FILE`.

A variable whose first part is no section is ignored, with a warning that suggests the right spelling. A wrong key
inside a section is an error.

## One value per file

Every file in a configuration directory that is not YAML holds one value. Its name is the path of the key with dots:

```text
/etc/stellwerk/secrets/
  sources.alertmanager.token
  sources._any.token
  targets.matrix.accounts.alerts.password
```

That is how Kubernetes mounts a Secret, and Docker and systemd credentials fit as well. A line break at the end of the
file is removed.

## Editor support

stellwerk publishes a JSON schema. Editors with the YAML language server complete keys and mark mistakes when the file
starts with this line:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/johnnycube/stellwerk/v{{< version >}}/docs/stellwerk.schema.json
```

`stellwerk -schema` prints the schema of the version you run. A commented
[example with every section](https://github.com/johnnycube/stellwerk/blob/v{{< version >}}/stellwerk.example.yaml) is in
the repository.
