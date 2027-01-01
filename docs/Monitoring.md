# Monitoring with Prometheus and Grafana

Every provider can serve Prometheus metrics at `/metrics`. The `monitoring/` bundle runs Prometheus and Grafana with a ready-made dashboard, so you can watch a whole fleet from one page.

It takes two steps: confirm metrics is on at each provider (it is on by default, and `urnet-tools metrics on` turns it back on after an `off`), then start the bundle on any machine that can reach them.

## Billable packet metrics

`urnet_billable_packets_total{dir="rx"}` and `urnet_billable_packets_total{dir="tx"}` count observed billable IP packets received and sent by the provider. They reset on restart. These counts do not include all socket traffic.

The aggregate byte and packet counters retain observed values when a proxy leaves. Traffic from a proxy that both appears and leaves between scrapes can be missed. They reset on process restart. Use the lifetime metrics for persistent totals.

## IPv4 versus IPv6 metrics

`urnet_traffic_v6_bytes_total{kind="billable"|"total",dir="rx"|"tx"}` counts the IPv6 share of the billable and total byte counters. IPv4 is the matching total minus the IPv6 figure: the provider counts IPv6 only, so an IPv4 packet costs the accounting path no extra work.

The IPv6 counters start at zero on every provider start and are never persisted, so the persisted byte totals read as IPv4 until new IPv6 traffic arrives. They never decrease: a proxy that leaves keeps its IPv6 bytes in the counter.

The base series they pair with are `urnet_proxy_billable_bytes_total` (billable) and `urnet_proxy_bytes_total` (total), summed over `proxy`. Their `direction="in"` matches `dir="rx"` and `direction="out"` matches `dir="tx"`. Those per-proxy series end when a proxy leaves, so their sum can drop below the IPv6 counter. Work out IPv4 from rates over one window. Take `rate()` of each proxy's series first and then sum, for example `clamp_min(sum by (instance) (rate(urnet_proxy_bytes_total{direction="in"}[5m])) - on(instance) rate(urnet_traffic_v6_bytes_total{kind="total",dir="rx"}[5m]), 0)`. The `sum by (instance)` and `on(instance)` keep the two sides matched: a plain `sum` drops the `instance` label that the IPv6 series still has, and the subtraction then matches nothing. Summing first and then taking the rate turns a departing proxy into a false spike, and raw totals can give a negative IPv4 figure.

The family means different things for the two kinds:

- **Billable** traffic is the users' packets. Its family is the IP version in each packet's header.
- **Total** traffic is the provider's own sockets. Its family is the address family of the socket's far end. A TCP connection through a proxy counts the proxy's address family. An H3 connection through a proxy counts the family of the platform address it was opened for. A UDP flow counts the flow's IP version.

## Extender discovery metrics

`urnet_extender_discovery_state` is a gauge with one series for each bounded state: `off`, `waiting`, `running`, `feed-only` and `failed`. The active state is 1. `urnet_extender_discovery_peers` counts mesh peers and `urnet_extender_discovery_feed_subscribers` counts feed subscribers. `urnet_gossip_dial_attempts_total` counts mesh dial attempts, and `urnet_gossip_dial_failures_total` counts dial failures. `urnet_extender_dns53_state` reports the state of DNS port 53. `urnet_extender_carrier_requests_total{carrier=...,outcome=...}` counts served and refused requests for `tcp-443`, `udp-443`, `udp-4053` and `udp-53`. `urnet_extender_carrier_refused_total{carrier=...,stage=...}` splits refused requests by carrier and refusal stage.

## Per-proxy series limit

A provider with thousands of proxies would export tens of thousands of per-proxy lines at every scrape, and Prometheus keeps each one as a series. By default the 200 proxies that earned the most recently have their own `proxy` series (`urnet_proxy_bytes_total`, `urnet_proxy_billable_bytes_total`, `urnet_proxy_clients` and `urnet_proxy_session_age_seconds`). Proxies selected earlier can keep theirs, so more than 200 can have series. The totals (`urnet_billable_bytes_total`, `urnet_bytes_total`, `urnet_clients_active`) still count every proxy.

A proxy gets its own series at the next scrape once its rank is within the limit. With a positive limit, it loses the series only after it has had it for at least a day and its rank is past 125% of the limit. The counters are cumulative totals, so `rate()` and `topk()` see no counter reset. A proxy that leaves and later returns has a gap in its series. The dashboard graphs the top 15 proxies, so the default keeps it unchanged.

```
urnet-tools set metrics-proxy-series 1000   # more proxies
urnet-tools set metrics-proxy-series all    # every proxy, as in earlier versions
urnet-tools set metrics-proxy-series 0      # no per-proxy series
```

A rendered scrape is reused for 15 seconds, so several scrapers or retries cost one render. `urnet-tools set metrics-cache-seconds <n>` changes that time, and `0` turns the cache off.

`urnet_proxy_series_exported` shows how many proxies have their own series, and `urnet_proxy_series_tracked` shows how many proxies the selection covers. `urnet_proxy_earnings_share{bottom="10|25|50"}` shows how much of the recent billable traffic the lowest earners carry, and `urnet_proxy_zero_earners` counts the ones with no billable bytes in the last 24 hours. Use them to size a pool without per-proxy series.

## Before you set anything up: the built-in baseline

Prometheus is the fleet view: it answers "how is this node doing right now", across every box, on a live dashboard. It is also the heavier option, and it says nothing about how a box behaved *before* an upgrade unless you were already recording.

Every provider therefore also keeps a small local record of its own behaviour in `~/.urnetwork/baseline.jsonl`, on by default, with no setup. It holds counts and totals only, never proxy addresses, usernames or passwords. The same file also records the GC state (`gc`: GOGC in force, whether the governor is tightening, and the GC CPU share) and the kernel's socket-table pressure (`net`: conntrack fill, TIME_WAIT and orphaned TCP sockets). These are observation only and feed no decision; a field the box cannot read is left out rather than written as zero. `urnet-tools baseline show` prints the newest rows and `urnet-tools baseline compare` reports a rate, proxy count, memory and restart difference across an upgrade, warning you when the capacity changed so a trimmed box is not misread as a regression.

This is the no-setup alternative for the one question Prometheus does not answer: did that upgrade make this box worse? It is not a replacement for the fleet view, and it is not a time-series database. For a fleet, use the bundle below.

## 1. Turn on metrics on each provider

```bash
urnet-tools metrics on
```

The command prints where the endpoint listens and what to give Prometheus:

```
Metrics: on
  listening  http://127.0.0.1:9100/metrics
  listening  http://100.64.0.10:9100/metrics
Prometheus target: 100.64.0.10:9100
```

The setting survives restarts and updates. Run `urnet-tools metrics status` at any time to see it again. `urnet-tools metrics off` stops the listener now. After a restart or HotSwap, an address or `auto` in `URNETWORK_METRICS` starts it again. The values `off`, `false`, `no`, `0` and `none` keep the listener disabled, and `metrics on` does not override them. To keep metrics off, set one of those values or remove the variable.

### Where the endpoint listens

| Situation | Listens on |
|---|---|
| Bare metal or VM (default) | `127.0.0.1` plus this machine's Tailscale address, if it has one |
| Docker container (default) | Every IPv4 interface inside the container, unless its network has a public address; then loopback and Tailscale only |
| `urnet-tools metrics listen <ip:port>` | Exactly that address |
| `URNETWORK_METRICS=<ip:port>` set in the environment | Exactly that address (overrides everything above) |

The default port is 9100. If another program already uses it (Prometheus's `node_exporter` does), the provider takes the next free port up to 9103. Use whatever `metrics status` prints. If another program holds the Tailscale address's port and forwards it to the provider (`tailscale serve` does this), the start-up line says `/metrics` is already reachable there.

> [!TIP]
> Tailscale is the easiest way to connect Prometheus to providers on different networks. If Tailscale starts after the provider, the provider starts serving on the Tailscale address within 30 seconds. No restart is needed.

**Without Tailscale**, pick an address Prometheus can reach, such as a private LAN or VPN address:

```bash
urnet-tools metrics listen 10.0.0.5:9100
urnet-tools metrics listen auto   # back to the default
```

> [!WARNING]
> The metrics include every proxy's address and traffic. Never expose the endpoint on a public address. `metrics listen 0.0.0.0:9100` on an internet-facing server is readable by anyone who can reach that port, unless a firewall blocks it.

### Docker

Inside a container `/metrics` is on by default and listens on port 9100 on every IPv4 interface of the container, so there is nothing to turn on. Other containers and hosts with a route to the container can reach it even without a published port. To scrape from outside, publish the port on an address Prometheus can reach:

```bash
docker run -d --name urnetwork -p 100.64.0.10:9100:9100 ... ghcr.io/full-bars/meso-miner:latest
```

To check the listener, run `urnet-docker metrics status` on the host, or `docker exec urnetwork urnet-tools metrics status`. A container with a public address on one of its interfaces stays on loopback and Tailscale instead (see the warning below).

Here `100.64.0.10` is the host's Tailscale address, and the Prometheus target is `100.64.0.10:9100`. For several containers on one host, publish each on its own host port (`-p 100.64.0.10:9101:9100`) and use that port as the target.

> [!WARNING]
> With `--network host`, the container shares the host's interfaces. If the host has no public address, the default binds every host interface, including the LAN. If it has one, the default stays on loopback and Tailscale. To choose the address, set `URNETWORK_METRICS=<tailscale-ip>:9100` in the container's environment. You can also run `urnet-docker metrics listen <ip:port>` on the host.

## 2. Run the monitoring stack

You need Docker with Compose v2 on the monitoring machine. Download `urnetwork-monitoring-<version>.tar.gz` from the [latest release](https://github.com/full-bars/meso-miner/releases/latest), then:

```bash
tar xzf urnetwork-monitoring-*.tar.gz
cd monitoring
./setup.sh 100.64.0.10:9100=node-1 100.64.0.11:9101=node-2
docker compose up -d
```

Each `address=name` argument adds one provider. Use the address from `metrics status`; the name is what the dashboard shows. On first run, `setup.sh` also creates `.env` with a random Grafana admin password.

Open `http://<monitoring machine>:3000` and sign in as `admin` with the password from `.env`. The **URnetwork Providers** dashboard is the home page.

To add providers later, run `./setup.sh` again with the new ones. Prometheus picks them up within a minute, with no restart.

> [!IMPORTANT]
> Grafana listens on port 3000 on every interface, protected by the admin password. To keep it private, set `GRAFANA_BIND` in `.env` to `127.0.0.1` or the machine's Tailscale address, then run `docker compose up -d` again.

### Settings

Add any of these to `.env`, then run `docker compose up -d`:

| Variable | Default | Meaning |
|---|---|---|
| `GRAFANA_BIND` | `0.0.0.0` | Address Grafana listens on |
| `GRAFANA_PORT` | `3000` | Grafana port |
| `PROMETHEUS_PORT` | `9090` | Prometheus port, always on `127.0.0.1` |
| `PROMETHEUS_RETENTION` | `30d` | How long Prometheus keeps data |

## What the dashboard shows

- **Fleet:** nodes up and down, billable throughput, active clients, and proxies up or failing. A table lists each node's version, uptime, clients, proxies, memory, and resource pressure.
- **Traffic:** billable and total bytes per second, clients per node, and the top 15 proxies by billable traffic.
- **Proxies:** pool status, grades, recoveries and losses, and contract outcomes.
- **Node health:** errors by category, resource pressure, memory, goroutines, sessions, and DNS-over-HTTPS failures. Two panels plot memory and file descriptors against their limits (the limit is a dashed line).
- **Transport (H1 and H3):** payload bytes per second by transport mode and direction, the share of outbound frames carried by H3, H3 connections up, H3 connect attempts, failures and drops per hour, how many connections offered and had QUIC DATAGRAM accepted, datagram messages received and dropped per second, and the WhoDis DNS and DNS-pump transports (connections up, attempts and failures). Those panels stay at zero until an identity falls back to one of these transports.
- **Lifecycle:** restarts by reason, uptime per node, HotSwap outcomes per hour, and version skew (each version in the fleet and how many nodes run it).

The transport panels need a provider that exports the `urnet_transport_*` and `urnet_h3_*` series. On older providers they stay empty, and the H3 and DATAGRAM series only move once `h3` and `h3_datagram` are switched on.

Use the **Node** selector at the top to narrow the view to specific providers.

The memory, descriptor and restart-reason panels need a provider that exports `urnet_mem_limit_bytes`, `urnet_rss_bytes`, `urnet_open_fds`, `urnet_fd_limit` and `urnet_restart_reason`. On older providers those panels stay empty and the rest of the dashboard works as before. Descriptor metrics are Linux only.

## Alerts

The bundle ships alert rules in `monitoring/prometheus/rules/urnetwork.yml`. Prometheus loads them at startup, and `docker compose up -d` mounts the `rules` directory for you. Firing alerts show at `http://127.0.0.1:9090/alerts`.

> [!NOTE]
> The bundle has no Alertmanager. Alerts are visible in Prometheus and as the `ALERTS` series, but nothing is emailed or posted until you add an Alertmanager and point Prometheus at it.

### Enabled by default

| Alert | Fires when | Does not detect |
|---|---|---|
| `UrnetworkNodeDown` | A node's `/metrics` endpoint has not answered for 5 minutes (`up == 0`). | A stopped provider looks the same as metrics switched off, a blocked port or a Tailscale outage. A node removed from `targets/providers.yml` never fires. It says nothing about whether a reachable node is earning. |
| `UrnetworkRestartLoop` | More than 3 restarts of one node in an hour. | A restart that hides between two scrapes, and the cause of a restart. Check `urnet_restart_reason` and the node's logs. |

`UrnetworkRestartLoop` counts drops of `urnet_uptime_seconds` with `resets()`. It does not use `urnet_startup_restarted`, because that gauge keeps one fixed value for the life of a process, so it cannot be counted with `increase()`.

### Optional rules

These are in the same file, commented out, because they need thresholds that suit your fleet.

| Alert | Fires when | Does not detect |
|---|---|---|
| `UrnetworkOldVersion` | A node runs a different version from most of the fleet for 7 days. | Which version is newer. During a slow rollout it can flag the early upgraders. It does not fire on a fleet that is uniformly out of date. |
| `UrnetworkMemoryNearLimit` | `urnet_mem_sys_bytes` is above 90% of `urnet_mem_limit_bytes` for 15 minutes. | Resident memory, other processes on the machine, and a container limit lower than the Go limit. Nodes with no limit set are skipped. |
| `UrnetworkFileDescriptorsNearLimit` | `urnet_open_fds` is above 85% of `urnet_fd_limit` for 10 minutes. | Which kind of descriptor leaks, and a spike between two scrapes. |
| `UrnetworkNoBillableTraffic` | A node is up, has been up for over 30 minutes, and billed no traffic for 30 minutes. | A broken node versus a quiet one with no demand. It can be noisy on idle nodes. |

To enable one, open `monitoring/prometheus/rules/urnetwork.yml`, read the note above the rule, adjust the threshold, and remove the leading `# ` from every line of that block (the block ends at the next blank line). Then reload Prometheus:

```bash
curl -X POST http://127.0.0.1:9090/-/reload
```

Nodes whose provider does not export a metric never match its rule, so a fleet with mixed versions is safe.

### Checking your changes

If you have `promtool` (it ships with Prometheus), run these from the `monitoring/` directory after editing the rules:

```bash
promtool check rules prometheus/rules/urnetwork.yml
promtool test rules prometheus/rules/urnetwork.test.yml
```

The test file covers the two enabled rules. `prometheus.yml` lists `urnetwork.yml` by name, so the test file is never loaded as rules.

## Troubleshooting

**A node shows as down.** On that node, run `urnet-tools metrics status` and check that the address matches the target in `prometheus/targets/providers.yml`. From the monitoring machine, `curl http://<target>/metrics | head` should print metrics. `connection refused` means nothing listens on that address. A timeout usually means a firewall or Tailscale ACL is blocking the port.

**The target in Prometheus shows an error.** Open `http://127.0.0.1:9090/targets` on the monitoring machine. The error column says why the last scrape failed.

**Panels are empty right after starting.** Rates need two scrapes, so allow about a minute.

Cumulative counters survive a provider restart. Traffic, transport, contract, error, DoH, control-command and loop-restart totals are written to `~/.urnetwork/metrics_counters.json` every 45 seconds and on a clean shutdown, and a starting provider adds the stored totals before it serves its first scrape. A restart (upgrade, reboot, crash) therefore continues every series instead of resetting it to zero, and a 24-hour delta computed from `/metrics` alone continues across a clean restart. A clean shutdown flushes the final totals. A crash loses the increments since the last successful save, so a delta that spans a crash can undercount. A HotSwap candidate restores the store but does not write to it while the parent is still serving; on takeover it catches up to the parent's last write and becomes the writer. Both processes' counts survive the handoff: a write adds the writer's own increments to the latest stored totals instead of taking the larger of the two series, and the catch-up adds what the other process wrote. The write runs under a short inter-process lock, and a final save at shutdown or handoff exit waits up to 250 ms for the other process to finish.

Because a series continues instead of resetting, `rate()` or `increase()` computed across a restart would read the restored total as one step of traffic. The shipped dashboards therefore drop a node's series for the five minutes after `urnet_process_start_time_seconds` changes, so the restart is not shown as a spike; hand-written queries that rate these counters should do the same. Gauges are process-scoped and are not restored. `urnet_process_start_time_seconds` marks when the current process started, and `urnet_uptime_seconds` remains the current process's uptime.

## Peer-to-peer source checks

Two rules guard frames that arrive over a direct peer-to-peer lane, which is a lane opened to one peer by the stream signalling.

- A frame that names the platform id or this client's own id is forged: only the platform may name the platform, and only this client names itself. The frame is dropped before decode when `p2p-forged-source-drop` is on, which is the default.
- A frame on a lane bound to one peer that names a different source is dropped before decode and counted by the binding rule by default (`p2p-source-binding drop`), as upstream does. Production streams are direct, so the bound peer is the stream's other end and legitimate traffic names it. The platform tells each endpoint of a multihop stream only its adjacent hop, so the endpoint's lane is bound to that hop while every frame names the stream's origin. `drop` therefore breaks any multihop stream that ends at this node over a P2P leg. This is a known limit: multihop over P2P needs upstream origin authentication before it can run under `drop`, and the platform builds no multihop streams today. `count` delivers such frames and counts them. Other receive checks can still reject a delivered frame, for example a plaintext frame where encryption is required. A transit hop relays a stream on a separate forward path that this rule never sees, so relaying works in every mode. `off` counts nothing and the binding rule never drops a frame. The forged-source rule is separate. To remove both source barriers, set `p2p-forged-source-drop off` and set `p2p-source-binding` to `count` or `off`.

Both settings are live through `urnet-tools set` with no restart. There is no environment variable.

| Metric | Type | Labels | Meaning |
|---|---|---|---|
| `urnet_p2p_forged_source_drops_total` | counter | `kind` | Frames dropped because they named the platform (`kind="platform"`) or this client (`kind="self"`). Cumulative since the process started, not persisted across restarts |
| `urnet_p2p_source_mismatch_total` | counter | `mode`, `outcome` | Frames on a lane bound to one peer that named a different source, by the mode in force when the frame arrived and what happened to it. Cumulative since the process started, not persisted across restarts |

The outcome values have one meaning each:

| Outcome | Meaning |
|---|---|
| `decoded` | The frame was accepted: it passed the contract check, and its frames were delivered or taken by the encryption session. This is what a legitimate multihop frame looks like at its destination |
| `rejected` | The frame could not be used. It failed to parse or decrypt, the receive buffer or sequence discarded it (such as an older sequence, a resend, or a sender with no contract), or this client requires encryption for that source and threw the plaintext frame away |
| `dropped` | A policy discarded the frame: `p2p-source-binding drop`, or a routing guard that could not place it |

Only `mode="count"` produces `decoded` and `rejected`. `drop` mode resolves every mismatch before decode, so it reports `dropped` alone. There is no `forwarded` outcome: a transit hop relays a stream on its own forward path, which never reaches this check.

### Reading the counters in each mode

The default `drop` mode discards mismatched frames before decode and reports each one as `mode="drop",outcome="dropped"`. `count` mode delivers them instead and measures what happened to each one. A multihop stream that ends here over a P2P leg shows up as `outcome="decoded"` under `count`, and `drop` cuts it. The mode does not affect relaying, because a transit hop forwards a stream on a separate path that never reaches this check. A frame for another destination that does reach the receive loop is handed to a forward callback and records no outcome.

| Signal | Reading | Action |
|---|---|---|
| `mode="drop",outcome="dropped"` rises | A peer on a P2P lane named a source other than the lane's peer. Production streams are direct, so this is a spoofed source, or multihop streams have started to end at this node | Find which peers send them. If streams that end at this node start to fail, set `count` and watch `decoded` |
| `outcome="decoded"` does not increase on a busy node in count mode throughout the observation period | No mismatched frame ending at this client was counted as decoded during that period; this does not measure transit traffic | If you switch to `drop`, watch for failing streams that end at this node. A zero count-mode increase while in `drop` gives no such evidence |
| `outcome="decoded"` is above zero | The node accepted frames that named a source other than the lane's peer. Some can be multihop traffic that ends here and some can be spoofing, and the count does not tell which | Find which peers send them. Keep `count`, because `drop` would cut any multihop stream that ends here |
| `outcome="rejected"` rises | Frames that cannot be used, including an older sequence discarded by the receive buffer, a corrupt frame, or plaintext where encryption is required | Investigate a sustained rise. It does not by itself establish spoofing, even without multihop traffic |
| `outcome="dropped"` above zero while mode is `count` | A routing guard discarded a frame this node could not place | Look for stream churn on the P2P lanes |
| `urnet_p2p_forged_source_drops_total` rises | A peer is naming the platform or this client on a direct lane, which no legitimate peer does | Inspect the peers on the P2P lanes. `p2p-forged-source-drop off` turns this drop off while you look, at the cost of accepting the frames. With `p2p-source-binding drop` set, the binding rule still drops them |

### Troubleshooting a counter that is not zero

- Start with the mode. `urnet-tools get p2p-source-binding` shows the mode in force, and every `mode` label is the mode at the moment the frame arrived, so a change of setting splits the series rather than rewriting it.
- A forged drop names its kind. `kind="platform"` means a frame claimed the platform id. `kind="self"` means a frame claimed this client's own id. Both are worth a look at which P2P peers are connected.
- `rejected` with `outcome` rising while no multihop stream exists points at a peer that sends frames this node cannot use. Compare with the provider's peer audit lines for the same source.
- A `dropped` count in `count` mode comes from the routing guard, not from the binding rule: the binding rule only drops in `drop` mode.
- Zero on both families is the expected state on a node with no P2P traffic. It is evidence of silence, not proof that the guard would have dropped nothing.

## Proxy capability scan

`urnet-tools proxy scan` starts a bounded UDP and IPv6 refresh on one provider. The provider logs `🔍 [proxy][scan] started:` with the candidate count and worker count, then a completion line with the reason, checked count, total and duration. Reasons are complete, deadline, deferred, partial, cancelled and panic. A deferred scan means pressure stayed high through the pause window. Two reasons end the request before a scan runs, so they write no completion line: `error`, when the proxy state or the proxy URL source cannot be read, and `disabled`, when `udp_probe` and `proxy_ipv6_probe` are both off. The status reason records `error` or `disabled`. On discovery failure, the command prints the underlying error text.

The snapshot carries `proxies.scan` with running, started, checked, total and reason, and `proxies.direct` with the native UDP and IPv6 result. Status shows both blocks. Top shows the scan view over the whole screen while a scan is running and returns to the normal view afterward. `Esc` leaves the scan view early and the scan carries on. A terminal below 72x20 keeps the compact view. Top also shows a compact scan and direct summary on direct-only panels. The existing `urnet_proxy_udp_proxies` and `urnet_proxy_ipv6_proxies` gauges update as results land. The scan adds no new metric.

## Metrics reference

| Metric | Type | Labels | Meaning |
|---|---|---|---|
| `urnet_info` | gauge | `version` | Always 1; carries the provider version |
| `urnet_tls_hello_info` | gauge | `hello`, `chrome_version` | Always 1. `hello` is the mode the provider selected (`chrome` or `go`). Normal and resilient dials fall back to Go's hello for a configuration the Chrome hello cannot carry, and the direct health probe always uses Go's hello, so the gauge shows the setting and not the hello of every connection. `chrome_version` is the Chrome release the Chrome profile follows, which shows how old the profile is |
| `urnet_platform_auth_info` | gauge | `mode` | Always 1. `mode` is the `platform_auth` setting: `default`, `on` or `off` |
| `urnet_platform_auth_checks_total` | counter | `outcome` | Connections to the platform by the result of their post-quantum server check. `verified` passed. Every other outcome is a failed check, and `unavailable` means that no proof came |
| `urnet_uptime_seconds` | gauge | | Provider uptime |
| `urnet_process_start_time_seconds` | gauge | | Unix time the current provider process started |
| `urnet_billable_bytes_total` | counter | `direction` | Observed billable bytes across proxies in this process |
| `urnet_billable_packets_total` | counter | `dir` | Billable IP packets across registered proxies by direction. Counts reset on restart |
| `urnet_bytes_total` | counter | `direction` | Observed bytes across proxies in this process |
| `urnet_clients_active` | gauge | | Active clients, all proxies |
| `urnet_connections_active` | gauge | | Active connections |
| `urnet_transport_frames_total` | counter | `mode`, `dir` | Payload frames carried by each platform transport mode (`h1`, `h1_websocket`, `h1_plus`, `h3`, `h3dns`, `h3dnspump`) per direction. The `h1` total is the sum of `h1_websocket` and `h1_plus`. Keepalives and speed or latency echoes are excluded, persisted across restarts |
| `urnet_transport_payload_bytes_total` | counter | `mode`, `dir` | Payload bytes carried by each platform transport mode, before framing, persisted across restarts. Split by carrier the same way as the frame counter |
| `urnet_transport_direct_h1_frames_total` | counter | `dir` | Payload frames carried by H1 for the direct identity only. In the default setting this is the fair comparison for H3, which then runs for that identity alone. Under `auto`, a number or `all`, proxies can run H3 too. `urnet_transport_frames_total{mode="h1"}` is every proxy identity together, persisted across restarts |
| `urnet_transport_direct_h1_payload_bytes_total` | counter | `dir` | Payload bytes carried by H1 for the direct identity only, persisted across restarts |
| `urnet_h3_up` | gauge | | H3 connections up now |
| `urnet_h3_connect_attempts_total` | counter | | H3 connect attempts, persisted across restarts |
| `urnet_h3_connects_total` | counter | | H3 connections that authenticated, persisted across restarts |
| `urnet_h3_connect_failures_total` | counter | | H3 connect attempts that failed, persisted across restarts |
| `urnet_h3_drops_total` | counter | | H3 connections that ended while still wanted. Switching `h3` or `h3_datagram` is not one, persisted across restarts |
| `urnet_h3_datagram_offered_total` | counter | | H3 connections that offered QUIC DATAGRAM, persisted across restarts |
| `urnet_h3_datagram_accepted_total` | counter | | H3 connections where the server accepted DATAGRAM. Offered without accepted means an old server, persisted across restarts |
| `urnet_h3_datagram_rx_messages_total` | counter | | Messages received over DATAGRAM, persisted across restarts |
| `urnet_h3_datagram_rx_bytes_total` | counter | | Bytes of messages received over DATAGRAM, persisted across restarts |
| `urnet_h3_datagram_rx_dropped_total` | counter | | Received DATAGRAM messages dropped because the receive route was full, persisted across restarts |
| `urnet_h3_datagram_rx_rejected_total` | counter | `reason` | DATAGRAMs refused by the datagram layer: `malformed`, `duplicate`, `checksum`, persisted across restarts |
| `urnet_h3_datagram_tx_messages_total` | counter | | Messages sent over DATAGRAM, persisted across restarts |
| `urnet_h3_datagram_tx_bytes_total` | counter | | Bytes of messages sent over DATAGRAM, persisted across restarts |
| `urnet_h3_datagram_tx_stream_messages_total` | counter | | Messages sent on the reliable stream of a connection that negotiated DATAGRAM, so the lane split is tx_messages against this, persisted across restarts |
| `urnet_h3_datagram_tx_errors_total` | counter | | DATAGRAM send errors, persisted across restarts |
| `urnet_h3_datagram_blackholes_total` | counter | | Connections whose datagram send was switched off because datagrams went out and none came back, persisted across restarts |
| `urnet_transport_pt_up` | gauge | `mode` | Packet-translation (`h3dns`, `h3dnspump`) transport connections up now |
| `urnet_transport_pt_connect_attempts_total` | counter | `mode` | Packet-translation transport connect attempts, persisted across restarts |
| `urnet_transport_pt_connects_total` | counter | `mode` | Packet-translation transport connections that authenticated, persisted across restarts |
| `urnet_transport_pt_connect_failures_total` | counter | `mode` | Packet-translation transport connect attempts that failed, persisted across restarts |
| `urnet_transport_pt_drops_total` | counter | `mode` | Packet-translation transport connections that ended while still wanted, persisted across restarts |
| `urnet_tls_handshake_cancel_total` | counter | `source`, `role`, `companion` | TLS handshakes cancelled before they completed. `source` is the transition that cancelled them: `parent_lifetime`, `session_retired`, `control_enqueue_rejected`, `epoch_retired` or `unknown`. `role` is `client` or `server` and `companion` is `true` or `false`. A wave of cancellations shows as a steep rise |
| `urnet_dualstack_mode` | gauge | `mode`, `reason` | Direct-identity platform transport mode, value always 1: `group` (v4 pin, v6 pin and standby) or `legacy` (single), with the decision reason |
| `urnet_dualstack_transport_state` | gauge | `transport`, `state` | Per-transport state: 1 for the state the transport is in (`ipv4`, `ipv6`, `standby`) |
| `urnet_dualstack_connect_attempts_total` | counter | `family`, `mode` | Platform connect attempts of the native identity's transports |
| `urnet_dualstack_connects_total` | counter | `family`, `mode` | Platform connects that authenticated |
| `urnet_dualstack_connect_failures_total` | counter | `family`, `mode` | Platform connect attempts that failed |
| `urnet_dualstack_drops_total` | counter | `family`, `mode`, `cause` | Sessions that ended on their own, by close cause |
| `urnet_dualstack_sessions_up` | gauge | `family` | Platform sessions up right now |
| `urnet_dualstack_connected_seconds_total` | counter | `family` | Seconds with at least one session up (overlapping carriers count once) |
| `urnet_dualstack_last_connect_timestamp_seconds` | gauge | `family` | Unix time of the last connect, 0 if none yet |
| `urnet_dualstack_last_drop_timestamp_seconds` | gauge | `family` | Unix time of the last session drop, 0 if none yet |
| `urnet_dualstack_family_mismatch_total` | counter | `family` | Pinned transports that connected over the other family; anything above 0 is a bug |
| `urnet_dualstack_session_lifetime_seconds` | histogram | `family` | Lifetime of ended sessions |
| `urnet_dualstack_pinned_down` | gauge | | 1 while no pinned transport is connected, after the first connect |
| `urnet_dualstack_pinned_down_events_total` | counter | | Times every pinned transport was down at once |
| `urnet_dualstack_pinned_down_seconds_total` | counter | | Seconds with no pinned transport connected |
| `urnet_dualstack_pinned_down_longest_seconds` | gauge | | Longest single stretch with no pinned transport connected |
| `urnet_dualstack_standby_active` | gauge | | 1 while the family-agnostic standby is dialing because no pinned transport is connected |
| `urnet_dualstack_standby_activations_total` | counter | | Times the standby started dialing |
| `urnet_dualstack_standby_active_seconds_total` | counter | | Seconds the standby has been dialing |
| `urnet_h1_max_message_bytes` | gauge | | Largest complete message read on any H1 transport (websocket or H1+); the read limit is 65535 |
| `urnet_h1plus_enabled` | gauge | | 1 while H1+ upgrades are allowed (`h1_plus`, default on) |
| `urnet_h1plus_attempts_total` | counter | | H1 dials that attempted the H1+ upgrade |
| `urnet_h1plus_accepted_total` | counter | | H1 dials the server upgraded to the custom H1+ carrier |
| `urnet_h1plus_websocket_selected_total` | counter | | H1 dials that ended on a plain websocket (a fallback, or H1+ off) |
| `urnet_h1plus_fallbacks_total` | counter | `reason` | H1+ upgrades that fell back to a websocket: `rejected`, `invalid`, `io`, `proxy` |
| `urnet_h1plus_handshake_failures_total` | counter | | H1+ upgrades that failed without falling back (TLS, authentication) |
| `urnet_h1plus_auth_failures_total` | counter | | H1+ upgrades answered 401 or 403 |
| `urnet_h1plus_handshake_seconds_total` | counter | | Time spent in H1+ handshakes, seconds |
| `urnet_h1plus_messages_total` | counter | | Messages carried on H1+ connections |
| `urnet_h1plus_bytes_total` | counter | | Message bytes carried on H1+ connections |
| `urnet_h1plus_rx_messages_total` | counter | | Messages read on H1+ connections, persisted across restarts. `urnet_h1plus_messages_total` is the write side |
| `urnet_h1plus_rx_bytes_total` | counter | | Message payload bytes read on H1+ connections, persisted across restarts. The framing is stripped on read, so this is the payload and not the wire bytes, unlike the write side |
| `urnet_h1plus_writes_total` | counter | | Physical writes on H1+ connections |
| `urnet_h1plus_flushes_total` | counter | | Batched flushes on H1+ connections |
| `urnet_h1plus_read_errors_total` | counter | | Read errors on H1+ connections |
| `urnet_h1plus_write_errors_total` | counter | | Write errors on H1+ connections |
| `urnet_proxy_pool_size` | gauge | `status` | Proxies by status: up, connecting, degraded, dead |
| `urnet_proxy_bytes_total` | counter | `proxy`, `direction` | Bytes per proxy, persisted across restarts |
| `urnet_proxy_billable_bytes_total` | counter | `proxy`, `direction` | Billable bytes per proxy, persisted across restarts |
| `urnet_proxy_clients` | gauge | `proxy` | Active clients per proxy. A proxy with no clients has no sample. |
| `urnet_proxy_session_age_seconds` | gauge | `proxy` | Length of the current client presence window per proxy. A proxy with no window has no sample. |
| `urnet_proxy_series_tracked` | gauge | | Proxies tracked for per-proxy series |
| `urnet_proxy_series_exported` | gauge | | Proxies that have their own `proxy` series. The rest are counted only in the totals. |
| `urnet_proxy_zero_earners` | gauge | | Tracked proxies with no billable bytes in the last 24 hours |
| `urnet_proxy_earnings_share` | gauge | `bottom` | Percent of recent billable bytes (decayed, half-life of two days) held by the lowest 10, 25 and 50 percent of tracked proxies |
| `urnet_proxies_known` | gauge | | Proxies in the provider's proxy state |
| `urnet_proxy_grades` | gauge | `tier` | Proxies by grade: A, B, C, D, F, pending or ungraded. Pending takes precedence over a previous grade. |
| `urnet_proxy_health` | gauge | `status` | Known proxies by live health. A proxy that is up only in the saved state is counted as `last_known_up` |
| `urnet_proxy_saved_unreached` | gauge | | Proxies that were up at startup and have not been reached by this process |
| `urnet_proxy_graded_recent` | gauge | | Proxies graded in the last hour |
| `urnet_proxy_graded_stale` | gauge | | Proxies with an older grade |
| `urnet_proxy_auth_failures` | gauge | | Auth failures summed over current proxies |
| `urnet_proxy_ipv6_transports` | gauge | - | Proxied identities that hold an extra IPv6 platform connection through their proxy |
| `urnet_proxy_ipv6_transport_changes_total` | counter | `change` | Starts and stops (`start`, `stop`) of that extra connection |
| `urnet_proxy_ipv6_proxies` | gauge | `state` | Online proxies by cached IPv6 capability result: `yes`, `no`, `unknown`, `not_probed_yet` |
| `urnet_proxy_ipv6_udp_proxies` | gauge | `state` | Online IPv6 proxies by cached UDP relay result: `yes`, `no`, `unknown` |
| `urnet_proxy_ipv6_probes_total` | counter | | Number of proxy IPv6 capability probes run |
| `urnet_proxy_udp_proxies` | gauge | `state` | Online proxies by cached UDP check result: `ok`, `no_relay`, `mismatch`, `unknown`, `unchecked` |
| `urnet_url_proxy_grades` | gauge | `tier` | URL-sourced proxies by grade: A, B, C, D or F. The URL cache does not store pending status. |
| `urnet_url_proxy_ungraded` | gauge | | URL-sourced proxies not yet graded |
| `urnet_client_ipv6_dials_total` | counter | `proxy`, `result` | Users' IPv6 connections through proxies, `ok` or `failed`. `proxy="capable"` is a proxy known to reach IPv6 and `other` is the rest. A refused connection, an expired TTL and a failed dial to the proxy are not counted. Persisted across restarts |
| `urnet_client_ipv6_would_refuse_total` | counter | `proxy` | IPv6 connections that the former per-proxy rule would have refused |
| `urnet_client_ipv6_rescued_total` | counter | `proxy` | Connections the former rule would have refused that connected |
| `urnet_contracts_total` | counter | `result` | Contract outcomes since start, persisted across restarts |
| `urnet_errors_total` | counter | `category` | Process-local error events. `transport` counts failed platform dials; `auth` counts failed provider authentication attempts; `worker` counts unexpected supervised loop exits; `control_socket` counts failed control socket starts. The reserved `ip`, `proxy` and `webrtc` categories have no producers here. |
| `urnet_auth_outcomes_total` | counter | `result` | Provider authentication calls by `ok`, `rejected`, `rate_limited` or `error`. Reused identities count as `ok`; retries are counted separately. |
| `urnet_doh_failures_total` | counter | | DNS-over-HTTPS failures, persisted across restarts |
| `urnet_doh_plain_dns_fallback_total` | counter | | Names resolved by plain DNS because no DoH server responded, persisted across restarts. A rising value means the network blocks secure DNS |
| `urnet_sessions_pqe` | gauge | | Active post-quantum sessions |
| `urnet_sessions_classical` | gauge | | Active classical sessions |
| `urnet_peers_tls_only` | gauge | | Served peers with no verified end to end session now (TLS only), including idle peers and unfinished handshakes. A peer that sends plaintext beside a verified session is not counted |
| `urnet_peers_tls_only_total` | counter | | Finished peer visits without a verified end to end session since start. A returning peer counts again |
| `urnet_sessions_opened_total` | counter | `encryption` | Sessions opened, lifetime |
| `urnet_sessions_opened_recent` | gauge | `window`, `encryption` | Sessions opened in the last hour, day, or week |
| `urnet_lifetime_sessions_total` | counter | `encryption` | Sessions, persisted across restarts |
| `urnet_lifetime_peers_tls_only_total` | counter | | Finished peer visits without a verified end to end session, persisted across restarts. `urnet_peers_tls_only_total` counts since start. A peer is counted when it leaves |
| `urnet_lifetime_contracts_total` | counter | `result` | Contract outcomes, persisted across restarts |
| `urnet_lifetime_proxies_total` | counter | `event` | Proxy recoveries and losses, persisted across restarts |
| `urnet_lifetime_billable_bytes_total` | counter | | Billable bytes, persisted across restarts |
| `urnet_lifetime_errors_total` | counter | `category` | Errors, persisted across restarts |
| `urnet_hotswap_outcomes_total` | counter | `reason` | HotSwap attempt outcomes |
| `urnet_control_commands_total` | counter | `cmd` | Control socket commands, persisted across restarts |
| `urnet_startup_clean_shutdown` | gauge | | 1 if the previous run shut down cleanly |
| `urnet_startup_restarted` | gauge | | 1 if the previous run did not shut down cleanly |
| `urnet_startup_upgraded` | gauge | | 1 if the version changed since the previous run |
| `urnet_startup_previous_version` | gauge | `version` | Always 1; the version before the last upgrade |
| `urnet_pressure_score` | gauge | | Resource pressure, 0 (fine) to 1 (emergency) |
| `urnet_mem_heap_bytes` | gauge | | Go heap in use |
| `urnet_mem_sys_bytes` | gauge | | Memory obtained from the OS |
| `urnet_mem_limit_bytes` | gauge | | The Go memory limit in effect |
| `urnet_rss_bytes` | gauge | | Resident set size (Linux) |
| `urnet_cpu_seconds_total` | counter | | CPU time the provider process has used, user plus system (not on Windows) |
| `urnet_open_fds` | gauge | | Open file descriptors (Linux) |
| `urnet_fd_limit` | gauge | | File descriptor limit (Linux) |
| `urnet_restart_reason` | gauge | `reason` | Value 1 for the reason the current process started; absent for other reasons |
| `urnet_gc_cycles_total` | counter | | Garbage collection cycles |
| `urnet_gc_gogc` | gauge | | GOGC value currently in force |
| `urnet_gc_tightening` | gauge | | 1 while the GC governor holds GOGC below its baseline |
| `urnet_gc_cpu_fraction` | gauge | | Share of CPU spent in GC over the last window; absent until a window completes |
| `urnet_conntrack_used_ratio` | gauge | | `nf_conntrack_count` over `nf_conntrack_max` (Linux, when conntrack is loaded). Overflow drops packets silently |
| `urnet_tcp_time_wait` | gauge | | TCP sockets in TIME_WAIT (Linux) |
| `urnet_tcp_orphans` | gauge | | Orphaned TCP sockets (Linux) |
| `urnet_goroutines` | gauge | | Goroutines |
| `urnet_pool_latency_ms` | gauge | | Message pool average latency |
| `urnet_p2p_forged_source_drops_total` | counter | `kind` | Frames dropped on a direct peer-to-peer lane that named the platform (`platform`) or this client (`self`), not persisted across restarts. See [Peer-to-peer source checks](#peer-to-peer-source-checks) |
| `urnet_p2p_source_mismatch_total` | counter | `mode`, `outcome` | Frames on a lane bound to one peer that named a different source, by mode and outcome (`decoded`, `rejected`, `dropped`), not persisted across restarts. See [Peer-to-peer source checks](#peer-to-peer-source-checks) |
| `urnet_loop_restarts_total` | counter | `loop` | Times a supervised background loop ended unexpectedly and was restarted, persisted across restarts |
| `urnet_loop_up` | gauge | `loop` | 1 while a supervised loop is running, 0 while it is stopped or backing off |
| `urnet_transfer_window_blocked_total` | counter | | Waits of a send sequence for send window space |
| `urnet_transfer_window_blocked_seconds_total` | counter | `limit` | Time send sequences waited for window space, by which limit was full. `own` is this provider's send window, `peer` is a smaller window the peer advertised, which applies for 30 seconds after the peer last held data out of order |
| `urnet_transfer_window_growth_bytes` | gauge | | Bytes send sequences hold now above their configured windows. Always 0 while `send-window-growth` is off |
| `urnet_transfer_peer_window_bytes` | histogram | | Receive window the peer advertises, sampled once a second from each send sequence with data outstanding. A sequence is one sample a second, so this counts busy sequence seconds, not peers |
| `urnet_transfer_peer_window_unadvertised_total` | counter | | The same samples for peers that never advertised a window |
| `urnet_transfer_min_rtt_seconds` | histogram | | Minimum round trip of the same samples. A window of W bytes carries at most W divided by this per second |

## Transports in the live traffic reply

The provider's `traffic` reply carries a `transports` block beside the byte totals. Each kind has `bytes_tx`, `bytes_rx`, `frames_tx`, `frames_rx` and `up`, where `up` is the number of that kind's connections open now. The counters are cumulative like the byte totals, so a reader takes the difference of two readings to get a window.

The kinds are `h1_websocket`, `h1_plus`, `h3`, `dns` and `dns_pump`. H1 is split into its two carriers, so a plain websocket and the authenticated framed upgrade appear as separate segments. The two H1 kinds are always present, and a provider with H1+ off reports zero for `h1_plus`. A kind the provider never ran is left out instead of sent as zeros.

A provider that predates the block sends no `transports` at all. A reader then hides the transport view, the same way it hides the direction pages.

## Platform API route metrics

A route is the kind of dial that carried a request to the platform API. The label values are fixed: `normal`, `fragment`, `reorder`, `fragment_reorder`, `fragment_segment`, `alt_h3`, `alt_whodis`, `extender`, `vless`, `dns`, `dnspump` and `other`. `egress` is `direct` or `proxy`. A series appears after its route is first tried.

| Metric | Type | Labels | Meaning |
|---|---|---|---|
| `urnet_api_route_requests_total` | counter | `route`, `egress`, `outcome` | Attempts. `ok` means an answer of any HTTP status came back. `error` means it did not. `canceled` means the provider stopped the attempt, for example because another route answered first |
| `urnet_api_route_payload_bytes_total` | counter | `route`, `egress`, `dir` | Bytes of answered requests. `tx` is the declared length of the request body: it is 0 when the length is unknown, and the full length when the server stopped the upload early. `rx` is the response body read. Headers, handshakes and failed attempts are not counted |
| `urnet_api_route_latency_seconds` | histogram | `route`, `egress` | Time from the start of an attempt to the end of its answer. Only answered attempts count |

With `platform_auth on`, a checked host is never tried on `alt_h3` or `alt_whodis`. One request can be tried on more than one route, so the attempts are more than the requests. A route that loses most races shows a latency of only the races it won. The platform carriers (H1, H3 and the DNS carriers) are counted by `urnet_transport_*`, not here.

```
sum by (route) (rate(urnet_api_route_requests_total{outcome="ok"}[15m]))
sum by (route) (rate(urnet_api_route_latency_seconds_sum[1h])) / sum by (route) (rate(urnet_api_route_latency_seconds_count[1h]))
```

## Extender carrier metrics

An extender host exports one series per carrier (`tcp-443`, `udp-443`, `udp-4053`, `udp-53`).

| Metric | Type | Labels | Meaning |
|---|---|---|---|
| `urnet_extender_carrier_requests_total` | counter | `carrier`, `outcome` | Requests by carrier, `outcome` is `served` or `refused`, cumulative since the provider started |
| `urnet_extender_carrier_refused_total` | counter | `carrier`, `stage` | Refusals by carrier and the stage that refused them |
| `urnet_extender_carrier_bytes_total` | counter | `carrier`, `direction`, `family` | Bytes this extender relayed by carrier, direction and family (`v4`, `v6`). `direction="ingress"` is from clients and `egress` is to clients. These are relayed bytes, not earnings: the network credits contracts |
| `urnet_extender_carrier_connections` | gauge | `carrier`, `family` | Connections this extender is relaying now by carrier and family (`v4`, `v6`) |
| `urnet_extender_service_bytes_total` | counter | `service`, `carrier`, `direction` | Every byte the extender moved, by the service that used it. See the lists below |
| `urnet_extender_all_bytes_total` | counter | `direction` | Everything the extender moved: the sum of `urnet_extender_service_bytes_total` |
| `urnet_extender_dns53_state` | gauge | `state` | DNS port 53 state: bound, disabled, address_in_use, permission_denied, unknown, not_requested, pending |
| `urnet_gossip_dial_attempts_total` | counter | `mesh` | Extender gossip peering dial attempts |

`urnet_extender_service_bytes_total` counts live, while the bytes move. `direction="ingress"` is received by this host and `egress` is sent by it, on every connection.

`service` is one of:

- `forward`: client traffic relayed to the platform.
- `gossip` and `feed`: the extender directory.
- `probe`: checks that the extender can be reached.
- `proxy`: the web site served to visitors who are not clients. `splice` is a borrowed site passed through unread. `nlayer` is reserved and stays 0.
- `dns`: name lookups the extender makes itself.
- `other`: handshakes, refused connections, and the QUIC and DNS overhead on the udp carriers.

`carrier` is one of the five carriers, or `outbound` for the connections the extender opens itself, for example to the platform or to a gossip peer. Relayed traffic appears once on the client side and once under `outbound`, so `forward` is about twice `urnet_extender_carrier_bytes_total`. That counter keeps its meaning: client side relayed bytes only.

What the counts leave out:

- TCP, UDP and IP headers. A network interface counter is therefore higher.
- The ICE, DTLS and SCTP bytes under the webrtc carrier. Only its data channel is counted.
- TCP connections refused before a byte is read.
- The provider's own traffic outside the extender, such as proxied client traffic and platform API calls.

On the udp carriers a service gets its stream payload and `other` gets the rest of the datagrams. On `tcp-443` the TLS overhead is part of the service.

These counts are not earnings. The network credits contracts, and the provider cannot see which relayed bytes belong to one.

| `urnet_gossip_dial_failures_total` | counter | `class` | Failed outgoing gossip peering calls by error class (`timeout`, `refused`, `canceled`, `backoff`, `no_addrs`, `gated`, `other`) |
| `urnet_proxy_udp_proxies` | gauge | `state` | Online proxies by UDP relay coverage state: ok, no-relay, exit-mismatch, unknown |

`urnet_client_limit_closes_total` counts platform connection closes caused by the client limit, including closes for superseded declarations.

`urnet_client_limit_held_clients` counts live clients with an active hold. `urnet_client_limit_hold_remaining_seconds` is the longest remaining live hold, or zero when none are active. Persisted holds for clients that are not currently registered are excluded.

`urnet_proxy_udp_circuit{state}` counts live proxy slots whose UDP circuit is `ok`, `failed`, or `unchecked`. It does not include the direct slot.

The process-local `urnet_h3_connect_failure_detail_total` counter breaks H3,
WhoDis and DNS pump connection failures down by `mode`, `stage` and `reason`.
Stages are `setup`, `resolve`, `dial` and `auth`. The dial stage includes socket
setup, translation and QUIC. With early QUIC dialing, auth can also include a
handshake failure. Reasons are `timeout`, `canceled` and `other`. The counter
uses the same exclusions as the existing connect failure count. It resets when
the process restarts and does not contain addresses or error messages.

## Vitals metrics

The provider exports its latest vitals sample as `urnet_vitals_heap_fraction`, `urnet_vitals_load`, `urnet_vitals_proxies` and `urnet_vitals_sample_timestamp_seconds`. Use the timestamp to tell a fresh sample from an old one.
