# urnet-tools (Go) — Provider-Aware Fleet Ops

> This guide covers the Go tool commands in the current source tree.

## Why this exists

The legacy `urnet-tools` resolved its target from a hardcoded path (`$HOME/.local/share/urnetwork-provider`) with zero awareness that other providers exist on the box. On a multi-provider machine it could act on the **wrong provider entirely** — and did (08-08 pool-wipe, 08-09 half-update). The Go rewrite makes the tool's single most important guarantee structural: **it never guesses which provider you mean.**

## The two binaries

| Binary | What it manages |
|---|---|
| `urnet-tools` | Process/systemd providers (`--proxy_file`, internal config, systemd units) |
| `urnet-docker` | Docker-deployed providers (discovers containers, delegates via `docker exec`) |

Both are cross-compiled from one Go source — the shell↔PowerShell drift is gone.

---

## 📋 Complete Command Reference

### Core & Lifecycle Commands

| Command | What it does |
|---|---|
| `providers` (`list`, `ps`) | List providers: your own OS user's by default, or all providers on the box with `--all` (JWT identities, systemd units, state dirs). |
| `status [--live] [--brief] [--json] [--json-summary] [--summary] [--plain]` | One-screen health summary: version, time-boxed cached update check, proxy counts, UDP relay coverage, IPv6 proxy coverage, extender state, unit health, and resource utilization. `--live` (or `-l`, with `--interval`) refreshes in place until Ctrl-C. `--brief` prints warnings and failures with exit codes 0 for healthy, 1 for warning, 2 for broken and 3 for unreachable. A healthy result prints nothing. `--json` prints the raw snapshot. `--json-summary` prints the summary as a stable schema document (`urnet-tools-status/1`). `--detail` restores the classic full view (`systemctl status` on Linux, styled panel on Windows/macOS, followed by the live and extender blocks). `--plain` uses plain text without ANSI escapes. |
| `diag [--profile] [--share]` | Capture a running provider's diagnostic bundle over the owner-only control socket. The default is light: goroutines, heap profile, verdict and text evidence. It forces no garbage collection and takes no CPU profile. `--profile` also forces a garbage collection and takes a 30 second CPU profile. `--share` also writes one redacted archive, `<timestamp>-share.tar.gz`, that is safe to send. Bundles go to `<state dir>/diag/`. The provider keeps the five newest. See [Diagnostics](https://github.com/full-bars/meso-miner/wiki/Diagnostics). |
| `start` | Start the provider's systemd unit. Target a specific provider with target flags. |
| `stop` | Stop the provider's systemd unit. Target a specific provider with target flags. |
| `restart` | Restart the provider's systemd unit. Confirm-gated (`-f`/`--force` skips prompt). |
| `reinstall [target]` | Cleanly reinstall provider binary (delegates to latest updater). |
| `uninstall [target]` | Uninstall provider, unit files, and optional state. Confirm-gated. |
| `update [target]` | Update provider to the latest release (or `--tag <version>`). Digest-verified. |
| `hotswap` (`hot-swap`) | Zero-downtime in-process binary reload: hands live service to a verified candidate with no restart. Requires a `Type=notify` unit; see the deep-dive below. |
| `self-update` (`selfupdate`) | Update the tool binary itself without touching running providers. |
| `logs [target] [N]` (also `urlogs`) | Stream provider logs (N lines, default 250). RAMLOGS-aware. The ramlog and file views use a native follower, so they work on Windows (no `tail` needed) and wherever `tail` is missing. It prints the last N lines and then follows. If the log is rotated or replaced it finishes the old file and follows the new one from its start, and a truncated log is followed from its start. |
| `top [target] [--interval D] [--no-mouse] [--copy] [--plain] [--no-logo] [--theme NAME] [--style split\|blend]` (also `urtop`) | Live full-screen view of one provider: throughput graphs, clients, proxy pool heatmap dots with fading glow tracks, memory, and recent events. Press `?` for keys, `q` to quit, `u` to toggle binary and decimal units, `m` for menu. Needs an interactive terminal; use `status` in scripts. `--style` picks the dashboard layout for this run: `split` (default) or `blend`. An unknown name is an error. Press `V` to cycle the layouts. The `V` choice is saved. `--copy` writes the screen to `~/.local/state/urnet-tools/top-<time>.txt` and prints it to stdout on exit; `--plain` turns the box characters into `+ - \|` for pasting. The Events panel shows relative times (`12m ago`), severity icons and collapsed repeats (`x12`). It also lists what an operator changed on the provider, such as a `set` or `clear`, a `proxy trim`, a hot swap or a shutdown request, and a failed change shows as a warning. A setting value appears only when it is short and plain (`on`, `off`, a number), so a proxy URL never shows; press `+` or `-` to change the refresh interval down to 100 ms. Every traffic reading goes on one time axis with a fixed scale, see Pages below. Press `]` or `[` (or `PageDown`, `PageUp`, or a digit) to move between pages of graphs, `w` and `W` to change the time scale, and `A` for About. Press `t` to cycle graph history, `o` for the provider overview, and `a`, `i`, or `v` for alerts, resource gauges, or carriers. Drag panel dividers to resize them; `K` switches between mouse mode and keyboard mode, and `c` copies the screen while it runs when a clipboard is available (a local clipboard tool first, then the terminal through OSC 52, then a saved file). Press `L` to enable lingering when the banner says it is off. |
| `get [key] [target]` (alias `show`) | Read-only view of the runtime overrides. With no key it lists every active override; pass one key to see its value. Use `set` to change anything. |
| `version` (`--version`, `-v`) | Print stamped binary version and build metadata. |

### Restored Provider & Session Commands (v3.23.0-fix.30.4+)

| Command | What it does |
|---|---|
| `auth <code> [target] [-f]` | Authenticate provider with an auth code. `-f` forces overwrite of existing JWT. Drops privileges to run as target user when called by root. |
| `direct [on\|off\|status] [target]` | Toggle or report direct/local IP providing state. Taking effect immediately via reload. Available across `provider` and `urnet-tools`. In Docker, `urnet-docker direct` and `urnet-tools direct` inside the container both run it. |
| `show-ip [on\|off\|status] [target]` | Control whether the provider appends its public IP to the dashboard label set by `rename`. Renamed from `ip-detect` in v3.23.0-fix.31.0, which is kept as an alias. This is about what the dashboard shows, not which address the provider serves on; for that see `direct`. |
| `sn-status [--json] [target]` | The command shows the URnetwork bandwidth rank, bandwidth provided, the coldkey and its source, the network wallet consent, Subnet 25 epoch blocks, an estimated claim date and the finalized epoch pool payout share. See [Bittensor Operations](https://github.com/full-bars/meso-miner/wiki/Bittensor-Operations#the-status-dashboard-sn-status) for coldkey precedence. In Docker, run `urnet-docker sn-status` or run `urnet-tools sn-status` inside the container. |
| `usage [graphs\|graph <view>] [target]` | Display traffic & billing accounting: billable relay bytes vs control-plane protocol overhead, with rolling time-series summaries. Available with `urnet-tools`. In Docker, `urnet-docker usage` and `urnet-tools usage` inside the container both run it. |
| `usage direct [graphs\|graph <view>] [target]` | Show the same usage cards or graphs for the direct transport. Direct tracking begins with the first snapshot written by a provider version that supports it. Windows that begin earlier show the tracked start time. |
| `choose-network <api> <connect> [target]` | Point provider to custom API and WebSocket signaling endpoints. Use `--reset` to restore default bringyour endpoints. |
| `fast-auth [on\|off\|status] [target]` | Toggle or check `~/.urnetwork/fast_auth` marker to bypass auth rate limiter. Confirm-gated. |
| `extender status [target]` | Show the active extender ports, the IPv4 and IPv6 state, the peers and any issues. |
| `extender events [--since D] [--kind K] [--json] [target]` | Inspect recent extender gossip events from the bounded memory ring. Filter by age (`--since 10m`) or kind (`--kind dial`). |
| `set [help \| <key> <val> \| <key> off \| <key>] [target]` | Get, set, or clear runtime provider state overrides (`node-name`, `fast-auth`, `self-heal`, `proxy-url-max`, `proxy-url-refresh`, `cleanup-scope`, `cleanup-interval`, `hot-restart`, `oom-cap`, `mem-shed`, `metrics-proxy-series`, `metrics-cache-seconds`, `smart-dialer`, `gomemlimit`, `gogc`, `profile`, `ramlogs`, `metrics`, `metrics-listen`, `h3`, `platform-auth`, `log-level`, `h1-plus`, `ip-version`, `proxy-target-family`, `p2p-source-binding`, `p2p-forged-source-drop`, `send-window-growth`, `send-window-peer-limit`, `h3-datagram`, `h3-datagram-send`, `tls-hello`, `dns-servers`, `dns-backup`, `connection-region`, `connection-recovery`, `baseline`, `pprof`, `proxy-audit`, `udp-probe`, `proxy-ipv6-probe`, `proxy-udp-ipv6`, `identity-self-heal`, `proxy-dualstack`, `extender`, `extender-discovery`, `extender-tcp443`, `extender-udp443`, `extender-udp4053`, `extender-udp53`, `extender-camouflage`, `extender-seed-mirrors`). `h3` accepts `off`, `direct`, `on`, a positive proxy count, `all` or `auto`. `ip-version` accepts `dual`, `ipv4`, `ipv6` or `legacy`. `proxy-target-family` accepts `v4` or `proxy`. `tls-hello` accepts `on` or `off` and selects Chrome's or Go's hello for new connections. Open ones keep their handshake. Its `off` is a stored value, not a clear: it survives restarts and takes precedence over `URNETWORK_TLS_HELLO=on`. A control socket `clear` returns the key to `URNETWORK_TLS_HELLO` ([ef3508eee](https://github.com/full-bars/meso-miner/commit/ef3508eeee806477c36686431331e884a0061bfa), [27664c9fd](https://github.com/full-bars/meso-miner/commit/27664c9fdafbd7cf5d1f4ab937bd528cf0c90f6f)). Sent live over the provider control socket, or queued to `pending_overrides.json` if the provider is stopped. Confirm-gated. |
| `set extender-discovery <off\|on\|feed-only>` | Control the extender directory feed and gossip mesh. Default: `on` when the extender runs. Applies live and persists; `off` is saved explicitly. |
| `set extender-tcp443 <on\|off>` | Enable or disable the TCP 443 TLS carrier. Default: `on` (or `URNETWORK_EXTENDER_TCP443`). A change restarts an active extender role. Disabling TCP 443 stops listening on TCP 443 and keeps the platform from verifying or listing this host. |
| `set extender-udp443 <on\|off>` | Enable or disable the UDP 443 QUIC carrier. Default: `on` (or `URNETWORK_EXTENDER_UDP443`). A change restarts an active extender role. |
| `set extender-udp4053 <on\|off>` | Enable or disable the UDP 4053 DNS carrier. Default: `on` (or `URNETWORK_EXTENDER_UDP4053`). A change restarts an active extender role. |
| `set extender-udp53 <on\|off>` | Enable or disable the UDP 53 DNS carrier. Default: `on` (or `URNETWORK_EXTENDER_UDP53` / legacy `URNETWORK_EXTENDER_DNS53`). A change restarts an active extender role. Port 53 needs bind permission. |
| `set extender-camouflage <on\|off>` | Run the camouflage role on the extender's TCP carrier, with the splice off. Default: `on`. A change restarts an active extender role. |
| `set extender-seed-mirrors <urls>` | HTTPS mirrors of the signed extender seed, comma separated, each `url` or `url@ip[:port]`. Each mirror must be an `https` URL. At most 16 mirrors. Default: none. If the platform does not answer, the provider can ask a mirror when no relay is usable, even with recovery off. With recovery on, three consecutive failed requests through known relays also qualify. The mirror sees your public address and request. A bundle counts only when it verifies. `off` clears them. Applies live. |
| `set proxy-dualstack <on\|off>` | Emergency switch for the extra IPv6 platform connection of proxies that were measured to carry IPv6. Default: `on`. `off` stops every extra connection and keeps them off. |
| `set proxy-udp-ipv6 <on\|off>` | Relay client UDP to IPv6 destinations through proxies that were measured to carry it. Default: `on`. `off` refuses every IPv6 destination. |
| `set proxy-ipv6-probe <on\|off>` | Whether the background proxy sweep checks proxies for IPv6 capability alongside the UDP check. Default: `on`. `off` stops scheduling new IPv6 capability probes and keeps cached results until they are invalidated. `on` schedules them again for online proxies when due. |
| `set pprof [on\|off\|<ip:port>]` | Turn the loopback pprof diagnostics on or off, or move them to another loopback address. The default is on at `127.0.0.1:6060`. Applies live, no restart. See [Troubleshooting](https://github.com/full-bars/meso-miner/wiki/Troubleshooting#a-provider-is-stuck-slow-or-uses-too-much-memory). |
| `set p2p-source-binding [off\|count\|drop]` | Show or set what to do with a frame that arrives on a peer-to-peer lane bound to one peer while naming a different source. `drop` (default) discards it before decode and counts it. Production streams are direct, so legitimate frames name the bound peer. `drop` breaks any multihop stream that ends at this node over a P2P leg, because the endpoint's lane is bound to the adjacent hop while every frame names the stream's origin. Multihop over P2P needs upstream origin authentication before it can run under `drop`. `count` delivers the frame and counts it. Relaying is not affected. `off` counts nothing and never drops a frame by this rule. The mode alone does not guarantee delivery: a plaintext frame can still be rejected where encryption is required, and a frame that names the platform or this client is still dropped by `p2p-forged-source-drop`. Live and persisted, no restart. Counted in `urnet_p2p_source_mismatch_total{mode,outcome}`. See [Monitoring](https://github.com/full-bars/meso-miner/wiki/Monitoring#peer-to-peer-source-checks). |
| `set p2p-forged-source-drop [on\|off]` | Show or set whether a frame on a direct peer-to-peer lane that names the platform id or this client's own id is dropped before decode. On by default, and `off` is the kill switch. It does not change `p2p-source-binding`, so with `drop` set a frame that is not the bound peer is still dropped. Live and persisted, no restart. Counted in `urnet_p2p_forged_source_drops_total{kind}`. See [Monitoring](https://github.com/full-bars/meso-miner/wiki/Monitoring#peer-to-peer-source-checks). |
| `set platform-auth <default\|on\|off>` | Post-quantum check of the platform's own servers. `default`: check, count and warn, never refuse. `on`: refuse a connection that fails the check, so the provider can go offline when the check cannot pass. `off`: check nothing. Applies live. See `platform_auth` in Configuration.md. |
| `set send-window-growth [on\|off]` | Show or set whether send windows may grow on long fast paths. Default `off` (beta). Growth needs a configured send window of 4 MiB or more, a host with 3000 MiB or more of memory (the performance tier) and a memory target that is not low. Applies live. See `send_window_growth` in Configuration.md. |
| `set send-window-peer-limit [on\|off]` | Show or set whether a send sequence stays within the receive window its peer advertises after the peer holds data out of order. Default `on`, live and persisted. See `send_window_peer_limit` in Configuration.md. |
| `set identity-self-heal [on\|off]` | Show or set automatic replacement of removed clients, live. `on` by default. `off` stops new replacement attempts. Same-ID renewal continues. Set `URNETWORK_IDENTITY_SELF_HEAL=0` at startup to keep it off. See [Configuration](Configuration#automatic-client-identity-recovery). |
| `set log-level [quiet\|normal]` | Show or set the log level, live and persisted. `normal` by default. `quiet` hides the per-request and per-contract log lines and writes a `[health][backend]` summary every 5 minutes. A `[health][backend]` warning when a proxy stops reaching the backend shows at both levels, and errors always show. We do not recommend `quiet` while you are troubleshooting. It hides lines that can help find the problem. |
| `rename <name> [target]` | Set the dashboard identity label on the backend. Alias for `set node-name <name>`. The setting persists in provider state and takes precedence over the legacy node name file. Use `off` to clear. Available with `urnet-tools`. In Docker, `urnet-docker rename` and `urnet-tools rename` inside the container both run it. For container instructions, see [Node-Identity](https://github.com/full-bars/meso-miner/wiki/Node-Identity). |
| `session save <file> [target]` | Export encrypted AES-256-CBC bundle of provider JWT identity and state. Prompts for passphrase. |
| `session load <file> [target] [--allow-different-account]` | Decrypt and load identity bundle into provider. Automatically backs up current state first. Verifies account identity unless bypassed. |
| `self-heal [on\|off\|status] [target]` | Toggle or query resource-pressure self-healing monitor (`~/.urnetwork/proxy_self_heal`). |
| `default [set <target> \| show \| clear]` | Persist, inspect, or clear default provider target for current user in `os.UserConfigDir()/urnet-tools/default`. |

#### OpenRC (Alpine) command parity

On a host where OpenRC is the running init system, the lifecycle commands (`start`, `stop`, `restart`, `auto-start`, `auto-update`, `logs`, `status`, `uninstall`) act on the installer's `urnetwork` service. The command table, the multi-provider selector rules and the root requirement are on the [Alpine Linux (OpenRC)](https://github.com/full-bars/meso-miner/wiki/OpenRC#urnet-tools-command-parity) page.

### Proxy Management Commands

| Command | What it does |
|---|---|
| `proxy add <file\|url> [target]` | Merge proxies from text file (`host:port[:user:pass]`) or live URL. Supports straight paths with `~`, URLs (auto-routed to `add-source`), and flags (`--file=`, `--proxy_file=`, `--url=`). |
| `proxy paste [target]` | Stream raw proxies from stdin or pipe without creating host files. Auto-detects formats and URLs. |
| `proxy clear [target]` | Remove all proxies and URL sources. Confirm-gated (`-f` bypasses prompt). |
| `proxy remove [addresses...] [target]` | Remove specific proxies or patterns. Use `--match=<pattern>` for host substring matches, or `--all` for complete wipe. |
| `proxy trim [<N>] [target] [--preview]` | **(New in 30.4)** With `<N>`, set a persistent hard cap of `<N>` running proxies, shedding the worst A-F reachability graded proxies first. `proxy trim off` clears the cap. With no argument it reports the current cap, the configured pool size and how many proxies the cap is holding back. |
| `proxy refresh [target] [--force]` | Reload proxy list into running provider without restarting. `--force` bypasses warmup lockout. |
| `proxy add-source <url> [target]` | Add live URL proxy source. Fetched and probed immediately. |
| `proxy remove-source <url> [target]` | Remove URL proxy source. |
| `proxy ids [target]` | **(New in 31.0)** Show the `client_id` the platform assigned to each proxy, including the `direct` transport. Read from the provider's local client-JWT store; the bearer tokens themselves are never printed. |
| Exclusion via `proxy remove --match=<pattern>` | See `proxy remove` above. `--match=<pattern>` removes matching proxies and persists the pattern so future URL refreshes skip them. There is no `proxy exclude` subcommand. |
| `proxy health [target]` | Display live health state (Up, Down, Dead, Degraded). |
| `proxy doctor [target] [--json] [--dry-run] [--test-all]` | Says in plain words why proxies are missing or earn nothing, and what to do next. The first line is the verdict. Below it are the warnings, the billable traffic of the up proxies, what the platform says about the idle ones, the held-proxy tests, and the local details (caps, proxies not running, proxies not up). It changes no setting and stops no proxy. It tests held proxies through the proxy itself: TCP connect, SOCKS5 handshake and auth, DNS through the proxy, and three small HTTP GETs with timing. 20 or fewer held proxies are all tested; more than 20 are sampled at random across sources (10 percent, at least 20 and at most 50), and `--test-all` tests every held proxy. In a terminal it may ask the platform about idle proxies and save the answers for 6 hours. It does not ask again for 5 minutes. `--dry-run` asks the platform nothing, tests no held proxy and saves nothing. Exit code 0 means no warnings, 2 means warnings (the running pool is below the target, an enforced memory cap is standing, proxies are held or shed, or a cap file is corrupt), and 1 means the state could not be read. `--json` lists every proxy, includes the held-proxy test results and asks the platform nothing. |
| `proxy traffic [target]` | Display bandwidth, billable traffic, and active NAT sessions per proxy. |
| `proxy remove-dead [target]` | Interactively prune dead, inactive, and degraded proxies. Accepts `--degraded=<duration>` (default `24h` when bare `--degraded` is passed) and honors `--preview` / `--dry-run`. Removed proxies leave `proxy.state` at once, while load-shed proxies keep their entry. |
| `fleet wallet status` | Show the payout wallet pin and check status. |
| `fleet wallet set` | Set the optional payout wallet check. The address is read from a hidden prompt or stdin. Only a salted hash is stored. |
| `fleet wallet check` | Test whether a candidate address matches the check or the pin. The address is read from a hidden prompt or stdin. |
| `fleet wallet clear` | Remove the optional payout wallet check. |
| `summary [target]` | Fleet-style summary of proxy counts by source (url, file, internal). Top-level command, not a `proxy` subcommand. |

### System & Performance Tuning

| Command | What it does |
|---|---|
| `auto [on\|off]` | Enable or disable Smart Auto hardware profile. |
| `optimize [-f]` | Tune kernel parameters (conntrack, socket buffers, port ranges, BBR). Platform-aware. Self-elevates to root when needed (apply live + persist atomically, or roll back). |
| `eco [on\|off]` | Enable or disable Eco profile (RAM-constrained hosts). |
| `turbo [v4\|v8\|off]` | Enable Turbo V4 or Turbo V8 high-throughput modes. |
| `ramlogs [on\|off]` | Enable or disable RAM-disk logging (`/dev/shm`). |
| `profile [name]` | **(New in 31.0)** Show or set the memory and GC tuning profile (`auto`, `turbo-v4`, `turbo-v8`, `eco`, `lowmem`; `v4` and `v8` are accepted aliases). With no argument, prints the current profile and what each one is for. |
| `smart-dialer [status\|on\|off]` | Show or change the measured-cost transport preference. Changes are persisted and take effect on the provider's next start ([7b01ef217](https://github.com/full-bars/meso-miner/commit/7b01ef217f1f7a245602d97bba1e708b239fb23e)). |
| `metrics [status\|on\|off\|listen <ip:port\|auto>]` | Show where the Prometheus `/metrics` endpoint listens and the address to scrape, turn it on or off, or choose its listen address. Live, no restart, and persisted. See [Monitoring](https://github.com/full-bars/meso-miner/wiki/Monitoring). |


---

### Configuration & Introspection (v3.23.0-fix.31.0+)

| Command | What it does |
|---|---|
| `config [--json]` | Show every provider setting with the source it came from (`socket`, `env`, `pending`, `legacy`, `default`). The provider is the single source of truth; this is what it actually believes. |
| `set <key> <value>` | Set a runtime setting over the control socket. Prints `⚠ <key> requires a restart to take effect` when the provider reports the key has no live effect. Queued to `pending_overrides.json` when the provider is down, and applied once at the next start. |
| `set <key>` | Show one setting's current value. Reads are not logged at the provider, because `status` polls them on every invocation. |
| `set <key> off` | Clear or disable the setting, depending on the key. Same queueing behavior. For switches such as `tls-hello`, `p2p-source-binding`, `p2p-forged-source-drop`, `h3`, `baseline`, `oom-cap`, `mem-shed`, `proxy-ipv6-probe`, `proxy-udp-ipv6` and `proxy-dualstack`, `off` is a stored value and does not clear the override (use `unset` to clear it). For other keys, such as `gogc` and `gomemlimit`, `off` returns the provider to its default instead of disabling anything. See each key's description. |
| `unset <key>` | Clear a runtime setting so the provider follows its unit and code default again, including the keys where `off` is a value. Applies live over the control socket (the restart-only keys `profile`, `ramlogs` and `smart-dialer` take effect after a restart), or queues a clear for the next start when the provider is stopped. Confirm-gated. |
| `get <key>` | Show one setting with where the answer came from: the live socket, `(queued)` in `pending_overrides.json`, `(stored)` in `provider_state.json`, or the startup default. |
| `history [limit]` | Show the provider's command audit trail from its 1000-entry circular ring. Defaults to the last 50, maximum 100. |
| `dashboard` | Rich terminal status panel: state indicators, active settings, proxy sources, and restart warnings. Aliases `dash`, `panel`. |
| `baseline show [-n N] [--json]` | Show the newest rows of this box's own behaviour record: UTC time, kind, version, proxies up against desired, RSS, host memory available, swap, and the file's first and last timestamps and size. Default 20 rows, at most 200. Reads `~/.urnetwork/baseline.jsonl` directly, so it works on a box whose provider is stopped. |
| `baseline mark <label>` | Annotate the timeline, for example just before an upgrade. Goes through the control socket, so the provider stays the only writer to the file. Prints the timestamp recorded. A label is required: an unlabelled mark is a boundary `compare` cannot use. Works while the recorder is off, and never deletes the file. |
| `baseline compare [--from A] [--to B] [--skip-ramp 20m] [--json]` | Compare the box's behaviour across an upgrade. With no arguments it splits at the most recent start whose version differs from the previous one. `A` and `B` are a mark label, a timestamp prefix, or (for `A`) the default. See the rules below, because they decide what the numbers mean. |

#### What `baseline compare` actually computes

The billable rate is the **lifetime byte counter's delta divided by the time delta**, never an average of the instantaneous rates. Instantaneous readings are bursty: a box showing 4.6 KiB/s now and 56 KiB/s a minute later is ordinary, and averaging those would report a figure that never happened.

- A counter that went **down** was reset (a fresh lifetime store, or a wiped state directory). That interval is skipped rather than reported.
- Rows with no lifetime total are skipped, since the store may not have been running for the whole segment.
- The first `--skip-ramp` (default 20 minutes) after every start mark is excluded from **both** sides: a pool that just restarted under-earns while it ramps, and those minutes would otherwise make the comparison a story about the ramp.
- A segment with **fewer than 4 samples** prints `insufficient data` and no percentages, because a segment that short may sit entirely inside one burst.
- **Capacity and availability-source changes are warned about.** A box trimmed from 1170 to 500 is not a regression, and a container reporting host memory is not comparable to a systemd box. The row for `desired` and `trim cap` is always printed so the two sides can be read side by side.

Rows: billable KiB/s, proxies up (mean), clients (mean), RSS (mean and max), host available MiB (min), swap used MiB (max), PSI full avg60 (mean and max), desired, trim cap, restarts, OOM kills. Every row shows before, after and the change.

---

## When the service fails

On Linux with systemd, `start`, `restart` and `status` add two lines when systemd reports that the provider service is failing. `update` adds them only when the update fails, under the line `the provider service is also failing:`, because the update may have failed for another reason. `top` puts the same two lines in its events panel when the provider does not answer. `status` with `--json`, `--json-summary`, `--brief` or `--live` does not add them.

```
why: The provider file can't run on this machine (203/EXEC).
next: run the installer again to download a fresh copy.
```

Each command checks the service once and does not wait. A provider that dies after the command returns is not reported by that command. Run `urnet-tools status` later to check. It also checks once, so it shows no failure if the provider happens to be running at that moment.

The reason comes from what `systemctl show` reports and from the exit code of `systemctl`. The provider log is not read. A result with no plain wording is shown as systemd reports it, with the command that reads the log. OpenRC, FreeBSD, OpenBSD, macOS and Windows show the same output as before.

## Heatmap style

The Proxies panel shows a heatmap when the window has room. The count for the direct connection is separate from the proxy counts. Hover or click a cell to see its addresses, states and UDP check results (`ok`, `no UDP`, `mismatch`, `unknown` or `unchecked`). The direct connection appears as `direct (this host)`. The address contains only the proxy host and port. The popup shows traffic since the previous sample, normally about one second, and lifetime billable and total traffic in each direction. Lifetime values resume from the saved per-proxy counters. A question mark means the value is unavailable. The counters cover accepted TCP and UDP traffic over IPv4 and IPv6, including the direct connection. Proxied UDP to IPv6 destinations is relayed only through proxies whose IPv6 check measured TCP and UDP with matching exit addresses. Other proxies refuse it at once.

Color uses a lit-on-dark palette across the default, neon and other color themes so live proxies stand out against dark slate dead cells by both lightness and hue. In the health layer (default):

- up with UDP ok: ![#87FB67](https://raw.githubusercontent.com/full-bars/meso-miner/main/docs/images/swatches/87fb67.png) `#87FB67` (xterm 256 `119`, ANSI 16 `10`), brightening slightly with throughput
- up unchecked or unknown UDP: ![#4C9A3A](https://raw.githubusercontent.com/full-bars/meso-miner/main/docs/images/swatches/4c9a3a.png) `#4C9A3A` (xterm 256 `71`, ANSI 16 `2`), brightening with throughput
- up with no UDP (`no_relay` or `mismatch`): ![#EFF7BB](https://raw.githubusercontent.com/full-bars/meso-miner/main/docs/images/swatches/eff7bb.png) `#EFF7BB` (xterm 256 `229`, ANSI 16 `11`)
- connecting: ![#0099FF](https://raw.githubusercontent.com/full-bars/meso-miner/main/docs/images/swatches/0099ff.png) `#0099FF` (xterm 256 `33`, ANSI 16 `12`)
- dropped (degraded): ![#007ACC](https://raw.githubusercontent.com/full-bars/meso-miner/main/docs/images/swatches/007acc.png) `#007ACC` (xterm 256 `32`, ANSI 16 `6`)
- parked: ![#4B5563](https://raw.githubusercontent.com/full-bars/meso-miner/main/docs/images/swatches/4b5563.png) `#4B5563` (xterm 256 `240`, ANSI 16 `7` dim)
- dead: ![#1C232B](https://raw.githubusercontent.com/full-bars/meso-miner/main/docs/images/swatches/1c232b.png) `#1C232B` (xterm 256 `235`, ANSI 16 `8`)

Press `h` to toggle the Proxies heatmap between the health layer and the IPv6 layer. A second press returns to the health layer. The choice lasts for the session only and is not saved in `top.conf`. In the IPv6 layer, the legend under the grid switches to IPv6 `yes`, `no`, `unknown` and `not probed` counts with the IPv6 UDP split in matching colors. The `m` heatmap style menu keeps working in every style. Hit testing and the per-proxy popup work in `Glow`, `Aurora` and `Blocks`. When a rendered cell represents several proxies, the popup lists the most severe entries first. `Blocks` distributes the proxy pool across its tiles and shows the health and strongest activity of each tile. The IPv6 layer and the `m` style menu work in every style:

- IPv6 yes, UDP ok: ![#0099FF](https://raw.githubusercontent.com/full-bars/meso-miner/main/docs/images/swatches/0099ff.png) `#0099FF` (xterm 256 `33`, ANSI 16 `12`)
- IPv6 yes, UDP unchecked or unknown: ![#2F6F9F](https://raw.githubusercontent.com/full-bars/meso-miner/main/docs/images/swatches/2f6f9f.png) `#2F6F9F` (xterm 256 `25`, ANSI 16 `4`)
- IPv6 yes, no UDP (`no` or `mismatch`): ![#EFF7BB](https://raw.githubusercontent.com/full-bars/meso-miner/main/docs/images/swatches/eff7bb.png) `#EFF7BB` (xterm 256 `229`, ANSI 16 `11`)
- IPv6 no: ![#5B6674](https://raw.githubusercontent.com/full-bars/meso-miner/main/docs/images/swatches/5b6674.png) `#5B6674` (xterm 256 `242`, ANSI 16 `7`)
- unknown or not probed: ![#16324D](https://raw.githubusercontent.com/full-bars/meso-miner/main/docs/images/swatches/16324d.png) `#16324D` (xterm 256 `17`, ANSI 16 `6`)
Dead proxies use the same color in both layers.

Press `x` to toggle the three linked maps view in the Proxies panel (session only; the single-map view stays the default and is not saved in `top.conf`). It draws Health, IPv6 capability and UDP side by side using the same column-major contiguous index groups so position `(x, y)` always refers to the same proxies in all three maps. One linked cursor (arrow keys or mouse hover over any map) highlights the same position in every map and updates the detail line with exact counts and the proxy ID range. Press `Enter` or click a cell to open a group popup with exact counts across all three dimensions; press `Esc` to close the popup, and `Esc` again (or `x`) to return to the single-map view. Digits `1` through `9` count affected members in a group (`9` means nine or more): dead proxies in Health and UDP failures in UDP. IPv6 uses leaf green (`#C1F28C`) for IPv6 yes (`6`) and IPv6 UDP pass (`*`), amber (`#F5C451`) for IPv6 UDP failure (`!`), IPv4 blue (`#508CEE`) for IPv6 no (`-`), and dim slate for unknown/not probed (`·`). The UDP map distinguishes IPv4/general UDP (`·` in blue for ok, `1`-`9` in amber for failure, `?` for unresolved) from IPv6 UDP (`*` in leaf green for ok, `!` in amber for failure). Probe coverage sits below the maps so the decided, unknown and not-probed counts stay visible. Shared location does not prove shared identity: a group can hold one proxy that passes IPv6 and a different proxy that fails UDP. Dot motion and afterglow are disabled in the linked view so capability and count glyphs stay steady. On narrow panes (such as an 80-column terminal), the linked view switches to a compact stacked layout (or a single map with a note when too short). With an older provider that sends no IPv6 or UDP detail, only the Health map is drawn with a one-line note explaining why. Run `urnet-tools top --demo` and press `x` to preview it without a live provider.

In mouse mode, a click on a row of the `m` menu selects it and steps it forward, and a click on its left arrow steps it back. A click on `Capability scan` starts the scan. A reset row still needs uppercase `R`. A click outside the menu closes it.

Press `m` to open the menu. The `Heatmap view` row (`proxy.heatmap_view` in `top.conf`, values `health`, `ipv6`, `linked_maps` and `probe_coverage`) picks what the Proxies panel draws: Health (the default heatmap), IPv6 layer (the same view as key `h`), Linked maps (the three linked maps of key `x`) or Probe coverage. Left and right step the row, the screen behind the menu previews the choice as it changes, and the choice is saved at once and restored on the next start. The `h` and `x` keys still toggle their own layers for the session only and do not change the saved view. The key hint in the help overlay (`?`) lists the same views under `m`.

Probe coverage shows how much of the online proxy pool has a decided answer before a scan or a diagnosis. It draws three stacked horizontal bars over the online proxies: IPv6 decided (yes + no), UDP decided (OK + no UDP) and UDP over IPv6 decided (OK + failed among the IPv6 yes proxies). Each bar splits from left to right into yes, no, unknown and not probed (unchecked for UDP; unresolved or not probed for UDP over IPv6, where an IPv6 yes proxy without a UDP record counts as not probed). A category with a non-zero count keeps at least one cell, so a single confirmed proxy stays visible. The colours follow the family palette: leaf green `#C1F28C` for IPv6 yes and UDP over IPv6 OK, IPv4 blue `#508CEE` for general UDP OK, amber `#F5C451` for no, dark slate `#333A44` for unknown and slate `#4B5563` for not probed. The colorblind theme uses its Okabe-Ito roles, and mono and ASCII draw distinct block glyphs (`█ ▓ ▒ ░`, or `# + : .` in ASCII) so no state depends on color alone. Each bar prints its title, the decided count over its denominator (all online proxies for IPv6 and UDP, the IPv6 yes count for UDP over IPv6) and a percentage rounded to two decimals; a non-zero share below one percent prints `<1%` and never `0%`. The line under each bar keeps all four counts, a totals line gives proxies, online, dead and connecting (and up, degraded, parked and direct excluded when a row is free), and a note says that unknown means probed without an answer and not probed means never tried. When the Proxies panel is at least 86 columns wide, the heatmap stays visible beside the bars with a short `map: ...` caption; at 80 columns the view falls back to the bars only. With an older provider that sends no IPv6 or UDP detail, the view shows the totals and any bar it can fill, with a line explaining why the missing bars are absent. The map beside the bars does not open the per-proxy popup. Run `urnet-tools top --demo` and choose Probe coverage in the `m` menu to preview it without a live provider.

A bright dot that fades shows recent traffic. The `m` menu item `Dot fade time` (key `proxy.afterglow_seconds`, 1 to 60 seconds) sets how long a dot takes to fade out after its proxy's traffic drops, and the menu says so under the item. At 10 s a dot that carried traffic dims over ten seconds. A proxy that carries steady traffic stays lit at any setting, so the setting only changes dots with bursty traffic. Each dot represents one proxy. Dense cells stack upper and lower dots column-major, filling each column from top to bottom before moving to the next column. When proxies outnumber dot positions, each dot shows one state for its group in the health layer (or the highest IPv6 capability in the IPv6 layer) and the popup lists the most severe entries first. The same rule applies to every tile that holds several proxies, in every heat map style: `dropped` if the group has at least as many dropped as up proxies, else `up` if it has any, else `connecting`, `held` or `parked`. A tile shows `dead` only when all of its proxies are dead. The legend has the exact counts. The linked maps are different: they count problems in digits. The mono theme uses block shapes without color. The colorblind theme shows the same state for a dense cell. The ASCII theme uses symbols for state and activity (`. : + * o - x` in the health layer; `6 v ! . ? x` in the IPv6 layer). Press `?` for the key.

The `m` menu item `Dot motion` (key `proxy.motion`, values `off`, `flash`, `pulse`, default `pulse`) controls heatmap animation in `Glow`, `Aurora`, `Locality`, `Blocks` and `Timeline`. In `pulse` mode, busy up cells breathe in brightness: faster and deeper at higher throughput, with each proxy on its own phase. Idle and non-up cells stay still. Grouped or packed cells follow the group's highest bucket and its first member's phase. When an up proxy starts carrying traffic or jumps by three or more buckets, its cell flashes white for 350 ms, with a two-second cooldown per proxy. If more than a quarter of visible up cells would flash in the same frame, all flashes are skipped for that frame. In `flash` mode, cells flash on onset and jumps without breathing. In `off` mode, motion and flashes are disabled. In the `mono` and `ASCII` themes, breathing uses bold and dim and flashes use reverse video. `Sonar` keeps its own radar sweep. The redraw timer runs at 150 ms only while `Sonar` is visible or while motion is active with busy or flashing up cells.

The `m` menu includes a 'Heatmap style' row to cycle through six styles:

- `Glow` – the current behavior (state-colored dots, afterglow fade, one state per group)
- `Aurora` – scrolling wave across contiguous index ranges, colored by aggregated throughput
- `Sonar` – angular bearings: each proxy appears on a circle, distance by throughput, sweep animation
- `Locality` – Hilbert curve: contiguous index along a stable curve for locality perception
- `Blocks` – rectangular grid: per‑index group summary bars with health‑bucket colors
- `Timeline` – per‑index bucket history while the panel is visible, scrolling with time

Styles that group proxies use ranges of proxy indexes, not geographic locations or network subnets.

The chosen style is saved in `~/.config/urnet-tools/top.conf` (`proxy.heatmap_style`). All styles degrade gracefully:

- `mono` – block shapes only (no color, symbols for state)
- `colorblind` – blocks plus bold/dim for the state of the cell
- `ASCII` – symbols for state (`. : + x -`) and activity (`.` to `█`)

If the panel is too small for a style (less than the minimum grid height), it falls back to the classic state‑bar display exactly as today.

The style name appears in the legend row when the panel is wide enough; in narrow panels the help overlay (`?`) shows all six names.

## Color theme

Press `m` and step the `Theme` row, or name a theme on the command line with `--theme <name>`. The row applies the theme to the screen behind the menu as you step, so the screen is the preview. The choice is saved in `~/.config/urnet-tools/top.conf` as `theme` and the next start uses it. `urnet-tools top --theme neon` saves the same way.

The names are `default`, `nord`, `gruvbox`, `dracula`, `solarized-dark`, `tokyo-night`, `high-contrast`, `colorblind`, `neon` and `mono`. `default` follows the terminal's own palette and is the choice on a fresh install. `mono` is what `NO_COLOR` or a dumb terminal selects, and that environment choice outranks a saved one.

`neon` is built from the URnetwork brand palette: green `#87FB67` for traffic, pale lime `#EFF7BB` for warnings, coral `#FF6F7A` for errors and packets, and blue `#007ACC` and `#0099FF` for IPv6 and H1+. It is drawn for a dark terminal. The theme carries its own approximation for a 256 color terminal and its own base 16 colors, so the accents keep their hue where the terminal cannot show truecolor.

```bash
urnet-tools top --theme neon
```

## Dashboard style

`urnet-tools top` keeps the classic `split` layout as the default and adds an extensible style selector for page 1 (Overview) and pages 4, 5 and 6 (Traffic, Billable and Total). Pages 2, 3, 7, 8, 9 and 0 stay unchanged in every style.

Press `V` to cycle the style, pass `--style <name>` on the command line, or set `style = <name>` in `~/.config/urnet-tools/top.conf`. The active style name is shown in the legend bar and footer.

```bash
urnet-tools top --style blend
```

The available styles are:

- `split` (default): classic side-by-side dashboard layout.
- `blend` (alias `scoreboard`): Scoreboard layout with Stacks-style two-colour graphs.

In `blend` mode:

- Page 1 draws four Scoreboard cards (`↑ TOTAL`, `↓ TOTAL`, `↑ BILLABLE`, `↓ BILLABLE`) in four columns on wide terminals (120+ columns) or a 2x2 grid on narrow terminals (80 columns), with a two-line Extender ribbon at the bottom showing role state, clients, served counts, DOWN port warnings and a compact IPv4/IPv6 carrier split.
- Pages 4, 5 and 6 draw three-minute stacked horizontal bands with rate summaries.
- Stacked graphs draw IPv4 in `#508CEE` below IPv6 in `#C1F28C` (leaf). Whenever IPv6 traffic is non-zero, IPv6 always occupies at least one visible cell on top of IPv4, accompanied by a separate one-row IPv6 strip on its own scale and the live `v4 / v6` figures beside the headline rate.
- When a provider snapshot has nil IPv6 counters, the graphs fall back to single-colour combined bars with no IPv6 columns and display `no IPv6 counters / combined rates only`.
- Side panels open as toggleable popups: `N` (Now), `X` (Extender), `I` (Internals), `E` (Events) and `S` (Resources). Press the same key or `Esc` to close; use Up/Down arrows to scroll long popups. `R` remains the Traffic chart toggle.

## Pages, graph scales and the logo

`urnet-tools top` groups its graph screens into pages. The strip under the header lists the pages the provider has data for and marks the one on screen:

```
[1 Overview] [2 Lanes] [3 Gauges] [4 Traffic] [5 Billable] [6 Total] [7 Transports] [8 IPv4 / IPv6] [9 Bytes] [0 Host]
```

Press `]` or `[`, or `PageDown` and `PageUp`, to move between pages. A number key goes straight to a page, a click on a strip tab does the same, and `b` opens the Bytes page directly. Press `x` to toggle the three linked maps view (health, IPv6 capability and UDP side by side). The `m` menu's `Heatmap view` row picks health, IPv6 layer, linked maps or probe coverage and saves that choice. The strip is on by default and `p` hides it or shows it again. A hidden strip gives its row back to the graphs. Page 1 keeps the dashboard that earlier versions drew.

The throughput graphs on page 1 (Billable and Total, or one Throughput graph on a short screen) are mirrored, like the graphs in btop. An idle graph is a thin line on the middle row. A busy graph grows up and down from that row. The height grows with the cube root of the rate, so a small rate stays visible beside a burst. The footer under each graph reads `Cube-root scale`, followed by `◆ peak` (`^` in ASCII) and, on a time window when it fits, the peak rate. The axis shows the top value on the first and last row and zero on the middle row, and a graph of nine rows or more adds labels between them. The mirrored trace draws in every symbol style. The value scale rises at once when a burst needs it, and it comes down only after the peak has stayed low for 30 seconds, or for the window when that is shorter.

The Traffic page (page 4) draws the mirrored transfer chart, with billable traffic above the center line and total traffic below it. Pages 5 and 6 draw billable and total traffic by direction, upload above the line and download below. Page 5 also draws the billable packet rate as a pink curve that scales on its own peak, so a packet rate and a byte rate each reach their own maximum. The Transports page (page 7) draws the share of the last 60 seconds that each transport carried, with H1 and H1+ as separate segments. A page is left out of the strip when the provider reports nothing for it.

The graphs show a fixed time scale of 10s, 1m, 5m or 15m and fill the plot from edge to edge whatever the terminal width. Press `w` for the next scale and `W` for the previous one. The choice is saved in `top.conf` as `graph.window`. A scale that is still collecting says how much it holds, for example `Billable, 15m (collecting 40s)`.

The Now panel keeps the highest live, one minute and five minute rate it has seen since it started, for billable and for total traffic. A one or five minute peak counts only once its window is full, so the first minute cannot set a false one. The block is left out when the column has no rows to spare, and nothing about it is stored.

`K` switches between mouse mode and keyboard mode, and the footer names the mode that is on. Keyboard mode leaves the terminal's own text selection alone. `--no-mouse` starts in keyboard mode. `c` copies the current screen, but only when a clipboard is available. It tries a local clipboard tool first (`wl-copy`, `xclip`, `xsel`, or the Windows clipboard under WSL), then the terminal's own clipboard through an OSC 52 escape sequence, and if neither works it saves the screen to a file. The message above the footer says which path ran, and `No clipboard here (…); saved N lines to …` means the copy went to the file only.

The logo draws as a splash when top starts, as a dim watermark in a graph that has no data yet, and in the About window on `A`. Turn it off with `--no-logo`, `URNET_NO_LOGO=1` or `ui.logo = off` in the top settings file. The same switches keep the artwork out of the version output, the help pages, the full status view and the installer welcome.

## Lanes page

Lanes is page 2. It shows the billable traffic as OUT and BACK lanes. OUT is a request leaving the host for a website. BACK is the reply returning to the user. Green is paid traffic. Gold is traffic relayed by extender, bytes only. Per-carrier extender lanes and the CPU subsystem split sit below the lanes. A page that is too small for the lanes says `Lanes need more room`.

## Gauges page

Press the digit shown in the strip to open Gauges. The dials show billable traffic and host CPU busy. The extender bars show traffic relayed by extender, bytes only. The trip rows show H1 and H3 link RX and TX and counted socket RX and TX. Socket coverage is incomplete. Warning lamps mark stale data, incomplete coverage, high GC, active extender traffic, high CPU and low idle. The CPU subsystem split comes from the provider. A provider that cannot give it shows `Unavailable on this provider`.

### The CPU window request

The Lanes and Gauges pages ask the provider for its CPU split with the control socket request `cpu_window`. The provider samples a window of about five seconds with the Go CPU profiler and reuses a successful result for 15 seconds, so requests during that time do not start another profile. The reply carries a `state` (`ok`, `warming`, `busy` or `unavailable`), the age of the sample in milliseconds, the sample count, the lost sample count and the truncated flag. Once a profile has succeeded, it also carries one row per class in tenths of a percent. The classes are `h3`, `h1`, `tls`, `proxy_dial`, `extender`, `contracts`, `gc`, `idle` and `other`. The rows add up to about 1000. The pages show `Collecting` for `warming` and `Profiler busy` for `busy`. An older provider answers with an unknown command error, and the pages show `Unavailable on this provider`.

## Rates and bytes in the Now panel

The panel opens with a `RATE` block. `billable` and `total` each show the current rate and the provider's one and five minute averages under `now`, `1m` and `5m`. The now column keeps the full unit and the two average columns use the short units (`K`, `M`, `G`, `T`). The billable rate is green while it moves and dim when it is idle or the connection is stale. When the panel is too narrow for all three columns, `5m` drops first and then `1m`. The now column always stays.

When the provider reports IP family counters, a `family` line shows the IPv4 and IPv6 share of the billable rate. The shares are whole numbers that add to 100 and use the IPv4 and IPv6 palette colors. The line is left out when the provider sends no family block or the panel has no row for it.

A `BYTES` block follows. Its `session` column shows the billable and moved bytes of the current provider process, and its `lifetime` column shows the saved lifetime totals when the provider has them. A missing lifetime figure shows `-`. On a short panel that also shows unique client counts, the whole block is left out. The block uses the short units. The full figures are on the Bytes page.

## Encryption breakdown

The direct connection is never counted as a proxy. The snapshot reports it in `proxies.direct_state` (`up`, `connecting`, `dropped`, `dead`, `held` or `none`), and `status` names it beside the connected count, for example `58 connected, plus direct`. A provider that does not send `direct_state` still includes direct in its counts.

`urnet-tools status` prints an `encryption` table on its live block, and `top` shows the same table in the `N` Now popup. The Now side panel keeps a compact `sessions pqe 200 cl 12 tls 3` row, and the blend style's SESSIONS box lists PQE, Classical and TLS only. The table has post-quantum, classical and TLS only rows with `now` and `all time` columns. The units are on each row: post-quantum and classical count sessions; TLS only counts peers for `now` and finished visits for `all time`. `now` is the provider's live count: active end to end sessions for the first two, and peers with no verified end to end session at the moment for TLS only. That includes a peer whose handshake has not finished yet and one that has been idle for up to 5 minutes. `all time` is the provider's saved totals across restarts. A TLS only visit is added when the peer leaves, and only if none of its sessions verified, so `all time` can be lower than `now`. A peer that comes back, or that uses several proxies, is added each time. `pq` and `cl` are the provider's counted values; classical is never worked out as clients minus post-quantum. A figure the provider does not report reads `unknown` (and `?` in the compact side row).

Post-quantum sessions use TLS 1.3 with the X25519MLKEM768 key exchange; classical sessions use TLS 1.3 with X25519; both use an AES-256-GCM session cipher. These counts say that the peer verified. They do not say that every frame was encrypted: in the opportunistic mode the provider runs, it still accepts plaintext from a verified peer. A TLS only peer has no verified end to end session: only the transport TLS to the platform protects its traffic. Do not read the TLS only count as a security guarantee. When the provider's handshake histogram recorded a key-exchange group other than those two, the table names the recorded group as well. On a narrow terminal the parameter names fold onto one wrapped `detail` line instead of widening the table.

## The Bytes page

Press `b` for the Bytes page. It lists the session billable and moved bytes, the lifetime billable and moved bytes in full units, and then, under the caption `proxy counter sums, restored history included`, the IPv4 and IPv6 billable and moved sums that the proxy records report. The caption means each record's counters carry the history restored from the per-proxy store, so the sums are not live or session figures. The IPv4 and IPv6 billable and moved sums are drawn as one stacked bar each, green for IPv4 and blue for IPv6, with the total after the bar, and on a wide terminal the IPv4 and IPv6 byte counts with their whole-number shares. A missing lifetime figure shows `-`. When the provider records when the saved traffic totals began, a line under them says `lifetime moved since <date>`. Below that, when the extender is on, the page shows an `Extender` block. Its headline gives the total the extender relayed and the rate now. One stacked bar for all ports gives the overall IPv4 and IPv6 share. Then each carrier (`tcp-443`, `udp-443`, `udp-4053` and `udp-53`) has a row with a bar scaled to the busiest port and split into IPv4 and IPv6, its total, its rate now, a 30 minute trend and its live connections. Carriers that have moved nothing yet keep their row. The counts are the lifetime totals the provider saves across restarts, and the line under the headline says when the count began. Press `e` on this page to switch to what the extender relayed since the provider started. A provider that saves no lifetime totals is shown since it started. A short page keeps one row per carrier and drops the notes and the all-ports bar first. A terminal without color or braille uses `#` for IPv4 and `=` for IPv6, and the legend says so. The page appears only when the provider reports traffic. `moved` counts every byte on the provider's sockets, including traffic forwarded for other peers and control traffic, so it is expected to be larger than billable.

The lifetime total on the moved line can read `since before <date>`. The history then started earlier than the oldest date the tool knows.

## The Host page

Press the digit shown in the strip to open Host when the provider supplies CPU or memory readings.
On Linux the left side shows host CPU across all logical cores, scaled from 0% to 100%.
The memory panel shows Total, Used, Available, Cached and Free, plus Buffers and Swap when reported.
Used is Total minus Available. Available estimates the RAM that new work can use without swapping.
Swap shows used and total space.

The right side shows the provider's CPU and resident memory (RSS). For provider CPU, 100% is one core, so the value can go higher.
The graphs show the latest readings and the peak in the visible sample window.
A provider without host readings shows the available process graphs and a short note.
Run `urnet-tools top --demo` to see sample readings move.

## The Resources panel

The Resources panel lists the figures the provider process reports: heap, open file descriptors, the CPU load, resident memory (`rss`) and, without the runtime panel, the goroutine count. A figure the platform cannot supply is left out. The `cpu` row shows the load as a percentage of one core, so 100% is one core and 250% is two and a half cores. top works the load out from the change in the provider's CPU seconds between two readings, so the row shows `...` until the second reading arrives. The `cpu` and `rss` rows each carry a small trend of the readings top has taken. The provider also exports the CPU time as `urnet_cpu_seconds_total`. The `cpu` row is absent on Windows and with a provider that does not send the figure.

## The Transports page

The Transports page (page 7) draws the share of the window's traffic that each transport carried, in the shape of the client app's transport bar. It appears once the provider has answered with a transport block, and it stays out of the strip on a provider that predates the block. If a later reply has no transports block (for example after restarting onto an older build), the page clears its stored readings and falls back to its no-data state.

```
last 60s
▌████████████████████████████████████████████████████████████████████████████▐

● H3 60%   ● H1 30%   ● H1+ 9%   ● whodis 1%

unused ○ whodis pump

transport      share                                               rate  conns
H3               60%                                          1.0 MiB/s
H1               30%                                        512.0 KiB/s     20
H1+               9%                                        153.6 KiB/s      5
whodis            1%                                         17.1 KiB/s
whodis pump   unused                                              0 B/s
H1 connections: 25, of them 5 on the H1+ carrier (20%)
```

The window is 60 seconds, the same window the Traffic page draws. The page differences the newest transport counters against the newest reading a window back; a session shorter than a window uses the oldest reading it has, so the bar is live from the second poll and the caption names the span it covers.

The caption also names the provider's effective H3 mode when the provider reports it, for example `H3 mode: on (beside H1 on the direct slot)`. The modes are `off`, `direct`, `on`, a count of proxies, `all` and `auto`.

A kind that carried traffic but less than 1% of the window shows `<1%` in place of its share. A kind that carried nothing shows `unused`. The table in the sample is the layout at 80 columns. On a box wider than 78 columns the table adds attempts, failures, last error, next retry, oldest session and datagram RX drops for each transport that reports them. Those columns give way in the reverse order when the width runs short, so datagram RX drops go first and attempts last. A counter shows a per-minute rate over the window, or the total since start while only one reading exists.

When the provider reports its end-to-end handshake tracker, the page ends with `E2E handshake since start`. It counts attempts, TLS ok and failed, identity verified and failed, PQE and non-PQE sessions, and the TLS curves the sessions negotiated. Attempts and TLS outcomes count each epoch, including rekeys. A verification opens a session only on its first verified epoch.

The bar is one row across the content width. Each kind takes a run of cells in proportion to the bytes it carried, by the largest remainder, so the runs add up to exactly the bar width and every kind that carried traffic keeps at least one cell. The first and last cells are half blocks, which rounds the ends. H1 and H1+ are separate carriers and separate segments. The colors are green for H3, light blue for H1, the URnetwork blue for H1+, pink for WhoDis and yellow for its pump. The mono and ASCII themes draw the bar in `#` cells and use `*` and `o` for the markers.

The legend gives the whole percent of each kind that carried traffic. Whole percents add up to exactly 100, and the largest remainder takes the spare point where one is needed. The footer lists every kind the provider runs that carried nothing, with a hollow marker, so a kind that sat out is not read as a zero share. A window with no traffic at all says `idle`, draws the bar as empty cells and lists every kind in the footer.

The table repeats the window per kind, with the payload as a rate over the span, and the live connection gauge. Only the two H1 carriers report a gauge. The line under the table splits the live H1 connections over the two carriers, because one total would hide which carrier carries the traffic. A counter that went down, for example when a proxy is removed, is skipped instead of read as negative traffic, so that kind shows as unused for the window.

## IPv4 and IPv6 traffic

The IPv4 / IPv6 page splits billable traffic by IP version. It uses the same mirrored layout as the direction pages, with two curves in each half:

- IPv4 is drawn in the green the other pages use.
- IPv6 is drawn in the URnetwork blue. The colorblind theme uses its accent, and a theme without colour tells the two apart by the `#` and `+` glyphs. A `*` marks a cell where the IPv4 and IPv6 curves overlap.

Each half carries two series, so the legend, the corner averages and the peak label all name both figures, in the same order as the legend. The bold line under the box title is the window share, for example `IPv4 78%  IPv6 22%`. The two percentages are whole numbers and always add to 100, IPv6 taking the remainder. A window with no traffic reads `IPv4 0%  IPv6 0%  idle`.

Press `s` on the IPv4 / IPv6 page to switch between the combined view and a split view with one chart per family. In split view, IPv4 and IPv6 each get a title row and their own scale, so a small IPv6 flow fills its own chart height. The two charts stack vertically when the box is tall enough, move side by side on shorter wide screens, and fall back to the combined chart when the screen has too little room. The choice lasts for the current session only.

The provider counts IPv6 traffic and derives IPv4 by subtraction, so both curves are real figures from the same second. The IPv6 counters start at zero on every provider start and are not persisted, so a provider that just restarted reads as IPv4 until new IPv6 traffic arrives.

The page appears only when the provider reports the split. A provider that predates it keeps its pages and offers no IP family page.

## Lifetime totals and unique clients

The `BYTES` block in the Now panel shows billable and moved bytes for the current provider process in the `session` column and, when available, their saved lifetime totals in the `lifetime` column. On upgrade from an earlier build that persisted only billable bytes, lifetime moved starts at zero and can read lower than lifetime billable until new traffic accumulates. `urnet-tools status` prints the same figures on its `moved` row: session billable and moved, then lifetime billable and lifetime moved when the provider reports them. `clients` is the current client count. `uniq all` counts distinct source client IDs observed since tracking began, and `1h / 24h` counts distinct IDs with traffic during the last hour and day. These are network client IDs, not necessarily distinct people or devices. Counts start when the provider first records them, so earlier client history is not included.

Only totals are saved, in `~/.urnetwork/lifetime_metrics.json`: bytes, a client count and the dates they began. The snapshot `traffic` block also carries `lifetime_traffic_since`, the date the saved traffic totals began, when the provider has an exact start to report. Client IDs stay in memory, are dropped 24 hours after their last packet and are never written to disk. So `1h / 24h` start empty after a restart, and `uniq all` counts a client again when its traffic spans a restart, an update or a hot swap, or when it comes back after 24 hours without traffic.

Press `m` to open the menu. The reset rows independently clear saved traffic totals and the unique-client count. Select a reset row, press `Enter`, then confirm with uppercase `R`. Resetting unique clients also clears the hourly and daily counts. During a hot swap, pending client observations from another process are dropped when it detects a reset, including observations that cannot be ordered against the reset. A traffic reset reaches the other process within about a second, and what that process moves before then is not counted. The current process totals continue until the provider restarts.

## Lingering for systemd user units

A provider that runs as a systemd user unit stops when the account logs out unless lingering is on for that user. Top checks this for every provider that runs as a user unit, at most every 30 seconds, and only on Linux.

When lingering is off, a full width banner sits above the page tabs: `LINGERING IS OFF for <user>: the provider STOPS when you log out. [ click here or press L to fix ]`. It cannot be dismissed for the session, and it goes away by itself within a few seconds of a recheck that finds lingering on.

A click on the banner or `L` opens a confirmation dialog that lists the exact command. `No` is selected, and Esc, `n` or Enter on No closes it without running anything. On Yes top tries `loginctl enable-linger <user>` as the current user first, which many systems allow for your own account. If that is refused, it runs the same command under sudo with the terminal given back to the shell, so the password prompt works. If the terminal cannot suspend for sudo, top stops and shows the command to run in a root shell. Top then reads lingering again and says what it found. A failure keeps the banner and shows the first line of the error with the command to run by hand.

## Docker top

`urnet-docker top [container]` opens the dashboard in the selected running container. It needs an interactive terminal and an image that includes the Go dashboard. The image keeps the existing shell tool for other Docker commands. Update and recreate an older image if the dashboard executable is missing.

The dashboard uses the writable `/root/.urnetwork` mount for its settings when that mount is present. Use a named volume or a bind mount and reuse it when recreating the container. An anonymous volume is not automatically reused. Without a writable state mount, settings remain in the container and can be lost on recreation. Terminal colors follow `TERM` and `COLORTERM` when they are set on the host. Container network interfaces describe the container namespace, not necessarily the host network.

## 🎯 Targeting & Selectors

The tool accepts selectors in both space-separated and equals-separated format (`--flag value` or `--flag=value`):

| Flag | Selects by | Example |
|---|---|---|
| `--unit <name>` or `--unit=<name>` | systemd unit name (system or user) | `--unit=urnetwork-native.service` |
| `--user <user>` or `--user=<user>` | OS user running the provider | `--user=urnet` |
| `--network <name>` or `--network=<name>` | JWT network name (account) | `--network=alpha-fleet` |
| `--network-id <id>` or `--network-id=<id>` | JWT network ID (for identical network names) | `--network-id=net_94f8a...` |
| `--state-dir <path>` or `--state-dir=<path>` | Explicit state directory | `--state-dir=/home/urnet/.urnetwork` |

### Targeting Rules
1. **One provider per OS user** is the supported deployment model. Your provider, your user: an unprivileged `urnet-tools` command with no explicit target resolves to the provider owned by your own OS account.
2. **Unprivileged, no target, exactly one provider for your user = AUTO-SELECT.** The tool acts on it with minimal commentary. It deliberately does not enumerate other users' providers on every command.
3. **Unprivileged, no target, more than one provider for your user = REFUSAL** with a short inventory of *your* providers (you broke the one-per-user contract), pointing at `urnet-tools providers`, `default set --network <name>`, or `--unit <unit>`. The tool never guesses.
4. **Unprivileged, no provider for your user = error** saying so, pointing at `urnet-tools providers --all` (as root) to see other users' providers.
5. **`providers` shows your providers by default; `providers --all` (root) shows every provider on the box** — the single place multi-user inventory is visible.
6. **Explicit target always wins** — `--unit`, `--user`, `--network`, `--network-id`, `--state-dir` resolve exactly, never narrowed.
7. **Root, no target, more than one provider total = REFUSAL** with the full inventory. Root must name a target or pass `--all`.
8. **Persisted Default Provider:** `urnet-tools default set <target>` pins an implicit target for future no-flag commands, printing a visible notice to stderr. It only fills the "no target" gap.
9. **Conflicting selectors** (e.g. `--unit foo --network bar` pointing to different instances) = ERROR.
10. **`-f` / `--force` (or `-y` / `--yes`) only skips confirmation prompts:** It **never** selects a provider. To target all providers with force, use `-f --all`.
11. **`--help` always prints help** and never executes actions.
12. **Every provider unit is discovered, not just `urnetwork.service`.** The listings also include `urnetwork@*.service` template instances and other `urnetwork-*.service` units whose `ExecStart` runs a provider binary, so one box can run more than one provider. When more than one provider shares an identity directory, the tool says so once; it never deletes or disables anything.
13. **Update verification does not fail on an unreadable image.** A provider binary with a file capability (`cap_net_bind_service`) is non-dumpable, so `/proc/<pid>/exe` is unreadable. The verifier then confirms the restart through the process start time after the binary swap, the installed binary's version stamp, the control socket version, and a changed pid. A restart that truly did not land still fails.

---

## 🔧 Deep-Dive: Key Restored & New Features

### 1. Persistent Proxy Trim (`proxy trim <N>`)

`urnet-tools proxy trim <count>` sets a persistent hard cap on the number of running proxies:

```bash
# Report the cap in force, the configured pool size and what the cap holds back
urnet-tools proxy trim

# Preview what proxies would be shed without making changes
urnet-tools proxy trim 500 --preview

# Set running proxy cap to 500
urnet-tools proxy trim 500

# Remove the cap
urnet-tools proxy trim off
```

`urnet-tools status` and `urnet-tools top` show the actual trim-parked count separately from the active pool. Parked proxies do not count as down. Sessions on proxies still draining remain in the client count. Older providers do not report a parked count.

`urnet-tools status` carries the same information as a `trim` row on the live block whenever a cap is in force, so a capped box is visible at a glance instead of looking like a small one.

- **A-F Grade Ranking:** Sheds worst-graded proxies first using the provider's website-reachability probe scores (`dead` → `never-graded` → `F` → `D` → `C` → `B` → `A`).
- **Traffic Tiebreaker:** Proxies with active billable bandwidth are shed last within their grade tier, preserving active earning connections.
- **Persistence:** Stored at `~/.urnetwork/proxy_trim`, surviving provider restarts and reloads.
- **AIMD Integration:** Clamps the AIMD pool controller `TargetPoolSize` so automated pressure management works within the hard cap.

### Proxy Doctor (`proxy doctor`)

`urnet-tools proxy doctor [target] [--json]` explains why proxies are missing
from the running pool and why proxies that are up earn nothing. It changes no
setting and stops no proxy. In a terminal it may ask the platform about idle
proxies. `--dry-run` and `--json` ask the platform nothing. It needs no root when you own the
provider, and works on systemd, OpenRC, launchd and Windows providers the same
way the other commands discover them.

```bash
# Diagnose the targeted provider
urnet-tools proxy doctor

# Machine-readable report with every proxy, from saved platform answers
urnet-tools proxy doctor --json
```

While the client limit holds clients, the report lists each one with its cause,
check status and next check time (`held_clients` in `--json`). `urnet-tools
proxy health` prints the same list.

#### Held proxy tests

The doctor tests held proxies (held by a cap, and held by the platform client
limit) through the proxy itself, so the report says what works and what does
not instead of only what the platform calls `network_checks`:

- TCP connect to the proxy.
- SOCKS5 handshake and auth (no auth, or username/password from
  `proxy_url.json` when the proxy is URL-sourced).
- DNS through the proxy: a SOCKS5 CONNECT by host name, so the proxy resolves
  it and reaches it.
- Three small HTTP GETs with timing: `example.com` (about 1.3 KB),
  `cp.cloudflare.com/generate_204` (no body) and
  `www.msftconnecttest.com/connecttest.txt` (22 bytes).

Each tested proxy costs about 3 KB of proxy traffic, including the SOCKS5
exchanges; the report states the measured data per tested proxy on its
`Test data:` line (`bytes_per_proxy` in `--json`). Tests run on their own
connections with at most 8 at once and per-step timeouts (4-10 seconds, 2
minutes for a whole run), so they do not touch the running provider or its
state.

Sampling: 20 or fewer held proxies are all tested. More than 20 are sampled at
random across proxy sources (at least one from each source when the sample is
large enough): 10 percent, minimum 20 and maximum 50. `--test-all` tests every
held proxy. The section header says `tested N of M held proxies`. Each line
names the step that failed (or the site that failed and why) and the timing of
the steps that worked. `--dry-run` runs no test and says so; `--json` carries
the same results in `held_tests`.

Exit codes for scripts:

- `0`: no warnings.
- `2`: the report was built and lists warnings: running URL proxies below the
  target pool size while self-heal is on, an enforced OOM cap, held or
  shed proxies, a corrupt cap file (`oom_cap.json`, `thrash_cap.json`), or a
  `local_problem` verdict (the provider is stopped, no proxies are loaded, or
  none is running or up).
- `1`: the command cannot read the state (corrupt or unreadable `proxy.state`
  or `proxy_url.json`, or a bad target).

Every warning line says what is wrong and what to do about it, for example
`Run 'urnet-tools proxy trim off' to clear it` or
`Run 'urnet-tools set oom-cap off' to clear the standing cap`. The `--json`
output carries the same list in its `warnings` array.

#### Reading the report

The first two lines are the verdict and the next step. The verdict is one of:

| `verdict.status` in `--json` | Meaning |
|---|---|
| `local_problem` | Something on this box: the provider is stopped, or no proxy is running or up. |
| `platform_reason` | The platform holds most of the checked idle proxies back and says why. |
| `still_measured` | The platform is still testing most of them. Wait, and avoid restarts. |
| `nothing_wrong` | Most of them are ready and accepted. Earnings depend on client demand. |
| `earning` | Every up proxy has billable traffic. |
| `unknown` | It cannot be told yet. The line says why. |

A `local_problem` verdict is a warning too: it is listed in `warnings` and the
command exits 2. A proxy without a traffic record is never counted as fine.

An idle proxy is up and has zero billable bytes since the provider started,
read from `proxy_traffic.state`. The doctor does not judge traffic when the
provider has run for less than 15 minutes or when the snapshot is missing or
older than three heartbeats (`URNETWORK_HEALTH_INTERVAL`, 5 minutes by
default). Up proxies without a traffic record are counted as unknown, not idle.

The answers are grouped by cause. Each cause has one action (`Do`), the places
it applies to (`Where`: list, list URL, vendor domain or address range) and a
few proxies as examples. What the doctor cannot know is written there too. The
platform does not publish client demand, so "not shown to any client in the
last hour" is not proof of a fault.

#### How the platform is asked

A terminal run with idle proxies asks `GET /network/provider-status` once for
the whole account, then once per proxy with `client_id`. It is the same command
for 5 proxies and for 5,000:

- One proxy per second, at most 100 requests in 5 minutes, one request for
  the whole account included in that budget, and at most 3 minutes per run.
- Every list, domain or address range gets its turn, so a small group is not
  hidden by a large one.
- It stops early after 30 answers when one cause has 80% of them, more than 30
  proxies are left, and every group of 5 or more has 3 answers with the same
  cause in the lead.
- It stops when the platform asks for a pause (`Retry-After`, or 15 minutes when
  none is named), after 3 failures in a row, and on `Ctrl-C` or `SIGTERM`. What
  is known by then is shown.
- The answers are kept for 6 hours in `~/.urnetwork/proxy_doctor_platform.json`
  (mode `0600`, no tokens, client ids, addresses or list names). The next run,
  5 minutes later or more, goes on with the proxies not asked yet and then
  renews the oldest answers. The 5 minute gap applies after a failed run too.
- The window count and each answer are written as the run goes, so a crash or
  kill does not hand the next run a fresh budget or forget what was received.
- A verdict built from saved answers older than 5 minutes names how old the
  newest answer is.

The login goes only to the API the provider itself uses: its `--api_url` flag,
else the network saved with `choose_network`, else the main network. If the
running provider's command line cannot be read, the doctor sends nothing. A list URL is shown
by its host only. `--json` and output that is not a terminal show saved answers
and send nothing. Platform answers do not change the exit code.
`urnet-docker proxy doctor` works the same way.

### UDP proxy coverage

`urnet-tools status` reports coverage for online proxies. Online means up or degraded. The counts are:

- `ok`: the relay works and its exit address matches TCP.
- `no_relay`: the proxy refuses UDP ASSOCIATE or the relay does not answer.
- `mismatch`: the relay works but its exit address differs from TCP.
- `unknown`: the relay works but its TCP exit address is unknown.
- `unchecked`: the result is missing, in flight or expired.

The counts sum to the online total. Checked is the sum of all counts except unchecked. `ok/checked` is the percentage of checked proxies that are ok. `ok/online` is the percentage of online proxies that are ok. A zero denominator shows `n/a`. When a provider omits the field, the UDP row is omitted.

### IPv6 proxy coverage

`urnet-tools top` and `urnet-tools status` also report IPv6 coverage for online proxies. Online means up or degraded.

- `IPv6 proxies: <Y> yes, <N> no, <U> unknown[, <NP> not probed]`: yes means the proxy carries IPv6 with a matching exit address, no means no IPv6 capability was confirmed, unknown means the check has no confirmed result, and not probed means the proxy was not measured yet.
- `IPv6 UDP probes: <Y> yes[, <N> no][, <U> unknown]`: the cached results of the IPv6 UDP check. Yes means the relay works with a matching exit address, no means the relay refused or did not answer. The row reports measurements only. Whether a relay is actually used also depends on the `proxy_udp_ipv6` key.

In `top` both counts sit on one line, as `IPv6 proxies: ... (udp: ...)`. A terminal narrower than 60 columns abbreviates the line to `ipv6:`, `unk` and `unprobed`, and counts drop off the end when the line runs out of room. In `status` they are rows labelled `IPv6` and `IPv6 UDP`, printed below the UDP row.

The top proxy popup shows, per proxy, `TCP exit (IPv4) <ip>` or `TCP exit (IPv6) <ip>` and `UDP exit (IPv4) <ip>` or `UDP exit (IPv6) <ip>` for a known exit address, and `IPv6 exit: <status> [(<ip>)]`, where the status is `yes`, `no` or `unknown`.

### 2. Session Save and Load

Securely backup, migrate, or clone provider identities:

```bash
# Save encrypted identity bundle (AES-256-CBC, prompts for password)
urnet-tools session save /path/to/backup.urnsession

# Load identity bundle (automatically backs up existing state directory first)
urnet-tools session load /path/to/backup.urnsession

# Load onto a host with a different account identifier
urnet-tools session load /path/to/backup.urnsession --allow-different-account
```

- **Pre-Load Safety Backup:** Automatically creates a timestamped copy of `~/.urnetwork/` (e.g. `~/.urnetwork.bak.1724288000`) before modifying live files.
- **Permission Hardening:** Unpacks files with `0700` directory permissions and `0600` file permissions, automatically chowning them to the unit owner when run with elevated privileges.

### 4. Persisted Default Provider

Avoid passing `--unit` or `--network` on every invocation:

```bash
# Set default provider by unit name
urnet-tools default set --unit urnetwork.service

# View current default
urnet-tools default show

# Clear default
urnet-tools default clear
```

---

### 5. Control Socket, Queued Overrides, and Confirming a Change (v3.23.0-fix.31.0+)

Runtime settings no longer go through hand-edited systemd drop-ins. The provider
owns a Unix domain socket at `~/.urnetwork/provider.sock` (owner-only, `0600`)
and is the single writer of `~/.urnetwork/provider_state.json`.

```bash
# Change a setting on a running provider. No restart.
urnet-tools set node-name atl-1

# Read one back
urnet-tools set node-name

# Clear it
urnet-tools set node-name off
```

**When the provider is stopped**, the change is written to
`~/.urnetwork/pending_overrides.json` instead (flock-guarded, so the CLI and the
installer's shell helpers cannot lose each other's writes). The provider applies
a queued change once. At start it renames the file to
`pending_overrides.claimed.<seq>.<id>`, applies that batch, saves the values with
a receipt for the batch, then deletes the claimed file. The new claim takes a
sequence past every receipt, every claimed name and every superseded key record,
so a record left by an old claim cannot discard a newer queued value. A claimed
file with a receipt is never applied again, so a crash, a restart or a hot swap
cannot replay a value.

The queue and the live socket are ordered by the same lock. A socket `set`,
`clear` or `proxy audit on|off` first applies the older queued changes, then the
one you just sent, so the newer value is the one the next start keeps. An older queued
value for the same key is applied first and then replaced by your value. Only a same-key
value the drain could not commit is dropped when the socket command lands. If the
provider is killed while a socket command is being saved, after the queued value
for its key was dropped and before the new value was saved, both values are lost
and the command is not acknowledged. Queue the value again.
The provider checks a queued value the way the socket checks it, so a `set` value
over 4 KiB is refused and archived with its reason.

The provider never stops because of the queue, and `get`, `status` and the other
read commands always answer. A socket write is refused only when the provider
cannot take the queue lock, cannot list the directory that holds the claimed
override files, or cannot rewrite `pending_overrides.json`. In the listing case
it cannot prove that no older unapplied claim survives the write, so it saves
nothing for that one command. The error names the queue file and the state
directory. A claimed file the provider cannot read, or cannot prove was applied,
stays in place and is reported once per start. The provider keeps at most 8
unapplied claimed files. A refused queued value is written to
`pending_overrides.rejected.json`, which keeps the newest 50 entries. If that
write fails, the accepted values still apply and the claimed file stays until the
refusals are archived. The provider
probes the archive once per pass, so a permanent failure prints one line, not one
per kept file.

The guarantee holds across a process crash at any point. It does not cover power
loss, which was not tested. After a power loss that undoes the removal of a
claimed file, the file can come back without its receipt. The provider replays
nothing from it and stops applying queued changes at that file, and the log names
it. Remove that file to continue.

**Confirming the change registered.** The CLI's exit code only tells you the
request was accepted. The provider logs the change itself, which is the
authoritative confirmation:

```text
⚙️ [control] set node-name=atl-1 (was unset)
⚙️ [control] cleared node-name (was atl-1)
⚙️ [control] applied 2 queued override(s) from pending_overrides.claimed.00000000000000000001.4f1c0a9e7d2b4c6f8a0e2d4b6c8a0e2d: profile=v8, cleared gogc
```

Rejected changes log too, so a setting that did not take explains itself:

```text
❌ [control] set profile=v9 rejected: unknown control key "profile" value
⚠️ [control] set gomemlimit=2GiB (was 1GiB) persisted but live apply failed, takes effect on restart: ...
```

`rename` uses the control socket, or queues the change if the provider is
stopped. `show-ip` uses a marker file instead. The provider reports the
resulting dashboard label when it changes at renewal:

```text
🏷️ [identity] dashboard label changed: nyc-1 [...] -> nyc-2 [...]
```

Reads are deliberately not logged: `urnet-tools status` polls the socket on
every invocation, so logging them would bury the writes that matter.

> [!TIP]
> `urnet-tools status` also reports whether the control socket is actually
> bound. A running PID with no reachable socket can mean that the provider is
> still starting, that another process holds the socket, that the socket
> stopped answering, or that the bind failed. While another process holds the
> socket, the provider tries again every second. It checks a bound socket every
> 30 seconds and binds it again if it does not answer. A first bind that fails
> for any other reason is not retried.

---

## 🔒 Safety & Security Guarantees

- **Mandatory Digest Verification:** `update` verifies downloads against release API SHA-256 checksums.
- **Isolated Staging:** Temporary files created in private `0700` directories.
- **Atomic Binary Replacement:** New executables staged as temporary files and renamed into place, preventing truncation of running binaries.
- **Privilege Separation:** Delegated commands automatically drop root privileges to the provider's UID/GID.

---

## 📦 Getting the Tool

Install from the GitHub raw source (raw.githubusercontent.com), the canonical source for this repository:

```bash
# Docker host tool (urnet-docker)
curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/install-urnet-docker.sh | sh

# Process/systemd tool (urnet-tools)
curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/install-urnet-docker.sh | sh -s -- urnet-tools
```
