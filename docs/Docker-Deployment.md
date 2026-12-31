# 🐳 Docker Deployment

This page keeps the copy-paste Docker examples from the README in one place. Use either `docker run` or Docker Compose, depending on how you prefer to manage containers.

## Supported Architectures

The published Docker image (`ghcr.io/full-bars/meso-miner`) supports `linux/amd64` and `linux/arm64` only.

- **`linux/arm/v6`** is not built because `.github/workflows/release.yml` ships no ARMv6 provider binary.
- **`linux/arm/v7` (arm32)** is not built as a Docker image. Although `.github/workflows/release.yml` publishes standalone `linux/arm` (`GOARM=7,softfloat`) provider and tool binaries (`urnetwork-provider-<tag>-linux-arm.tar.gz`, `urnet-tools-linux-arm`, and `urnet-docker-linux-arm`), `Dockerfile` does not map `TARGETVARIANT` to `GOARM` and the container runtime scripts (`provider_common.sh`, `pelican_panel.sh`, `urnet-tools.sh`, and `start_update.sh`) support `amd64` and `arm64` only. Operators on 32-bit ARMv7 Linux hosts should use the native Linux installer (`scripts/Provider_Install_Linux.sh`).

## 🛠️ Managing Containers with `urnet-docker`

> [!IMPORTANT]
> **Host-Side vs. In-Container Tooling:**
> - **`urnet-docker`** runs **on the Docker host** (outside the containers). It discovers provider containers, reads their in-container JWTs, and dispatches management tasks directly.
> - **`urnet-tools`** runs **inside the container** (accessible via `docker exec -it <container> urnet-tools <command>`). The in-container tool handles a subset of commands; any other operation prints `not supported in Docker` and exits 1.

Install `urnet-docker` once on the host (SHA-256 verified against the release API):

```sh
curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/install-urnet-docker.sh | sh
# installs /usr/local/bin/urnet-docker (or ~/.local/bin when not root)
```

The installer also creates `urtop` and `urlogs` symlinks beside `urnet-docker` that dispatch to `urnet-docker top` and `urnet-docker logs`. If `urtop` or `urlogs` already exists and points elsewhere (for example to a systemd `urnet-tools` installation), the installer keeps the existing link and prints a short note. Running the installer with `--uninstall` removes `urnet-docker` and only the `urtop` and `urlogs` links that point to `urnet-docker`.

The tool is self-updating afterwards:

```sh
urnet-docker update                  # update the tool binary itself
urnet-docker update --unit urfix     # update a provider container in place (no recreate)
urnet-tools self-update              # same, for the process/systemd tool
```

`urnet-docker` forwards `direct`, `usage`, `rename`, `sn-status`, `top`, `show-ip`, `history`, `metrics`, `config`, `diag`, `proxy paste`, `proxy audit`, `proxy scan` and `proxy doctor` to the Go client inside the image. The shell wrapper still owns the commands it already implemented.

`urnet-docker` has its own `set`, `rename`, `fast-auth`, `session`, `self-heal` and `diag` commands. Each one runs the matching `urnet-tools` command in the container. `urnet-docker` has no `unset`, `get`, `extender` or `fleet` command. To run one of these, use `urnet-docker exec --unit <unit> -- urnet-tools <command>`.

Inside the container, `urnet-tools` routes these commands to the Go client:

- `status` and `top`
- `direct` (and its `on`, `off` and `status` actions)
- `usage`, `sn-status`, `rename`, `show-ip`, `history`, `metrics`, `config`, `diag`, `extender`, `wallet`, `baseline`, `autopilot` and `providers`
- `proxy paste`, `proxy audit`, `proxy scan`, `proxy doctor` and `proxy ids`
- `set`, `unset` and `get` (every runtime setting goes through the Go client to the running provider's control socket, so keys such as `log-level`, `dns-backup`, `send-window-growth` and `identity-self-heal` take effect; with no running provider the command fails instead of pretending to save the change)

`set`, `unset` and `rename` skip the interactive confirmation prompt in the single-provider container, so `docker exec <container> urnet-tools set log-level quiet` works without `-f`. Pass `-n` to preview a change.

Host-only commands that do not apply inside a container (`reinstall`, `uninstall`, `auto-start`, `auto-update`, `hotswap` and `ramlogs`) return a clear refusal in `urnet-docker` that names the Docker alternative to use instead.

Every other command the container supports runs through the shell wrapper. That includes `auth`, `choose-network`, `logs`, `session`, `update`, `idle-update`, `fast-auth`, `self-heal`, `optimize`, `version` and the proxy commands `add`, `clear`, `remove`, `remove-dead`, `refresh`, `trim`, `exclude`, `summary`, `add-source`, `remove-source`, `health` and `traffic`. `urnet-tools help` lists the commands the container serves. `urnet-tools help <command>` prints the Go client page for one command. A Go-only command with no `urnet-docker` subcommand of its own still runs through the host tool, for example `urnet-docker exec -- urnet-tools show-ip status`.

`urnet-tools` inside the container takes the Go client's target flags (`--unit`, `--user`, `--network`, `--network-id`, `--state-dir` and `--pid`) only on the commands the Go client runs. The container has one provider, so the wrapper commands refuse those flags instead of dropping them. The refusal is one line that names the flag.

`--interval` refreshes the Go live views (`status` and `top`). A wrapper command refuses it under that name. Give an option of a command after the command, for example `urnet-tools update --tag <tag>` or `urnet-tools idle-update --window 600`.

Common host-side commands:

```sh
urnet-docker providers                          # list provider containers
urnet-docker status --unit urfix                # status of one container
urnet-docker proxy add --unit urfix ~/p.txt     # add proxies from host (or URL)
urnet-docker proxy paste --unit urfix < p.txt   # stream raw proxies from stdin
urnet-docker proxy trim --unit urfix 500        # hold running proxies at cap (A-F worst first)
urnet-docker proxy scan --unit urfix            # scan proxies in the container
urnet-docker proxy refresh --unit urfix         # reload proxies without restart
urnet-docker restart --unit urfix               # restart a container
urnet-docker logs --unit urfix 100              # stream logs (RAMLOGS-aware)
```

`direct` and `sn-status` run inside the container, where the image puts `provider` on the PATH:

```sh
docker exec <container> provider direct status   # show direct IP providing state
docker exec <container> provider direct off     # toggle direct IP (proxies only); on to re-enable
docker exec <container> provider sn-status       # Subnet 25 status (add --json for JSON)
```

> [!NOTE]
> `urnet-docker update` with a target flag (such as `--unit`) updates a provider container in place. The container ID stays the same. Plain `urnet-docker update` with no target updates only the host tool binary. Containers can also be updated by pulling a new image and recreating the container (e.g. via Docker Compose or Watchtower).

The update inside the container checks the release digest and the staged file, then checks that the running provider is the installed file. It reports a failure when it cannot confirm this.

## 🗄️ Image Registries

Primary image:

```text
ghcr.io/full-bars/meso-miner:latest
```

## ⚠️ Authentication selector

> [!IMPORTANT]
> Docker examples use `AUTH=authcode` or `AUTH=userpass`. `AUTH=authcode` uses `AUTHCODE` (or `URNETWORK_AUTH_CODE`, or a trailing auth-code argument). `AUTH=userpass` uses `USER_AUTH` and `PASSWORD`. The older `BUILD=stable|nightly|jwt` still works and maps to the same modes, with a deprecation warning (see [Legacy Variables](#-legacy-variables)).

## 🔑 Persistent JWT

The JWT is stored inside the container at `/root/.urnetwork/jwt`. Restarting the same container keeps that file. To keep it when replacing the container, mount the same persistent volume at `/root/.urnetwork`. Stable and nightly startup reuse a valid saved JWT ([e1a1c7ca1](https://github.com/full-bars/meso-miner/commit/e1a1c7ca1a3bee3bddbef1bfff9dde5e73573c41)).

The provider also checks the mount table when it starts. It writes a framed warning to its log, with the commands that fix it, when `/root/.urnetwork` is in the container's own filesystem, on a tmpfs, or on an anonymous volume (the volume `docker run` makes when the image's `VOLUME` line has no `-v` behind it). A named volume or a bind mount passes the check.

All examples below mount a config volume at `/root/.urnetwork`. With this volume in place, the startup script detects the existing JWT and skips authentication on later starts. Auth codes are only consumed once: on first run or after manually removing the config volume.

> If you already run a provider, keep using its existing volume name instead of `urnetwork_data`. A different name creates a new empty volume and a new provider identity.

## 🏃 Docker Run - GHCR

The examples below use `urfix` as the container name.

#### With proxy benchmarking:

```bash
docker run -d --name urfix \
  -v ~/.urnetwork:/root/.urnetwork \
  -v /path/to/proxy.txt:/app/proxy.txt \
  -e PROXY_URL='https://example.com/your-proxy-list.txt' \
  -e URNETWORK_PROXY_BENCHMARK=true \
  -e URNETWORK_PROXY_BENCHMARK_ENDPOINT=connect.bringyour.com:443 \
  ghcr.io/full-bars/meso-miner:latest
```

| Env var | Purpose |
|---|---|
| `PROXY_URL` | Live proxy list URL, fetched and merged on interval (see [Proxy URL Sources](https://github.com/full-bars/meso-miner/wiki/Proxy-URL-Sources)) |
| `URNETWORK_PROXY_BENCHMARK=true` | Enables per-proxy latency probes (TCP connect every 5m, SOCKS5 every 15m) |
| `URNETWORK_PROXY_BENCHMARK_ENDPOINT` | Target for SOCKS5 CONNECT probe (default `connect.bringyour.com:443`) |

For additional containers, change the container name and volumes together.

### 🔐 Auth Code Login (`AUTH=authcode`)

```bash
docker run -d \
  --name=urfix \
  --pull=always \
  --restart=unless-stopped \
  --cap-add=NET_ADMIN \
  --cap-add=NET_RAW \
  --sysctl net.ipv4.ip_forward=1 \
  --log-driver=json-file \
  --log-opt max-size=10m \
  --log-opt max-file=3 \
  -e AUTH=authcode \
  -e HOST_HOSTNAME=$(hostname) \
  -v urnetwork_data:/root/.urnetwork \
  -v /path/to/proxy.txt:/app/proxy.txt \
  ghcr.io/full-bars/meso-miner:latest AUTH_CODE_HERE
```

Replace `AUTH_CODE_HERE` with your token from [ur.io](https://ur.io). Auth codes are single-use; the token is saved to the `urnetwork_data` volume on first run and reused on later starts.

Alternative method:

```bash
-e URNETWORK_AUTH_CODE=YOUR_CODE
```

To label this server in webhook alerts and health logs, add:

```bash
-e URNETWORK_NODE_NAME=your-server-name
```

### ✉️ Email/Password Login (`AUTH=userpass`)

```bash
docker run -d \
  --name=urfix \
  --pull=always \
  --restart=unless-stopped \
  --cap-add=NET_ADMIN \
  --cap-add=NET_RAW \
  --sysctl net.ipv4.ip_forward=1 \
  --log-driver=json-file \
  --log-opt max-size=10m \
  --log-opt max-file=3 \
  -e AUTH=userpass \
  -e USER_AUTH=you@example.com \
  -e PASSWORD=yourpassword \
  -e HOST_HOSTNAME=$(hostname) \
  -v urnetwork_data:/root/.urnetwork \
  -v /path/to/proxy.txt:/app/proxy.txt \
  ghcr.io/full-bars/meso-miner:latest
```

## 🏃 Docker Run - Docker Hub

The commands are identical to GHCR except for the image name.

### 🔐 Auth Code Login (`AUTH=authcode`)

```bash
docker run -d \
  --name=urfix \
  --pull=always \
  --restart=unless-stopped \
  --cap-add=NET_ADMIN \
  --cap-add=NET_RAW \
  --sysctl net.ipv4.ip_forward=1 \
  --log-driver=json-file \
  --log-opt max-size=10m \
  --log-opt max-file=3 \
  -e AUTH=authcode \
  -e HOST_HOSTNAME=$(hostname) \
  -v urnetwork_data:/root/.urnetwork \
  -v /path/to/proxy.txt:/app/proxy.txt \
  ghcr.io/full-bars/meso-miner:latest AUTH_CODE_HERE
```

Alternative method:

```bash
-e URNETWORK_AUTH_CODE=YOUR_CODE
```

### ✉️ Email/Password Login (`AUTH=userpass`)

```bash
docker run -d \
  --name=urfix \
  --pull=always \
  --restart=unless-stopped \
  --cap-add=NET_ADMIN \
  --cap-add=NET_RAW \
  --sysctl net.ipv4.ip_forward=1 \
  --log-driver=json-file \
  --log-opt max-size=10m \
  --log-opt max-file=3 \
  -e AUTH=userpass \
  -e USER_AUTH=you@example.com \
  -e PASSWORD=yourpassword \
  -e HOST_HOSTNAME=$(hostname) \
  -v urnetwork_data:/root/.urnetwork \
  -v /path/to/proxy.txt:/app/proxy.txt \
  ghcr.io/full-bars/meso-miner:latest
```

## 🐙 Docker Compose

For another single-container deployment on the same host, copy your `docker-compose.yml` to a new folder and replace the `urfix` prefix with a unique name in `container_name`, `volumes`, and the top-level `volumes:` section.

For 3, 5, or 10 nodes in one Compose file, use the [Multi-Container Scaling](https://github.com/full-bars/meso-miner/wiki/Multi-Container-Scaling) guide.

### 🔐 Auth Code Login (`AUTH=authcode`)

```yaml
services:
  urnetwork:
    image: ghcr.io/full-bars/meso-miner:latest
    container_name: urfix
    restart: unless-stopped
    pull_policy: always
    cap_add:
      - NET_ADMIN
      - NET_RAW
    sysctls:
      - net.ipv4.ip_forward=1
    environment:
      - AUTH=authcode
      - HOST_HOSTNAME=${HOSTNAME}
    volumes:
      - urnetwork_data:/root/.urnetwork
      - ./proxy.txt:/app/proxy.txt
    logging:
      driver: json-file
      options:
        max-size: "10m"
        max-file: "3"

volumes:
  urnetwork_data:
```

On first start, provide your auth code using one of these methods:

1. Trailing argument: `docker compose run --rm urnetwork AUTH_CODE_HERE`
2. Environment variable: add `URNETWORK_AUTH_CODE=AUTH_CODE_HERE` to the `environment:` section, then run `docker compose up -d`

After the JWT is saved to the volume, subsequent starts need no auth code:

```bash
docker compose up -d
```

### ✉️ Email/Password Login (`AUTH=userpass`)

```yaml
services:
  urnetwork:
    image: ghcr.io/full-bars/meso-miner:latest
    container_name: urfix
    restart: unless-stopped
    pull_policy: always
    cap_add:
      - NET_ADMIN
      - NET_RAW
    sysctls:
      - net.ipv4.ip_forward=1
    environment:
      - AUTH=userpass
      - USER_AUTH=you@example.com
      - PASSWORD=yourpassword
      - HOST_HOSTNAME=${HOSTNAME}
    volumes:
      - urnetwork_data:/root/.urnetwork
      - ./proxy.txt:/app/proxy.txt
    logging:
      driver: json-file
      options:
        max-size: "10m"
        max-file: "3"

volumes:
  urnetwork_data:
```


## 💾 RAM Logging

Setting `URNETWORK_RAMLOGS=1` redirects provider logs to `/dev/shm/urnetwork.log` inside the container, a RAM-backed filesystem, instead of stdout. This keeps log I/O entirely off disk.

> [!TIP]
> **Live Monitoring (RAMLOGS)**
> If you have `URNETWORK_RAMLOGS=1` enabled, your logs are stored in high-speed memory instead of standard output. Use this command to live-tail them:
> ```bash
> docker exec -it <container_name> tail -F /dev/shm/urnetwork.log
> ```

> [!NOTE]
> `URNETWORK_RAMLOGS=1` and Docker `--log-opt` are mutually exclusive. When RAM logging is active, nothing is written to stdout, so Docker's log driver has nothing to capture. Remove `--log-driver` and `--log-opt` if you enable this.

Example Docker Run:

```bash
docker run -d \
  --name=urfix \
  --pull=always \
  --restart=unless-stopped \
  --cap-add=NET_ADMIN \
  --cap-add=NET_RAW \
  --sysctl net.ipv4.ip_forward=1 \
  -e URNETWORK_RAMLOGS=1 \
  -e URNETWORK_NODE_NAME=urfix \
  -e AUTH=authcode \
  -e HOST_HOSTNAME=$(hostname) \
  -e PROXY_URL='https://example.com/your-proxy-list.txt' \
  -v urnetwork_data:/root/.urnetwork \
  -v /path/to/proxy.txt:/app/proxy.txt \
  ghcr.io/full-bars/meso-miner:latest YOUR_AUTH_CODE
```

View logs live:

```bash
docker exec -it urfix tail -F /dev/shm/urnetwork.log
```

RAM logs are capped at 1MB with automatic rotation and are lost when the container restarts.

## 📊 Proxy Summary

View a single-pane fleet overview showing proxy counts by source (file vs URL), health breakdown, and URL cache status:

```sh
docker exec -it <container> provider proxy summary
```

## ♻️ Hot-Restart

Client JWTs are reused across restarts by default (no env var needed since v3.23.0-fix.26). The write path has been un-gated since v25.15, so JWTs were already being saved on every auth cycle, and the read path now follows suit. What is stored, how to inspect it, and what mints a new identity: [Hot-Restart.md](https://github.com/full-bars/meso-miner/wiki/Hot-Restart).

**Disabling:**
```bash
docker run -d \
  --name=urfix \
  --pull=always \
  --restart=unless-stopped \
  --cap-add=NET_ADMIN \
  --cap-add=NET_RAW \
  --sysctl net.ipv4.ip_forward=1 \
  -e AUTH=authcode \
  -e URNETWORK_HOT_RESTART=0 \
  -v urnetwork_data:/root/.urnetwork \
  -v /path/to/proxy.txt:/app/proxy.txt \
  ghcr.io/full-bars/meso-miner:latest YOUR_AUTH_CODE
```

**Status check:**
```bash
docker exec urfix sh -c 'echo ${URNETWORK_HOT_RESTART:-1}'
```

> [!NOTE]
> To opt out, set `-e URNETWORK_HOT_RESTART=0` at container creation. If you don't set anything, hot-restart is active by default.

## 💾 Session Save/Load

Export a provider's full identity state (client JWTs, account JWT, signing keys, proxy lists) as an encrypted, portable bundle for cross-machine transfer.

**Save** (two steps: save inside container, then copy out):
```bash
docker exec -it urfix urnet-tools session save /root/.urnetwork/nyc.urnsession
docker cp urfix:/root/.urnetwork/nyc.urnsession .
```

**Load** (two steps: copy in, then load inside container):
```bash
docker cp atlanta.urnsession urfix:/root/.urnetwork/
docker exec -it urfix urnet-tools session load /root/.urnetwork/atlanta.urnsession
```

The load will prompt for the passphrase, check the network_id against the current account, backup existing files, stage the new session, and ask "Restart now? (Y/n)". If yes, it kills the provider process — the container's start script crash loop picks it up with the new identity.

> [!IMPORTANT]
> Save and load require an interactive TTY (`docker exec -it`, not just `docker exec`). The script will fail with a clear error if `-it` is omitted.

## 🩺 Viewing Proxy Health

You can view the full list of never-up and dropped proxies, as well as a live event log of proxy state transitions. These files persist on the config volume and survive container restarts, even if RAM logging is active.

- Persistent (always): `docker exec -it <container> proxy-health`
- Live-tail RAMLOGS on: `docker exec -it <container> sh -c "tail -F /dev/shm/urnetwork.log | grep -E '\[health\]\[proxies\]|\[pulse\]'"`
- Live-tail RAMLOGS off: `docker logs -f <container> 2>&1 | grep -E '\[health\]\[proxies\]|\[pulse\]'`

## 🏎️ Auto-Tune Performance

The Auto-Tune feature (`URNETWORK_PROFILE=auto`) automatically optimizes the provider based on server hardware.

It detects total system RAM, assigns buffer sizes, enables Eco mode on very low-RAM machines, and benchmarks disk speed on startup. If storage is too slow, it can automatically enable RAM logging to prevent disk I/O from bottlenecking the network stack.

Example Docker Run:

```bash
docker run -d \
  --name=urfix \
  --pull=always \
  --restart=unless-stopped \
  --cap-add=NET_ADMIN \
  --cap-add=NET_RAW \
  --sysctl net.ipv4.ip_forward=1 \
  -e AUTH=authcode \
  -e URNETWORK_PROFILE=auto \
  -e URNETWORK_NODE_NAME=urfix \
  -e HOST_HOSTNAME=$(hostname) \
  -e PROXY_URL='https://example.com/your-proxy-list.txt' \
  -v urnetwork_data:/root/.urnetwork \
  -v /path/to/proxy.txt:/app/proxy.txt \
  ghcr.io/full-bars/meso-miner:latest YOUR_AUTH_CODE
```

> [!NOTE]
> Because Auto-Tune may enable RAM logging if it detects a slow disk, omit `--log-driver` and `--log-opt` from this command to avoid conflicts.

## 🔄 Automatic Updates

[Watchtower](https://containrrr.dev/watchtower/) can automatically pull new image versions and restart your container when an update is published. Add it to your `docker-compose.yml` alongside the `urnetwork` service:

```yaml
  watchtower:
    image: containrrr/watchtower
    container_name: watchtower
    restart: unless-stopped
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
    command: --cleanup --interval 3600 urfix
```

> [!IMPORTANT]
> The `urnetwork_data` volume is required when using Watchtower. Without it, Watchtower will pull a new image, recreate the container, and the auth code will be consumed again, which fails because auth codes are single-use. With the volume mounted, the existing JWT is reused.
> 
> **JWT Smart Refresh**: As of `v3.23.0-fix.17`, the container includes "smart refresh" logic. If the JWT stored in your volume expires, the provider will automatically detect this, delete the stale file, and attempt to re-authenticate using the `USER_AUTH` and `PASSWORD` environment variables if provided. This ensures your nodes stay online even if a JWT is revoked or corrupted during an update.
>
> An expired token no longer stops a running provider. Every 10 minutes the container checks the saved token. If it has expired and `USER_AUTH` and `PASSWORD` are set, the container signs in again while the provider keeps running. Set `TOKEN_WATCH_SECONDS` to change the interval.

> [!NOTE]
### Settings for a container

Pass these names with `-e` on `docker run`, or under `environment:` in Compose. The image does not filter them. The provider reads them as written.

| Variable | Set it to | Effect |
|---|---|---|
| `URNETWORK_LOG_LEVEL` | `normal` (default) or `quiet` | Sets the startup log level. We do not recommend `quiet` while you are troubleshooting. It hides lines that can help find the problem. |
| `URNETWORK_PORT_MAPPING` | `0` to turn it off | Stops the router port mapping for the extender ports. It is on by default. |
| `URNETWORK_FLEET_AUTO_SIGN` | `0` to turn it off | The provider never signs a Top 200 fleet binding by itself. |
| `URNETWORK_IDENTITY_SELF_HEAL` | `0` to turn it off | Keeps automatic replacement of removed clients off at startup. |
| `URNETWORK_NO_RELEASE_CHECK` | `1` to turn it off | The provider stops reading the release feed. |

Keep the `/root/.urnetwork` volume. Without it, the container gets a new identity.

> **Release warning**: A container never updates itself. Two minutes after start and every six hours, the provider reads the release feed and writes a warning to its log when a newer release is out, with the commands that pull the new image. With Watchtower the warning goes away at the next update. Set `URNETWORK_NO_RELEASE_CHECK=1` to stop the provider from reading the feed.

> [!NOTE]
> **Pelican Panel deployments**: When the image runs under a [Pelican panel](#-pelican-panel) with `PELICAN=yes`, the self-update scripts are disabled. The panel manages updates by re-pulling the published image. Runtime fetches are blocked to prevent silently replacing the audited fork binary mid-flight.

## ⏳ Idle Update

As of `v3.23.0-fix.26.5`, `urnet-tools idle-update` lets you apply a pending provider update without interrupting active client sessions — it waits for a quiet traffic window before swapping the binary, instead of updating immediately and cutting off whatever's in flight:

```sh
docker exec -it <container> urnet-tools idle-update
```

It polls `billable_rate` every 10s and waits until traffic stays at or below a threshold for a sustained window, then double-checks with 1s polling for 10s before actually applying the update — so a brief lull doesn't trigger an update while traffic is still fluctuating.

| Flag | Default | Meaning |
|---|---|---|
| `--threshold <bytes/sec>` | `5120` (5 KiB/s) | Traffic at or below this is considered "quiet". |
| `--window <seconds>` | `300` (5 min) | How long traffic must stay quiet before updating. |

```sh
# Wait for a 10-minute quiet window under 10 KiB/s
docker exec -it <container> urnet-tools idle-update --window 600 --threshold 10240

# Skip waiting entirely and update immediately
docker exec -it <container> urnet-tools idle-update --window 0
```

> [!NOTE]
> If `billable_rate` isn't available yet (provider predates this feature, or hasn't written its first sample), `idle-update` treats the node as **not idle** rather than assuming it's safe to update — it fails closed.

## 📊 (Optional) Running with vnStat Bandwidth Monitor

vnStat is retired. It is no longer built into the container, and `ENABLE_VNSTAT=true` now only prints a warning. Nothing listens on port 8080, and there is no `/var/lib/vnstat` volume to mount.

For traffic telemetry use the Prometheus `/metrics` endpoint on port `9100`, which starts by default.

## 🏛️ Legacy Variables

These variables still work for backward compatibility:

| Variable | Status | Description |
|---|---|---|
| `BUILD` | Deprecated | Legacy auth selector: `stable` (maps to `AUTH=userpass`), `jwt` (maps to `AUTH=authcode`), or `nightly`. An explicit `BUILD` takes precedence over `AUTH`, and a conflict logs a warning. When `BUILD` is set without `AUTH`, a deprecation warning advises `AUTH=userpass\|authcode`. With neither set, the entrypoint picks `authcode` when an auth code or trailing argument is present, otherwise `userpass`. |
| `URNETWORK_AUTH_CODE` | Alias | Earlier name for `AUTHCODE`. Both are accepted interchangeably. |
| `ENABLE_VNSTAT` | Retired | vnStat and port 8080 were removed. If set to `true`, a warning is logged and the container keeps running. Use Prometheus metrics (`URNETWORK_METRICS`) instead. |

## 🐦 Pelican Panel

As of `v3.23.0-fix.30.8`, the provider image is importable into the [Pelican game-server panel](https://github.com/pelican-dev/panel) as a one-click egg. The egg ships with the audit-preferred defaults pinned — vnStat off, IP checker off, and runtime self-update disabled.

### Importing the egg

1. Download the egg JSON from the repo: `pelican/egg-urnetwork-323fix.json`
2. In Pelican admin, go to **Nests**, select or create a nest, and use **Import Egg** to upload the JSON.
3. The egg pulls `ghcr.io/full-bars/meso-miner:latest` (multi-arch amd64/arm64).

### Configuration variables

| Variable | Editable | Description |
|---|---|---|
| `BUILD` | Yes | `stable`, `nightly`, or `jwt` |
| `USER_AUTH` | Yes | Email/phone for password-based auth. Required for `stable`/`nightly`, ignored for `jwt` |
| `PASSWORD` | Admin-only | Password for password-based auth. Required for `stable`/`nightly` |
| `AUTHCODE` | Admin-only | One-time auth code from [ur.io](https://ur.io). Required for `jwt` |
| `PELICAN` | Hidden | Always `yes` — set by the egg, not editable |
| `ENABLE_VNSTAT` | Hidden | Always `false` in the egg |
| `ENABLE_IP_CHECKER` | Hidden | Always `false` in the egg |

### Authentication modes

- **`BUILD=jwt`**: Uses `AUTHCODE` (one-time auth code from [ur.io](https://ur.io)). `pelican_panel.sh` calls `auth-provide "$AUTHCODE" -f` once; it does not retry on failure.
- **`BUILD=stable`** or **`BUILD=nightly`**: Uses `USER_AUTH` + `PASSWORD` for password-based authentication, with retry-on-failure and automatic JWT re-auth after 3 crashes.

> [!NOTE]
> Under Pelican, `BUILD=nightly` currently behaves identically to `BUILD=stable`: the panel always routes through `pelican_panel.sh`, which runs the stable provider binary regardless of `BUILD`. The nightly-vs-stable binary split only applies outside Pelican mode. Don't rely on `BUILD=nightly` to get nightly binary behavior when `PELICAN=yes`.

### Resource requirements

The provider needs raw packet access on the node running the egg:

- Container capability `NET_ADMIN` (and typically `NET_RAW`)
- IP forwarding enabled on the host
- Outbound UDP allowed, for WebRTC P2P transport

No inbound ports need to be forwarded — the provider dials out.

### Update behavior

Under Pelican (`PELICAN=yes`), the self-update checks in `start_nightly.sh` and `urnet-tools update` are **disabled**. The published image is the single source of truth; to update, re-pull the image via the panel (**Settings → Reinstall**) or `docker pull`.

### Testing

The egg ships with automated CI checks (`docker/scripts/test_pelican_gates.sh` for egg JSON structure, variable contracts, and PELICAN-gate behavior; `docker/scripts/test_pelican_smoke.sh` for a full boot smoke test against a fake provider binary). For a real-panel import walkthrough and log output to expect, see `pelican/README.md`.

## 🧾 Startup Checks and Debug Output

These checks apply to `ghcr.io/full-bars/meso-miner:latest`. The state directory in the container is `$HOME/.urnetwork` (`/root/.urnetwork`), and an optional proxy list is read from `/app/proxy.txt`.

**The saved proxy configuration survives a start without `proxy.txt`.** The start script no longer deletes `~/.urnetwork/proxy` before it looks at `/app/proxy.txt`:

```
[INFO] Checking proxy configuration
[INFO] No proxy.txt found; kept existing proxy configuration
```

When nothing was saved either, the second line reads `No proxy.txt found; none configured`. When the file is mounted, it is imported into a staging directory. After the import succeeds and produces valid servers, a malformed saved configuration is moved aside before the new configuration is installed. If the provider import fails or produces no valid servers, the malformed file stays at `~/.urnetwork/proxy`. A failed import keeps a usable saved configuration and the container carries on with it (`[WARN] Proxy import failed; kept the existing configuration`). If there is none, the container stops with `[ERROR] Proxy import failed and no configuration is saved; refusing to start without the mounted proxy`, rather than start sending traffic from its own address.

**`DEBUG=true` does not print your credentials.** The password-login path prints whether each of the account email and password is set and its length, plus the auth command's exit code. The auth output is replaced with `DEBUG: AUTH_OUTPUT=[redacted]` when it contains either value (the match ignores case); other auth output is still printed, so read a debug log before you share it. This applies to the shared login loop and to the Pelican login.

**The IP checker reports a failed download as a failure.** With `ENABLE_IP_CHECKER=true` the script downloads the checker to a temporary file and runs it only if the download succeeded. A failed download logs `[WARN] IP checker fetch failed` and nothing is run, a checker that runs and fails logs `[WARN] IP checker script failed`, and success logs `[INFO] IP checker script ran successfully`.

**Nightly starts check for the update before they import the proxy list.** The nightly bootstrap runs the update check, then the proxy check, then `choose_network`, so a fresh nightly container has its provider binary before the import and before `UR_API_URL` and `UR_CONNECT_URL` are applied. Nightly reuses a valid saved JWT the same way stable does.

## Letting the Thrash Watchdog Restart the Container's Provider

The swap-thrash watchdog ([details](https://github.com/full-bars/meso-miner/wiki/Configuration#swap-thrash-watchdog)) restarts the provider by exiting with status 75. In a container the watchdog counts the container as a supervisor, the same as systemd, so there is no opt-in variable. The container needs a restart policy that restarts on exit:

```yaml
services:
  provider:
    image: ghcr.io/full-bars/meso-miner:latest
    restart: unless-stopped
    environment:
      URNETWORK_SELF_HEAL: "1"
    volumes:
      - ur_config_1:/root/.urnetwork   # the thrash cap and its 24h ceiling live here
```

The start scripts (`start_stable.sh`, `start_nightly.sh`, `start_jwt.sh` and the provider loop of the Pelican egg) treat exit 75 as a planned restart: they wait 5 seconds, restart the provider and leave the JWT alone. Before it exits, the watchdog proves that `~/.urnetwork` can be written and read back. If it cannot, the watchdog logs `persist-failed` and does not restart, because a self-exit without its throttle record could loop. Keep `~/.urnetwork` on a persistent volume so the restart ceiling survives a restart. On runtimes that do not create `/.dockerenv` (Podman, Kubernetes) also set `URNETWORK_CONTAINER=1`.

## Crash Loops and the Restart Policy

The start script counts provider runs that end in a crash. A run that lasts long enough counts as healthy, and it resets the count. After three crashes in a row, the container exits with code 1. It keeps the login in `~/.urnetwork`. Docker starts the container again only when a restart policy is set, so keep `restart: unless-stopped` (or `--restart=unless-stopped`) on every container.

Exit 78 is different. It means the account token is expired or the saved login cannot run. Only exit 78 clears the saved token. A crash never clears it.

## IPv6

By default, Docker bridges only provide IPv4, so a container runs IPv4-only unless you use host networking, enable IPv6 on the default bridge, or attach a user-defined IPv6 network. That applies to any provider container, whether or not the extender role is enabled.

See the [Docker IPv6 setup and verification steps](https://github.com/full-bars/meso-miner/wiki/Extender#docker) in the Extender guide for host checks, `docker run` and Compose examples, container checks, and firewall notes.

With IPv6 on, the provider-local rule also learns the public IPv6 address of the container. A second lookup over IPv6 reports that address to the rule only. The startup script sets `URNETWORK_PUBLIC_IP` to the IPv4 address, and the dashboard keeps that IPv4 form. See [Configuration](https://github.com/full-bars/meso-miner/wiki/Configuration) for the rule.
