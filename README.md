# meso-miner

[![CodeRabbit Pull Request Reviews](https://img.shields.io/coderabbit/prs/github/full-bars/meso-miner?utm_source=oss&utm_medium=github&utm_campaign=full-bars%2Fmeso-miner&labelColor=171717&color=FF570A&link=https%3A%2F%2Fcoderabbit.ai&label=CodeRabbit+Reviews)](https://coderabbit.ai)
[![CI](https://github.com/full-bars/meso-miner/actions/workflows/build.yml/badge.svg)](https://github.com/full-bars/meso-miner/actions)
![Go Version](https://img.shields.io/github/go-mod/go-version/full-bars/meso-miner?labelColor=171717&color=FF570A)
![Release](https://img.shields.io/github/v/release/full-bars/meso-miner?labelColor=171717&color=FF570A)
![Language](https://img.shields.io/github/languages/top/full-bars/meso-miner?labelColor=171717&color=FF570A)
![Activity](https://img.shields.io/github/commit-activity/m/full-bars/meso-miner?labelColor=171717&color=FF570A)

meso-miner runs a URnetwork provider: a small program on your server or home computer that shares your bandwidth with the network and earns for it. This is the meso-miner build, a production-focused fork made for people who run many proxies and many machines. It installs as a normal background service and updates itself with one command. It also supports Bittensor Subnet 25: sign one wallet message and your earnings can be paid there (see the [Bittensor Quick Start](https://github.com/full-bars/meso-miner/wiki/Bittensor-Quick-Start)).

## 🚦 Start here

New to this? Three steps to run a provider, then one optional step to get paid on Bittensor:

1. **Get an auth code** from the [web app](https://ur.io/app) or the URnetwork mobile app.
2. **Install** with the one-liner for your system (see [Install](#install) below) and open a new terminal. Run `urnetwork auth` and paste the code, then run `urnet-tools start` (on macOS and BSD, `urnet-tools restart`). All installers also put `provider` on PATH alongside `urnetwork` (unless a real `provider` file already exists), so `provider` subcommands such as `provider fleet init` and `provider sn-status` work directly.
3. **Check it works** with `urnet-tools status`.
4. **Get paid on Bittensor (optional).** Sign one wallet message, once, from your own computer. Your nodes do not change. See the [Bittensor Quick Start](https://github.com/full-bars/meso-miner/wiki/Bittensor-Quick-Start).

Steps 1 to 3 are all you need to start. Nothing has to be opened on your firewall, because the provider only makes outbound connections. It also works behind a home router or on a mobile (CGNAT) connection. Only the optional [extender role](https://github.com/full-bars/meso-miner/wiki/Extender) needs inbound ports.

Not sure which guide to read? Pick your level:

| If you are... | Read |
| :--- | :--- |
| Brand new, want the shortest path | [🐣 Beginner](https://github.com/full-bars/meso-miner/wiki/Beginner-Guide) |
| Choosing between Docker and a normal install, adding your own proxies | [🧭 Intermediate](https://github.com/full-bars/meso-miner/wiki/Intermediate-Guide) |
| Running several servers and tuning them | [🚀 Advanced](https://github.com/full-bars/meso-miner/wiki/Advanced-Guide) |

## ✨ What meso-miner adds

- **Proxy handling made easy.** Load proxies from a file or a live URL, add or remove them while the provider runs, check health with `urnet-tools proxy health`, and refresh UDP and IPv6 capability with `urnet-tools proxy scan`.
- **Updates without a process gap.** On an eligible node `urnet-tools update` hands over to the new version with automatic rollback, so there is no window without a provider process. Proxy connections rebuild over about 30 seconds after the handover, and the update falls back to a restart when HotSwap cannot run. The Linux installer also sets up a weekly automatic update, and `urnet-tools auto-update off` turns it off. See [HotSwap](https://github.com/full-bars/meso-miner/wiki/HotSwap).
- **Change settings live.** `urnet-tools set` changes tuning without editing service files or restarting.
- **Built-in traffic numbers.** `urnet-tools usage` shows billable traffic against control traffic, with history graphs.
- **Saved lifetime totals.** The provider keeps billed and moved byte totals and counts of unique clients (all time, 1 hour, 24 hours) across restarts, updates and hot swaps. `urnet-tools top` shows them. No file records which clients used the provider. See [Troubleshooting](https://github.com/full-bars/meso-miner/wiki/Troubleshooting#lifetime-totals-and-unique-client-counts).
- **Protects the host's own network.** A provider refuses remote client traffic to its own addresses and to its own small subnet, so other networks cannot use it to reach the host's network. See [Configuration](https://github.com/full-bars/meso-miner/wiki/Configuration).
- **Monitoring.** Prometheus metrics are on by default. Use them with the ready-made Grafana bundle. See [Monitoring](https://github.com/full-bars/meso-miner/wiki/Monitoring).
- **Safer under pressure.** Memory profiles (`auto`, `turbo`, `eco`, `lowmem`), a swap-thrash watchdog that restarts a stuck provider, and protection against reconnect storms during platform outages.
- **Many providers per machine.** One provider per OS user, with `urnet-tools providers` to list them.
- **Full-screen diagnostics and health summary.** `urnet-tools top` displays live throughput graphs, proxy health heatmap dots with fading glow tracks, UDP coverage, and interactive panels. `urnet-tools status` provides a one-screen health overview with exit codes for automated health monitoring.
- **Extender role.** Providers can accept client connections on TCP 443 and optional UDP carriers (UDP 443, UDP 4053, UDP 53). Setup inspects port use, bind capability and firewall rules, prints the exact commands, and asks before changes. Run `urnet-tools extender setup` to prepare a host. See [Extender](https://github.com/full-bars/meso-miner/wiki/Extender).
- **Move a node.** `urnet-tools session save` and `session load` carry your identity and proxies to another machine.
- **Runs almost anywhere.** Linux (systemd and Alpine/OpenRC), macOS, Windows, FreeBSD, OpenBSD and Docker.
- **Bittensor subnet 25 tools.** Sign one wallet message to get paid, then check with `provider wallet status`. See the [Bittensor Quick Start](https://github.com/full-bars/meso-miner/wiki/Bittensor-Quick-Start).

The complete list of differences from upstream is in [FORK_CHANGES.md](FORK_CHANGES.md).

## ₿ Bittensor Subnet 25

Most operators need to do one thing: sign a single wallet message, once, from their own computer. Your nodes do not change. Everything else here (hotkeys, claim daemons, fleets, multiple operators) is optional or advanced. Nothing here runs unless you start it, though leaving early settlement-v1 claims unclaimed can still cost you them.

- [Bittensor Quick Start](https://github.com/full-bars/meso-miner/wiki/Bittensor-Quick-Start): start here. Check where you stand, sign once, and see which commands you can ignore.
- [Bittensor operations](https://github.com/full-bars/meso-miner/wiki/Bittensor-Operations): the overview, from the two tiers and wallet consent through claims and the FAQ.
- [Bittensor head tier](https://github.com/full-bars/meso-miner/wiki/Bittensor-Head-Tier): the optional, advanced tier. Most operators should skip it.
- [Bittensor glossary](https://github.com/full-bars/meso-miner/wiki/Bittensor-Glossary): plain meanings of the words.
- [Bittensor claim daemons](https://github.com/full-bars/meso-miner/wiki/Bittensor-Claim-Daemons), [fleet](https://github.com/full-bars/meso-miner/wiki/Bittensor-Fleet), [hotkey delegation](https://github.com/full-bars/meso-miner/wiki/Bittensor-Hotkey-Delegation) and [multi-operator](https://github.com/full-bars/meso-miner/wiki/Multi-Operator): optional or advanced.

---

## 🗺 Find a topic

| If you want to... | Go here |
| :--- | :--- |
| **Get paid on Bittensor SN25 (do I need to do anything?)** | [Bittensor Quick Start](https://github.com/full-bars/meso-miner/wiki/Bittensor-Quick-Start) |
| **Run the provider as an extender** | [Extender guide](https://github.com/full-bars/meso-miner/wiki/Extender) |
| Install on a Linux host as a user-level service | [Installation Guide](https://github.com/full-bars/meso-miner/wiki/Installation) |
| Install on FreeBSD or OpenBSD | [FreeBSD Guide](https://github.com/full-bars/meso-miner/wiki/FreeBSD) · [OpenBSD Guide](https://github.com/full-bars/meso-miner/wiki/OpenBSD) |
| Run one Docker container | [Docker Deployment](https://github.com/full-bars/meso-miner/wiki/Docker-Deployment) |
| Run multiple containers on one host | [Multi-Container Scaling](https://github.com/full-bars/meso-miner/wiki/Multi-Container-Scaling) |
| Choose profiles, turbo mode, or host tuning | [Performance Tuning](https://github.com/full-bars/meso-miner/wiki/High-Volume-Performance-Tuning) |
| Understand environment variables | [Configuration Reference](https://github.com/full-bars/meso-miner/wiki/Configuration) |
| Understand what a log line means | [Log Message Reference](https://github.com/full-bars/meso-miner/wiki/Log-Message-Reference) |
| Track traffic usage (billable vs control overhead) | [Docker Deployment](https://github.com/full-bars/meso-miner/wiki/Docker-Deployment) · [CLI Reference](https://github.com/full-bars/meso-miner/wiki/urnet-tools-Go) |
| Load a proxy file into the provider (per-OS) | [Adding Proxies](https://github.com/full-bars/meso-miner/wiki/Adding-Proxies) |
| Feed the provider a live proxy list URL | [Proxy URL Sources](https://github.com/full-bars/meso-miner/wiki/Proxy-URL-Sources) |
| Understand IPv4/IPv6 support and what changes per proxy | [Dual-Stack](https://github.com/full-bars/meso-miner/wiki/Dual-Stack) |
| Fix a problem | [Troubleshooting](https://github.com/full-bars/meso-miner/wiki/Troubleshooting) |
| Import into a Pelican game-server panel | [Pelican Panel](https://github.com/full-bars/meso-miner/wiki/Docker-Deployment#-pelican-panel) · [Egg README](pelican/README.md) |

---

## ⚡ Quick Start

### Install

<details>
<summary>🐧 Linux (systemd)</summary>

```sh
curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_Linux.sh | sh
```

For Alpine/OpenRC, run the Linux installer from a root shell. See [docs/OpenRC.md](https://github.com/full-bars/meso-miner/wiki/OpenRC).

</details>

<details>
<summary>🍎 macOS (launchd)</summary>

```sh
curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_Mac.sh | sh -s -- install
```

</details>

<details>
<summary>🪟 Windows (PowerShell)</summary>

```powershell
irm https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_Win32.ps1 | iex
```

Windows Defender may flag this one-liner. See the note below.

> [!NOTE]
> Windows Defender may flag the Windows install one-liner, and it may flag the downloaded
> binaries. What we see are machine-learning heuristics (the `!ml` suffix), not signatures;
> for the binaries we publish they are false positives. Recent release pages record the scan
> results for the published binaries. If Defender blocks the one-liner, download the script,
> review it, and run it from disk instead. If Defender quarantines an extracted binary,
> allow it from Windows Security > Virus & threat protection > Protection history. Both lines
> go in PowerShell:
>
> ```powershell
> irm https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_Win32.ps1 -OutFile "$env:TEMP\install-win.ps1"
> powershell -NoProfile -ExecutionPolicy Bypass -File "$env:TEMP\install-win.ps1"
> ```

<details>
<summary>The detections you may see, and what each one means</summary>

- `Trojan:Script/Wacatac.B!ml`, `Trojan:Script/Wacatac.C!ml`: Defender's machine-learning label for the PowerShell installer script fetching and extracting a remote payload.
- `Trojan:Win32/Wacatac.B!ml`, `Trojan:Win32/Wacatac.C!ml`: Defender's machine-learning label for files whose shape looks like a packed trojan. Our Go binaries are stripped, statically linked and unsigned, which reads as a packed payload. The B and C variants are different model generations, so one binary can be flagged under more than one name. `Trojan:Win32/Execution.A!ml` is another label from the same family on some builds.
- `Trojan:Win32/Commando.A!ml`: fires on the download-and-run command line itself (the `irm ... | iex` one-liner), not on the installed files. Fetching a remote script and piping it into execution reads as a trojan-downloader pattern to the model.
- `Trojan:Win32/Bearfoos.A!ml`: a behavioural label for scheduled-task activity. The installer registers Task Scheduler tasks - a weekly update task (on `latest` installs) and, if you accept auto-start, a logon task so the provider starts at login - and a behavioural model cannot tell that apart from persistence malware.

</details>

</details>

<details>
<summary>🐋 Docker</summary>

```sh
docker pull ghcr.io/full-bars/meso-miner:latest
```

</details>

<details>
<summary>🐋 Docker Wrapper (Optional but Recommended -- For docker deployments, install this to control and interact with your container)</summary>

```sh
curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/install-urnet-docker.sh | sh
```

</details>

<details>
<summary>😈 FreeBSD (rc.d)</summary>

The base system's `fetch` is enough. See [docs/FreeBSD.md](https://github.com/full-bars/meso-miner/wiki/FreeBSD) for details.

```sh
fetch -qo urnet-install.sh https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_FreeBSD.sh
sudo sh urnet-install.sh install
```

</details>

<details>
<summary>🐡 OpenBSD (rc.d)</summary>

Run this as a regular user with configured `doas` or `sudo` access.

```sh
ftp -o urnet-install.sh https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_OpenBSD.sh && \
  sh urnet-install.sh install
```

The installer installs the provider and an `rc.d` service managed by `rcctl`. See [docs/OpenBSD.md](https://github.com/full-bars/meso-miner/wiki/OpenBSD).

</details>

### After you install

After installation, open a new terminal so the new commands are on your PATH. Then log in and start:

```bash
urnetwork auth                        # paste your auth code
urnet-tools proxy add ~/proxies.txt   # optional: skip this if you have no proxies
urnet-tools start                     # macOS and BSD: urnet-tools restart
urnet-tools status
```

- A new Linux (systemd) install does not start the provider by itself, so run `urnet-tools start` once. The macOS, FreeBSD and OpenBSD installers do start it, so run `urnet-tools restart` there to load the new login. After a reboot it starts by itself if lingering is on. The installer tries to turn lingering on and tells you if it could not.
- On Alpine (OpenRC) the service runs as its own user. Log in as that user, as the installer prints: `su -s /bin/sh urnet -c 'urnetwork auth <code>'`.
- `proxy add` also works while the provider runs. The provider loads the new proxies within seconds, with no `proxy refresh`.
- Run `urnet-tools auto on` to let the provider pick a tuning profile for your hardware. It asks before it restarts the provider.

On Windows, run the same commands in PowerShell but use a Windows path, e.g.
`urnet-tools proxy add "$env:USERPROFILE\Downloads\proxies.txt"`. Full per-OS
walkthrough, including the `.txt.txt` extension trap: [Adding Proxies](https://github.com/full-bars/meso-miner/wiki/Adding-Proxies).

> [!NOTE]
> `urnet-tools` is a provider-aware Go binary. It discovers every provider on the box and **refuses to act on an ambiguous target** - on multi-provider machines, pass `--unit` / `--user` / `--network` / `--network-id` / `--state-dir`. See [docs/urnet-tools-go.md](https://github.com/full-bars/meso-miner/wiki/urnet-tools-Go).
>
> Docker-only deployments: the provider runs in a container, but the management tool (`urnet-docker`) runs **on the docker host, outside the container**. Install it with the one-liner above (use `curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/install-urnet-docker.sh | sh -s -- urnet-tools` for the systemd variant). The tool self-updates afterward (`urnet-docker update`).

### Uninstall

<details>
<summary>Uninstall commands by platform</summary>

**🐧 Linux**

```sh
curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Uninstall_Linux.sh | sh
```

**🍎 macOS**

Do this by hand. See [docs/Installation.md](https://github.com/full-bars/meso-miner/wiki/Installation).

**🪟 Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Uninstall_Win32.ps1 | iex
```

**🐋 Docker**

```sh
docker rm -f <container> && docker rmi ghcr.io/full-bars/meso-miner:latest
```

**🐋 Docker (management wrapper)**

```sh
rm /usr/local/bin/urnet-docker   # root install
rm ~/.local/bin/urnet-docker     # non-root install
```

**😈 FreeBSD and 🐡 OpenBSD**

Do this by hand. See the [FreeBSD Guide](https://github.com/full-bars/meso-miner/wiki/FreeBSD#uninstall) or the [OpenBSD Guide](https://github.com/full-bars/meso-miner/wiki/OpenBSD#uninstall).

</details>

### 🐋 Docker (Production-Ready)

Recommended for real deployments. It includes auto-tuning, in-memory logs and persistent config. This command publishes no ports. The Prometheus metrics listener is on by default inside the container:

```bash
docker run -d \
  --name=urnetwork-provider \
  --pull=always \
  --restart=unless-stopped \
  --cap-add=NET_ADMIN \
  --cap-add=NET_RAW \
  --sysctl net.ipv4.ip_forward=1 \
  -e AUTH=authcode \
  -e URNETWORK_PROFILE=auto \
  -e URNETWORK_RAMLOGS=1 \
  -e HOST_HOSTNAME=$(hostname) \
  -e PROXY_URL='https://example.com/your-proxy-list.txt' \
  -v urnetwork_data:/root/.urnetwork \
  -v /path/to/proxy.txt:/app/proxy.txt \
  -e URNETWORK_AUTH_CODE='YOUR_AUTH_CODE_HERE' \
  ghcr.io/full-bars/meso-miner:latest
```

**Key env vars:**
- `AUTH=authcode` - Authentication mode: `authcode` (with `URNETWORK_AUTH_CODE` or `AUTHCODE`) or `userpass` (with `USER_AUTH` and `PASSWORD`).
- `URNETWORK_PROFILE=auto` - Auto-tunes based on available RAM (balanced, lowmem, etc.)
- `URNETWORK_RAMLOGS=1` - In-memory logging for fast diagnostics (view with `urnet-docker logs`)
- `URNETWORK_AUTH_CODE` - One-time auth code from the [web app](https://ur.io/app). The first run exchanges it for a JWT, and the JWT is saved to the volume.
- `PROXY_URL` - Optional live proxy list URL (comma-separated for multiple), additive with the mounted `proxy.txt`. See [Proxy URL Sources](https://github.com/full-bars/meso-miner/wiki/Proxy-URL-Sources).
- `UR_API_URL` / `UR_CONNECT_URL` - Point at a custom API + connect backend instead of `bringyour.com`. Must be set together; saved to the `~/.urnetwork` volume so it survives restarts. See [Configuration Reference](https://github.com/full-bars/meso-miner/wiki/Configuration).

> [!TIP]
> Providers need no inbound ports. Outbound connections carry all traffic. vnStat is retired and `ENABLE_VNSTAT` now only warns. For traffic telemetry use the Prometheus `/metrics` endpoint, on port 9100 by default (9101 to 9103 if that port is in use). See the [vnStat retirement note](https://github.com/full-bars/meso-miner/wiki/Docker-Deployment#-optional-running-with-vnstat-bandwidth-monitor).

See [Docker Deployment](https://github.com/full-bars/meso-miner/wiki/Docker-Deployment) for Docker Compose, email/password auth, Watchtower, multi-container, and advanced options.

> [!NOTE]
> **Docker Management** - Use `urnet-docker` directly on the host (no `docker exec` wrapping needed):
> - `urnet-docker status`
> - `urnet-docker proxy add ~/proxies.txt`
> - `cat proxies.txt | urnet-docker proxy paste`
> - `urnet-docker proxy traffic`
> - `urnet-docker direct status` and `urnet-docker usage` run the Go client inside the image

---

## 🔧 Common Operations

| Command | Use this when... |
| :--- | :--- |
| `urnetwork auth` | You need to log in or refresh your identity manually |
| `urnet-tools status [--live] [--brief] [--json] [--json-summary] [--summary]` | You want the service status, an update and health line, live metrics and the extender block of one provider (`--summary` gives a one-screen overview) |
| `urnet-tools direct [on\|off\|status]` | You want to check or toggle native direct IP providing (`off` = proxy-only stealth) |
| `urnet-tools usage [graphs]` | You want to view persistent traffic accounting (billable relay vs control plane split) |
| `urnet-tools proxy add <path\|url>` | You want to add proxies from a file (straight path or `--file=`) or URL source |
| `urnet-tools proxy paste < file` | You want to stream raw proxies from stdin or a pipe into the provider |
| `urnet-tools proxy trim [<count>\|off]` | You want to enforce a hard cap, shedding worst A-F reachability graded proxies first. `off` clears the cap |
| `urnet-tools proxy traffic` | You want to see active clients, bandwidth, and **Max Age** per proxy |
| `urnet-tools proxy health` | You need to see which proxies are `DEAD` vs `DEGRADED` vs `UP` |
| `urnet-tools proxy doctor [--json] [--dry-run]` | Proxies are missing or earn nothing and you want the reason in plain words. Exit code 0 means no warnings, 2 means warnings |
| `urnet-tools diag [--profile] [--share]` | A provider misbehaves and you need evidence for support. The default is light. `--share` also writes a redacted archive that is safe to send |
| `urnet-tools logs [N]` (or `urlogs` on Linux) | You want the last log lines (250 by default) and then the live log, from RAM or from disk |
| `urnet-tools optimize` | You just added many proxies and need higher OS and kernel network limits (socket buffers, open files, port range) |
| `urnet-tools summary` | You want a single-pane fleet overview -- sources, health, URL cache status |
| `urnet-tools proxy refresh [--force]` | You edited your proxy list by hand and want the running node to reload it. It refuses in the first 8 hours after a start unless you pass `--force`. `proxy add` and `proxy paste` reload by themselves |
| `urnet-tools set hot-restart on/off` | Toggle client JWT reuse across restarts (on by default; there is no standalone `hot-restart` command). See [docs/Hot-Restart.md](https://github.com/full-bars/meso-miner/wiki/Hot-Restart) |
| `urnet-tools set [<key> [<value>]]` | Show or change a runtime tuning override live, without editing a drop-in or restarting |
| `urnet-tools hotswap` | Swap to an updated binary without a gap where no process is running (needs a `Type=notify` unit; otherwise `update` falls back to a restart). Proxy connections still ramp back over about 30 s. Procedure and measured costs: [docs/HotSwap.md](https://github.com/full-bars/meso-miner/wiki/HotSwap) |
| `urnet-tools config [--json]` | Show every provider setting with the source it came from, so you can see which writer won |
| `urnet-tools history [limit]` | Read the provider's command audit trail, now including lifecycle events (start, hotswap, shutdown) alongside `set`/`clear` changes |
| `urnet-tools top` (or `urtop` on Linux) | Live full-screen dashboard with ten pages (Overview, Lanes, Gauges, Traffic, Billable, Total, Transports, IPv4/IPv6, Bytes, Host), two styles (`--style split` or `blend`), color themes, clipboard copy and a fix for systemd lingering |
| `urnet-tools dashboard` | Terminal status panel: state, active settings, proxy sources, restart warnings |
| `urnet-tools metrics on/off` | Toggle the Prometheus `/metrics` endpoint live, no restart |
| `urnet-tools profile [name]` | Show or set the memory and GC tuning profile |
| `urnet-tools proxy ids` | Show the `client_id` the platform assigned to each proxy, including `direct` |
| `urnet-tools rename <name>` | Set the dashboard display label without touching the hostname |
| `urnet-tools show-ip [on\|off\|status]` | Control whether the public IP is appended to that dashboard label (was `ip-detect`) |
| `urnet-tools providers [--all]` | List the providers on this box; `--all` (as root) covers every OS user |
| `urnet-tools session save <file>` | Export identity+proxy state as encrypted bundle (cross-machine transfer) |
| `urnet-tools session load <file>` | Import identity+proxy state. It backs up the current state first and asks before it restarts |
| `urnetwork choose_network <api_url> <connect_url>` | You run your own API/connect backend and want the provider to default to it |
| `urnetwork choose_network --reset` | You want to clear a saved custom network and revert to the main network |
| `urnetwork choose_network --show` | You want to see which network is in effect |

> [!TIP]
> `~/proxies.txt` and `/home/user/proxies.txt` are both valid straight path formats across all tools.

---

## 📡 Telemetry and monitoring

Traffic numbers are built in: `urnet-tools usage` (billable vs control plane accounting with hour/day/month historical graphs) on a host install, and `urnet-docker usage` for a container.

Prometheus metrics are built in and on by default. `urnet-tools metrics off` and
`urnet-tools metrics on` switch them without a restart. Either command prints the
address to scrape: loopback plus the machine's Tailscale address by default, or any
address you choose with `urnet-tools metrics listen`. To keep them off across
restarts, set `URNETWORK_METRICS=off`.
The `monitoring/` bundle runs Prometheus and Grafana with a ready-made fleet
dashboard. See [Monitoring](https://github.com/full-bars/meso-miner/wiki/Monitoring).

> [!NOTE]
> **No fleet dashboard in the app.** The old hub dashboard was removed in `v2026.10.22-1078651310-meso`. To watch many machines at once, scrape the Prometheus metrics with the [Monitoring bundle](https://github.com/full-bars/meso-miner/wiki/Monitoring) or your own Grafana.

---

## 💡 Recommended Defaults

- Use the installer for your system if you want a host-managed service
- Use **Docker** if you prefer containers. Both are fully documented
- Leave profile on **`auto`** unless you have a specific reason to override
- Mount `/root/.urnetwork` as a persistent volume in Docker deployments
- Run `urnet-tools optimize` after adding a large proxy list, or when the System Auditor flags kernel limits

---

## 📚 Documentation

**In-repo:**

- [Installation](https://github.com/full-bars/meso-miner/wiki/Installation)
- [Docker Deployment](https://github.com/full-bars/meso-miner/wiki/Docker-Deployment)
- [Multi-Container Scaling](https://github.com/full-bars/meso-miner/wiki/Multi-Container-Scaling)
- [Configuration Reference](https://github.com/full-bars/meso-miner/wiki/Configuration)
- [Node Identity & Dashboard Label](https://github.com/full-bars/meso-miner/wiki/Node-Identity)
- [Proxy Management & Hot-Reload](https://github.com/full-bars/meso-miner/wiki/Proxy-Management)
- [High-Volume Performance Tuning](https://github.com/full-bars/meso-miner/wiki/High-Volume-Performance-Tuning)
- [Monitoring](https://github.com/full-bars/meso-miner/wiki/Monitoring)
- [Troubleshooting](https://github.com/full-bars/meso-miner/wiki/Troubleshooting)
- [Bittensor Quick Start](https://github.com/full-bars/meso-miner/wiki/Bittensor-Quick-Start) · [Bittensor Operations](https://github.com/full-bars/meso-miner/wiki/Bittensor-Operations) · [Head Tier](https://github.com/full-bars/meso-miner/wiki/Bittensor-Head-Tier) · [Glossary](https://github.com/full-bars/meso-miner/wiki/Bittensor-Glossary)
- [Bittensor Claim Daemons](https://github.com/full-bars/meso-miner/wiki/Bittensor-Claim-Daemons) · [Bittensor Fleet](https://github.com/full-bars/meso-miner/wiki/Bittensor-Fleet) · [Fleet Storage](https://github.com/full-bars/meso-miner/wiki/Fleet-Storage) · [Bittensor Hotkey Delegation](https://github.com/full-bars/meso-miner/wiki/Bittensor-Hotkey-Delegation) · [Multi-Operator](https://github.com/full-bars/meso-miner/wiki/Multi-Operator)
- [Project Structure](https://github.com/full-bars/meso-miner/wiki/Project-Structure)
- [Log Message Reference](https://github.com/full-bars/meso-miner/wiki/Log-Message-Reference)
- [Go urnet-tools Reference](https://github.com/full-bars/meso-miner/wiki/urnet-tools-Go)
- [Changelog](CHANGELOG.md)
- [CI checks](.github/CI.md)

**Wiki:**

- [Online GitHub Wiki](https://github.com/full-bars/meso-miner/wiki)
- [Installer Matrix CI](https://github.com/full-bars/meso-miner/wiki/Installer-Matrix-CI)

---

## 🏗 Build Info

- **Base engine:** the URnetwork connect engine, brought up to the 33.1/34 generation (see [CHANGELOG.md](CHANGELOG.md)). This line began as a fork of the 3.23-fix line and has its own release numbers, such as `v2026.10.20-1076956260-meso`
- **Language:** Go 1.27.5, compiled on Alpine
- **Platforms:** Linux (systemd and Alpine/OpenRC), macOS, Windows, FreeBSD and OpenBSD. See [OpenRC](https://github.com/full-bars/meso-miner/wiki/OpenRC), [FreeBSD](https://github.com/full-bars/meso-miner/wiki/FreeBSD) and [OpenBSD](https://github.com/full-bars/meso-miner/wiki/OpenBSD).
- **Images:** Multi-arch `linux/amd64` + `linux/arm64` via GitHub Actions to GHCR. Release binaries for `darwin`, `windows`, `freebsd` and `openbsd` are attached to each GitHub release.
- **Bridge-friendly:** runs on standard Docker bridge networks. The extender role needs its ports published (`-p 443:443 -p 443:443/udp -p 4053:4053/udp`), and the default bridge has no IPv6, so on it the role activates for IPv4 only. For IPv6, either turn on IPv6 on the bridge in Docker's daemon config and publish the same ports, or run with `--network host`. `docker run` and Compose examples for both: [docs/Extender.md](https://github.com/full-bars/meso-miner/wiki/Extender#docker)

---

> [!WARNING]
> A community-maintained URnetwork provider. Changes are developed and tested here before they reach Meso Miner. This is not the official upstream provider.
