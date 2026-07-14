# Forgejo 15.0.3 docker-compose provisioning — research findings (issue #35)

Resolved against the **v15.0.3 source tree** on Codeberg, the official
[Forgejo v15.0 Docker install docs](https://forgejo.org/docs/v15.0/admin/installation/docker/),
the [v15.0 CLI docs](https://forgejo.org/docs/v15.0/admin/command-line/),
the [v15.0 config cheat sheet](https://forgejo.org/docs/v15.0/admin/config-cheat-sheet/),
and the proven `test-instance` target in
`../forgejo-sdk/Makefile` (which already runs **forgejo 15.0.3**).

> Methodology note: the exact token-output strings, the `/api/healthz` handler
> behaviour, and the container image layout were confirmed by reading the
> `v15.0.3` tag source via the Codeberg API, not guessed from memory.

---

## 1. `forgejo admin user create … --access-token`

**Confirmed present in 15.0.3.** Source: [`cmd/admin_user_create.go`](https://codeberg.org/forgejo/forgejo/src/commit/v15.0.3/cmd/admin_user_create.go).
The subcommand is `forgejo admin user create` with flags `--username`,
`--password`, `--email`, `--admin`, `--must-change-password`,
`--access-token`, `--access-token-name` (default `gitea-admin`),
`--access-token-scopes` (default `all`).

When `--access-token` is set, stdout is **two lines** (source lines 204 & 220):

```
New user '<USERNAME>' has been successfully created!
Access token was successfully created... <TOKEN>
```

Note the literal three dots (`...`) and a single space before the token. The
token itself is a SHA1-style hash with no spaces, so it is cleanly parseable.
Two robust extraction strategies:

```bash
# (a) from the combined create+token output
TOKEN=$(forgejo admin user create --username=… --access-token … \
  | sed -n 's/^Access token was successfully created\.\.\. //p')

# (b) split into two steps — generate-access-token --raw prints ONLY the token
forgejo admin user create --username=… --password=… --email=… --admin --must-change-password=false -c /data/gitea/conf/app.ini
TOKEN=$(forgejo admin user generate-access-token --username=… --token-name=ci --raw -c /data/gitea/conf/app.ini)
```

Option (b) is the safest for scripting because `--raw` emits the bare token and
nothing else ([`cmd/admin_user_generate_access_token.go`](https://codeberg.org/forgejo/forgejo/src/commit/v15.0.3/cmd/admin_user_generate_access_token.go) line 99). Option (a) matches the pattern already used in the SDK `Makefile`.

### Copy-pasteable (proven invocation, mirrors `../forgejo-sdk/Makefile`):

```bash
# run inside the container via `docker compose exec` (see Q3 for paths)
forgejo admin user create \
  --username=root \
  --password=changeme123 \
  --email=root@example.com \
  --admin \
  --must-change-password=false \
  --access-token \
  --access-token-name=ci \
  --access-token-scopes=all \
  -c /data/gitea/conf/app.ini
# capture the token:
TOKEN=$(... | sed -n 's/^Access token was successfully created\.\.\. //p')
```

---

## 2. Container config mechanism — env vars, mounted app.ini, or both

**Both work.** The official image auto-creates `/data/gitea/conf/app.ini` on
first start. You can override any key via **environment variables** with the
prefix `FORGEJO__<SECTION>__<KEY>` (confirmed in the
[v15.0 Docker docs — Configuration](https://forgejo.org/docs/v15.0/admin/installation/docker/#configuration)).
The top-level (DEFAULT) section is an empty string, so `FORGEJO____APP_NAME`
(four underscores). A mounted `app.ini` is also honoured — this is exactly what
the SDK `Makefile` does locally. Env vars cannot *remove* an existing value,
only add/override; for a fresh container that is a non-issue.

Key locations confirmed from the [config cheat sheet](https://forgejo.org/docs/v15.0/admin/config-cheat-sheet/):
- `INSTALL_LOCK` lives in **`[security]`** (default `false`).
- `DISABLE_REGISTRATION` lives in **`[service]`** (default `false`).
- `PASSWORD_COMPLEXITY` lives in **`[security]`** (the SDK Makefile sets it under `[security]`; confirmed working against 15.0.3).
- `ROOT_URL` lives in **`[server]`**.
- `DB_TYPE` lives in **`[database]`**.

### Copy-pasteable (minimal env block for a sqlite test service):

```yaml
environment:
  - USER_UID=1000
  - USER_GID=1000
  - FORGEJO__security__INSTALL_LOCK=true
  - FORGEJO__security__PASSWORD_COMPLEXITY=off
  - FORGEJO__database__DB_TYPE=sqlite3
  - FORGEJO__server__ROOT_URL=http://127.0.0.1:3000
  - FORGEJO__server__DOMAIN=127.0.0.1
  - FORGEJO__service__DISABLE_REGISTRATION=true
```

> `INSTALL_LOCK=true` is doubly important: the `/api/healthz` handler only
> performs its DB + cache checks when `setting.InstallLock` is true (see Q4).
> Without it, the healthcheck would report "pass" before the DB is ready.

---

## 3. Binary & config paths inside the container

Confirmed from the [`Dockerfile` at tag v15.0.3](https://codeberg.org/forgejo/forgejo/src/commit/v15.0.3/Dockerfile)
(fetched via the Codeberg API):

| What | Path |
|------|------|
| Real binary | `/app/gitea/gitea` |
| Symlink in PATH | `/usr/local/bin/forgejo` → `gitea` → `/app/gitea/gitea` |
| Alt symlink | `/app/gitea/forgejo-cli` → `/app/gitea/gitea` |
| Custom dir (env) | `GITEA_CUSTOM=/data/gitea` (set in image) |
| Config file | `/data/gitea/conf/app.ini` (= `CustomPath/conf/app.ini`) |
| Data volume | `/data` |

**Is `-c` needed?** Not strictly. Because the image exports
`GITEA_CUSTOM=/data/gitea`, the binary resolves its config to
`/data/gitea/conf/app.ini` automatically. Passing `-c /data/gitea/conf/app.ini`
explicitly is harmless and makes the script self-documenting — the SDK Makefile
passes it and it is the recommended pattern.

### Copy-pasteable:

```bash
# exec into the running container; both forms are equivalent:
docker compose exec -T forgejo /usr/local/bin/forgejo admin user create … -c /data/gitea/conf/app.ini
docker compose exec -T forgejo forgejo migrate                  -c /data/gitea/conf/app.ini
```

---

## 4. Readiness endpoint

Confirmed from the route registration in
[`routers/web/web.go`](https://codeberg.org/forgejo/forgejo/src/commit/v15.0.3/routers/web/web.go)
line 304:

```go
routes.Get("/api/healthz", healthcheck.Check)
```

The handler ([`routers/web/healthcheck/check.go`](https://codeberg.org/forgejo/forgejo/src/commit/v15.0.3/routers/web/healthcheck/check.go))
returns **HTTP 200** with JSON `{"status":"pass",…}` when healthy and **HTTP 424**
(Failed Dependency) when the DB ping or cache ping fails. Crucially, it only
runs those DB/cache checks when `INSTALL_LOCK=true`, so it is the *deepest*
available readiness signal and the right one to gate `--wait` on.

`/api/v1/version` also returns 200 + JSON and needs no auth (the SDK `Makefile`
gates on it), but it does **not** verify DB connectivity — it can return 200
before migrations finish. Prefer `/api/healthz` for the compose healthcheck.

The Dockerfile itself declares **no `HEALTHCHECK`**, so the compose file must
define one.

### Copy-pasteable (compose healthcheck + curl gate):

```yaml
services:
  forgejo:
    healthcheck:
      test: ["CMD", "curl", "-fsS", "http://127.0.0.1:3000/api/healthz"]
      interval: 5s
      timeout: 3s
      retries: 60
      start_period: 10s
```

```bash
# explicit gate if not relying on `docker compose up -d --wait`
until curl -fsS http://127.0.0.1:3000/api/healthz >/dev/null 2>&1; do sleep 1; done
```

A 200 means the web server is up **and** the sqlite DB + cache are reachable.

---

## Sources

- [Forgejo v15.0 — Installation with Docker](https://forgejo.org/docs/v15.0/admin/installation/docker/) (env-var prefix `FORGEJO__`, image paths, compose example)
- [Forgejo v15.0 — CLI reference (`admin user create` / `generate-access-token`)](https://forgejo.org/docs/v15.0/admin/command-line/)
- [Forgejo v15.0 — Configuration Cheat Sheet](https://forgejo.org/docs/v15.0/admin/config-cheat-sheet/) (`INSTALL_LOCK`, `DISABLE_REGISTRATION`, `ROOT_URL`, `DB_TYPE`)
- [`Dockerfile` @ v15.0.3](https://codeberg.org/forgejo/forgejo/src/commit/v15.0.3/Dockerfile) — binary `/app/gitea/gitea`, symlink `/usr/local/bin/forgejo`, `GITEA_CUSTOM=/data/gitea`, no HEALTHCHECK
- [`cmd/admin_user_create.go` @ v15.0.3](https://codeberg.org/forgejo/forgejo/src/commit/v15.0.3/cmd/admin_user_create.go) — exact token stdout format
- [`cmd/admin_user_generate_access_token.go` @ v15.0.3](https://codeberg.org/forgejo/forgejo/src/commit/v15.0.3/cmd/admin_user_generate_access_token.go) — `--raw` prints bare token
- [`routers/web/healthcheck/check.go` @ v15.0.3](https://codeberg.org/forgejo/forgejo/src/commit/v15.0.3/routers/web/healthcheck/check.go) — `/api/healthz` returns 200/424, gates DB+cache on `InstallLock`
- `../forgejo-sdk/Makefile` `test-instance` target — proven 15.0.3 app.ini + `admin user create` invocation
