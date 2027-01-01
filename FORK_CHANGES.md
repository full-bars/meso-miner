# URNetwork 3.23-fix Fork — Custom Changes

This document tracks all modifications made to the upstream URNetwork v3.23 codebase in this fork. Use this as a reference when rebasing to newer upstream versions.

**Fork Based On**: urnetwork/connect v3.23  
**Repository**: github.com/full-bars/meso-miner  
**Latest published release**: v2026.12.23-1132313380-meso (see [release notes](releases/v2026.12.23-1132313380-meso.md))

## Platform post-quantum server check (2026-12-31)

- Connections to the platform's api and connect hosts under `bringyour.com` and `ur.network` ask for a proof signed by a server key that the pinned ML-DSA-87 roots certified, bound to the TLS exporter (`platform_auth*.go`, `protocol/platform_auth.go`). It is added beside the WebPKI check.
- The provider setting `platform_auth` is `default` (log only), `on` (refuse) or `off` (`provider/platform_auth.go`). `default` stays log only even when a later release string enables refusal in the library.
- Keep the protocol format and the golden vectors compatible in a sync. The key-history and extender-directory signature checks are not in this tree. See `PLATFORM-AUTH.md`.

---

## Connection region, relay recovery and request retries (2026-12-31)

- `connection_region` (`cn`, `ir`, `kz`, `ru`, off by default) looks up the platform's names over DoH only, with no plain DNS fallback (`provider/connection_region.go`). An unreadable value never reads as off.
- `connection_recovery` (off by default) lets sign-in and API requests use an extender relay when the direct connection fails (`provider/connection_recovery.go`). Platform transports, proxy slots and the extender activation never use it.
- Every retry of an API request reads its own copy of the body, and a DoH lookup leaves the cache lifetime when it ends.

---

## Root runs its own copy of urnet-tools (2026-12-31)

- `/usr/local/bin/urnet-tools`, `urtop` and `urlogs` are launchers. Root runs `/usr/local/libexec/urnetwork/urnet-tools`, and the account runs the copy in its install directory (`internal/urnettools/root_tool_unix.go`).
- A root update writes the account's files with the account's rights. See `docs/root-safety.md`.

---

## Every byte the extender moves is counted (2026-12-31)

- `extender/extender_byte_count.go` counts bytes per service and carrier while they move, on client connections and on the connections the extender opens itself (`outbound`). The relay and carrier counters keep their meaning. Keep the two apart in a sync.
- A tcp connection starts as `other` and moves to its service when the header is read. On the udp carriers the socket is counted, a stream gives its payload to its service, and the rest is `other`. The socket wrapper must keep the batch read and out-of-band methods, or quic-go bypasses the count.
- `ConnectSettings.ConnWrapper` (`net.go`) wraps every connection the settings dial. The gossip role uses it to count the peers it dials (`provider/extender_discovery.go`).
- `provider/extender_service_bytes.go` exports `urnet_extender_service_bytes_total` and `urnet_extender_all_bytes_total`. `extender_bytes_tally.json` keeps the lifetime figures in `services`.
- No billable figure is derived from these bytes. The network credits contracts, which the extender cannot see.

---

## Proxy doctor held-proxy tests (2026-12-30)

- `urnet-tools proxy doctor` tests held proxies (held by a cap or by the client limit) through the proxy itself: TCP connect, SOCKS5 handshake and auth, DNS through the proxy, and three small HTTP GETs with timing, about 3 KB per tested proxy. 20 or fewer held proxies are all tested; more are sampled at random across sources (10 percent, at least 20 and at most 50), and `--test-all` tests every held proxy. The report says which step failed and how many were tested (new files `internal/urnettools/proxy_doctor_probe.go` and `proxy_doctor_probe_test.go`).

## `urnet-tools top` fixes and WebRTC traffic counts (2026-12-29)

- A shared heat map tile shows live proxies first. `dropped` wins when it is at least as common as `up`, and `dead` shows only when every member is dead (`proxyTileTally` in `top_heatmap_tile.go`). Keep this rule in a sync.
- A proxy held by the client limit has its own cell state, `ProxyCellHeld`, and is counted once (`proxy_cells.go`).
- WebRTC is the fifth extender carrier in the counters, the metrics and the saved lifetime tally. A peer with no readable address is counted as family `unknown` (`extender/extender_carrier_count.go`).
- Cut lines in the Extender box show in full on hover, the box scrolls, and the Bytes page shows the full extender status (`top_extender_view.go`).

---

## WebRTC carrier, private extenders, carrier switches, encryption table and DNS defaults (2026-12-29)

- The extender can be reached over a webrtc carrier with no public inbound address. It is on by default on the direct slot only. `URNETWORK_EXTENDER_WEBRTC=off` turns it off. One extender answers at most 64 sessions, 8 per source (`net_extender_webrtc*.go`).
- Private extender mode and a direct slot override use shared secrets in 0600 state files (`urnet-tools extender secrets` and `extender private`). An invalid override fails closed.
- Each socket carrier has its own switch (`extender_tcp443`, `extender_udp443`, `extender_udp4053`, `extender_udp53`), all on by default.
- `urnet-tools status` and `top` show post-quantum, classical and TLS only figures. Proxy counts in status, logs and metrics leave out the direct connection.
- Default DoH servers are Cloudflare, Quad9 unfiltered and DNS.SB (`net_http_doh.go`). Server response times are kept in `.doh_speeds`.
- See CHANGELOG.md for the full list and `docs/Extender.md` for the extender.

---

## Retention telemetry log and ack event (2026-12-28)

- A retained item acknowledged before its ack timeout no longer emits `retain_ack` with a negative held time. The event fires only when the item outlived the ack timeout, with a positive `held`.
- Retention rows (`RETAIN`) go to `proxy_retention.log` beside `proxy_health.log`, rotated at 20 MB to `.1`. `proxy_health.log` keeps only proxy health transitions.

## Quiet log level and backend health summary (2026-12-27)

**Purpose**: Cut the log volume of a large proxy pool without losing the facts that the per-request lines carried. Opt-in, never the default. The `[health][backend]` warning and recovery lines show at both levels, coalesced to at most one of each every 5 minutes at `normal`. The summary is `quiet` only.

**Files Modified**: `log_quiet.go` and `backend_health.go` (new), `net_http.go`, `transfer_contract_manager.go`, `transfer.go`, `message_pool.go`, `proxy_health.go`, `provider/log_level.go` (new), `provider/main.go`, `provider/control_socket.go`, `provider/control_state.go`, `internal/urnettools`.

**Sync notes**: keep the `QuietLog()` gates around the hidden lines, keep `noteBackendRequest` at the end of `httpSerial` and `HttpParallel`, and never gate an error or state change line.

---

## Send window and the peer's advertisement (2026-12-23)

- After a peer holds data out of order, a send sequence stays within the receive window that peer advertises, for 30 seconds. The decoder for acks now reads that field. Before, it was dropped.
- `/metrics` reports time blocked on the window, peer advertised windows and minimum round trips.
- `send-window-growth` (off by default, beta) lets a window grow on long fast paths, from one 32 MiB budget. This is the fork's own rule with no pacing, and differs from upstream's window layer.
- `send-window-peer-limit` (on by default) is the off switch for the peer clamp. Applied live by `SetSendWindowPeerLimit`.
- The hold start stores monotonic elapsed time from a process start value, so a wall clock step cannot extend the 30 second hold.
- A window update repeats the latest ack with the tag cleared; only a tagged selective ack starts the hold, so a repeated ack cannot extend it.
- The limit is at least one byte, so a peer that advertises zero cannot block an empty queue under retained-byte accounting.
- Growth is held by a memory target below 64 MiB, which is what the Configuration row now says.

---

## Recovery of removed clients (2026-12-27)

- A running slot recovers a client removed on the platform without a restart (`provider/identity_recovery.go`). It renews the same ID first, asks twice before it replaces a saved login, and paces replacements across restarts.
- `identity-self-heal off` disables replacement. Keep any doubt on the side of the saved login in a sync.

---

## Receive hold limits and full-contract nack refusal (2026-12-23)

**Purpose**: Keep receive holds bounded on retained memory without shrinking the message window, and refuse a nack that names a full open contract.

**Files changed**: `transfer.go`, `transfer_queue.go`, `frame_protobuf.go`, `transfer_queue_byte_accounting_test.go`, `transfer_receive_hold_memory_test.go`. **Files added**: `transfer_receive_hold_memory_test.go`, `transfer_receive_hold_limit_test.go`, `transfer_receive_nack_contract_test.go`.

**Behavior**:
- Message bytes in the out-of-order hold stay under `ReceiveQueueMaxByteCount`. Retained bytes have their own ceiling of the larger of 16 times that value and 16 MiB, so a small hold still carries small packs through loss and reordering.
- The retained charge includes the wire buffer root, decoded frame records (96 bytes each), frame copies, the contract frame record and copy, and the fixed item overhead.
- A Pack with more than 64 frames is refused at decode.
- A nack that names an open contract with no room is refused instead of accepted without a debit.

**How to Identify in New Upstream**: search for `receiveHoldRetainedByteCountMultiplier`, `receiveHoldFrameRecordByteCount`, `maxDecodePackFrames` and `CanAddWithinByteCounts`.

---

## Local plain HTTP refusal is no dial verdict (2026-12-23)

**Purpose**: A refused plain dial sent no packet, so it must not hold or remove a healthy extender.

**Files changed**: `net_http.go`, `net_http_plain_dial_test.go`. **Files added**: none.

**Behavior**:
- `clientDialer.Update` records no success or failure when the complete error is a local plain HTTP refusal (or a full carrier memory budget). A joined hard failure still counts.
- A wrapped or joined refusal is neutral; the first test covers both.

**How to Identify in New Upstream**: `Update` in `net_http.go` calls `flattenHttpRequestCauses` and skips `errPlainHttpRefused`.

---

## Streaming POST uses the caller strategy (2026-12-23)

**Purpose**: The streaming upload sent its body and token from the host, past a SOCKS proxy or extender, because it used default settings.

**Files changed**: `net_http.go`. **Files added**: `net_http_stream_dial_test.go`.

**Behavior**:
- `HttpPostStreamWithStrategyRaw` takes the caller's client strategy.
- A replayable body, including an open file, follows the strategy route selection like a keyed POST.
- A one-shot stream uses the strategy's settings dial path and refuses a redirect that leaves https.
- The one-shot transport lives for the one request, so it keeps no idle connection.
- Tests cover a strings reader, an open file and a non-replayable reader through a SOCKS proxy.

**How to Identify in New Upstream**: the streaming POST in `net_http.go` takes `clientStrategy` and calls `httpSerial` for replayable bodies.

---

## Plain HTTP stays on the proxy (2026-12-23)

**Purpose**: Keep a provider behind a SOCKS proxy from reaching a server from the host's own address, and keep the token out of clear text.

**Files changed**: `net_http.go`, `net_http_redirect.go`, `net_http_smart_dialer.go`, `net_extender.go`. **Files added**: `net_http_plain_dial_test.go`.

**Behavior**:
- A normal route sends plain HTTP and `ws://` through `ConnectSettings.DialContext` (the proxy or a supplied dialer).
- Extender and VLESS routes refuse plain HTTP and `ws://`.
- A redirect from `https` to `http` is returned to the caller and not followed.

**How to Identify in New Upstream**: search for `apiCheckRedirect` and `refusePlainDial`. Upstream sets the plain dial on its clients; the redirect rule and the refusal are ours.

---

## DoH refuses an https to http redirect (2026-12-23)

**Purpose**: A DoH server that redirected to plain HTTP could send the DNS query in clear text.

**Files changed**: `net_http_doh.go`. **Files added**: `net_http_doh_redirect_test.go`.

**Behavior**:
- The DoH http client uses `apiCheckRedirect`, so an `https` to `http` redirect is returned to the caller and not followed.

**How to Identify in New Upstream**: `CheckRedirect: apiCheckRedirect` in `httpClientWithDialerCounts`.

---

## Ended TCP flows and removed proxies are released, other fixes (2026-12-23)

**Purpose**: Release memory that stayed after a TCP flow ended or a proxy left the pool.

**Files changed**: `ip.go`, `provider/main.go`, `provider/proxy_reload.go`, `provider/proxy_scout.go`, `transport_sessions.go`. **Files added**: `provider/proxy_identity_prune.go`.

**Behavior**:
- An ending TCP flow is canceled before it wakes its acknowledgement sender and socket reader.
- The health heartbeat drops the source tag and the H3 launch record of each proxy that is neither wanted nor registered. A launch registers a proxy before it tags it.
- The same day's changes also judge contract deadlines on measured platform time, ask named DNS-over-HTTPS resolvers first, discard unused extender proofs, count returns discarded by full pool shards and refresh the blocklists (see CHANGELOG.md).

**How to Identify in New Upstream**: search for `pruneProxyIdentityStores` and for the `self.cancel()` at the start of the deferred cleanup in the TCP sequence.

---

## TCP NAT, ICE candidate and TLS hello fixes (2026-12-22)

**Files changed**: `ip.go`, `transport_p2p_webrtc.go`, `transport_p2p_webrtc_candidate.go`, `net.go`, `net_tls_hello.go`, `net_tls_hello_gate.go`.

**Behavior**:
- The NAT compares TCP sequence numbers as serial numbers, so a flow survives the 2^32 wrap, and it answers a keepalive (the empty segment one behind the next sequence).
- A peer's ICE candidates must be public addresses of another host unless the peer is on the same network (`ProvideMode_Network`, trust bounded at 1024 peers).
- The Chrome TLS hello is the default for the library too: an empty setting and an unset gate select it, and `go` turns it off.

**How to Identify in New Upstream**: `remoteIceCandidateAllowed`, `trustNetworkPeer`, `keepAliveAck`, `TlsClientHelloFingerprintChrome` in `DefaultConnectSettings`.

---

## Faster retained-item scan, smaller flow queues, orphan file cleanup (2026-12-22)

**Purpose**: Raise download speed, lower per-flow memory and free disk space.

**Files changed**: `transfer.go`, `ip.go`, `provider/extender_activation.go`, `provider/main.go`. **Files added**: `ip_flow_queue.go`, `provider/extender_directory_orphans.go`, `provider/extender_directory_lock_unix.go`, `provider/extender_directory_lock_windows.go`.

**Behavior**:
- The send loop scans the resend queue for expired retained items only when one can be due (`nextRetainScan`).
- The per-flow TCP and UDP queues start at 8 items and grow once to the configured size.
- At start, the provider removes `extender_directory.json.<digits>.tmp` files that are at least one hour old and have no writer lock.

**How to Identify in New Upstream**: search for `dropExpiredRetained`, `flowQueue` and `sweepExtenderDirectoryOrphans`.

---

## Linux system service, diagnostics history and flow limits (2026-12-15)

- The Linux installer can set up a system service that runs as the user and binds TCP 443 with `CAP_NET_BIND_SERVICE`. Root path units let that user start, stop, restart, update and uninstall without `sudo`.
- The provider keeps 24 hours of vitals in append-only segment files (`provider/vitals.go`). `urnet-tools diag` is light by default, `--profile` takes the deep capture and `--share` writes a redacted archive. See `docs/Diagnostics.md`.
- The per-source TCP and UDP flow limit is enforced when a new flow is admitted (`ip.go`). The least recently used flow of that source is retired.

---

## December 2026 provider upstream batch (extender B5, SMTP/CFAA, data-path, DNS/API, installer)

**Purpose**: Port the December 2026 provider-relevant upstream connect/sdk fixes and wire the native provider B5 extender probe attestor and reporter lifecycle, while hardening installer temporary-space checks and selective binary extraction.

**Files changed**: `extender/`, `net_extender_*`, `provider/extender_*`, `provider/main.go`, `protocol/extender.*`, `ip_smtp_*`, `ip.go`, `ip_security*`, `security/`, `ip_nat_flow_stats.go`, `ip_icmp.go`, `transfer.go`, `transfer_contract_manager.go`, `transfer_encrypt.go`, `transfer_stream_manager.go`, `memory_budget.go`, `transport.go`, `transport_pt.go`, `transport_pt_queue.go`, `transport_family.go`, `platform_transport_budget.go`, `net_http.go`, `net_http_doh*.go`, `platform_clock.go`, `api.go`, `id.go`, `control_family_interfaces_*.go`, `control_family_rib_*.go`, `scripts/Provider_Install_*`, and `docs/IP_SECURITY.md`.

**Behavior**:
- **Receive window root floor:** the advertised receive window follows the RX budget root share through `AdvertisedReceiveWindowRootFloorByteCount`, and idle ACK workers re-advertise on a total budget change.
- **Forward sequence cap and always-use-extenders option:** `ForwardBufferSettings.MaxSequenceCount` defaults to the RAM-scaled peer-slot limit (4096 to 32768; 40 on the low-memory tier) and bounds live forward sequences with idle reclaim and bounded waiting. `ClientStrategy.SetAlwaysUseExtenders(true)` restricts strategy dials to extenders and exposes `ExtenderUnreachableMonitor`. Spoof resources and the country table build on first use.
- **Extender B5 attestor and vouch:** Native providers run one process-lifetime `ExtenderNetworkClient` over shared `extender_directory.json`, attach direct and proxied slots under their own Ed25519 keys and live JWTs without mixing paths, gate `ServeProbePeers` before attachment and after shutdown, retain vouched probe peers only on room eviction, and clear gated records via `ForgetGatedRecords`.
- **SMTP and CFAA safety:** Providers limit each authenticated remote client to 60 SMTP submission connections per rolling hour across ports 465, 587, 2465, 2525, 2587, and 3535 (1,024-owner and 1,024-flow tables). `CfaaReputationExemptAddrs` and `security/main.go` subtract well-known exempt endpoints from generated reputation feeds.
- **Data-path, NAT, and low-memory safety:** NAT send shards hand packets to flows non-blockingly (`flowHandoffTimeout = 0`) with `LocalUserNatFlowStats`; control and server-role send sequences retire after 120s idle (nonzero logical data lanes use the same class when present); contract close reports bound concurrency (8 below 64 MiB), use lightweight queue records, never block callers, and hold `CreateContract` at 2x share; `SetMemoryBudget <= 32 MiB` applies low-tier caps; and `MaxSessionCount` retires the least recently active idle unreferenced session.
- **DNS, API, and carrier budgets:** `ww.dev.` decodes beside `ur.xyz.`; `HttpMaxConnsPerHost` defaults to 2; `DohCache.Close()` releases held dial owners and caches server lists; `platform_clock.go` measures HTTP Date clock; Linux/Android interface reads use one address dump; `SecurityPolicyStatsSettings` caps tracked destinations; and carrier budgets claim only when dialing.
- **Installers:** All five OS installers check `TMPDIR`/`TEMP` free space (1 GiB advisory and measured archive size) and extract only the host binary into a private work directory cleaned on exit.

**How to Identify in New Upstream**: Search for `extenderProbeManager`, `CfaaReputationExemptAddrs`, `LocalUserNatFlowStats`, `MemoryLowTierCount`, `WhodisDnsTld`, `SetPlatformClock`, and `prepare_release`.

---

## `provider` command on PATH across all installers

**Purpose**: Docs and release tarballs call the binary `provider`, while installer setups exposed only `urnetwork` on PATH.

**Files changed**: `scripts/Provider_Install_Linux.sh`, `scripts/Provider_Install_Mac.sh`, `scripts/Provider_Install_FreeBSD.sh`, `scripts/Provider_Install_OpenBSD.sh`, `scripts/Provider_Install_Win32.ps1`, `scripts/Provider_Uninstall_Win32.ps1`, `internal/urnettools/tool_path_unix.go`, `scripts/test_provider_link_{mac,freebsd,openbsd}.sh`, `scripts/test_provider_install.sh`, `scripts/test_uninstall_windows_guard.py`.

**Behavior**: Each installer exposes `provider` on PATH alongside `urnetwork` (a symlink on Unix, a `provider.cmd` shim on Windows) without replacing any existing real `provider` file, and uninstall removes only links or shims owned by the install.

---



## urtop heatmap dot motion and onset flashes

**Purpose**: Static heatmap cells made it hard to spot which proxies were actively carrying traffic or just woke up. Busy up cells now breathe with throughput and flash briefly on traffic onset, with a menu setting to tune or disable motion.

**Files changed**: `internal/urnettools/top_heatmap_motion.go` (new), `internal/urnettools/top_heatmap.go`, `internal/urnettools/top_heatmap_aurora.go`, `internal/urnettools/top_heatmap_locality.go`, `internal/urnettools/top_heatmap_blocks.go`, `internal/urnettools/top_heatmap_timeline.go`, `internal/urnettools/top_menu.go`, `internal/urnettools/top_settings.go`, `internal/urnettools/top_model.go`, `internal/urnettools/top_view.go`, `internal/urnettools/top_run.go`.

**Tests changed**: `internal/urnettools/top_heatmap_motion_test.go` (new), `internal/urnettools/top_glow_test.go`, `internal/urnettools/top_heatmap_test.go`, `internal/urnettools/top_test.go`, and the menu and motion goldens under `internal/urnettools/testdata/`.

**Behavior**:
- **Breathing pulse.** In `pulse` mode (default), busy up cells breathe in brightness. Higher buckets pulse faster and deeper, while each proxy keeps its own phase. Idle and non-up cells stay still. Grouped or packed cells use the group's highest bucket and its first member's phase.
- **Onset flash and strobe guard.** An up proxy flashes white for 350 ms when it goes from idle to active or jumps by at least three buckets, subject to a two-second per-proxy cooldown. If more than a quarter of visible up cells would flash in one frame, all flashes are skipped for that frame.
- **Settings and themes.** The `m` menu adds `Dot motion` (`proxy.motion` in `top.conf`: `off`, `flash`, `pulse`, default `pulse`). `off` produces byte-identical rendering. `mono` and `ASCII` use bold and dim for breathing and reverse video for flashes. `Sonar` stays unchanged.
- **Shared redraw ticker.** One 150 ms ticker in `top_run.go` serves both Sonar and heatmap motion. It stops when neither Sonar nor active motion needs a redraw.

**How to Identify in New Upstream**: Search for `proxyMotionLevel`, `applyProxyMotionStyle`, `wantMotionTick` and `proxy.motion`.

---

## Control socket keeps retrying the bind and rebinds a dead socket

**Purpose**: A restart can start the new provider while the old process still holds the control socket. The new provider then ran with no control socket until its next restart. When the old process exited, it could leave a socket file with nothing listening on it, and `urnet-tools` could not reach the provider. The provider now binds the socket again on its own.

**Files changed**: `provider/control_socket.go`, `provider/pending_overrides.go`, `provider/main.go`.

**Tests changed**: `provider/control_socket_rebind_test.go` (new), `provider/control_socket_test.go`, `provider/control_listen_window_test.go` (new).

**Behavior**:
- **Retry while another process holds the socket.** When the path has a live listener, the provider tries again every second. It logs the first failure, then one more line about every 60 attempts. It never takes a socket from a live holder.
- **Bind when the holder lets go.** After a later bind, the provider merges the override queue before it accepts socket changes, the same order as the startup bind. Commands sent while no socket answered apply at that point, without waiting for the next restart.
- **Check every 30 seconds.** A bound socket is dialed every 30 seconds. If it does not answer, or its file is gone, the provider binds again.
- **Leave a socket it does not own alone.** Closing an old listener leaves the path alone, so a socket that another process bound there in the meantime stays in place.
- **Stale files are still removed.** A file left by a killed process, with nothing listening on it, is removed at bind.
- **Other start errors still stop the start.** At start, a bind error other than a live listener is returned to the caller, for example when the home directory is missing. After start, the same error is retried.

**How to Identify in New Upstream**: Search for `controlSocketBinder`, `newControlSocketBinder` and `startControlSocketHooked`.

---

## urtop Now panel with rate and bytes blocks, and a Bytes page

**Purpose**: The Now panel listed rates, lifetime totals and moved bytes as separate rows. An operator had to read several lines to compare a rate with a total. The panel now has a rate block and a bytes block. The full byte figures sit on their own page.

**Files changed**: `internal/urnettools/top_view.go`, `internal/urnettools/top_page_bytes.go` (new), `internal/urnettools/top_pages.go`, `internal/urnettools/top_model.go`.

**Tests changed**: `internal/urnettools/top_now_layout_test.go` (new), and the screen goldens under `internal/urnettools/testdata/`.

**Behavior**:
- **RATE block.** `billable` and `total` show the current rate under `now`. The one and five minute averages sit beside it under `1m` and `5m`. A narrow panel drops `5m` first, then `1m`. The `now` column always stays.
- **BYTES block.** `session` shows the billable and moved bytes of the current provider process. `lifetime` shows the saved totals, or `-` when the provider sends none. On a short panel that also shows unique client counts, the whole block is left out. The Bytes page still has the figures.
- **Bytes page.** Press `b`. The page lists session and lifetime billable and moved bytes in full units, the date the lifetime traffic totals began when the provider records one, and, under `proxy counter sums, restored history included`, the IPv4 and IPv6 sums of the proxy records. `moved` counts every socket byte, including forwarded and control traffic. When the extender is on, the page also shows an Extender block: the total relayed, the rate now, one stacked IPv4 and IPv6 bar for all ports, and one row per carrier (idle ones included) with a bar, total, rate, 30 minute trend and live connections. The counts are lifetime totals the provider saves in `extender_bytes_tally.json`. `e` switches to the count since the provider started. The page appears only when the provider reports traffic.

**How to Identify in New Upstream**: Search for `drawBytesPage`, `hideNowBytes` and `showLifetimeTraffic`.

---

## Clear message when the provider runs but its control socket does not answer

**Purpose**: When the control socket did not answer, `urnet-tools` printed the raw dial error, such as a missing socket file or a refused connection. A stopped provider and a running provider with a dead socket looked the same. The command now says which of the two it is.

**Files changed**: `internal/urnettools/control_client.go`, `internal/urnettools/snapshot.go`.

**Tests changed**: `internal/urnettools/control_socket_hint_test.go` (new).

**Behavior**:
- **Running, socket silent.** The message is "provider is running, but its control socket <path> does not answer. Restart the provider to rebind it". A same-user provider counts as running when its state directory is the socket's directory, or when it reports no state directory. The provider also binds the socket again on its own when the socket stops answering, within about 30 seconds (see the control socket entry above), so a restart is no longer the only fix.
- **Not running.** The message is "provider is not running (control socket <path> unavailable)".
- **Where it shows.** `urnet-tools status` prints the running-case message under its normal output when the provider is running. The other commands return the message as their error.

**How to Identify in New Upstream**: Search for `classifySocketDialError`, `sameUserProviderRunning` and `socketHintError`.

---

## Proxy slot UDP check runs from slot start, with an optimistic window

**Purpose**: A proxy slot's UDP verdict used to be produced by the flow that needed it, inside the NAT's UDP buffer mutex, and a relay that died after the verdict kept failing every flow for up to 30 minutes. The slot now checks from slot start, carries flows optimistically until the first answer, and opens the circuit the moment a check or an association fails.

**Files changed**: `provider/proxy_slot_udp.go` (new), `provider/socks5_udp.go`, `provider/proxy_udp_egress.go`, `provider/h3_direct.go`, `provider/alt_url.go`, `provider/main.go`.

**Tests changed**: `provider/proxy_slot_udp_test.go` (new), `provider/proxy_udp_egress_test.go`, `provider/udp_invariants_test.go`, `provider/udp_invariants_timeout_test.go`, `provider/h3_direct_test.go`, `provider/h3_mode_test.go`, `provider/h3_proxy_set_test.go`, `provider/alt_url_test.go`.

**Behavior** (owner decisions, 2026-12-09):
- **Quick first probe, jittered.** The first check starts at slot start, spread by up to five seconds, so a fleet of hundreds does not probe at one instant. The checks stay bounded by the store's own concurrency limit.
- **Optimistic window.** Until the first answer the slot carries flows, each association bounded at three seconds, up to four unproven flows per proxy. Past the cap a flow is refused at once. Each unproven flow holds a TCP connection on the proxy, which is what the cap bounds.
- **Circuit open and close.** A failed check, or an association that fails to set up or drops, makes the slot TCP only at once and closes every association of the slot. Nothing falls back to a socket on this host.
- **No permanent refusal.** Transient failures wait 10 seconds doubling to 30 minutes; a refusal that names the command or its address type (SOCKS5 reply 0x07 or 0x08) waits 30 minutes doubling to three hours. Both carry jitter. A restart, or a proxy settings change that relaunches the slot, starts the schedule again.
- **Seams.** The slot manager is both the H3PacketConnFactory the identity's QUIC uses and the datagram dial the exit nat's udp flows take. The direct slot gets neither.

---

## Chain runtime 499

**Purpose**: Keep mainnet fleet commands working after Subtensor enacted runtime 499 on Finney on 2026-12-08.

**Files changed**: `provider/fleet_runtime_499_test.go` (new). No production code change: the fleet mainnet path selects the chain's runtime and transaction version from the reviewed authority document, never from a compiled spec-version table.

**Behavior**:
- The operator fetches `mainnet/fleet-runtime-authority/runtime-499.json` from the sn repository (SHA-256 `21ee32adcdbcd8a4ecca649cab9152183dd7ef184eeecae8ab0cca84d769cbb7`) and passes it with `--mainnet-runtime-authority` and `--mainnet-runtime-authority-sha256`.
- A 499 document admits a chain at `node-subtensor/499/2/1`; the 498 document refuses it and names both runtimes. The test `provider/fleet_runtime_499_test.go` pins both outcomes against the local synthetic chain fixture.
- Signing takes the transaction version from the bound artifact, so fleet writes sign at transaction version 2 as the runtime requires.

**How to Identify in New Upstream**: Search for `fleetMainnetRuntimeAuthority` and `authenticateFor`.

---

## Fleet manifest builder

**Purpose**: Let an operator build a canonical fleet manifest with `provider fleet init`, as the head tier guides tell them to, instead of writing the file by hand.

**Files changed**: `provider/fleet_init.go` (new), `provider/fleet_init_test.go` (new), `provider/fleet.go`, `provider/main.go`, `provider/cli_front.go`, `docs/Bittensor-Fleet.md`, `docs/Bittensor-Head-Tier.md`, `CHANGELOG.md`.

**Behavior**:
- `provider fleet init --chain_id=<n> --coordinator=<0xhex> --hotkey=<hotkey> [--netuid=<n>] [--fleet_id=<0xhex>] [--generation=<n>] [--client_seed_file=<path>] [--client_id=<hex>] [--member=<client_id>:<client_key>]...` writes one manifest line to stdout. The commitment hash and member count go to stderr.
- The client key is derived from the seed file. The seed is never printed or logged, and the file must be a private regular file.
- For the same inputs the output is byte for byte what the upstream command prints, and `provider fleet manifest` accepts it unchanged. The tests `TestFleetInitOffline` and `TestFleetInitRefusals` cover the round trip and the refusals.

**How to Identify in New Upstream**: Search for `fleetInit` in the upstream miner's `fleet_init.go`.

---

## Provider share limiter

**Purpose**: Let a provider owner cap the speed the device shares at.

**Files added**: `provider_share_limiter.go`, `provider_share_limiter_test.go`, `ip_provider_share_limit_test.go`.

**Files changed**: `ip.go`.

**Behavior**:
- `RemoteUserNatProviderSettings.ShareLimiter`, when set, paces every return the provider sends to the limiter's byte rate. The rate is a token bucket kept as a theoretical arrival time, with a burst of 200 ms of the rate and a 64 KiB floor. A rate change fills the bucket and releases every wait in flight.
- The wait runs in `RemoteUserNatProvider.Receive`, on the nat's socket reader for that flow, so a paced TCP flow slows through flow control and a paced datagram flow drops what its buffer refuses. A wait that the client's close ends sends nothing.
- Nil does not pace, and nothing in this repository sets a rate yet, so a provider that does not opt in behaves as before.

**How to Identify in New Upstream**: Search for `ProviderShareLimiter` and `ShareLimiter`.

---


## Word sum for NAT transport checksums

**Purpose**: Keep the provider's per-packet checksum cost down on every return it sends.

**Files added**: `ip_transport_checksum_test.go`.

**Files changed**: `ip.go`.

**Behavior**:
- `transportChecksum` sums the segment four bytes at a time into a 64-bit accumulator and folds the carry once at the end, instead of one add per two bytes. The checksum is the same one the byte walk gives, and the test checks it against an independent byte-wise oracle for IPv4 and IPv6, TCP, UDP and ICMPv6, odd tails and MTU-size packets.
- No dependency is added. This fork carries no gvisor checkout, so the word sum is kept in `ip.go` rather than importing `gvisor.dev/gvisor/pkg/tcpip/checksum`.

**How to Identify in New Upstream**: Search for `checksumWords` and `transportChecksum`.

---


## Post-quantum client identity key in the protocol

**Purpose**: Carry an ML-DSA-87 identity key beside the Ed25519 key in the client key message, so peers can check both keys against one binding statement.

**Files added**: `protocol/client_post_quantum_key.go`, `protocol/client_post_quantum_key_test.go`.

**Files changed**: `protocol/transfer.proto`, `protocol/transfer.pb.go`.

**Behavior**:
- `ClientKey` gains `post_quantum_key` at field 3, and the protocol defines the `ClientPostQuantumKey` message and the `ClientPostQuantumKeyKind` enum. A peer or platform that does not know the field ignores it.
- The private key is derived from the Ed25519 seed under its own HKDF-SHA-256 label, so a new seed changes both keys at once. The public key, the binding statement and its signatures have fixed widths.
- `ClientKey` also gains `history_domain_hash` at field 2, which upstream defines and this fork did not carry until now. No code here sets it.
- No code reads or writes `post_quantum_key` yet.

**How to Identify in New Upstream**: Search for `ClientPostQuantumKeyKind` and `post_quantum_key`.

---

## Lifetime traffic counters and unique clients

**Purpose**: Keep billable and moved traffic totals, and distinct client counts, across a hot swap, a restart, a reboot and an update instead of starting at zero.

**Files added**: `provider/client_identity_service.go`, `provider/client_identity_tracker.go`, `provider/jwt_store_lock_retry.go`, `provider/jwt_store_lock_unix.go`, `provider/jwt_store_lock_windows.go`.

**Files changed**: `provider/lifetime_metrics.go`, `provider/metrics_persist.go`, `provider/hotswap.go`, `provider/control_socket.go`, `provider/node_snapshot.go`, `internal/urnettools/` (Now panel, reset rows), `docs/urnet-tools-go.md`.

**Behavior**:
- **Saved totals**: `~/.urnetwork/lifetime_metrics.json` keeps billed and moved bytes. A stopped provider flushes them on exit, and a hot swap samples and flushes them before the new process takes over.
- **Unique clients**: the provider counts client IDs for all time, the last hour and the last day. The IDs stay in memory and are dropped 24 hours after their last packet; only the count is saved, in `~/.urnetwork/lifetime_metrics.json` (`unique_clients` and `clients_since`). A client is counted again when its traffic spans a restart or it comes back after 24 hours. The provider deletes the `client_identities.json` store that earlier builds of this change kept.
- **Reset and recovery**: traffic and unique-client resets come through the control socket, are recorded in the audit log, and the `urnet-tools top` menu resets them live. A stale handoff write cannot replace committed counters, and restoring a lower store needs every provider process stopped.

**How to Identify in New Upstream**: Search for `lifetimeMetricsPath`, `clientIdentityTracker` and `CountClients`.

---

## Provider-local security rule (URN-01)

**Purpose**: Stop remote clients in the provider role from reaching the provider host's own public addresses, local links, or service anycast addresses.

**Files added**: `ip_security_local.go`, `ip_security_dial.go`, `ip_security_nat_dial.go`.

**Files changed**: `ip_security.go`, `ip_security_reason.go`, `ip.go`, `ip_icmp.go`, `ip_egress_realism.go`, `provider/main.go`, `provider/extender_role.go`.

**Behavior**:
- **Refused traffic**: Remote client traffic in the provider role (including NAT upstream dials and extender forward dials) targeting the host's public IPv4 interface addresses (each address alone, plus its interface subnet when that subnet is `/28` or narrower), the `/56` around each public IPv6 interface address (never narrower than its `/64`, a wider interface prefix kept as reported down to `/48`), observed public addresses (including `URNETWORK_PUBLIC_IP`, IPv4 exact and IPv6 at the configured width, default `/56`), or service anycast addresses is dropped with reason `provider-local` and no abuse report. The widths, the allow before the first read and the no-report refusal are an owner decision and deliberately narrower than upstream; do not widen them in a sync.
- **Before the first read**: Until the first host interface-address read succeeds the guard is open: every otherwise public destination is allowed, and only the observed and anycast addresses, which need no read, are refused. The first refused read logs one warning without an address and the read that ends it logs one recovery line.
- **Not refused**: Neighbouring addresses outside an interface address, its `/28` or narrower subnet, or its `/56` stay public. Same-network (`Network` mode) traffic bypasses the guard so a user's own devices can reach their own LAN. The client role has no guard.
- **Reused NAT**: The NAT rule follows the provider attached at the time, and a closing provider clears its own rule only.

---

## Required post-quantum encryption mode

**Purpose**: Let a consumer require post-quantum end-to-end encryption, and fail closed instead of falling back to classical TLS or plaintext.

**Files added**: `transfer_key_registration.go`, `pq_registration_port_test.go`, `pq_required_config_port_test.go`, `ip_remote_multi_client_expand_pqe_test.go`, `ip_remote_multi_client_api_pqe_test.go` and `transfer_pq_negotiation_e2e_test.go`.

**Files changed**: `transfer.go`, `transfer_encrypt.go`, `transfer_key.go`, `ip_remote_multi_client.go`, `ip_remote_multi_client_api.go`, `docs/Configuration.md` and `CHANGELOG.md`.

**Behavior**:
- **Required TLS only** (`transfer_encrypt.go`): a required session forces TLS 1.3 and a post-quantum group in both roles, refuses a `GetConfigForClient` callback or a TLS 1.2 ceiling, and checks the negotiated version and group again before it derives the cipher.
- **Processed key registration** (`transfer_key.go`, `transfer_key_registration.go`): `ClientSettings.ClientKeyRegistrationRequired` publishes the client key through processed out-of-band control. One publisher serializes rotations, `SetSeed` refuses a rotation while a registration is pending, and the `SkipClientKeyPublication` skip is overridden and logged.
- **Required window clients** (`ip_remote_multi_client.go`, `ip_remote_multi_client_api.go`): `PerformanceProfile.PostQuantumEncryption` or `EncryptionSettings.Mode = EncryptionModeRequired` selects required mode. The client works from a copy of the generator's settings, turns on the registration gate, and answers a provider's handshake over a regular contract (`EncryptionControlUseCompanion` false), because public providers publish no stream key and a companion request would time out. A client that cannot be built is logged at the window. A candidate still in flight when the profile turns required mode on is discarded and rebuilt required by the next pass.
- **Window expansion budgets** (`ip_remote_multi_client.go`): a pass separates candidate acquisition (`WindowExpandTimeout`) from pending-ping completion. Required passes include `TlsTimeout` and release unresolved pings when they return. Default passes keep their previous wait at `WindowExpandTimeout`; a ping still pending then keeps running and a late acknowledgement adds the provider as before.
- **Tests**: deterministic synctest expansion tests cover both budgets, late acknowledgements, cleanup and the profile lock. The wiring tests fail when either required-client line is removed. An end-to-end test seals bidirectional traffic between a required consumer and an opportunistic provider.

**Impact**: a consumer that turns required mode on cannot receive from a provider without post-quantum TLS and a processed key, by design, and may be left with no usable provider. Default mode keeps its previous expansion wait.

- **Replies use the session of the request** (`ip_reply_key.go`, `ip.go`, `ip_icmp.go`, `transfer.go`): `Peer.TransferKey` names the session that carried a request. Each NAT flow keeps the key of its latest packet, and the provider passes it as a send option for ping echoes, TCP, UDP and ICMP returns and SMTP resets. Every provide mode keeps the companion contract. Upstream also moves the returns of network peers to a direct contract, which this line does not do.
- **Contract packs stay readable during a rekey** (`contractControlNeedsPlaintext`, `pinContractControl`): replies share a sequence with the handshake frames, so a contract-only pack goes out in plaintext while a new handshake is pending.
- **Rekey bound** (`sequenceCipher.ShouldRekey`): opened messages count too, because both peers seal under one key. Only the client role starts a rekey.

**How to Identify in New Upstream**: Search for `providerReplyTransferKey`, `requiredPostQuantumTLSConfig`, `ClientKeyRegistrationRequired`, `WaitForRegistration`, `multiClientExpandDeadlines` and `requiredEncryptionEnabled`.

**Status**: ✅ Shipped, pending next tagged release.

---

## Blocklist data set versions and signed updates

**Purpose**: Keep the decoder and the generator compatible with the tables that upstream generates, so the blocklist sync can copy them.

**Files added**: `ip_blocker_update.go`, `ip_blocker_update_test.go`, `blocker/sign/main.go`, `blocker/sign/main_test.go` and `blocker/update_payload_test.go`.

**Files changed**: `ip_blocker.go`, `blocker/main.go`, `blocker/main_test.go`, `blocker/packed_data_test.go` and `blocker/packed_literal_test.go`.

**Behavior**:
- **Data set version** (`ip_blocker.go`, `blocker/main.go`): the blocker reads one immutable data set through an atomic pointer. Each data set has a version, its generation time. The generated table sets `blockerEmbeddedVersion` from `init`. The generator stamps `blockerGeneratedVersion`, and `-version-unix` fixes it.
- **Signed network update** (`ip_blocker_update.go`): `BlockerUpdater` can replace the embedded data set with a verified update. It refuses a file over 2 MiB, a signature that does not verify against the compiled key, a version that is not newer, and a version more than 48 hours in the future. On any error it keeps the current data. The public half of the production key is compiled in, so an app that builds the updater fetches the signed list about once a day. Nothing in this repository builds it yet.
- **Update payload and signer** (`blocker/main.go`, `blocker/sign`): the generator writes the unsigned payload with `-update-out`, and `blocker/sign` signs it from a key file.
- **Local test difference**: the "another blocker" case in `TestBlockerUpdaterInert` uses a small local stand-in blocker, because the upstream test helper is not in this repository.

---

## First sends are counted after a successful write

**Purpose**: Keep the first-send statistics to writes that reached the wire.

**Files changed**: `transfer.go` and `transfer_send_stats_test.go`.

**Behavior**: `recordTransferFirstSend` runs inside the success branch of the send. A failed first write no longer counts as a first send, as resends already did. The change affects statistics only. `TestTransferSendStats_FailedFirstWriteIsNotAFirstSend` fails on the previous code.

---

## urnet-docker exec target, proxy exclude help and help corrections

**Purpose**: Make `urnet-docker exec` honor a container name, describe `proxy exclude` as it works, and correct help statements that the code did not match.

**Files changed**: `internal/urnettools/cli_docker.go`, `internal/urnettools/cobra_docker.go`, `internal/urnettools/cobra.go`, `internal/urnettools/restore_delegate.go`, `internal/urnettools/baseline.go`, `internal/urnettools/cmd_direct.go`, `internal/urnettools/enforcement.go`, `internal/urnettools/docker_test.go` and `internal/urnettools/help_menu_sync_test.go`.

**Behavior**:
- **Exec target** (`cli_docker.go`): a bare container name selects that container. A name that matches no container is an error. A name combined with `--pid` is an error. Everything after `--` goes to the container unchanged.
- **Proxy exclude** (`cobra_docker.go`): the command is kept. The container's tool sends it to the provider, which lists, adds and removes URL-fetch exclude patterns. The help now says that, and a test checks that `--remove` reaches the container.
- **Help corrections**: `auth` prompts for the code when it is omitted. `set <key> off` can also clear a key. `baseline compare` takes marks or timestamp prefixes and ignores them when there is no upgrade in the record. A saved `direct on` or `direct off` takes precedence over `DISABLE_DIRECT_IP`. `completion` is in the root menu. `get --help` shows its own help.

---

## Receive buffer waits for a replaced sequence without its lock

**Purpose**: Stop a receive callback that needs the receive buffer lock from blocking the replacement of its own sequence.

**Files added**: `transfer_receive_buffer_wait_test.go`.

**Files changed**: `transfer.go` and `transfer_receive_sequence_cap_test.go`.

**Behavior**:
- **Wait without the lock** (`transfer.go`): `ReceiveBuffer.pack` cancels the old sequence of a peer, releases the buffer lock, waits for the old sequence to exit and then decides again from the current state. A sequence that has already exited is replaced without releasing the lock.
- **Slot kept across the wait**: a peer that replaces its own sequence keeps its slot, up to twice the limit while retiring workers exit. The per-peer cap behaves as before.
- **Close, Cancel and Flush during the wait**: each bumps a counter under the lock. A replacement whose wait overlapped one drops its pack, and the sender resends.
- **Late pack of the replaced generation**: the sequence is marked while a replacement waits for it, and a late pack that meets the mark is dropped, so it cannot open a second worker.
- **Known limit**: a callback that never returns still holds up its own sequence. While a replacement waits, the receive loop that called the buffer does not read its next frame, so a slow callback also delays the other peers of this client.
- **Tests**: `transfer_receive_buffer_wait_test.go` models the run loop of the old sequence. Six of its seven tests fail on the previous code. One existing cap test now sets one more worker in its backlog, because the replaced worker retires during the wait.

---

## Security hardening for contract MAC, DNS carrier, IPv6 ranges and peer caps

**Purpose**: Tighten contract verification, DNS carrier parsing, IPv6 destination exclusions and per-peer resource limits.

- **Contract MAC cutover** (`transfer_contract_manager.go`): `VerifyStoredContract` and `ContractManager.Verify` reject the legacy key-only tag `HMAC(key,"")` once `NetworkEventTimeChangeHmac` (2026-09-01) has passed. Contracts signed with the standard `HMAC(key, storedContractBytes)` format are unaffected.
- **DNS carrier bounds** (`transport_pt.go`, `transport_pt_codec.go`): Constructor checks require a suffix, a header prefix of at most 16 bytes and positive limits. Request and response decoders validate section counts before the parser allocates (up to 2 questions and 16 answers for carrier traffic, and a 16-question parse ceiling so ordinary multi-question DNS queries still reach `handleDnsOther`), cap fragment sizes, require the pump header label to decode to 18 bytes, and return errors instead of stalling the worker.
- **IPv6 range subtraction** (`security/main.go`): `reservedCIDRs6` adds `100:0:0:1::/64`, `2001::/32`, `2001:2::/48`, `2001:10::/28`, `3ffe::/16`, `3fff::/20`, `5f00::/16` and `fec0::/10` so the blocklist feed subtracts them and feed entries that overlap them no longer cover them.
- **Per-peer resource caps** (`transfer.go`, `transfer_encrypt.go`): Bounds the per-peer handshake inbox at 512 KiB (`sequenceHandshakeInboxLimit`) and adds `MaxSessionCount` (live per-peer sessions) and `MaxPeerSequenceCount` (live ordinary receive sequences). Both default to one slot per MiB of effective RAM (cgroup v2, then cgroup v1, then host total), clamped to `[4096, 32768]`, with unreadable readings falling back to 4096. Control sources never count and bypass these limits; live peers that retry are not refused at the limit; retiring workers count until they exit; refused peers release their queue budget. A benchmark measured about 1.8 KB of heap per session and about 9 KB per receive sequence. `MaxSessionCount` applies when the session layer is on (Opportunistic or Required mode, refusing new peers at the cap with no plaintext fallback), while the receive sequence cap and handshake bound apply in every mode.

---

## Proxy capability scan

**Purpose**: Let an operator refresh UDP relay and IPv6 capability across the full proxy pool in one bounded command, instead of waiting for the slow background sweep.

**Files added**: `provider/proxy_capability_scan.go`, `provider/proxy_capability_scan_test.go`, `provider/proxy_scan_regression_test.go`, `provider/proxy_capability_scan_wiring_test.go`, `provider/proxy_udp_persist_generation_test.go`, `internal/urnettools/proxy_scan_test.go` and `internal/urnettools/top_scan_test.go`.

**Files changed**: `provider/proxy_udp_check.go`, `provider/proxy_udp_persist.go`, `provider/proxy_ipv6_probe.go`, `provider/proxy_dualstack_test.go`, `provider/proxy_udp_persist_capacity_test.go`, `provider/proxy_udp_persist_concurrency_test.go`, `provider/proxy_udp_persist_test.go`, `provider/proxy_udp_review_round3_test.go`, `provider/node_snapshot.go`, `provider/control_socket.go`, `provider/control_state.go`, `provider/main.go`, `internal/testsocket/dir.go`, `internal/urnettools/proxy.go`, `internal/urnettools/cobra.go`, `internal/urnettools/snapshot.go`, `internal/urnettools/snapshot_render.go`, `internal/urnettools/top_model.go`, `internal/urnettools/top_menu.go`, `internal/urnettools/top_run.go`, `internal/urnettools/top_mouse.go`, `internal/urnettools/top_test.go`, `internal/urnettools/top_view.go`, `internal/urnettools/top_heatmap_dispatch.go`, four top goldens, `docs/Configuration.md`, `docs/Monitoring.md` and `CHANGELOG.md`.

**Behavior**: A non-persisted `proxy_scan` control command starts a forced-due pass with an isolated sixteen-slot pool, pressure pause, adaptive deadline and six-hour ceiling. Results share `proxy_udp_state.json` with the sweep, and a partial run resumes from its start stamp. The native direct result is display only. Top shows a scan view during the scan and restores the chosen heatmap afterward. Sonar uses a rotating radar with afterglow.

---

## Platform front Retry-After, control DNS bootstrap, TLS epoch binding and DNS timer

**Purpose**: Keep four upstream connect changes in step with upstream and record where this fork differs from them.

**Brought over as upstream has them**:
- The wait after a 429 answer with `Retry-After` and after a QUIC connection cap close (`transport_retry_after.go` and the dial paths).
- The DNS translation expiry timer that keeps a pending deadline (`transport_pt.go`, type `dnsExpiryTimer`).

**Where this fork differs from upstream**:
- Control name bootstrap (`net_http_doh.go`, `net_http_doh_bootstrap.go`): the plain DNS lookup asks for the fully qualified name (a trailing dot) and for the ASCII form of an international name. A bootstrap answer carries `DohResult.HardExpiration`, so it is never served stale after its 60 second cap.
- TLS epoch binding (`transfer_encrypt.go`, `transfer.go`, `transfer_encrypt_cancellation.go`): every cancellation in a wave is counted, and the provider metrics expose the count as `urnet_tls_handshake_cancel_total`. The test fixtures restore `backendFailures` in the cleanup order that the cancel function needs.

---

## Peer-to-peer source checks

**Purpose**: A direct peer-to-peer lane carries a bound source and a policy for frames that name a different one. Upstream binds the lane to its adjacent peer and drops frames that name another source. This fork ports two parts of upstream connect: the forged-source drop rule from `5a71282c6` and the adjacent-peer lane binding from `e90fbf769`. Like upstream, it drops a mismatch on a bound lane by default (`drop`). `count` and `off` remain live settings, so an operator can still accept multihop streams.

**Where this fork differs from upstream**:
- The lane keeps the transport type and the source the adjacent peer's authenticated signalling bound it to, captured with the route list before a frame is read (`transfer_route_manager.go`, `transport_p2p.go`). The production `P2pReceiveTransport` reports `TransportTypeP2p`.
- The receive loop drops a frame on a direct peer-to-peer lane that names the platform or this client, and by default drops a frame that names another source (`p2p_source_controls.go`, `transfer.go`). Under `count` it delivers such a frame and counts it as `decoded`, `rejected` or `dropped`. A frame counts `decoded` only after it passes the contract check and is delivered, so a sender with no contract counts `rejected`.
- The two control keys `p2p_source_binding` (`off`, `count` or `drop`, default `drop`) and `p2p_forged_source_drop` (`on` or `off`, default `on`) are live over the control socket with no environment variable, and the process metrics expose `urnet_p2p_forged_source_drops_total{kind}` and `urnet_p2p_source_mismatch_total{mode,outcome}` (`metrics_prometheus.go`, `provider/control_socket.go`).
- Production streams are direct, so the bound peer is the stream's other end, and a direct stream delivers and acks every frame under `drop` (`transfer_p2p_direct_drop_test.go`). Under `count`, 256 forged plaintext packs leave 256 receive sequences and their goroutines, and under `drop` they leave none (`transfer_p2p_forged_state_test.go`).
- Known limit: the endpoint of a multihop stream has its lane bound to the adjacent hop while every frame names the stream's origin, so `drop` cuts such streams at the endpoint (`transfer_p2p_multihop_test.go`). Multihop over P2P needs upstream origin authentication before it can run under `drop`. A transit hop relays on a separate path that never reaches the check.
- Not ported in this change: the key-pin bypass fixes from `5a71282c6` (this tree has no key-history pin code), the constant-time extender HMAC comparison from `5a71282c6` (`ExtenderServer.IsAllowedSecret` already compares with `hmac.Equal`), and the undecryptable-wrap session limit from `e90fbf769` (`UnknownWrapNackMaxSessionCount`).

---

## Yamux stream refusal

The vendored yamux v5.1.0 copy resets an incoming stream when its memory reservation is refused. The existing session remains open. See `third_party/go-yamux/PATCH.md` and `THIRD_PARTY_LICENSES.md`.

---

## OpenBSD support

The provider and urnet-tools cross-compile for OpenBSD amd64 and arm64. The OpenBSD installer uses GitHub release assets and manages the service with rcctl. The release workflow builds and packages both architectures. Runtime validation on an OpenBSD host remains pending.

---

## Inherited from urnetwork-3.23-fix (carried by the parity port)

Sections 1 through 165 are inherited history from `full-bars/urnetwork-3.23-fix`, carried over by the parity port. They are recorded here for rebase reference and are not meso-miner changes. The meso-miner parity work begins at section 166.

---

## Stop the URL proxy source cycle cleanly on shutdown

**Purpose**: A shutdown that arrives while the provider reads or probes its URL proxy sources must end the cycle quietly. Before, it failed every remaining source, set the resolution status to failed and warned the operator once per source.

**Files changed**: `provider/proxy_url_source.go`, `provider/proxy_url_cycle_shutdown_test.go`.

**Impact**: `fetchAndMergeProxyURLs` checks its context before each source, after a failed fetch and after each source. A cancel logs one `fetch cycle cancelled after N of M sources` line with the cause and stops the cycle. The results of finished sources are still merged. A probe that ends because of the cancel no longer logs "all unparseable or dead" and no longer warns. The sn line has the same logic.

---

## 1. Enhanced Logging — `[net][s]select` Visibility

**Purpose**: Make the provider's control-plane connectivity observable in logs without `-v` (debug mode). Critical for warmup monitoring, proxy health checks, and outage detection.

**Files Modified**: `net_http.go`

**Change**:
- Log level: `[net][s]select` serial-select messages promoted from `Debug(2)` → `Info()`
- **Effect**: One log line per successful **backend (control-plane) dial** — i.e. the provider's own API/WebSocket connection to the URnetwork platform (e.g. `api.bringyour.com/connect/control`), visible in standard log output
- **Impact**: Makes per-proxy control-plane connectivity observable (critical for warmup testing and outage monitoring)

> [!IMPORTANT]
> `[net][s]select` measures the **provider's own control-plane traffic**, NOT end-user relay throughput. `success=N` counts successful backend dials; it does not mean bytes are flowing for users. The `clients=N` field and the separate `[traffic]` log line are the actual data-plane / earnings signals — a proxy can show `success=5000 clients=0` and be relaying zero bytes. See `LOG_REFERENCE.md`.

**How to Identify in New Upstream**:
- Search for `[net][s]select` log statements in `net_http.go`
- Look for debug-level assignments; promote to info-level if they exist
- Verify logs show success counts (e.g., `success=4474 error=193`)

**Status**: ✅ Shipped in all releases; no upstream PR (too specific to fork needs)

---

## 2. Increased Contract Byte Limit

**Purpose**: Faster throughput ramp-up for providers. Higher initial contract limit allows more bytes to transfer before renegotiating, reducing overhead on cold starts.

**Files Modified**: `transfer_contract_manager.go`

**Change**:
```
InitialContractTransferByteCount: 16 KiB → 2 MiB (fork default)
```
- **Old**: 16384 bytes per contract
- **New**: 2097152 bytes per contract (mib(2)) — fork default
- **Ratio**: 128x increase
- Per-profile: auto tier 1 (lowmem) 128 KiB, explicit lowmem and auto tier 2 (balanced) 256 KiB, eco and performance+ 2 MiB (via `applyTier*` + `applyLowmodeSettings` override chain)

**Effect**: Reduces contract renegotiation overhead during traffic ramp-up; faster throughput scaling.

**How to Identify in New Upstream**:
- Search for `InitialContractTransferByteCount` in `transfer_contract_manager.go`
- Fork default is `mib(2)` (in bytes); per-profile values in `tuning.go`

**Status**: ✅ Shipped in all releases; could be upstreamed if performance gains are universal

---

## 3. Log Spam Reduction — Rate-Limited Errors

**Purpose**: Prevent log explosion during outages or high-error conditions. Reduces noise while preserving diagnostics.

**Files Modified**: 
- Error logging in transport/auth layers (exact files depend on error type)

**Changes**:
- `[t]auth error` — Rate-limited (suppressed repeated occurrences)
- `[contract]oob error` — Rate-limited
- `[r]drop` — Rate-limited (Added in v3.23.0-fix.15.3)
- `completeHandshake failed` — Rate-limited per reason class, not per client (Added in v3.23.0-fix.31.0). A per-client throttle still emits one line per client per minute, which on a node carrying a thousand clients is no throttle at all. Keying on the reason class (timeout, canceled, deadline) bounds it to one line a minute per failure type.
- `[c]audit send error` — Rate-limited globally (Added in v3.23.0-fix.31.0)

**Example**: When auth fails repeatedly, logs show "X suppressed" instead of identical message spam.

**How to Identify in New Upstream**:
- Search for `[t]auth error`, `[contract]oob error`, and `[r]drop` log patterns
- Look for "suppressed" or "rate" patterns in logging calls
- Check if glog has rate-limiting wrappers (e.g., `Infof` vs `Infof_Limited`)

**Status**: ✅ Shipped in v3.23.0-fix.15.3; extended to the handshake and audit-send lines in v3.23.0-fix.31.0.

---

## 4. Docker Configuration & Multi-Arch Build

**Purpose**: Production-ready containerization with traffic monitoring and multi-architecture support (amd64, arm64).

**Files Modified**:
- `Dockerfile` — Alpine base, multi-stage build, vnStat integration
- `provider/Makefile` — Multi-arch build targets
- `.github/workflows/build.yml` — CI/CD for Docker image publishing
- Entrypoint scripts: `start_jwt.sh`, `start_stable.sh`, `start_nightly.sh`

**Changes**:
- **Base Image**: Alpine Linux (minimal footprint)
- **Traffic Monitoring**: vnStat listening on port 8080
- **Build Variants**: JWT, stable, nightly startup modes
- **Environment Variables**:
  - `BUILD`: selects startup script
  - `USER_AUTH`, `PASSWORD`: credential-based auth
  - `ENABLE_VNSTAT`, `ENABLE_IP_CHECKER`: optional monitoring
- **Multi-arch Push**: Builds and pushes `ghcr.io/full-bars/urnetwork-3.23-fix:latest` for both amd64 and arm64

**How to Identify in New Upstream**:
- Check if upstream provides `Dockerfile` (unlikely — 3.23 may not have it)
- If upstream adds Docker support, compare entry points and environment handling
- Ensure `BUILD` env var routing still works correctly
- Test multi-arch builds with: `docker buildx build --platform linux/amd64,linux/arm64 -t IMAGE:TAG .`

**Status**: ✅ Custom to this fork (not in upstream). Needs manual maintenance per upstream upgrade, but logic is isolated.

---

## 5. Build Flags & Optimization

**Purpose**: Reduce binary size and enable low-memory mode for providers.

**Files Modified**: `provider/Makefile`, build commands

**Changes**:
- **GOEXPERIMENT=greenteagc**: Enabled for reduced memory overhead
- **Strip symbols**: `-ldflags "-w -s"` (reduces binary size)
- **Version injection**: `-X main.Version=...` (custom versioning)
- **CLI flag**: `max-memory` — applies soft memory limit

**How to Identify in New Upstream**:
- Check `provider/Makefile` for build flags
- `greenteagc` experiment verified viable in Go 1.27.0: it is an upstream experiment bundled in stock 1.27 (mgcmark_greenteagc.go + exp_greenteagc_on/off.go). The provider builds and runs clean under `GOEXPERIMENT=greenteagc` on 1.27. No source patch needed.
- Confirm `-ldflags` pattern is preserved

**Status**: ✅ Shipped; unlikely to conflict with upstream unless build system changes significantly

---

## 6. Provider CLI Customizations

**Purpose**: Support custom auth backends and proxy management.

**Files Modified**: `provider/main.go`

**Known Customizations**:
- Auth backends: JWT token or user/password via `https://api.bringyour.com`
- Proxy management: `provider proxy add|remove` commands
- Docopt-based CLI

**How to Identify in New Upstream**:
- If upstream changes auth flow or CLI structure, review for conflicts
- Check if provider CLI is still docopt-based
- Verify proxy management commands still exist

**Status**: Likely stable; main risk is if upstream refactors CLI structure

---

## 7. Turbo Mode (V4 / V8)

**Purpose**: Remove the per-connection throughput ceiling on RAM-rich servers. The ceiling exists because per-connection bandwidth is bounded by `MaxWindowSize / RTT`. Turbo raises the window to 4 or 8 MiB and scales all dependent buffers accordingly.

**Files Modified**: `provider/main.go`, `scripts/Provider_Install_Linux.sh`, `docker/scripts/entrypoint.sh`

**Changes**:
- `applyTurboSettings()` in `provider/main.go` — reads `URNETWORK_PROFILE=turbo-v4` or `turbo-v8` and applies:
  - `MaxWindowSize`: 1 MiB → 4 MiB (V4) / 8 MiB (V8) for both TCP and UDP
  - `ResendQueueMaxByteCount` / `ReceiveQueueMaxByteCount`: scaled to 2× window (8/16 MiB)
  - IP-layer `SequenceBufferSize`: 256 → 512
  - Transfer-layer `SequenceBufferSize`: 16 → 64
  - WebRTC `ReceiveBufferSize`: 2× window per peer
  - `ContractTransferByteSeqScale`: 4 → 3 (reaches full contract size in 3 contracts)
  - `GOGC`: 200, no GOMEMLIMIT
- `toggle_turbomode()` in `Provider_Install_Linux.sh` — `urnet-tools turbo <v4|v8|off>` command
- `entrypoint.sh` — translates Docker `TURBO=v4/v8` env var to `URNETWORK_PROFILE` before exec

**Impact**:
- Significantly higher theoretical throughput ceilings for low-latency paths.
- Removes the mathematical cap inherent in the upstream window defaults.

**How to Identify in New Upstream**:
- If upstream changes `TcpBufferSettings`, `SendBufferSettings`, or `ReceiveBufferSettings` struct fields, verify `applyTurboSettings` still sets valid fields
- If upstream changes `WebRtcSettings`, verify `ReceiveBufferSize` field still exists
- `ContractTransferByteSeqScale` lives in `ContractManagerSettings` — verify path if contract manager is refactored

**Status**: ✅ Shipped in fix.13. Custom to this fork. Needs netem testing on a test host before tuning values further.

---

## 8. Message Pool Auto-Sizing

**Purpose**: The message pool free-list caps at 1 MiB by default regardless of available RAM. With large proxy lists, this pool is exhausted almost immediately under any real load — every packet above the cap falls back to a `make([]byte, ...)` GC allocation, adding constant allocation churn. Auto-sizing scales the cap to available RAM so the pool actually serves its purpose.

**Files Modified**: `provider/main.go`

**Changes**:
- `applyPoolAutoSize()` in `provider/main.go` — called at startup from `provide()`:
  - Detects effective RAM via the existing cgroup-aware `detectEffectiveRAMLimitBytes()`
  - Calls `connect.ResizeMessagePools(RAM / 32)` with floor 8 MiB and cap 256 MiB
  - Skipped when `URNETWORK_PROFILE=lowmem` (lowmem manages its own footprint)
  - Skipped when `--max-memory` is set (that path already calls `ResizeMessagePools(maxMemory/8)`)
  - Logs `[pool] message pool NMiB (RAM=NMiB)` once at startup

**Per-server effect (approximate)**:
- ATL (1.9 GiB RAM): ~61 MiB (was 1 MiB)
- ATL2 (4.7 GiB RAM): ~150 MiB (was 1 MiB)
- honk (23 GiB RAM): 256 MiB capped (was 1 MiB)

**How to Identify in New Upstream**:
- Search for `InitialMessagePoolByteCount` in `message_pool.go`
- Search for `ResizeMessagePools` call sites — verify `provide()` still calls it at startup
- If upstream changes the pool size class structure (2KB, 4KB, 16KB, 32KB, 64KB tiers), verify `Resize` still accepts a byte-count argument and divides by pool size internally

**Status**: ✅ Shipped in fix.14. Custom to this fork.

---

## 9. Outage Webhook and Health Heartbeat

**Purpose**: Operators managing fleets of providers have no push signal when a backend outage starts or clears. The only indicator was log spam (rate-limited auth errors). These two features give active and passive observability: push alerts on outage events, and a regular heartbeat line for liveness and memory trend monitoring.

**Files Modified**: `provider/main.go`, `transport.go`

**Changes**:

`transport.go`:
- Exported `IsBackendDegraded()` — wrapper around `isBackendDegraded()`. Degraded is reported only when **both** conditions hold: a consecutive-failure counter (`consecutiveBackendFails`) has crossed `backendDegradedFailThreshold` (3), and the last failure was within `backendDegradedWindow` (2 min). The counter is incremented at every auth/connect failure (H1 and H3 paths) and every contract OOB error, and reset to 0 on every successful connect **and** every successful OOB result. Because any one success resets the count, isolated transient timeouts never accumulate — only broad, sustained failure (a real outage) drives the counter past the threshold.

`provider/main.go`:
- `runHealthHeartbeat(ctx, startTime, profile)` — background goroutine, always runs:
  - Logs `[health] uptime=X profile=Y heap=ZMiB sys=WMiB connections=N` on a configurable interval (default 5 minutes)
  - Provides real-time visibility into active TCP/UDP proxy sessions (instrumented via `ip.go`)
  - Uses `runtime/metrics` (lock-free, no stop-the-world) rather than `runtime.ReadMemStats`
  - Interval set via `URNETWORK_HEALTH_INTERVAL` (Go duration string, min 1 minute)

**Node identity**: `URNETWORK_NODE_NAME` sets the node label in payloads. Auto-fallback: detects Docker via `/.dockerenv` and appends `(docker)` or `(binary)` to the hostname, so alerts from containers and bare binaries on the same host are distinguishable without configuration. Newlines stripped from env var to prevent log injection.

**How to Identify in New Upstream**:
- If upstream renames `lastBackendFailNano` / `consecutiveBackendFails` or refactors the degraded-state machinery, update the `IsBackendDegraded()` export in `transport.go`
- If upstream moves auth error handling out of `transport.go` (e.g., into a dedicated health module), check that both `lastBackendFailNano` and `consecutiveBackendFails` are still written at every auth and OOB failure path, and that the counter is reset to 0 at every success path (H1/H3 connect success and OOB success) — a missing reset would make the counter climb monotonically and produce false outages
- `runHealthHeartbeat` launch site is in `provide()` — if the provide function is refactored, ensure it still launches with the correct `ctx`

**Status**: ✅ Shipped in fix.14. Custom to this fork.

---

## 10. System Optimizer & Auditor

**Purpose**: Maximize system-level throughput and stability by automatically tuning kernel limits (ulimit, conntrack) for high-volume traffic.

**Files Added**: `audit.go`
**Files Modified**: `provider/main.go`, `scripts/Provider_Install_Linux.sh`

**Changes**:
- **System Auditor**: Runs on provider startup; passively checks host `ulimit -n`, `nf_conntrack_max`, and `tcp_timeout_established`. Logs `[audit]` warnings if host settings are suboptimal. Docker-aware hint tells users to run the optimizer on the host machine.
- **`urnet-tools optimize`**: New management command (requires root) that applies "Golden Fleet" settings:
  - **Auto-Install**: Installs `conntrack` on Arch, Debian, and RHEL distros.
  - **Boot Persistence**: Writes `nf_conntrack` to `/etc/modules-load.d/urnetwork.conf` to solve the systemd race condition where sysctl applies before the module loads.
  - `ulimit -n`: 1,048,576
  - `nf_conntrack_max`: 2,097,152 (standard across all RAM sizes based on fleet observations)
  - `nf_conntrack_tcp_timeout_established`: 3,600s (1h)
  - `net.ipv4.tcp_fin_timeout`: 10s
  - `net.ipv4.ip_local_port_range`: 1024 65535
  - `net.ipv4.tcp_tw_reuse`: 1
- **Persistence**: Writes settings to `/etc/sysctl.d/99-urnetwork.conf` and systemd service overrides.

**Status**: ✅ Shipped in fix.14 (unreleased).

---

## 11. Auto-Tune Performance Profile

**Purpose**: Dynamically scale internal buffer and contract settings based on detected system RAM. Replaces the "binary" choice between `lowmem` and `default` with a smart `auto` profile.

**Files Added**: `tuning.go`
**Files Modified**: `provider/main.go`, `util.go`

**Changes**:
- **`URNETWORK_PROFILE=auto`**: Opt-in profile that selects one of four tiers:
  - **Tier 1 (Low, <1.2GB)**: 128KB contracts, 32 seq buffers, 128KB TCP window, 512KB WebRTC.
  - **Tier 2 (Balanced, 1.2-3GB)**: 256KB contracts, 128 seq buffers, 512KB TCP window, 1MB WebRTC.
  - **Tier 3 (Perf, 3-8GB)**: 2MB contracts, 256 seq buffers, 4MB TCP window, 4MB WebRTC.
  - **Tier 4 (Extreme, >=8GB)**: 2MB contracts, 512 seq buffers, 8MB TCP window, 16MB WebRTC, GOGC 200, contract ramp scale 3.
- **Cgroup Awareness**: `DetectEffectiveRAMLimitBytes()` (moved to `util.go`) correctly reads limits in Docker/K8s environments.

**Status**: ✅ Shipped in fix.14 (unreleased).

---

## 12. Installer Robustness & Systemd Integration

**Purpose**: Make the install and optimize experience seamless across different execution contexts (Docker, root, regular user, etc.).

**Files Modified**: `scripts/Provider_Install_Linux.sh`

**Changes**:
- **Date Parsing Fix**: Python 3 `datetime.fromisoformat()` fails on ISO 8601 strings with `Z` suffix (Python < 3.11). Converted to `+00:00` before parsing. Fixes crashes when installer queries GitHub release metadata.
- **Root Installation Handling**: When running as root in a Docker container (no user session bus), installer gracefully warns instead of exiting on `systemctl --user enable` failure. Docker users can still proceed without systemd --user services; the provider binary works standalone.
- **Systemd Lingering Auto-Enable**: `urnet-tools optimize` now automatically enables lingering (`loginctl enable-linger <user>`) so systemd --user services persist after logout. This was previously a manual step users had to remember. Kept in `optimize` (not `install`) to defer root/sudo prompts to a single explicit optimization step.
- **Robust Tag Resolution**: Added a fallback to resolve the `latest` tag using GitHub HTTP redirects when the JSON API returns malformed data.
- **Direct URL Construction**: Fixed the download URL pattern to correctly include the `v` prefix in filenames and added `-f` to `curl` to prevent downloading 404 pages.
- **Robust ZRAM Manual Fallback**: The `optimize` command now includes a universal fallback for ZRAM enablement. If the distro-specific systemd service fails (common in restricted environments), the script manually initializes a ZRAM device via `zramctl` and `swapon`.
- **Simplified Proxy Management**: Added `proxy add` and `proxy clear` wrappers to `urnet-tools` to simplify bulk proxy operations without requiring long `provider` command arguments.

**How to Identify in New Upstream**:
- Search for GitHub release metadata fetching in the install script; if new date parsing logic appears, apply the `Z` → `+00:00` conversion.
- Verify `systemctl --user enable` failures are handled gracefully (warn, don't exit) for root/Docker contexts.
- Check if `loginctl enable-linger` is called somewhere; if not, add it to the optimize command for consistency.

**Status**: ✅ Shipped in fix.14. Purely operational improvements (no provider code changes).

---

## Porting Checklist for Future Upstream Versions

When merging a new upstream version (e.g., v3.24, v4.0):

### Pre-Merge
- [ ] Clone new upstream tag into a temporary branch: `git fetch upstream v<NEW> && git checkout -b upstream-new upstream/v<NEW>`
- [ ] Create new branch for porting: `git checkout -b upgrade-to-v<NEW>`

### Code Changes
- [ ] **Logging**: Verify `[net][s]select` is still at debug level; promote to info if needed (net_http.go)
- [ ] **Contract limit**: Update `InitialContractTransferByteCount` to 2 MiB (`mib(2)`) if reset to 16 KiB (transfer_contract_manager.go)
- [ ] **Error logging**: Check for new error paths; apply rate-limiting if spam appears ([t]auth, [contract]oob, [r]drop)
- [ ] **Docker**: If upstream adds Dockerfile, review and merge; preserve BUILD env var routing and multi-arch build
- [ ] **Makefile**: Preserve greenteagc, strip flags, version injection
- [ ] **Turbo mode**: Verify `TcpBufferSettings`, `SendBufferSettings`, `ReceiveBufferSettings`, and `WebRtcSettings` struct fields used in `applyTurboSettings` still exist; re-check field names if contract manager or IP stack is refactored
- [ ] **Per-proxy loop spam**: Scan any new functions or goroutine starts added inside the per-proxy provide loop (`provideWithProxy`). If a function logs an identical line or starts a monitor goroutine on every call, apply a `sync/atomic` once-guard (see Section 14 pattern)

### Testing
- [ ] Build for current platform: `go build -ldflags "-X main.Version=dev" -o provider_bin ./provider/main.go`
- [ ] Build multi-arch Docker: `docker buildx build --platform linux/amd64,linux/arm64 -t test:v<NEW> .`
- [ ] Run unit tests: `./test.sh`, which runs `-short -race` like CI (`-v` verbose, `-p` profiles)
- [ ] Smoke test with container: Start container, verify logs show `[net][s]select` at INFO level
- [ ] Verify contract behavior: Check logs for contract sizes (~2 MiB default batches; 128 KiB / 256 KiB under auto lowmem / explicit lowmem / balanced profiles)

### Post-Merge
- [ ] Update version tag: `git tag v3.23.0-fix.<N>`
- [ ] Update `FORK_CHANGES.md` if any changes modified or removed
- [ ] Push to GitHub: `git push origin upgrade-to-v<NEW>` → Create PR for review
- [ ] Document any upstream changes that affected our modifications in this file

---

## Files Safe to Skip During Upstream Merges

These files are fully custom or unlikely to change:
- `Dockerfile`
- `.github/workflows/build.yml`
- `provider/start_*.sh` (startup scripts)
- `FORK_CHANGES.md` (this file)

**Caution**: If upstream restructures directories (e.g., moves provider CLI or protocol buffers), review all custom files for import path changes.

---

## Known Upstream Additions to Monitor

These features from upstream should be reviewed before merging to ensure compatibility:
- **Log spam fixes** (upstream PR#180): Compare with our rate-limiting approach
- **Contract behavior changes**: If upstream ever increases contract sizes, reconsider our 2 MiB default choice
- **Outage handling** (v3.23.0-fix.9 validates this): Monitor for upstream improvements to outage detection/retry logic
- **Docker support**: If upstream adds official Docker build, evaluate vs. our custom Dockerfile

---

## Questions for Future Merges?

If a new upstream version introduces changes to files in the "Modified" list above, follow this process:
1. Generate diff: `git diff upstream/v3.23 HEAD -- [file]` to see exact change
2. Apply diff manually to new upstream version
3. Test the change in isolation (see Testing section)
4. Document any conflicts or assumptions in this file

---

**Maintained By**: @full-bars  
**Contact**: Reference GitHub issues in urnetwork-3.23-fix repo

---

## 13. Root Guard & Assisted User Setup

**Purpose**: Guide users away from running the provider as root on systemd hosts. Prevents "Failed to connect to bus" errors and improves fleet security by ensuring services run in a proper user session.

**Files Modified**: `scripts/Provider_Install_Linux.sh`

**Changes**:
- **`func_root_guard`**: Detects root execution on systemd hosts and provides an interactive menu to correct the deployment path.
- **Assisted Setup**: Automatically creates a dedicated `urnet` service user, detects the correct admin group (`wheel` or `sudo`) based on the Linux distribution, and enables systemd lingering.
- **`func_run_as_user`**: A hardened hand-off mechanism using `runuser`. It is **SELinux-aware** and correctly handles `XDG_RUNTIME_DIR` and `DBUS_SESSION_BUS_ADDRESS` propagation to ensure the user-level systemd bus is reachable even from a direct-root SSH session.

**Impact**:
- Verified stable on **Arch, AlmaLinux (RHEL), Debian, and openSUSE**.
- Eliminates "Permission Denied" errors during installation on SELinux-enforcing systems.
- Ensures all new fleet deployments follow security best practices.

**Status**: ✅ Shipped in v3.23.0-fix.15.

---

## 14. Startup Log Spam — Once-Per-Process Guards

**Purpose**: Prevent identical log lines from repeating once per proxy server on startup. With large proxy lists (~3000 proxies), functions that run inside the per-proxy `provideWithProxy` closure but produce global-state side effects were firing thousands of times.

**Root cause pattern**: Functions that belong logically at startup were placed inside the per-proxy closure. Settings mutation is correct per-proxy (each proxy gets its own `ClientSettings`/`LocalUserNatSettings`), but logging and goroutine starts are process-wide and must happen once.

**Files Modified**: `tuning.go`, `provider/main.go`

**Changes**:

- **`ApplyAutoTuning` (`tuning.go`)**: The `[tune] auto-profile` log line was emitted once per proxy. Added `autoTuneLogged atomic.Bool` and `autoTuneLogf` test seam. The log now fires exactly once per process via `CompareAndSwap`; per-proxy settings application (contract floors, buffer depths, GOGC, GOMEMLIMIT) is unchanged.

- **Eco memory monitor (`provider/main.go`)**: `go runEcoMemoryMonitor(ctx)` was called inside `provideWithProxy`, spawning one goroutine per proxy. Each goroutine polled independently on a 30-second ticker. Under memory pressure, all copies logged the same `[eco]` line and called `runtime.GC()` simultaneously — a log-spam and GC-storm bug. Added `ecoMonitorStarted atomic.Bool`, `startEcoMonitor` test seam, and `startEcoMonitorOnce()` wrapper. Both call sites (top-level eco profile check and per-proxy closure) now go through this wrapper so exactly one monitor goroutine starts per process.

**How to Identify in New Upstream**:
- When merging a new upstream, scan the per-proxy loop for any log calls or goroutine starts that produce global/identical output. The pattern to watch: a function called inside a proxy or connection loop whose log message would be identical across all iterations.
- Look for new monitoring goroutines added to `provideWithProxy` or equivalent — they should always be guarded.

**Status**: ✅ Shipped in v3.23.0-fix.15. Tests added: `TestApplyAutoTuningLogsOncePerProcess`, `TestApplyAutoTuningSkippedWhenProfileNotAuto`, `TestSelectTierThresholds`, `TestEcoMonitorStartsOnce`.

---

## 15. Dead-Proxy Health Report

**Purpose**: Provide a pure-observability per-heartbeat report of which proxies are dead vs degraded, a record of how many the fix.11 retry pulse recovers, and durable on-disk files so the picture survives RAMLOGS.

**Files Modified**: `connect/proxy_health.go`, `connect/transport.go`, `provider/main.go`, `provider/proxy_health_log.go`, `scripts/Provider_Install_Linux.sh`, `docker/scripts/proxy-health.sh`

**Changes**:
- `[health][proxies]` lines listing `dead` (never authenticated) and `degraded` (worked before, down now) proxies, plus transition counters.
- A `[pulse]` marker logs each retry sweep.
- Persistent state and event logs in `proxy_health.state` and `proxy_health.log` (default `~/.urnetwork`).
- Access commands: host `urnet-tools proxy health` and Docker `proxy-health`.

**Status**: ✅ Shipped in v3.23.0-fix.16.

---

## 16. Dialer Selection Error Suppression

**Purpose**: Reduce log spam during backend outages. When the backend is unreachable, `[net][s]select:` error logs fire hundreds per second across dialer variants (fragment, direct, reorder, etc.), making log analysis impossible. Rate-limit these errors to one per minute with suppression counts.

**Files Modified**: `transport.go`, `net_http.go`

**Changes**:

- **New atomic counters** (`transport.go`, lines 31-32):
  - `var lastSelectErrLogNano atomic.Int64`
  - `var suppressedSelectErrCount atomic.Int64`

- **New rate-limiting function** (`transport.go`, lines 83-96):
  - `func shouldLogSelectErr() (bool, int64)` — Exact mirror of existing `shouldLogAuthErr()` with only variable names changed. Same 1-minute window, same atomic CAS pattern for thread-safety, same suppression count swap.

- **Error log wrapper** (`net_http.go`, around lines 679-686):
  - Original: `self.log.Infof("[net][s]select: %s = %s\n", dialer.String(), result.err)` (was `glog.Infof(...)` before the glog→Logger refactor — see Section on logger de-globalization)
  - Now wrapped: `if ok, suppressed := shouldLogSelectErr(); ok { ... }`
  - Format: `[net][s]select: {variant} = {error} (N suppressed)` when suppressed count > 0, otherwise `[net][s]select: {variant} = {error}` for first error in window
  - The success log (the `success=N error=N` line) remains untouched (visible on every successful selection)

**Impact**:
- Normal operation: Success logs (`[net][s]select: {variant}`) appear regularly; error logs appear at normal rate
- Backend unreachable: Error logs suppressed to one per minute with count of suppressed attempts shown
- Log volume reduction: ~99% reduction during extended outages (hundreds/second → one/minute)

**How to Identify in New Upstream**:
- If upstream modifies the `[net][s]select` logging in `net_http.go` (the `self.log.Infof("[net][s]select: ...")` calls), ensure the error log line still exists
- If upstream adds new error logging in the serial-select path, consider applying the same rate-limiting pattern
- Verify `shouldLogAuthErr()` still exists and uses the same atomic-counter/CAS pattern (reference for this feature)

**Status**: ✅ Shipped in v3.23.0-fix.17. Follows established rate-limiting pattern used for `[t]auth error`, `[contract]oob error`, and `[r]drop` errors.

---

## 17. Proxy Hot-Reload Engine

**Purpose**: Allow adding and removing proxies from a running provider without incurring the massive 8-hour warmup penalty associated with a full process restart. Proxy slot assignments (`proxy[N]`) are address-stable across reloads.

**Files Modified**: `provider/main.go`, `proxy_health.go`, `provider/proxy_reload.go`, `provider/proxy_id.go`

**Changes**:
- **Stable IDs**: `proxy_id.go` assigns monotonic stable IDs based on IP/Port, saving state to `proxy.state`.
- **Watcher**: `proxy_reload.go` watches a `.reload` trigger file to stagger additions/deletions.
- **Signal Map**: A per-proxy context map allows cancelling individual proxies without touching healthy connections on others.

**Status**: ✅ Shipped in v3.23.0-fix.17.

---

## 18. JWT Smart Refresh (Self-Healing Auth)

**Purpose**: Reduce manual intervention and API load by validating JWT expiry locally and providing a "self-healing" mechanism for entrypoint scripts to refresh tokens automatically.

**Files Modified**: `provider/main.go`, `docker/scripts/start_jwt.sh`, `docker/scripts/start_stable.sh`, `docker/scripts/start_nightly.sh`, `provider/jwt_test.go` (added)

**Changes**:

- **Local Expiry Validation**: `provider/main.go` now parses the JWT locally using `validateJWTExpiry(token)` before any network call. If the token's `exp` claim is in the past (with a 30s leeway for clock skew), it returns `ErrTokenInvalid` immediately.
- **Exit Code 78**: The provider now exits with **exit code 78** specifically when an authentication token is invalid or expired. This distinguishes auth failures from transient network errors (exit 1) or clean shutdowns (exit 0).
- **Self-Healing Shell Logic**: All startup scripts trap exit code 78. When detected:
  - The stale `jwt` file is deleted.
  - The script attempts to re-authenticate using available credentials (`USER_AUTH`/`PASSWORD` or positional tokens).
  - Includes a re-auth attempt cap (3) and backoff logic to prevent API hammering if credentials themselves are invalid.
- **Auth Panic Guard**: Replaced 4 `panic` calls in the `provideAuth` path with structured error returns and added nil-guards for API response fields.

**How to Identify in New Upstream**:
- Search for `provideAuth` in `provider/main.go`; ensure it doesn't panic on API errors.
- Check if upstream adds its own JWT expiry check.
- If upstream changes the `AuthNetworkClientResult` structure, verify the nil-guards in `provideAuth`.

**Status**: ✅ Shipped in v3.23.0-fix.17.

---

---

## 19. Per-Proxy Failure Reason Tracking

**Purpose**: Track the reason each proxy fails (auth errors, transport drops, contract failures) via atomic counters on `proxyHealth`, so operators can distinguish recurring auth errors from transient timeouts without grepping logs.

**Files Modified**: `proxy_health.go`, `transport.go`, `provider/main.go`

**Changes**:
- New `ProxyFailureCounters` struct with atomic.Int64 fields: `AuthFailures`, `TransportDrops`, `ContractFailures`, `TimeoutFailures`
- `RecordProxyAuthFailure(index)` at H1/PT auth failure sites in `transport.go`
- `RecordProxyTransportDrop(index)` alongside `markProxyDown` in both transport defer blocks
- Counters exposed via `ProxyHealthStatus` as `AuthFailures`, `TransportDrops`, `TimeoutFails`, `ContractFails`

**Status**: ✅ Shipped in v3.23.0-fix.18.4.

---

## 20. Graceful Drain on Proxy Removal

**Purpose**: When a proxy is removed via hot-reload, wait for all active sessions (`ProxyBandwidth.Clients`) to finish before tearing down, instead of cancelling the context immediately. Zero billable traffic is interrupted.

**Files Modified**: `proxy_health.go`, `provider/proxy_reload.go`, `provider/main.go`

**Changes**:
- `ProxyBandwidthByAddress(addr)` lookup in `proxy_health.go`
- `drainingProxies` tracking map on `ProxyReloader` with `isDraining()` guard
- Removal loop in `reload()`: if clients > 0, spawns drain goroutine that polls until 0, then cancels context
- Re-add of same address during drain is safely skipped with a log line
- `reload()` returns immediately — drain runs in background, other adds/removes not blocked
- No timeout — process stays alive until all drains complete

**Status**: ✅ Shipped in v3.23.0-fix.18.4.

---

## 21. Proxy Benchmarking (Opt-In)

**Purpose**: Periodically measure per-proxy latency with staggered, opt-in probes. Two probe types: TCP connect time (raw network RTT to proxy SOCKS5 port) and SOCKS5 CONNECT RTT (end-to-end latency through the proxy to a configurable target).

**Files Added**: `provider/proxy_benchmark.go`
**Files Modified**: `proxy_health.go`, `provider/main.go`

**Changes**:
- `LatencyNs` / `SocksLatencyNs` atomic.Int64 fields on `ProxyBandwidth`
- TCP connect probe every 5 min (~400 B/probe) — measures raw network RTT
- SOCKS5 CONNECT probe every 15 min (~800 B/probe) — measures end-to-end proxy latency
- Random startup jitter (0–5 min) prevents thundering herd at the benchmark endpoint
- Results exposed in `ProxyHealthStatus` as `LatencyMs` / `SocksLatencyMs`

**Configuration**:
- `URNETWORK_PROXY_BENCHMARK=true` — enables benchmarking (off by default)
- `URNETWORK_PROXY_BENCHMARK_ENDPOINT=connect.bringyour.com:443` — SOCKS5 CONNECT target

**Bandwidth estimate at scale (both probes, 10k proxies)**:
- TCP connect only: ~35 GB/month
- SOCKS5 CONNECT only: ~69 GB/month
- Total: ~104 GB/month

**Status**: ✅ Shipped in v3.23.0-fix.18.4.

---

## 22. Bandwidth Hub Dashboard

**Purpose**: Live fleet monitoring dashboard that aggregates bandwidth reports from all provider nodes. Shows per-node traffic rates (Mbps), billable vs total traffic, per-proxy drilldown with status/age/bytes, sortable columns, and auto-refresh.

**Files Modified**: `hub/main.go` (new), `provider/bandwidth_reporter.go`

**Changes**:
- New `hub/` directory with standalone dashboard server
- **Rate tracking**: Delta between consecutive reports computes RX/TX Mbps per node
- **Billable distinction**: `proxyReport` struct carries both `TotalRX/TX` and `BillRX/TX`; dashboard displays both
- **Per-proxy drilldown**: Click any node row to expand its full proxy list with individual metrics
- **Auto-refresh**: 30s countdown with toggle; full page reload on expiry
- **Sortable columns**: 12 sortable columns with numeric-aware sorting and direction indicators
- **Status badges**: Color-coded up/connecting/degraded proxy counts per node
- **Heartbeat health**: Green/yellow/red dot based on report freshness
- **JSON API**: `/api/nodes` returns full node state for external tooling
- **Bandwidth reporter**: Posts to `/api/report` hub endpoint, skips empty reports, includes connecting count

**Running the hub**:
```sh
./hub -addr :8080 -data /path/to/data
```

**Configuring provider reporting**:
```sh
URNETWORK_REPORT_URL=http://HUB_IP:8080
```

**Status**: ✅ Shipped in v3.23.0-fix.19. ⚠️ **Deprecated** - hub removed in v3.23.0-fix.32.0 (see §165).

---

## 23. Proxy Startup Pacing & Pace Monitor

**Purpose**: Prevent thundering-herd WebSocket dials when starting a provider with large proxy lists (500+). A jittered stagger spreads initial connections across a configurable window, and a pace monitor logs warmup progress every 30s until the fleet is up.

**Files Modified**: `provider/main.go`, `proxy_health.go`, `proxy_health_test.go`

**Changes**:
- `backoffPacer(n)` — waits `n × stagger_ms ± 50% jitter` before dialing
- `paceMonitor(ctx)` — background goroutine logs warmup progress at 30s intervals, then exits once warmup is complete
- Warns (⚠) when <50% up with >10 connecting; marks done (✓) when >90% up with <5 connecting, then returns
- Pulse log now includes connecting count from health snapshot
- `ProxyHealthSnapshot()` extended to return `connecting []string` (5th return value)
- `proxyIndex()` for native direct transports now correctly returns `index=0, ok=true`

**Configuration**:
- `URNETWORK_PROXY_STAGGER_MS=1000` — base stagger per proxy (default 1000, min 10)

**Log examples**:
```
[pace] ⚠ warmup: 47/200 up (24%), 150 connecting, 3 done
[pace] warmup: 142/200 up (71%), 55 connecting
[pace] ✓ warmup: 196/200 up (98%), 4 connecting — done
```
Once the `✓ done` line is logged, `paceMonitor` exits. No further `[pace]` output is produced.

**Breaking**: `ProxyHealthSnapshot()` now returns 5 values. Update any custom callers.

**Status**: ✅ Initial pacing shipped in v3.23.0-fix.19. Goroutine exit fix shipped in PR #122.

---

## 24. Zero-Contention Proxy Health Tracking (O(1) Lookup)

**Purpose**: Eliminate CPU spikes and lock contention during mass proxy reconnects and hot-reloads. The provider used to perform an `O(N)` scan across all proxies under a global mutex lock for every bandwidth update or health query.

**Files Modified**: `proxy_health.go`, `provider/proxy_reload.go`, `transport.go`

**Changes**:
- Replaced the global `O(N)` array scan with an address-based pointer index map (`map[string]*proxyHealth`) inside `proxyHealthRegistry`.
- `ProxyBandwidthByAddress` and `ProxyHealthByAddress` now perform instant `O(1)` direct memory lookups.
- Reduced the scope of `proxyHealthMu` to only protect structural changes (adds/removes) rather than read-only bandwidth queries.

**Status**: ✅ Shipped in v3.23.0-fix.21.1.

---

## 25. TLS Session Lock-Ordering Deadlock Fix

**Purpose**: Fix a chronic, silent deadlock that could permanently freeze live nodes and CI tests. The `EncryptionSessionManager` and `peerEncryptionSession` locks were occasionally acquired in inverted order between the idle-reaping background timer and active TLS handshakes.

**Files Modified**: `transfer_encrypt.go`

**Status**: ✅ Shipped in v3.23.0-fix.21.1.

---

## 26. Message Pool Race Fix & Orphaned Buffer Leak

**Purpose**: Close two silent correctness bugs in the memory recycling subsystem found during a scheduled code review.

**Files Modified**: `message_pool.go`

**Changes**:

*Bug 1 — Share/Return race*: When `MessagePoolReturn` and `MessagePoolShare` ran concurrently on the same buffer, `Return` could reset the metadata (tag, flags, count to zero) and call `pool.Put()` while `Share` had already read count=1 and was about to increment it. The returning goroutine's `pool.Put()` would race a `pool.Get()` in a third goroutine, handing out the buffer before `Share` finished. Fixed by moving the metadata reset (`tag=0, flags=0, count=0`) inside the `stateLock` closure, so any concurrent `Share` that reads the count under the same lock sees count=0 and returns `false` before the buffer reaches the freelist.

*Bug 2 — Orphaned buffer leak in `ProtoMarshalWithTag`*: The function called `proto.Size` to estimate serialized size, grabbed a pool buffer of that size, then passed it to `proto.MarshalAppend`. If the estimate was too small, `MarshalAppend` allocated a new backing slice and returned it — abandoning the pool buffer. The orphaned buffer was never returned, accumulating as a steady GC-allocation leak. Fixed by comparing `cap(out) != cap(buf)` after the marshal; a cap change indicates reallocation, and the original buffer is explicitly returned to the pool.

**How to Identify in New Upstream**:
- Look for `MessagePoolReturn` in `message_pool.go` — verify metadata reset happens inside `stateLock`
- Look for `ProtoMarshalWithTag` — verify a cap-change guard returns the original buffer on reallocation

**Status**: ✅ Shipped in v3.23.0-fix.21.2 (PR #78).

---

## 27. CI Full Test Suite

**Purpose**: Replace a hand-picked test allowlist with auto-discovery so new tests are never silently skipped and Go's race detector catches concurrency bugs (like the one in §26) automatically.

**Files Modified**: `.github/workflows/build.yml`, `message_pool_test.go`

**Changes**:
- CI test step replaced: `go test -run TestFoo|TestBar` → `go test -short -race -timeout 600s ./...`
- `TestMessagePoolShare` fixed: assertion was checking against the old maximum bucket size (4 KiB) before the pool gained larger buckets (16 KiB, 32 KiB, 64 KiB). Updated to use `pools[len(pools)-1].size` dynamically.
- Added daily drift monitor job (`monitor-sibling-drift`) in `.github/workflows/upstream_monitor.yml` that checks `full-bars/connect` for new commits to critical files and posts a Discord "port check" alert.

**Status**: ✅ Shipped in v3.23.0-fix.21.2 (PR #79, #81).

---

## 28. Hub Report Visibility & Reporter Startup Jitter

**Purpose**: Surface silent hub reporting failures in logs, and prevent thundering-herd on fleet restart.

**Files Modified**: `provider/bandwidth_reporter.go`

**Changes**:
- `runBandwidthReporter`: non-2xx HTTP responses now log `[report] hub rejected report: <status>` instead of silently moving on.
- Added random startup jitter (0 to one full interval) before the first report POST. Without this, all providers that restart together (e.g., after a fleet update) post on the same wall-clock boundary, spiking the hub. Mirrors the existing jitter pattern in `proxy_benchmark.go`.

**Status**: ✅ Shipped in v3.23.0-fix.21.2 (PR #80, #82). ⚠️ **Deprecated** - hub removed in v3.23.0-fix.32.0 (see §165).

---

## Exit Code Reference

All non‑zero exit codes write a `FATAL [exit <code>]: ...` line to both stderr (Docker logs) and the ramlog file (`/dev/shm/urnetwork.log`) via `shmLogFatal` before terminating.

| Code | Meaning |
|------|---------|
| 0 | Clean shutdown |
| 10 | `auth`: home directory not found |
| 11 | `auth`: login request failed (network) |
| 12 | `auth`: API rejected the login credentials |
| 13 | `auth`: account requires additional verification via the app |
| 14 | `auth`: auth code request failed (network) |
| 15 | `auth`: auth code rejected (expired or single‑use code reused without persistent volume) |
| 16 | `auth`: could not create `~/.urnetwork` directory for JWT storage |
| 20 | `provide`: proxy file cannot be read |
| 21 | `provide`: proxy file contains no valid entries |
| 40 | `logs`: ramlog file not found (is `URNETWORK_RAMLOGS=1` set?) |
| 50 | `proxy refresh`: proxy state file not found |
| 51 | `proxy refresh`: provider is not currently running |
| 52 | `proxy refresh`: provider has not reached the 8‑hour warmup threshold (use `--force` to override) |
| 53 | `proxy refresh`: could not acquire the proxy lock (another operation in progress) |
| 54 | `proxy refresh`: could not read the proxy source file |
| 55 | `proxy refresh`: could not determine the reload trigger path |
| 56 | `proxy refresh`: could not write the reload trigger |
| 60 | `proxy remove-dead`: provider is not currently running |
| 61 | `proxy remove-dead`: provider has not reached the 65‑minute dead‑confirmation threshold |
| 62 | `proxy remove-dead`: could not update the proxy source file |
| 63 | `proxy remove-dead`: could not acquire the proxy lock |
| 64 | `proxy remove-dead`: could not write the reload trigger |
| 78 | `provide`: JWT expired or invalid — startup scripts intercept this code to delete the stale JWT and re‑authenticate |

**Status**: ✅ Shipped in v3.23.0-fix.19.

---

## 29. Expanded RAMLOGS & Enhanced Log Triage

**Purpose**: Provide a larger diagnostic window for high-volume nodes and simplify log extraction for troubleshooting without requiring full journald access.

**Files Modified**: `provider/shmlog_linux.go`, `scripts/Provider_Install_Linux.sh`

**Changes**:
- `shmLogMaxSize`: Increased the in-memory log buffer from 1 MiB to 5 MiB. This allows the provider to retain more history in RAM (critical for high-throughput nodes with frequent log events) while still avoiding disk I/O.
- `urnet-tools logs`: Added subcommands to control output:
    - `all` / `full`: Streams the entire buffer from the beginning (useful for capturing startup sequences after the buffer has rolled over in normal tail mode).
    - `dump`: Copies the current RAM buffer to `~/urlogs.txt` and exits. Simplifies log gathering for operators on remote systems.

**Status**: Released in v2026.11.20-1103478850-meso.

---

## 30. Security: QUIC Handshake Memory Exhaustion Fix

**Purpose**: Protect providers against a vulnerability where an unauthenticated remote attacker could cause the provider to allocate excessive memory during the QUIC handshake, potentially leading to an OOM crash.

**Files Modified**: `go.mod`, `go.sum`

**Changes**:
- Bumped `github.com/quic-go/quic-go` from `v0.59.0` to `v0.59.1`.
- This version includes protection against handshakes that attempt to stall or leak memory before authentication is complete.

**Status**: Released in v2026.11.20-1103478850-meso.

---

## 31. Proactive Periodic JWT Refresh

**Purpose**: Ensure JWT tokens never expire under normal operation by proactively refreshing every 7 days, with a 48-hour expiry fallback as safety net.

**Files Modified**: `provider/main.go`

**Changes**:
- Tracks last successful refresh timestamp on disk (`~/.urnetwork/jwt_last_refresh`)
- **Primary mechanism**: Refreshes every 7 days regardless of token expiry, ensuring continuous service
- **Secondary fallback**: Also refreshes if token gets within 48h of expiry (catches failures in primary mechanism)
- **Startup jitter**: 0-9 minute random delay before first check to desynchronize fleet

**Benefit**: Eliminates the risk of tokens expiring unexpectedly. Multi-day outages don't cause exit-78 failures because the 48h expiry buffer provides recovery time even if weekly refresh is missed. All auth modes benefit equally via JWT-to-JWT mechanism.

**Status**: Released in v2026.11.20-1103478850-meso.

---

## 32. Proxy URL Sources

**Purpose**: Let the provider track a live, rotating proxy list (e.g. a free SOCKS5 feed) without manual re-downloading, re-importing, or duplicate-checking. Previously the only input was a static `proxy.txt`/`proxy add`.

**Files Modified**: `provider/proxy_url.go`, `provider/proxy_url_source.go`, `provider/main.go`, `provider/proxy_reload.go`, `provider/proxy_state.go`

**Changes**:
- `--proxy_url=<url>` / `PROXY_URL` (comma-separated for multiple sources) — fetches on an interval (`--proxy_url_refresh`, default `15m`) and merges new entries into the same hot-reload desired-set pipeline used by `--proxy_file`. Already-running proxies (by address) are never disturbed.
- `--proxy_url_max=<n>` / `PROXY_URL_MAX` — caps total URL-sourced proxies; once hit, new entries are skipped rather than evicting existing ones.
- `--proxy_dead_cleanup_scope=url|all|none` (default `none`) / `--proxy_dead_cleanup_interval` (default `24h`) — automatic dead-proxy cleanup, scoped by where a proxy was added from (`url`, `file`, `internal`) so cleanup of a noisy public list never touches hand-curated entries unless explicitly widened to `all`.
- `urnet-tools proxy add-source <url>` / `remove-source <url>` — manage sources at runtime; `add-source` triggers an immediate fetch and persists the URL across restarts.
- v1 list format: plain text, one proxy per line, optional `socks5://` prefix; blank lines and `#` comments ignored; non-SOCKS5 prefixed lines skipped with a warning rather than failing the whole fetch.
- Every proxy is tagged with its source (`url`, `file`, `internal`) in `proxy.state`, which is what cleanup scoping and dedup keys off of.

**Fixed during live deployment hardening** (discovered running a 1600+ proxy free list against this feature in production):
- `reload()` checked for an empty desired set *before* merging in the URL-sourced cache, so a URL-only configuration (no `--proxy_file`) was treated as "remove everything" on every reload cycle.
- The added-proxy stagger used a fixed `100ms × i` delay instead of the existing jittered `backoffPacer`, so a large URL-sourced batch landed on the auth API in a near-simultaneous burst instead of spread out.
- HTML error-page bodies from the auth API (e.g. a 429 from an upstream rate limiter) were logged verbatim instead of collapsed — see #35.
- A proxy whose addresses came only from a URL source had no path to retry after exhausting `maxAuthFailures`, since the existing hourly-pulse retry only covered file/manually-added proxies; it now auto-retries 15 minutes after giving up.

**Docs**: [Proxy URL Sources](docs/Proxy-URL-Sources.md), [design doc](docs/design/proxy-url-source-design.md).

**Status**: ✅ Shipped, pending next tagged release.

---

## 33. Proxy State File Not Written Until First Reload

**Purpose**: Fix `urnet-tools proxy refresh` failing with `FATAL [exit 51]: provider does not appear to be running` on a brand-new provider with 0 proxies — the status check read `proxy.state`, which previously wasn't written until the first hot-reload occurred.

**Files Modified**: `provider/main.go`, `provider/proxy_state.go`

**Changes**:
- The provider now unconditionally writes `proxy.state` at startup, even with zero proxies configured.
- A zero/missing `started_at` timestamp is healed during normal heartbeat execution instead of only at hot-reload time.

**Status**: ✅ Shipped, pending next tagged release.

---

## 34. Hot-Reload Added-Proxy Visibility

**Purpose**: A hot-reload that *adds* proxies (editing `--proxy_file`, or a URL source landing new entries) printed nothing beyond per-removal lines, making it hard to confirm the reload actually picked up new proxies without cross-checking `proxy.state` by hand.

**Files Modified**: `provider/proxy_reload.go`

**Changes**:
- Hot-reload now prints `[proxy] reload: adding N proxies:` followed by the same per-proxy `proxy[%d] addr (user/pass)` line format used at startup, for every proxy the reload adds.

**Status**: ✅ Shipped, pending next tagged release.

---

## 35. 429-Aware Auth Retry Backoff & Global Adaptive Rate Limiter

**Purpose**: Two related problems surfaced testing the Proxy URL Sources feature against a large, low-quality free proxy list: (1) a rate-limited (429) auth attempt retried on the same flat jitter as an ordinary timeout, so a proxy that got 429'd kept re-hitting the API at the same rate that triggered the 429; (2) even with per-attempt backoff scaled to the 429, hundreds of proxies starting or retrying concurrently still hammer the API in aggregate, since no single proxy's backoff has visibility into how many siblings are doing the same thing at the same time.

**Files Modified**: `provider/main.go`, `provider/auth_rate_limiter.go` (new)

**Changes**:
- `proxyAuthRetryDelay(err, attempt)`: a 429/"Too Many Requests" error now waits `attempt × 5s + jitter`, capped at 60s, instead of the flat `0.5–10.5s` jitter used for every other error.
- `formatDuration`: omits the redundant hours segment when zero (`15m` instead of `0h 15m`) — surfaced by the above logging the new scaled delays.
- `authRateLimiter` (`golang.org/x/time/rate`-backed): a single process-wide token bucket that every auth attempt — first try and retry alike — waits on (`Wait(ctx)`) before calling the API, instead of relying on uncoordinated per-proxy backoff to bound aggregate request rate.
  - AIMD-adaptive: starts at the believed ceiling (10 req/s, burst 15, so an initial batch of proxies isn't artificially slow-ramped), halves on any 429 (floor 1 req/s), and creeps back up by 1 req/s after 20 consecutive non-429 results (ceiling 10 req/s).
  - A 2-second cooldown between adjustments prevents a burst of already-in-flight 429s (issued before the first cut takes effect) from each triggering their own additional cut.
  - Logs `[proxy][authrate] 429 received — cutting auth rate X -> Y req/s` and the equivalent on recovery, so the adaptation is visible in normal operation.

**Status**: ✅ Shipped, pending next tagged release.

---

## 36. v3.23.0-fix.23 - Various Enhancements & Fixes

### SOCKS5 Handshake Probe (Was TCP-Only)

The TCP connect probe now performs a full SOCKS5 handshake (`0x05 0x01 0x00` greeting + response) instead of a bare TCP connect. This verifies the proxy actually speaks SOCKS5 before marking it as reachable, eliminating false positives from hosts that accept TCP connections but aren't functioning SOCKS5 proxies.

**Files Modified**: `provider/proxy_benchmark.go`

**Status**: ✅ Shipped in v3.23.0-fix.23.

---

## 37. Bounded Auth Concurrency

**Purpose**: Prevent resource exhaustion when many proxies attempt authentication simultaneously.

**Files Modified**: `provider/main.go`

**Change**:
- Introduced a concurrency semaphore limiting in-flight auth attempts to 5.
- When the limit is reached, additional auth attempts block until a slot opens, ensuring auth API calls remain bounded regardless of proxy list size.

**Status**: ✅ Shipped in v3.23.0-fix.23.

---

## 38. Contract Logging - No Longer Rate-Limited

**Purpose**: Ensure every contract event is visible in logs for debugging and earnings verification.

**Files Modified**: `transfer.go`

**Change**:
- Contract lifecycle events (`[contract] acquired`, `[contract] denied`, `[contract] oob`) are now logged unconditionally — no rate-limiting applied.
- Previously, contract errors were suppressed during high-churn periods. Now every event is recorded for complete auditability.

**Status**: ✅ Shipped in v3.23.0-fix.23.

---

## 39. ControlPingTimeout Enabled (30s Keepalive)

**Purpose**: Detect silent connection drops to the control plane faster.

**Files Modified**: `transport.go`

**Change**:
- `ControlPingTimeout` set to 30 seconds, enabling active keepalive pings on control-plane connections.
- Previously disabled, this ensures the provider detects a dead control connection within 30 seconds rather than waiting for the next application-level message or TCP timeout.

**Status**: ✅ Shipped in v3.23.0-fix.23.

---

## 40. Stale `proxy.lock` Detection After Crash

**Purpose**: Automatically detect and clean up stale lock files left behind after a provider crash, preventing "another operation in progress" errors on restart.

**Files Modified**: `provider/proxy_state.go`

**Change**:
- On startup, the provider checks if `proxy.lock` exists and whether the process that created it is still alive.
- If the owning process is gone, the lock file is removed and a warning is logged (`[proxy] cleaned stale lock from PID <N>`).
- Prevents manual intervention after a crash.

**Status**: ✅ Shipped in v3.23.0-fix.23.

---

## 41. Admission Gate Slot Leak Fixed

**Purpose**: Close a resource leak where admission gate slots were not released on certain error paths, causing the provider to gradually exhaust its admission budget and reject new connections.

**Files Modified**: `admission.go`

**Change**:
- All error return paths in the admission gate now properly release the acquired slot via `defer` or explicit release calls.
- Previously, a subset of early-exit paths skipped the release, leaking one slot per occurrence until the gate capacity was exhausted.

**Status**: ✅ Shipped in v3.23.0-fix.23.

---

## 42. Raised Default Throughput Ceilings

**Purpose**: Remove conservative defaults that artificially capped throughput on medium-to-large nodes. The fork's previous defaults were designed for memory-constrained environments, leaving significant bandwidth unused on production hardware.

**Files Modified**: `transport.go`, `ip.go`, `tuning.go`, `transfer_contract_manager.go`

**Changes**:
- **TransportBufferSize**: 1 → 16. Only 1 message was buffered in-flight between the protocol framer and WebSocket writer. This serialized all upstream traffic regardless of available bandwidth. Now matches the transfer buffer depth.
- **TCP/UDP MaxWindowSize**: 1 MiB → 4 MiB. Removes the ~160 Mbps per-connection throughput ceiling at 50ms RTT. UDP window raised to match.
- **applyTier3 sets actual performance values**: Previously `URNETWORK_PROFILE=auto` on 4GiB+ boxes left all settings at defaults. Now applies 2 MiB initial contracts, 256-depth IP buffers, 4 MiB TCP window, and 4 MiB transfer queues.
- **Tier 4 Extreme added for >= 8 GiB**: New `applyTier4` applies turbo-v8-equivalent settings (8 MiB windows, 16 MiB queues, 512 seq buf, GOGC 200) with a contract ramp scale of 3.
- **ContractTransferByteSeqScale**: 4 → 2. Reaches the 128 MiB standard contract in 2 sequences instead of 4, halving cold-start ramp time. Previously only turbo profiles got this.

**Status**: ✅ Shipped in v3.23.0-fix.24.

---

## 43. Relaxed Client-Side Auth Rate Limiter

**Purpose**: The server-side ConnectionRateLimit already caps auth connections per client IP hash (~200 conns/60s). The client-side limiter at 1 req/s (burst 3) was unnecessarily serializing fleet warmup on top of the server's own limits.

**Files Modified**: `provider/auth_rate_limiter.go`, `provider/auth_rate_limiter_test.go`

**Changes**:
- Default min: 1 → 20 req/s, max: 10 → 200 req/s, burst: 3 → 50
- Added `URNETWORK_AUTH_UNLIMITED=true` env var to bypass the limiter entirely
- The limiter is preserved (not removed) because it still provides adaptive 429 backoff protection

**Status**: ✅ Shipped in v3.23.0-fix.24.

---

## 44. CPU-Scaled MultiRaceClientCount

**Purpose**: Replace the hardcoded MultiRaceClientCount (2) with a value that scales with available CPU cores. More parallel sends at connection-establishment time means higher chance of winning the first-packet race.

**Files Modified**: `ip_remote_multi_client.go`, `ip_remote_multi_client_test.go`

**Changes**:
- Added `defaultMultiRaceClientCount()` function: 1-2 cores → 4, 3-4 cores → 6, 5-8 cores → 8, 9+ cores → 12
- The race cost is purely transient (parallel sends only at connection-establishment, not per-packet)

**Status**: ✅ Shipped in v3.23.0-fix.24.

---

## 45. Dynamic ContractFillFraction Based on RTT

**Purpose**: Replace the static ContractFillFraction (0.7) with a value that adapts to observed round-trip time. On high-latency links, contract bytes drain faster relative to the API round-trip, so more headroom prevents pipeline stalls. On low-latency links, we can fill closer to capacity.

**Files Modified**: `transfer.go`, `transfer_rtt.go`, `transfer_rtt_test.go`

**Changes**:
- Added `MeanRtt()` public method to `RttWindow`
- Added `computeFillFraction(meanRtt, fallback)`: RTT ≤ 100ms → 0.85, ≥ 1000ms → 0.50, linear interpolation between
- `SendSequence.contractFillFraction()` now delegates to `computeFillFraction`, falling back to the static settings value when no RTT data is available
- Added 3 unit tests for MeanRtt and fill fraction computation

**Status**: ✅ Shipped in v3.23.0-fix.24.

---

## 46. Sharded Packet Dispatch

**Purpose**: Replace the single-goroutine packet dispatch loop in LocalUserNat with N shard goroutines (one per CPU, capped at 16). Each shard has its own buffer instances and processes packets independently.

**Files Modified**: `ip.go`, `ip_test.go`

**Changes**:
- Packets are routed to shards via a deterministic FNV-1a flow hash of the IP 4-tuple (source/dest IP + ports), ensuring per-flow affinity
- Each shard runs its own `select` loop with independent UDP/TCP buffer instances
- `CallbackList` is already mutex-protected, so concurrent receives across shards are safe
- Added 7 unit tests for flowHash and pickShard

**Status**: ✅ Shipped in v3.23.0-fix.24.

---

## 47. MultiRaceClientCount to 16 (Unconditional)

**Purpose**: The CPU-based tier system (10-14-16) was unnecessarily conservative. All race goroutines are I/O-bound (block on network response), so single-core nodes benefit just as much as multicore ones. The runtime actually races `min(16, len(healthyProviders), packetBudget)`, so the value is just a ceiling — no downside to setting it high.

**Files Modified**: `ip_remote_multi_client.go`, `ip_remote_multi_client_test.go`

**Change**: `MultiRaceClientCount` = 16 on all platforms, replacing the CPU-tier function.

**Status**: ✅ Shipped in v3.23.0-fix.24.1.

---

## 48. CI Pipeline Improvements

**Purpose**: Faster feedback and less wasted compute during PR checks.

**Files Modified**: `.github/workflows/build.yml`, `.github/workflows/release.yml`

**Changes**:
- `build-and-push` now `needs: test-and-lint` — skips Docker build on failing PRs (~3 min saved)
- Re-added Go module cache (`~/go/pkg/mod`) alongside existing build cache
- Go tests (with `-race`) run before shell installer tests
- Fixed release.yml `checkout@v4` → `v6`, added caching

**Status**: ✅ Shipped in v3.23.0-fix.24.1.

---

## 49. Per-Minute Earning Windows (Independent Goroutine)

**Purpose**: Give operators real-time earning visibility without waiting for the ~5-minute health heartbeat. A separate goroutine polls `ProxyHealthSnapshot()` for cumulative billable across all proxies every 60 seconds and emits rolling windows.

**Files Modified**: `provider/main.go`

**Change**:
- Added `runEarningWindows(ctx)` — standalone goroutine with a 1-minute ticker
- Tracks cumulative billable (BillableRx + BillableTx) across all proxies each tick
- 60-sample ring buffer stores per-minute deltas with counter-reset guard
- Computes rolling sums: 1m, 5m, 15m, 60m
- Emits: `[earn] billable_1m=X billable_5m=Y billable_15m=Z billable_60m=W active=yes|no`
- `active=yes` when billable_1m > 0, `active=no` when idle
- Partial windows during warmup (no silent gaps before 60 minutes of data)
- Silent when `ProxyHealthCount() == 0` (non-proxy mode)
- Launched in `provide()` alongside other goroutines

**Status**: ✅ Shipped in v3.23.0-fix.24.8 (PR #121).

---

## 50. `urnet-tools update -f` Stops, Updates, and Restarts Automatically

**Purpose**: `urnet-tools update -f`/`--force` previously only swapped the binary on disk and printed "Restart the service when convenient" — the running provider was never touched, so unattended/scripted updates left the old binary running until a human intervened.

**Files Modified**: `urnet-tools` (or equivalent installer/update script)

**Change**:
- `stop_systemd_units()` now distinguishes a plain update from a force-update
- With `-f`/`--force`: stop the running provider (no confirmation prompt) → replace binary → restart the service automatically
- Plain `urnet-tools update` (no `-f`) is unchanged: swap binary in place, leave the service running, so auto-update timers are unaffected

**Status**: ✅ Shipped in v3.23.0-fix.24.9 (PR #125).

---

## 51. Hub Dashboard Per-Proxy Earning Column

**Purpose**: Make it visible at a glance which proxies (and nodes) are actively carrying billable traffic versus sitting up but idle, without digging through provider logs node by node.

**Files Modified**: `hub/main.go`

**Change**:
- New in-memory tracking on `store` (`prevBillable`, `earning` maps, nodeID → proxyID) computed in `upsert()` from the billable-bytes delta against the previous report
- `earning=yes` when a proxy's billable bytes (`BillRX+BillTX`) grew since the previous report **and** it currently has active clients — same criteria as the provider's own `[traffic]` log line
- Rendered in three places: per-proxy detail table (`Yes`/`No` badge), per-node summary row (`X/Y` earning count), and the top fleet summary bar (fleet-wide total)
- No wire format or SQLite schema change — purely a hub-side computed/rendered signal

**Status**: ✅ Shipped in v3.23.0-fix.24.9 (PR #124). ⚠️ **Deprecated** - hub removed in v3.23.0-fix.32.0 (see §165).

---

## 52. `[profit]` Heartbeat and `[contract]` Close Utilization Logging

**Purpose**: The 5-minute `[health]` heartbeat and 1-minute `[earn]` rolling windows are too coarse to answer "is billable traffic moving right now," and `[contract] acquired` only shows a contract was granted, never how much of it actually got used.

**Files Modified**: `provider/main.go`, `transfer_contract_manager.go`

**Change**:
- Added `runProfitHeartbeat(ctx)` — standalone goroutine with a 15-second ticker, using `ProxyHealthSnapshot()` (safe — doesn't disturb the health heartbeat's dead/recovered baseline)
- Sums billable bytes (`BillableRx+BillableTx`) and `Clients` across all proxies each tick; `earning=yes` when billable bytes grew since the last tick **and** clients > 0
- Emits: `[profit] earning=yes|no clients=N rate=X` (rate via existing `fmtRate` helper, e.g. `4.5 MB/s`)
- Log throttling to avoid flooding quiet/warmup periods: `earning=yes` logs every 15s tick; `earning=no` logs only on the first occurrence, on the immediate yes→no transition (so the exact stop time is visible), or after ≥5 minutes since the last log
- Added a `[contract] closed acked=X allotted=Y util=Z% destination=W` line in `CloseContractWithCheckpoint`, pairing with the existing `[contract] acquired size=X destination=Y` line — shows how much of a granted contract actually got used before it closed

**Status**: ✅ Shipped in v3.23.0-fix.24.9 (PR #126).

---

## 53. File Proxies Start Before URL-Sourced Proxies on Boot

**Purpose**: Operator-curated paid proxy lists loaded via `--proxy_file` should start authenticating before URL-scraped free proxies. The URL fetcher was racing ahead during startup, causing file-based proxies to queue behind URL proxy probes.

**Files Modified**: `provider/main.go`

**Change**:
- Moved `go runProxyURLFetcher(ctx)` and `go runProxyURLCleanup(ctx)` from line 1583 to line 2056 — after `reloader.StartWatcher(ctx)` ensures file proxies are fully loaded first
- No new env vars or CLI flags (YAGNI) — file-before-URL is the correct default by design
- No behavioral change after startup: URL refresh/cleanup tickers and hot-reload behavior are identical

**Status**: ✅ Shipped in v3.23.0-fix.24.9 (PR #127).

---

## 54. URL-Sourced Proxy Give-Up Backoff and Eviction

**Purpose**: Replace the flat 15-minute give-up-to-retry cycle for URL-sourced proxies with an escalating per-address backoff, and permanently evict addresses that prove hopeless after enough cycles. Fix a discovered bug where lifetime failure/give-up counters were silently wiped during the wait window between cycles.

**Files Modified**:
- `provider/proxy_failure_history.go` — added `giveUps` map, `RecordGiveUp`/`GiveUpCount` methods, extended `Reset`/`Prune` to cover new counter
- `provider/main.go` — added `proxyURLGiveUpRetryDelay` (15m→30m→1h→2h→4h→8h→16h→24h, +20% jitter), `proxyURLGiveUpEvictAfterCycles=4`; rewrote give-up site to use escalating delay and eviction; rewrote Prune call site to use `currentDesiredProxyAddresses` instead of live health registry
- `provider/proxy_url.go` — added `Blacklist map[string]time.Time` to `ProxyURLState`; `mergeProxyURLEntries` now skips blacklisted addresses
- `provider/proxy_url_source.go` — added `evictProxyURLAddress` (cache remove + blacklist + reload trigger) and `currentDesiredProxyAddresses` helper (file/internal + URL cache, independent of health registration)

**Change**:
- New `proxyURLGiveUpRetryDelay(giveUpCount)` computes escalating delay: cycle 1=15m, 2=30m, 3=1h, 4=2h, 5=4h, 6=8h, 7=16h, 8+=24h (capped), with up to 20% jitter
- `proxyFailureHistory` gains `giveUps` map tracking lifetime give-up cycles per address (not per-attempt), with same `Reset`/`Prune` lifecycle as `failures`
- `ProxyURLState.Blacklist` persisted to `proxy_url.json`; `mergeProxyURLEntries` skips any address present in the blacklist, enforcing permanent eviction at the only add path
- `evictProxyURLAddress` removes from cache, writes to blacklist, triggers hot-reload — called at cycle 4+ instead of scheduling another retry
- `currentDesiredProxyAddresses()` returns all addresses from file/internal + URL cache, used by both `globalProxyFailureHistory.Prune` and `globalProvenProxies.Prune` — fixes the bug where `keepAddrs` was built from live health registry `report.Bandwidth`, which drops give-up'd proxies during their wait window

**11 new unit tests** covering: give-up counter, Reset/Prune for giveUps, delay schedule (monotonic increase + cap + jitter bounds), blacklist round-trip, blacklist enforcement on merge, eviction (removal + blacklist + reload trigger), blacklist surviving a fetch cycle, desired-address-set helper (file merge, internal config fallback, URL-cache-only address survives health absence).

**Status**: ✅ Shipped in v3.23.0-fix.30.8 (PR #485).

---

## 55. `urnet-tools update` Self-Update Fix

**Purpose**: Fix `urnet-tools update` to actually fetch the latest `urnet-tools` script from GitHub when updating, and bundle the script in the provider release tarball for offline-capable installation.

**Files Modified**:
- `scripts/Provider_Install_Linux.sh` — priority: tarball-bundled `urnet-tools` > GitHub fetch > `cat "$0"`; removed `[ -n "$URNET_INSTALL_URL" ]` guard that blocked GitHub fetch during normal `update` because the env var is only set for dev/testing overrides
- `.github/workflows/release.yml` — copies `scripts/Provider_Install_Linux.sh` into release tarball as `urnet-tools`

**Change**:
- New three-tier priority for script source: bundled tarball (highest) → GitHub raw fetch → current script on disk (fallback)
- Removed the `&& [ -n "$URNET_INSTALL_URL" ]` condition from the update path — this was the bug causing `urnet-tools update` to never fetch the latest script
- Bundling script in tarball ensures `urnet-tools update` works even when GitHub is unreachable (the tarball contains the matching script for the release)
- Nested `if` structure (instead of `{ }` grouping) for POSIX sh / dash compatibility

**1 dash-compatible test** (`test_fallback_logic.sh`) passing.

**Status**: ✅ Merged (PR #136, v3.23.0-fix.24.12). **Note**: v24.12 has chicken-and-egg bootstrap issue — the fix can't propagate from old scripts. v24.13 fixes the bootstrap by checking `$workdir/urnet-tools` in the common script-writing section.

---

## 56. `proxy remove --all` Clears URL Cache and Source URLs

**Purpose**: `proxy clear` was clearing the internal config and `proxy.state`, but leaving `proxy_url.json` untouched. The cached URL proxies (previously fetched from `--proxy_url` sources) survived the clear and were re-loaded on restart, and the configured source URLs caused the background fetcher to re-add free proxies within minutes — defeating the clear entirely.

**Files Modified**:
- `provider/main.go` — `proxyRemove()` now also wipes `urlState.Cache` and resets `urlState.Sources` to nil in `proxy_url.json`, alongside the existing proxy.state reset

**Change**:
- `proxy remove --all` now reads `proxy_url.json`, clears both `Cache` and `Sources`, and writes back
- Source URLs must be re-added via `urnet-tools proxy add-source` if URL fetches are desired again
- Comment updated to reflect that both cache and sources are cleared

**Status**: ✅ Merged (PR #139, v3.23.0-fix.24.16).

---

## 57. Proxy Launch Order Sorted for File-Before-URL Priority

**Purpose**: The proxy launch order at startup was non-deterministic (Go random map iteration over `proxyDesiredSet`), so file-based and URL-sourced proxies were interleaved in the launch sequence. File proxies (paid, operator-curated) should start connecting before URL proxies (free, scraped).

**Files Modified**:
- `provider/main.go` — `provide()` now sorts `allProxySettings` by source after building the slice

**Change**:
- Added `sort.SliceStable` call after building `allProxySettings` from the desired set, ordering by source: `file`/`internal` before `url`
- `backoffPacer` uses the slice index for startup delay (`n * staggerMs`), so file proxies get a head start of ~len(file proxies) × 1s before URL proxies begin
- Added `"sort"` import

**Status**: ✅ Merged (PR #139, v3.23.0-fix.24.16).

---

## 58. Hot-Path Allocation Optimizations (Upstream d474f36b Port)

**Purpose**: Eliminate per-packet heap allocations on hot send/receive/ack/forward/teardown paths. Ported from upstream d474f36b.

**Files Modified**: `transfer.go`, `ip.go`, `ip_remote_multi_client.go`

**`transfer.go`** (PR #150):
- `safeAck()` standalone function — eliminates per-send closure alloc on every ack callback.
- `Snapshot()` returns by value + `clear()` map reuse — eliminates pointer alloc per ack window read.
- `time.After()` → `time.NewTimer().Reset()` in 6 hot loops — eliminates per-iteration timer+channel alloc.

**`ip.go`** (PR #149):
- `StreamState.IpPath()` lazy-cached — eliminates IpPath struct alloc per UDP datagram.
- `singleDataPacket [1][]byte` reuse — eliminates slice-header alloc for unfragmented case.
- `ParseIpPathWithPayload` shared `ipBacking` slice — eliminates 2× `make(net.IP)` per packet.

**`ip_remote_multi_client.go`** (PR #148):
- `waitForIdle`/`rst` closures hoisted to methods — eliminates per-packet closure alloc in teardown.
- `ipPacketToProviderFrame` helper — avoids per-packet proto wrapper struct allocs on v2+ path.

**Status**: ✅ Merged `main` (2026-06-26). PRs #148–#150.

---

## 59. Dual-Stage SOCKS5 + API Reachability Probe for URL Proxies

**Purpose**: Free public proxy lists are mostly dead entries that waste auth-rate-limiter slots and generate log noise. The existing SOCKS5 greeting probe filtered out non-SOCKS5 endpoints, but proxies that passed the greeting could still fail to route traffic to `api.bringyour.com` through the tunnel — resulting in infinite retry loops (51+ attempts observed in production).

**Files Modified**: `proxy_probe.go`, `proxy_url.go`, `proxy_url_source.go`, `provider/main.go`, `proxy_probe_test.go`, `proxy_url_source_test.go`

### Changes

**Unified dual-stage probe** (`proxy_probe.go`):
- `probeProxy()` performs both the SOCKS5 greeting AND a SOCKS5 CONNECT to `api.bringyour.com:443` on a single TCP connection
- Returns one of three results: `probeDead` (not SOCKS5), `probeSocks5Only` (SOCKS5 but can't reach API), `probeAPIReachable` (fully verified)
- API destination IP resolved once via `resolveAPIProbeAddr()` and cached across all probes — no DNS storm from 50 parallel CONNECTs
- 100ms random stagger before each probe dial spreads the concurrent burst across ~5s
- `probeAndFilterProxyURLLines()` replaces `filterReachableProxyURLLines()`, returning API-reachable and socks5-only addresses in separate buckets
- SOCKS5-only addresses are cached with `ProbeOK=false` for background retry by the reaper; API-reachable addresses are cached with `ProbeOK=true` and enter the auth queue immediately

**Proxy URL entry tracking** (`proxy_url.go`):
- `ProxyURLEntry` gains three new fields: `ProbeOK` (passed API probe), `ProbeFails` (consecutive failure count), `LastProbe` (last probe timestamp)
- Existing `proxy_url.json` files without these fields work correctly — zero values default to `false`/`0`/zero time, triggering re-probe on the next reaper cycle

**Background reaper** (`proxy_url_source.go`):
- `runURLProxyReaper()` scans the URL cache every 5 minutes for entries with `ProbeOK=false`
- Re-probes each entry with the dual-stage check
- After 3 consecutive `probeSocks5Only` or `probeDead` results, the address is moved to the persistent `Blacklist`
- Launched at provider startup alongside the URL fetcher

**Blacklist pruner** (`proxy_url_source.go`):
- `pruneURLProxyBlacklist()` removes blacklist entries older than 24 hours every 30 minutes
- Gives previously-dead addresses a second chance: on the next fetch cycle, `mergeProxyURLEntries` no longer skips them, and they're re-probed from scratch

**Auth-time probe** (`provider/main.go`):
- `probeProxySocks5()` preserved as a thin wrapper for the pre-auth SOCKS5 gate on URL-sourced proxies (doesn't test API reachability — that's handled by the fetch pipeline and reaper)

### Status
✅ Merged `main` (2026-06-27). PR #152.

---

## 60. IP Security DPI Refactor — Layered Packet Inspection (Upstream ac91c55)

**Purpose**: Replace the monolithic `ip_security.go` (~66K lines, mostly a `map[[4]byte]bool` blocklist) with a layered deep-packet-inspection pipeline that separates static endpoint reputation, BitTorrent signature detection, and web-standard protocol recognition. Provides payload-level BitTorrent detection instead of port-only heuristics, and adds IPv6 blocklist support.

**Files Added**:
- `ip_security_cfaa.go` — Static endpoint-reputation detector (blocked IP ranges + port/protocol policy). Three-way verdict: drop/allow/pass-to-DPI.
- `ip_security_cfaa_block.go` — Packed binary-search IP blocklist (44225 IPv4 ranges + 513 IPv6 ranges as of 2026-08-19 sync). Replaces 66K-line `map[[4]byte]bool`.
- `ip_security_dmca.go` — Stateful deep-packet inspection: BitTorrent signature detection (BEP 3/5/15/29), entropy-based encrypted-flow heuristic, 16-shard LRU flow table.
- `ip_security_webstandard.go` — Stateless TLS/DTLS/QUIC/STUN byte-signature matcher. Exempts legitimate encrypted flows from the DMCA entropy heuristic.

**Files Modified**:
- `ip_security.go` — `SecurityPolicy.Inspect()` interface gains `payload []byte` parameter. Egress rewritten as CFAA → DMCA two-layer pipeline. Ingress uses CFAA source-endpoint check. Exported `NewEgressSecurityPolicy()`, `NewIngressSecurityPolicy()` constructors.
- `ip.go` — `ClientReceive` and `SendPacket` use `ParseIpPathWithPayload` and pass payload to `Inspect`.
- `ip_remote_multi_client.go` — Both `Inspect` call sites updated to pass payload/nil.
- `net_tls.go` — Added `TlsContentType` type and constants (0x14–0x18) for web-standard byte matchers.

**Key Behavior Changes**:
- **Payload-level DMCA detection**: BitTorrent handshake signatures (BEP 3 peer wire, BEP 3 HTTP tracker, BEP 5 DHT KRPC, BEP 15 UDP tracker, BEP 29 uTP) now detected from L7 content, not just port heuristics.
- **IPv6 blocked subnets**: `cfaaBlockedPrefix6Data` introduces 214 IPv6 prefix ranges from Spamhaus DROPv6 and other feeds. Previously, IPv6 was unchecked (`// FIXME`).
- **Blocklist format change**: 66K-line `map[[4]byte]bool` replaced by ~8K-line packed string + binary search. Same feeds, zero-allocation lookup.
- **Port policy refined**: Three-way verdict (drop/allow/pass-to-DPI) instead of binary allow/drop. Known-safe protocols (NTP, IKE, DNS/UDP) skip DPI entirely.

**Fork Adaptation**: Dropped `Ip6Path.ServerName` reference in `ip_security_dmca.go` (fork's `Ip6Path` is pure 5-tuple; upstream uses `ServerName` for flow affinity which is unused here).

**How to Identify in New Upstream**:
- The monolithic `ip_security.go` with `var blockIp4s` is gone; replaced by `ip_security_cfaa*.go`, `ip_security_dmca.go`, `ip_security_webstandard.go`
- Search for `cfaaDetector`, `dmcaDetector`, `webStandardDetector` types
- `SecurityPolicy.Inspect(provideMode, ipPath, payload)` signature with 3 params

**Status**: ✅ Merged `main` (2026-06-28). PR #160.

---

## 61. Fix `urnet-tools` No-Args Fallback to Install

**Purpose**: Running `urnet-tools` with no arguments was triggering a full install (fetching release tarball, prompting for restart) instead of showing the help menu. This broke the UX for 5 releases.

**Root Cause**: Commit `c29facf` (v24.18) added a `cp "$workdir/urnet-tools" "$install_path/bin/urnet-tools"` that overwrites the installed script with the tarball-bundled copy, stripping the injected `URNETWORK_TOOLS_MODE=1` env var. Without that flag, the empty-argument fallback defaults to `operation="install"`.

**Fix**: Replaced the env-var injection approach with a direct `$0` path check. When the script's path ends with `urnet-tools`, it shows help on no args instead of defaulting to install. Removed the now-dead `URNETWORK_TOOLS_MODE` injection code.

**Affected Releases**: v3.23.0-fix.24.18 through v3.23.0-fix.24.22. Escape hatch: `urnet-tools update` still works on broken versions (the bug only triggers on empty args) and will download the fixed script.

**How to Identify in New Upstream**: Search for `URNETWORK_TOOLS_MODE` — if it still exists, the old injection approach is in use. The fix is the `case "$0" in *"/urnet-tools")` check in the no-ops fallback block.

**Status**: ✅ Merged `main` (2026-06-28). PR #161.

---

## 62. Codebase Audit Fixes — Error Logging, DoH Pinning, Dead Config Cleanup

**Purpose**: Address findings from a systematic codebase review of the provider and connect packages. Four PRs fixing silent error discards, a security gap, operational hazards, and dead code.

### 62a. Error Propagation for Reload/State Writes (PR #163) — H1, H2

**Problem**: `writeReloadTrigger()` and `writeProxyState()` silently discarded errors with `_ =`. If a write failed (disk full, permissions), hot-reloads silently stopped working and proxy.state went stale — no log, no alert.

**Fix**: All 6 production call sites now log a `tlog` warning on failure. No change to the success path.

**Files**: `provider/main.go` (4 sites), `provider/proxy_url_source.go` (2 sites)

### 62b. DoH Certificate Pinning (PR #164) — H6

**Problem**: The DNS-over-HTTPS resolver built its own `http.Transport` with no TLS config. The `TLSClientConfig` field was commented out with a `// FIXME`. An attacker who could intercept DNS traffic could MITM DoH responses — no cert pinning.

**Fix**: DoH now uses `DefaultTlsConfig()` which pins the ISRG Root X1/X2 certs, same as every other TLS connection the provider makes. Removed stale FIXME comments.

**Files**: `net_http_doh.go`

### 62c. Reload Watcher and Proxy Probe Error Handling (PR #165) — M3, M1

**Problem**: Two issues:
- `readReloadSeq` errors in the reload watcher were merged into the "no change" branch (`if err != nil || seq == lastSeq`), making transient FS read failures spuriously trigger a full proxy reload (auth storm).
- `conn.SetDeadline()` return values were discarded at both probe stages. Stage 2 had no context timeout backup — if `SetDeadline` failed the probe could hang indefinitely.

**Fix**:
- Split the error check from the sequence comparison. Read errors now log a warning and skip the poll cycle instead of spurring a reload.
- Stage 1 deadline errors log a warning (context timeout is backup). Stage 2 deadline errors log and return `probeSocks5Only` so the probe doesn't hang.

**Files**: `provider/proxy_reload.go`, `provider/proxy_probe.go`

### 62d. Remove Dead Config Fields (PR #166) — H5

**Problem**: `ContractManagerSettings` had two config fields (`LegacyCreateContract`, `TrackUsedContracts`) that were always `false`, never set to `true` anywhere, and marked `// TODO remove`. The code paths guarding them were dead.

**Fix**: Removed both fields from the struct, defaults, and all referencing code paths. Cleaned up test files (4 test files, 6 reference removals).

**Investigated, not changed**: `MultiRouteSelector.Read` returning `nil, nil` on timeout (H3). The FIXME expressed uncertainty but the nil return is the correct signal — `transfer_stream_manager.go:420` checks `if transferFrameBytes == nil` to trigger stream idle-close. Changing it would break stream teardown.

**Files**: `transfer_contract_manager.go`, `transfer_contract_manager_test.go`, `transfer_encrypt_contract_test.go`, `transfer_test.go`

### How to Identify in New Upstream
- Search for `_ = writeReloadTrigger` or `_ = writeProxyState` in the provider directory — if any remain, the fix hasn't been fully ported.
- Search for `// FIXME DoH` in `net_http_doh.go` — if found, DoH cert pinning hasn't been ported.
- Search for `LegacyCreateContract` or `TrackUsedContracts` — if found, the dead config cleanup hasn't been ported.

**Status**: ✅ Merged `main` (2026-06-28). PRs #162, #163, #164, #165, #166.

---

## 63. DoH System Cert Pool + `isHttpRequest` Detection (Upstream b6ee955 Port)

**Purpose**: Fix two issues found post-v24.24: (1) applying the narrow LE-only cert pool to DoH broke all four DoH providers (Cloudflare, Google, Quad9, OpenDNS), (2) port upstream's `isHttpRequest` check to fix false positives in DPI.

### 63a. DoH Uses System Cert Pool (PR #167)

**Problem**: `DefaultTlsConfig()` only pins ISRG Root X1/X2 — correct for `api.bringyour.com` but none of the four DoH providers use Let's Encrypt. Every TLS handshake failed silently, falling back to plain UDP DNS.

**Fix**: DoH now leaves `TlsConfig` nil, letting Go's `net/http` use the system cert pool automatically. Restores working encrypted DNS and matches upstream behavior.

**Files Modified**: `net_http_doh.go`

### 63b. `isHttpRequest` Detection (Upstream b6ee955)

**Purpose**: Upstream commit `b6ee955` added plaintext HTTP/1.x request line detection so radio/media streaming on non-standard ports isn't falsely flagged by the encrypted-traffic entropy heuristic. The check fires after BitTorrent signatures so HTTP-tracker GET is still classified correctly.

**Files Added**: 36-line `isHttpRequest` function in `ip_security_dmca.go`

**Files Modified**: `net_http_doh.go` — major DoH restructure (dnsmessage parsing, MinCacheTtl, MaxConcurrentResolutions, 4 DoH servers with wire-format support, local DoH) with fork's cert pinning applied via `DefaultTlsConfig()` injected into `DefaultDnsResolverSettings()`.

**Status**: ✅ Merged `main` (2026-06-29). PR #167.

---

## 64. Hub TLS, Live Heartbeat, SSE Dashboard Push, Dashboard Polish (PR #186, #188)

**Purpose**: Enable encrypted provider-to-hub reporting with trust-on-first-use cert pinning, add a lightweight in-memory heartbeat endpoint for sub-minute dashboard freshness, push real-time updates to browser tabs via Server-Sent Events, and visually polish the dashboard.

### 64a. Hub TLS with Cert Pinning (PR #186)

**Problem**: Provider bandwidth reports were sent over plain HTTP. An attacker on the same network could read or modify report data. The upstream hub has no TLS support.

**Solution**: The hub binary accepts a `-tls-addr` flag (`URNETWORK_HUB_TLS_ADDR` env, default `:8443`). On first boot with TLS enabled, the hub auto-generates a self-signed ECDSA P-256 certificate and starts an HTTPS listener in addition to the existing HTTP listener. A `/api/cert` endpoint exposes the SHA-256 fingerprint for trust-on-first-use pinning.

**Provider side**:
- `bandwidth_reporter.go` uses `newClientForURL()` which detects HTTPS URLs and creates an HTTP client with a `VerifyConnection` callback that checks the peer cert's SHA-256 fingerprint against `~/.urnetwork/hub.pin`
- Cert mismatch: connection refused with a descriptive error + debug info written to `/tmp/hub-tls-debug.txt`
- The dashboard shows a green padlock icon next to nodes that reported via TLS

**`urnet-tools hub` subcommands**:

| Command | What it does |
|---|---|
| `hub init` | Enables TLS via `URNETWORK_HUB_TLS_ADDR=:8443`, restarts, waits for cert gen, prints fingerprint + firewall hint |
| `hub link https://host:8443` | Fetches fingerprint from `/api/cert`, prompts for confirmation, pins to `hub.pin` and sets `report_url` |
| `hub unlink` | Removes pin, rewrites report URL to plain `http://:8080` |
| `hub test [url]` | Connects via openssl to verify the TLS cert fingerprint matches the pinned value |

**Files Added**: `hub/tls.go` (cert generation / fingerprint / API endpoint / TLS config applied in `main()`)

**Files Modified**: `hub/main.go`, `hub/store_db.go`, `provider/bandwidth_reporter.go`, `urnet-tools` (hub subcommand methods)

### 64b. Transactional Hub Update (PR #186)

**Problem**: Updating the hub binary was a manual, error-prone process with no rollback safety.

**Solution**: `hub update` is atomic and rollback-capable:

**Sequence**: stop service → backup `hub.db` → download to same-fs temp file → verify `--version` → copy old binary to `.old` → `rename()` new in → create systemd unit if missing → start service → verify it came up.

**Rollback**: any failure restores the old binary + DB backup + restarts the old service with a descriptive error. After success, keeps `hub.db.bak` as safety net and removes `.old`.

**Idempotent**: exits 0 with "Nothing to do" if already at the target version (unless `--force`).

**Testing**: 40 test cases in `scripts/test_hub_update.sh` covering tag resolution, idempotency, rollback states, systemd templating, E2E, Docker wrapper.

**Files Added**: `scripts/test_hub_update.sh`

**Files Modified**: `urnet-tools` (hub update subcommand methods)

### 64c. Live Hub Heartbeat + SSE Push (PR #187, #188)

**Problem**: Full reports arrive every 5-15 minutes, so dashboard Mbps, client counts, and contract rates can be minutes stale. Increasing the report cadence would hammer the hub DB.

**Solution**: Two layered additions:

**`/api/heartbeat`** — lightweight POST endpoint (15s default cadence, configurable via `HEARTBEAT_INTERVAL` env):
- Carries `node_id`, `mbps_rx`, `mbps_tx`, `clients`, `conns`, `heap_mib`, `sys_mib`, `uptime`, `contracts_acquired`, `contracts_denied`
- Per-proxy status array included only for proxies whose status or contract counters changed since the last tick (`filterChangedProxies`)
- Zero DB writes — merges into in-memory node state only
- One `http.Client` reused per reporter instance (no TCP+TLS handshake per tick)
- Consecutive failures back off exponentially (capped at 5m)

**`GET /api/events`** (SSE) — pushes a bare `data: refresh` to connected dashboard tabs the instant a heartbeat or report lands:
- Implemented via an in-process `broadcaster` (non-blocking, nil-safe)
- Dashboard subscribes via `EventSource` and re-fetches node metadata on push
- Existing 30s poll stays as backstop for environments where SSE is buffered/stripped

**Blocker**: `api.go:552` was not reachable via `make all` + `go get` flow because `golang.org/x/net/context` is a deprecated alias. The fix replaces `x/net/context` with `context` from the stdlib.

**Files Modified**: `hub/main.go`, `provider/bandwidth_reporter.go`, `api.go`

### 64d. Dashboard Visual Polish (PR #186)

**Problem**: The node table had a grouped-header layout that wasted space, no source-IP visibility for multi-node fleets, no TLS indicator, and columns were not sortable.

**Changes**:
- **Inline IP tags**: Each node row shows its source IP as a color-coded badge. Same-NAT boxes (same IP) share a color from a 10-color palette so they cluster visually.
- **TLS padlock**: A green lock icon appears next to nodes that reported via HTTPS.
- **Sortable columns**: Click any column header to sort ascending/descending. Active sort column shows ▼/▲ indicator.
- Removed group-header rows in favor of a simpler flat layout.
- `fmtBytes` defensive against `undefined` input.

**Files Modified**: `hub/main.go` (template + static JS/CSS), `hub/node_info.go`

**Status**: ✅ Merged `main` (2026-07-02). PRs #186, #187, #188. ⚠️ **Deprecated** - hub removed in v3.23.0-fix.32.0 (see §165).

### 64e. DNS Cache, Dial Timeout, Connecting-State Cleanup (PR #190)

**Purpose**: Fix proxy warmup death spiral on nodes with large proxy pools (2000+). Three compounding issues caused 100% CPU, thousands of goroutines stuck in "connecting" state, and swap thrashing during warmup.

**Changes**:

1. **DNS cache** (`net.go`): The `net.DefaultResolver.LookupIP` call added in PR #189 was hitting the system resolver on every SOCKS5 dial. With 2000+ concurrent warmup goroutines resolving the same hostnames simultaneously, the resolver became a bottleneck. Fix: cache hostname-to-IPv4 lookups behind `sync.Mutex` with a 60s TTL. Falls back to stale entries on transient resolver failures.

2. **Dial timeout** (`net.go`): The startup warmup creates proxy goroutines with `context.WithCancel` (no deadline). A SOCKS5 proxy that accepts TCP but never responds to the handshake could pin a goroutine indefinitely. Fix: apply a 30s timeout to the SOCKS5 dial when the caller's context has no deadline. Paths with existing deadlines (e.g., `serialEval` with 15s `RequestTimeout`) are unaffected.

3. **Connecting-state fix** (`proxy_health.go`): `markProxyDown` now clears `h.connecting`. Previously, only `markProxyUp` cleared it, so a proxy whose initial connection attempt failed stayed in "connecting" state forever, making the health snapshot show thousands of "connecting" proxies that were actually stuck.

**Files Modified**: `net.go`, `proxy_health.go`

**Status**: ✅ Merged `main` (2026-07-03). PR #190. v3.23.0-fix.24.32.

### 64f. Transport Mode Monitor Self-Wake Fix (PR #191)

**Severity**: High — caused 100% CPU on all deployments since first shipped in v3.23.0-fix.24.27 (June 30, 2026).

**Root Cause**: Commit `1f64686` (PR #188, live heartbeat SSE push) added `modeMonitor.NotifyAll()` to `PlatformTransport.setActiveMode()` so that goroutines waiting on transport mode changes would be woken immediately. However, `PlatformTransport.run()` calls `setActiveMode()` on every loop iteration unconditionally — even when the selected mode is already active. `NotifyAll()` closes the notification channel that `run()` literally just captured half an iteration earlier via `modesAvailable()`. The `select { case <-notify: }` fires instantly, creating a self-wake feedback loop that runs the loop body (map clone, extract keys, sort, mutex operations) at ~8,000 Hz per CPU core.

Each `NotifyAll` also wakes 4+ mode-waiting goroutines (H1/H3 read/write loops), which check the mode, find nothing changed, and re-park — creating a futex storm and saturating both cores.

**Fix**: Gate `NotifyAll()` on actual state change — only fire the wake signal when the mode or availability genuinely transitions. `run()` now blocks normally on its select, waiting for real mode changes from `setModeAvailable` or external triggers. Same guard applied to `setModeAvailable()`.

**Affected releases**: v3.23.0-fix.24.27 through .32. First shipped June 30, 2026.

**Diagnostic** (all shipped in v3.23.0-fix.24.33):
- `setActiveMode` now logs a rate-limited warning when called with the mode already active

**Follow-up diagnostics shipped in v3.23.0-fix.24.34**:
- `[health]` log line now includes `goroutines=N` for spotting goroutine leaks
- Provider logs `[startup] provider version=...` exactly once at process startup (before proxy setup)

**Files Modified**: `transport.go`, `provider/main.go`

**Status**: ✅ Merged `main` (2026-07-03). PR #191. Core fix shipped in v3.23.0-fix.24.33; diagnostics above shipped in v3.23.0-fix.24.34.

### 64g. Remove Redundant WARP_VERSION Env Var

**Purpose**: The `WARP_VERSION` environment variable was a legacy override for the binary version string. It duplicated the linked-in `main.Version` (set via `-ldflags`) and was only set in Docker to the same value. If someone ran `urnet-tools update` inside a Docker container, the version string would freeze at the image's build version instead of showing the actual running binary version.

**Changes**:
- `RequireVersion()` now returns `Version` directly instead of checking `WARP_VERSION` first
- Removed `ENV WARP_VERSION=${VERSION}` from the Dockerfile
- Added a single `[startup] provider version=...` log line at the top of `provide()` so every deployment shows the running binary version once at process startup

**Files Modified**: `provider/main.go`, `Dockerfile`

**Status**: ✅ Merged `main` (2026-07-03). v3.23.0-fix.24.34.

---

## 65. Core Networking Audit Fixes (PR #200–#206)

**Purpose**: Fix 7 correctness and performance bugs found in a July 4, 2026 deep-dive audit of the fork's transfer/contract/route-manager/message-pool code. Five correctness bugs (one HIGH, three MEDIUM, one LOW), one throughput config change, and one tuning change.

### 65a. HIGH — Park resend-capped items instead of dropping (transfer.go)

When `sendCount >= MaxResendCount` (16), the old code continued without re-adding the item to the resend queue. The item was already removed at line 2125, so it stayed orphaned in `sendItems`. When a cumulative ack later reached that item, the implicit-ack loop called `resendQueue.RemoveByMessageId`, got nil, and hit `panic("Missing item")`. HandleError would recover but the entire send sequence was torn down — pending sends erred, contracts flushed.

Reachable under ordinary sustained loss (16 resends at ≥2s `ScaledRtt` fit inside 60s `AckTimeout`), worst at outage recovery.

**Fix**: Park instead of drop — set `resendTime = sendTime + AckTimeout` and re-`Add` to the queue. Retransmission stops but ack/teardown bookkeeping stays consistent. The ack-timeout check at line 2107 uses `sendTime` (never updated on resend), so once `sendTime + AckTimeout` elapses, the loop closes the entire sequence gracefully.

**Status**: ✅ Merged `main` (2026-07-04). PR #201. v3.23.0-fix.25.

---

### 65b. MEDIUM — Dispatch ContractStatus on Trust/Invalid errors (transfer_contract_manager.go)

`HandleControlFrame` constructed `ContractStatus` structs in both error branches (Trust on `addContract` failure, Invalid on `ProtoUnmarshal` failure) but `return err` fired before `self.contractStatus()` dispatch. Only the success branch dispatched. Platform denials (the `contractErrors` loop) did dispatch, so hub metrics were mostly correct, but locally-rejected and malformed contracts were invisible to `registerContractCallback` (provider contract metrics) and multi-client penalty logic.

**Fix**: Call `self.contractStatus(contractStatus)` before the `return err` in both error branches.

**Status**: ✅ Merged `main` (2026-07-04). PR #202. v3.23.0-fix.25.

---

### 65c. MEDIUM — Pooled buffer leak on write timeout (transfer_route_manager.go, transfer_stream_manager.go)

`writeMaybeWrappedBytes` calls `MessagePoolShareReadOnly` to increment the pool message refcount before passing to `Write`/`WriteDetailed`. When `WriteDetailed` failed (timeout, ctx-cancelled, done channel), the shared ref was never returned — the `MessagePoolReturn` calls were commented out. Each timed-out write (WriteTimeout=15s) permanently stranded one refcount. `reflect.Select` guarantees the send case didn't fire on those branches, so returning is safe.

The caller-side `StreamSequence` at `transfer_stream_manager.go:429` passes a raw (unshared) buffer from `Read()` and returns it itself on failure. After restoring `WriteDetailed`'s returns, both callee and caller returned the same buffer — creating a double-free that could reassign a live buffer to another goroutine (silent cross-sequence corruption under production concurrency).

**Fix (v2)**: Restore `MessagePoolReturn` in `WriteDetailed`'s contextDoneIndex/doneIndex/timeoutIndex branches. Remove the two redundant `MessagePoolReturn` calls in `transfer_stream_manager.go`'s err/!success branches — `WriteDetailed` handles the return on all failure paths; on success the route owns the buffer.

**Status**: ✅ Merged `main` (2026-07-04). PRs #203, #206. v3.23.0-fix.25.

---

### 65d. LOW — MinRtt returns garbage, setActive ignores param (transfer_rtt.go, transfer_route_manager.go)

Two latent bugs with no current impact:

- `rttHeap.MinRtt()` returned `items[n-1]` — an arbitrary heap leaf, neither min nor max. Min is `items[0]`. Unused today; fixed before anyone builds on it.
- `MultiRouteSelector.setActive(route, active)` always set `routeActive[route] = false`, ignoring the `active` param. Both current callers pass `false` so behavior is correct; fixed to remove the footgun.

**Status**: ✅ Merged `main` (2026-07-04). PR #200. v3.23.0-fix.25.

---

### 65e. Performance — Default resend queue 2→4 MiB (transfer.go)

Commit `c3cefc7` raised TCP/UDP `MaxWindowSize` to 4 MiB, but `DefaultSendBufferSettings.ResendQueueMaxByteCount` stayed at `mib(2)`. Transfer-layer in-flight is capped at `min(window, resend_queue)`, so the effective per-sequence ceiling was 2 MiB/RTT (~160 Mbps at 100ms) — half the window ceiling.

**Fix**: Raise to `mib(4)`. Tier3 auto and turbo already set 4 MiB queues, so the value is fleet-proven. Memory cost is +2 MiB per active send sequence. Profiles that set their own queue size explicitly (tier1/lowmem/tier2/tier3/turbo) are unaffected.

**Status**: ✅ Merged `main` (2026-07-04). PR #204. v3.23.0-fix.25.

---

### 65f. Tuning — RTT fill-fraction floor 0.5→0.7 (transfer.go)

`computeFillFraction` linearly interpolates fill fraction from 0.85 (RTT ≤100ms) to a floor (RTT ≥1s). The floor was 0.5, meaning only ~64 MiB of a 128 MiB standard contract was consumed before renegotiation on ≥1s-RTT clients — doubling contract-negotiation frequency for the slowest links (mobile, satellite, remote).

**Fix**: Raise the floor to 0.7 (~90 MiB consumed). Halves contract churn on high-RTT paths while the 0.85 ceiling still provides a 0.15 head start on renegotiation vs the hot path. 60s AckTimeout + 15s WriteTimeout provide ample slop if renegotiation is slower than expected.

**Status**: ✅ Merged `main` (2026-07-04). PR #205. v3.23.0-fix.25.

---

### 65g. Cleanup — gofmt

Tab indentation introduced by PRs #201, #202, #203 in `transfer.go`, `transfer_route_manager.go`, and `transfer_contract_manager.go` was cleaned up with `gofmt -w`.

**Status**: ✅ Merged `main` (2026-07-04). PR #206. v3.23.0-fix.25.

---

## 66. Message Pool N-Way Mutex Sharding (PR #207)

**Purpose**: Eliminate per-size-class lock contention — the dominant synchronization bottleneck on the provider hot path. At fleet-node packet rates (hundreds of K pps), every ~1500B packet's Get/Put/Return/ShareReadOnly previously serialized on a single `stateLock` per size class, capping per-node throughput.

### 66a. Internal sharding

Each `messagePool` now holds N `poolShard` structs (N=16 default), each with its own freelist, mutex, nextId counter, and per-tag accounting arrays. No buffer ever migrates across shards — a buffer created in shard K stays in shard K for life.

**Shard selection**: Per-pool atomic `shardNext` counter, incremented on every Get. `shardIndex = counter & (shardCount-1)`. Round-robin; guaranteed even distribution.

**Shard routing on Return**: The shard index is stored in buffer metadata at `size+12` at creation time. `MessagePoolReturn`, `MessagePoolShareReadOnly`, and `MessagePoolCheck` all read this byte and lock only the designated shard. Every read path has a bounds check — a hypothetically corrupted byte fails safe (drops buffer) rather than panicking or accessing wrong shard.

### 66b. Metadata layout change

`MessagePoolMetaByteCount` bumped 12→13. Byte `size+8` remains the tag byte (used by `MessagePoolGetDetailedWithTag` for per-caller accounting). The new byte at `size+12` is the shard index.

```
[size : size+8]      — nextId (uint64, 8 bytes)
[size+8]             — tag (uint8, 0-254=active, 255=untagged)
[size+9]             — flags (uint8, MessagePoolFlagShared)
[size+10 : size+12]  — refcount (uint16, 2 bytes)
[size+12]            — shard index (uint8, NEW)
```

All `make([]byte, size+MessagePoolMetaByteCount)` call sites automatically use the new size via the constant. No migration needed — on restart, old 12-byte-metadata buffers are GC'd; new allocations use 13 bytes.

### 66c. Rollback lever

Env var `URNETWORK_MESSAGE_POOL_SHARD_COUNT` overrides the shard count (must be power of two, 1–256). Set to 1 for functionally identical pre-sharding behavior — all Gets route to shard 0, one mutex behind the scenes.

### 66d. Tag accounting

`takenTags`, `returnedTags`, `createdTags` are per-shard (`[256]uint64` on each `poolShard`). `poolStats` and `MessagePoolStats` iterate all shards, summing each tag column. `ResetMessagePoolStats` zeros all shard tag arrays.

### 66e. Per-shard freelist capacity

Pool budget is divided evenly: `maxCount / shardCount`. Per-shard capacity floors at 1 buffer. At shipped defaults this distributes correctly (e.g. lowmem's 1 MiB budget → 512 pool entries / 16 shards = 32 per shard). If shard count is raised significantly without raising the pool budget, this floor inflates memory — see comment in `newMessagePool`.

**Files Modified**: `message_pool.go`, `message_pool_test.go`

**Tests**: 5 new shard-specific tests + power-of-two validation test, all passing under `-race`:
- `TestMessagePoolShardRouting` — buffer routes to correct shard, Return increments correct freelist
- `TestMessagePoolShardWithTag` — tag byte (size+8) and shard byte (size+12) don't collide; per-shard tag accounting correct
- `TestMessagePoolShardRoundRobin` — 1600 Gets distributes evenly across 16 shards (100 each)
- `TestMessagePoolShardContention` — 32 goroutines × 1000 iterations concurrent Get/Return, `-race` clean
- `TestMessagePoolShardTagConcurrent` — 16 goroutines with distinct tags, taken=returned for all tags, `-race` clean
- `TestMessagePoolShardPowerOfTwo` — validates bitmask routing constraint
- All existing `TestMessagePool` / `TestMessagePoolShare` / transfer / send-receive tests continue passing

**Status**: ✅ Merged `main` (2026-07-04). PR #207. v3.23.0-fix.25.

---

## 67. Contract Ramp-Up Scale 3

**Purpose**: Increase `ContractTransferByteSeqScale` from 2 to 3, adding an intermediate ramp step between the 2 MiB initial and 128 MiB standard contract sizes. Reduces the proportion of unused contract allocations on short-lived connections (probes, quick disconnects, unreachable targets).

**Files Modified**: `transfer_contract_manager.go`, `provider/main.go`, `tuning.go`

**Changes**:
- Fork default `ContractTransferByteSeqScale`: 2 → 3 (`transfer_contract_manager.go`)
- Turbo V8 `ContractTransferByteSeqScale`: 2 → 3 (`provider/main.go`, `applyTurboSettings`)
- Auto Extreme (Tier 4) uses scale 3 (`tuning.go`, `applyTier4`)

**Ramp progression**:

| Step | Scale=2 (before) | Scale=3 (after) |
| :--- | :--- | :--- |
| 0 (initial) | 2 MiB | 2 MiB |
| 1 | ~65 MiB | ~44 MiB |
| 2 | 128 MiB | ~86 MiB |
| 3 | — | 128 MiB |

**Tradeoff**: One additional contract negotiation per session for more granular sizing that better matches actual usage. Connections that complete in 1-2 contracts now allocate ~44 MiB instead of ~65 MiB, reducing waste.

**Status**: ✅ Merged `main` (2026-07-05). PR #209. v3.23.0-fix.25.

---

## 68. P2P Transport Async Startup + DNS Fragment Buffer Leaks (PR #211)

**Purpose**: Fix two correctness bugs found in a July 5, 2026 deep-dive audit — both introduced when the fork first branched from stock v3.23 and never ported from upstream's later fixes.

### 68a. HIGH — P2P transport setup blocked forever, dropping one direction of every bidirectional relay stream (transport_p2p.go, transfer_stream_manager.go)

`NewP2pTransport()` started its connection-negotiation loop with `HandleError(p2pTransport.run)` — no `go`. Upstream runs this as `go HandleError(p2pTransport.run, cancel)`, fire-and-forget. `run()` is a `for {}` loop that only returns on `ctx.Done()`, so the synchronous call never returned until the stream tore down.

`StreamSequence.Run()` needs two P2P transports for a bidirectional relay stream — one "to destination", one "to source" — calling `NewP2pTransport` twice back to back. Because the first call blocked for the stream's entire lifetime, the second call was unreachable code. Every bidirectional P2P stream ended up with only one direction's WebRTC transport ever negotiated; the other direction silently fell back to the lowest-priority gateway transport (relayed through the platform's own servers instead of a direct peer hop). No error, no log — this degraded routing performance and understated relayed-bandwidth on affected streams for the entire life of the fork.

**Fix**: Restore `go HandleError(p2pTransport.run, cancel)`. Added INFO-level logging (`[p2p]` transport start/stop, `[sm]` both-transports-created) so a regression of this kind shows up as a missing log line instead of failing silently.

**Status**: ✅ Merged `main` (2026-07-05). PR #211. v3.23.0-fix.25.1.

---

### 68b. MEDIUM — Message pool buffer leak in DNS fragment reassembly (transport_pt_queue.go, transport_pt.go)

Three leak paths in `combineQueue`/`decodeDns`, all fixed upstream but absent here:

- `RemoveOlder`: when a fragment-reassembly item timed out before all fragments arrived, its already-received fragment buffers (`MessagePoolGet`-backed) were dropped without a `MessagePoolReturn`.
- `Combine`: a duplicate/retransmitted fragment index overwrote `item.packets[i]` without returning the buffer it replaced.
- `decodeDns`'s goroutine had no shutdown drain — buffers still queued in `dnsCombineQueue` or `readPipeline` at teardown were never returned.

Bounded by `DnsMaxCombine`/`DnsMaxCombinePerAddress` so not unbounded, but a steady, avoidable drain on the pool under sustained fragmented-DNS or retransmit traffic.

**Fix**: Return buffers in all three paths. Added `TestCombineRemoveOlderReturnsPooledBuffers` and `TestCombineDuplicateIndexReturnsPooledBuffer` regression tests.

**Status**: ✅ Merged `main` (2026-07-05). PR #211. v3.23.0-fix.25.1.

---

## 69. Systemd Restart Drop-In Self-Heal + Log File:Line Fix

**Purpose**: Two fixes from a live fleet incident response on 2026-07-05.

### 69a. Self-heal invalid `Restart=` systemd drop-in (scripts/Provider_Install_Linux.sh)

A provider node's `urnetwork.service` was found `inactive (dead)` after an update. Root cause: a `urnetwork.service.d/restart-override.conf` drop-in set `Restart=yes` — not a valid systemd value (the directive is an enum: `no`/`always`/`on-success`/`on-failure`/`on-abnormal`/`on-watchdog`/`on-abort`, not a boolean). systemd silently rejected that one line on every `daemon-reload` (logged as a parse warning, easy to miss) and fell back to the base unit's `Restart=no`, leaving the node with zero crash-restart protection since at least 2026-07-01.

A full history search of this script (all commits, all branches) found no reference to `restart-override.conf` or `Restart=yes` ever — urnet-tools has never generated this file. Origin is unknown; most likely a manual `systemctl --user edit` at some point, possibly by analogy to other tools' boolean restart flags. A fleet sweep afterward found the same rogue drop-in (with varying values, `yes` on 2 nodes, the correct `on-failure` on 1) on 3 of 31 reachable nodes, confirming it wasn't isolated to a single node.

**Fix**: `install_systemd_units` now runs `sanitize_restart_dropins`, which scans all `urnetwork.service.d/*.conf` files (not just the ones urnet-tools manages) on every install/update/reinstall and rewrites `Restart=yes|true|1` to `Restart=on-failure`.

**Status**: ✅ Merged `main` (2026-07-05, direct commit — hotfix). v3.23.0-fix.25.2.

---

### 69b. Restore correct file:line in log output (log.go)

The glog→Logger interface migration (#65, PR #69, 2026-06-15) added a wrapper frame between call sites and the actual `glog` calls. The `V(n)` verbose path was updated to account for the extra frame (`glog.VDepth`, `InfoDepth`), but the plain `Info`/`Infof`/`Warningf`/`Errorf` methods on `glogLogger` called glog's non-depth-aware functions directly — so every plain-level log line in the codebase (the majority of INFO output, including the message-pool stats line) has reported `log.go`'s own line instead of the real caller since that PR merged.

**Fix**: Switched to glog's depth-aware variants (`InfoDepth`/`InfoDepthf`/`WarningDepthf`/`ErrorDepthf`) with `depth=1` to skip the wrapper frame, matching the verbose path's existing convention. Verified via `TestCombine`: log output now shows `message_pool.go:231` instead of `log.go:100`.

**Status**: ✅ Merged `main` (2026-07-05). PR #213. v3.23.0-fix.25.2.

---

## 70. Code Review Findings — Reaper Lock, Heartbeat, Hub Regressions (PR #225)

**Purpose**: Fixes for critical bugs found in a comprehensive code review audit conducted by Opus. Covers provider reliability, data integrity, and hub infrastructure.

### 70a. Reaper Lock Fix (proxy_url_source.go)

The reaper was holding the proxy file lock across serial HTTP probes (up to 8s per dead entry, ~40 candidates on a typical public list). This caused concurrent reloads or fetches to race on `proxy_url.json`, losing blacklist entries and resurrecting dead proxies.

**Fix**: Candidates are now collected under the lock, probed serially outside it, then results applied atomically under re-acquired lock.

### 70b. Heartbeat Correctness (bandwidth_reporter.go)

- **Delta baseline**: Now advances only on POST success — failed sends no longer permanently drop status deltas during hub outages
- **Body cap**: Raised from 64 KiB to 256 KiB so first heartbeat after restart (with every proxy marked "changed") doesn't 400 on fleets above ~600 proxies
- **HTTP client**: Cached across ticks (same as heartbeat reporter), eliminating fresh TCP+TLS handshake per report cycle
- **Data race**: `loggedLegacyPinDeprecation` swapped from `bool` to `atomic.Bool`
- **Certificate validation**: `verifyHubChain` now takes DNSName from the URL host; IP literals skip DNSName

### 70c. Drain Re-Trigger (proxy_reload.go)

Proxies removed-then-re-added while still draining were staying dead indefinitely. `reload()` skipped draining entries, and drain-complete only called `cancelFn()` with no re-trigger.

**Fix**: Drain-complete now checks if the address is back in the desired set and fires a reload trigger if so.

### 70d. io.Reader Contract (message_pool.go)

`MessagePoolReadAllWithTag` was dropping trailing data on `(n>0, io.EOF)` and treating `(0, nil)` as EOF.

**Fix**: Switched to standard pattern: process bytes first, check EOF/error after.

### 70e. Hub Regressions (hub/main.go)

- **SSE/gzip**: `gzipMiddleware` was wrapping `/api/events` but `gzipResponseWriter` doesn't implement `http.Flusher` — every browser EventSource hit got a 500. Exempted like the rate limiter already does.
- **Signal shutdown**: `signal.NotifyContext` was capturing SIGTERM/SIGINT but ctx was never wired to the servers. First signal was silently swallowed, `docker stop` waited the full grace period then SIGKILLed. Both TLS and plain-HTTP servers now shut down cleanly.

### 70f. Other Fixes

- `fetchAndMergeProxyURLs` only wrote LastProbe stamps when new proxies were found — on steady-state refreshes, stamps were lost. Tracked a dirty flag instead.
- `RecordProxyAuthFailure` switched from substring-matching "timeout" to `errors.Is(DeadlineExceeded)` and `net.Error.Timeout()`
- Snapshot copies use `proxyBandwidthSnapshot` helper instead of `AddSession("snapshot", ...)` hack — latency fields no longer silently zeroed
- `test_bin` untracked from git and added to gitignore

**Status**: ✅ Merged `main` (2026-07-07). PR #225. v3.23.0-fix.25.4.

---

## 71. Tactical Emoji + Log Visibility Improvements (PR #226)

**Purpose**: Make provider logs scannable at a glance by adding tactical emoji to key log lines, plus additional visibility into contracts, traffic, and JWT health.

### 71a. Tactical Emoji (Phase 1)

14 log lines now carry emoji prefixes for visual scanning:

| Tag | Emoji | Rationale |
|-----|-------|-----------|
| `[outage]` | 🚨 | Critical state change |
| `[eco]` | 🌿🔴🟡🟢 | Memory state transitions (leaf + severity color) |
| `[proxy] reloaded` | 🔄 | Fleet change event |
| `[contract] denied` | ⛔ | Contrasts with 🤝 acquired |
| `[net][s]select` | 🌐 | Proxy control plane comms |
| `[jwt]` | 🔑 | Auth reliability signal |
| `[webhook]` | 📡 | Alert infrastucture failure |
| `[pool]` | 📦 | Startup sizing confirmation |
| `[traffic]` (per-proxy detail) | 📈 | Traffic detail lines |

### 71b. Contract Aggregates (Phase 2)

Atomic counters in `transfer_contract_manager.go` track contracts acquired, denied, and rolling average utilization. Surfaced on the `[profit]` heartbeat:

```
💰 [profit] earning=yes rate=2.1 MB/s contracts=8 denied=2 avg_util=72%
```

Fields only appear when there's data — zero clutter when idle.

### 71c. WebRTC Peer Lifecycle (Phase 3)

`🔗 [signal] peer connected` and `🔗 [signal] peer disconnected` events in `transport_p2p_webrtc.go`. One per P2P session (low frequency).

### 71d. DNS Visibility (Phase 4)

- DNS failure counter (`dns_failures=N`) on `[health]` heartbeat
- Rate-limited `[doh]` warnings capped at 1 per 5 minutes globally
- Escalation to 🚨 when failures exceed 100 in a window

### 71e. Traffic Velocity Alerts (Phase 5)

Velocity detection fires when total rate changes 3x+ between health heartbeat ticks (5 minutes):

```
📈 [traffic] velocity: 3.2x → rx=12.3 MB/s tx=8.7 MB/s (was rx=3.8 MB/s tx=2.1 MB/s)
📈 [traffic] velocity: 0.3x → rx=1.2 MB/s tx=0.8 MB/s — traffic dropping
```

Added peak tracking (`peak_rx`/`peak_tx`) to `[traffic]` total line. Client flight markers (`✈️` when transitions 0→>0, `🛬` when >0→0).

### 71f. JWT Visibility (Phase 6)

Startup and periodic JWT health logging:

```
🔑 [jwt] expires in 12 days
🔑 [jwt] EXPIRED 3 days ago — refresh needed
🔑 [jwt] ⚠ expires in 18h — refresh triggered (12 suppressed)
```

**Files changed**: `provider/main.go`, `provider/proxy_reload.go`, `transfer_contract_manager.go`, `transport_p2p_webrtc.go`, `net_http.go`, `net_http_doh.go`, `audit.go`, `log_throttle.go` (exported NewLogThrottle)

**Status**: ✅ Merged `main` (2026-07-07). PR #226. v3.23.0-fix.25.4.

---

## 72. JWT Refresh Rewrite — Fix Token Species Corruption (PR #227)

**Purpose**: Fix the never-verified JWT self-refresh feature that was silently corrupting on-disk tokens and creating orphan client/device rows on every 7-day cycle.

### 72a. Bug Confirmed (Code Audit)

Old `refreshJWT()` (`provider/main.go:1504-1535`) called `/network/auth-client` with no `ClientId` in the request body. Server (`server/model/network_client_model.go:140`) unconditionally minted a new client_id + device row on every call (no session-based fallback exists). Each 7-day refresh cycle:

1. Created one orphan client+device row per node
2. Overwrote the on-disk network JWT with a client JWT (different token species)
3. Zero live impact on running proxies (proxies independently mint their own client_ids on reconnect)

### 72b. Fix

Rewrite `refreshJWT()` to use `/auth/code-create → /auth/code-login` — the same flow the provider `auth` command uses at initial login. Returns a same-species **network JWT** with zero side effects.

### 72c. Protections

- **`jwtContainsClientId()` regression guard**: Refuses to return a JWT that contains a `client_id` claim. Catches future regressions where the server might return a client JWT instead of a network JWT.
- **Verification step**: Before returning, hits `GET /transfer/stats` with the new token to verify it's accepted. Caller never overwrites the on-disk JWT with a dead or rejected token.
- **Verbose logging**: Each step (code-create → code-login → verification) is logged with step N/3 markers for operator visibility.

### 72d. Files Changed

- `api.go` — Added `AuthCodeCreate` types and methods (previously only `AuthCodeLogin` existed in the client)
- `provider/main.go` — Rewrote `refreshJWT()`, added `jwtContainsClientId()`
- `provider/jwt_test.go` — Added `TestJWTContainsClientId` (4 cases), added `createFakeJWTWithClaims` helper

## 73. Persisted Custom Network Selection (`choose_network`, PR #288)

**Purpose**: Let operators running their own API/connect backend (test networks, private infrastructure) point the provider at it without a custom-built binary or repeating `--api_url`/`--connect_url` on every invocation. Ported from `urfoundation/sn` PR #1 (`miner choose_network`), adapted to this fork's `provider` CLI.

### 73a. CLI

- `provider choose_network <api_url> <connect_url>` — validates (`<api_url>` must be `http`/`https`, `<connect_url>` must be `ws`/`wss`) and saves to `~/.urnetwork/network.json`.
- `provider choose_network --reset` — clears the saved network, reverting to the hardcoded main-network defaults.
- Resolution order for `auth`, `provide`, `wallet set`, `claim`: `--api_url`/`--connect_url` flag > saved `network.json` > hardcoded default. Unchanged from upstream if no network is ever chosen.

### 73b. Docker

`UR_API_URL` / `UR_CONNECT_URL` env vars, wired into all three entrypoints (`start_stable.sh`, `start_jwt.sh`, `start_nightly.sh`). Both must be set together — either alone fails the container fast rather than silently running against the wrong backend. Calls `choose_network` once at boot; `nightly` runs it after the update-check step since that build's binary doesn't exist on disk until downloaded. Also wired into `docker/scripts/urnet-tools.sh` (`urnet-tools choose_network ...` via `docker exec`) and `scripts/urnet-tools.ps1` for Windows Docker installs.

### 73c. Files Changed

- `provider/network.go`, `provider/network_cmd.go` (new) — config I/O, URL validation, precedence resolution. Reuses the existing `providerStatePath` helper rather than a new path helper.
- `provider/main.go`, `provider/sn.go` — `auth`/`provide`/`wallet set`/`claim` migrated to the new resolvers.
- `provider/network_test.go` (new) — validation, round-trip, precedence, reset, corrupt-config, file-permission, and partial-write-prevention tests.
- `docker/scripts/start_stable.sh`, `start_jwt.sh`, `start_nightly.sh`, `urnet-tools.sh` — `UR_API_URL`/`UR_CONNECT_URL` wiring.
- `scripts/urnet-tools.ps1` — Windows Docker wiring.
- `docs/Configuration.md`, `README.md`, `AI.md` — documented the new command and env vars.

**Status**: ✅ Merged `main` (2026-07-17). PR #288. v3.23.0-fix.26.3.

---

## 74. Disk-Based Critical Event Log + RAM-Log Restart Persistence (PR #242)

**Purpose**: `/dev/shm` ramlogs are wiped on every restart, so a crash that took the process down with it left zero forensic trail. Needed a log that survives the event that necessitated looking at it.

**Change**:
- New `~/.urnetwork/events.log` — 1MB capped, auto-rotating, lives on disk (not RAM). Captures `STARTUP`, `SIGNAL`, `PROVIDER EXIT`, `PANIC`, and `FATAL` events specifically — not general chatter.
- `connect.CritLogger`/`connect.LogCritical()` (new, in the root `connect` package) lets any networking goroutine write a recovered panic to this disk-based log, not just `provider/`.
- `shmLogPath`/`shmImportantLogPath` (the RAM logs) switched from `O_TRUNC` to `O_APPEND` — a restart no longer wipes the previous run's tail. A `--- provider restarted at ... ---` separator marks the boundary, which is also what `shmlog_linux.go`'s current ghost-fix-adjacent notice printing (see entry #92) builds on.

**Files Changed**: `critlogger.go`, `provider/critlog.go`, `provider/main.go`, `provider/shmlog_linux.go`, `trace.go`

**Status**: ✅ Merged `main` (2026-07-08). PR #242. v3.23.0-fix.26.

---

## 75. Help Text Reorganization + No-Arg Status Toggles (PR #245, #247)

**Purpose**: `Provider_Install_Linux.sh`'s `--help` output hadn't been touched since the script was much smaller; hub commands weren't documented at all, and running a toggle command (`eco`, `ramlogs`, `lowmode`, `hot-restart`) with no argument errored instead of reporting current status.

**Change**: `show_help()` rewritten with full descriptions and a `urnet-tools set help` sub-menu; hub commands documented for the first time. `eco`/`ramlogs`/`lowmode`/`hot-restart` invoked with no args now print current status; space-separated aliases (`hot restart`) work the same as the hyphenated form.

**Files Changed**: `scripts/Provider_Install_Linux.sh`, `scripts/test_help_text.sh`

**Status**: ✅ Merged `main` (2026-07-09). PR #245, #247. v3.23.0-fix.26.

---

## 76. IPv6 STUN Auto-Detect (PR #246)

**Purpose**: On hosts with no real IPv6 connectivity (common on cheap VPS/NAT setups), ICE candidate gathering wasted time and log noise trying IPv6 STUN reachability on every connection attempt.

**Change**: Provider probes IPv6 STUN reachability once at startup via a `sync.Once`-guarded 100ms UDP dial. If unreachable, ICE candidates are restricted to `NetworkTypeUDP4`/`NetworkTypeTCP4` for the process lifetime, eliminating repeated "network is unreachable" STUN noise.

**Files Changed**: `transport_p2p_webrtc.go`, `transport_p2p_webrtc_pc.go`

**Status**: ✅ Merged `main` (2026-07-10). PR #246. v3.23.0-fix.26.

---

## 77. Transport Self-Wake CPU Loop — Structural Fix (PR #248)

**Purpose**: Follow-up to the 100% CPU bug from PR #191. That fix addressed the symptom; this addresses the actual structural hazard so no future code change inside the mode-selection loop can reintroduce it.

**Root Cause**: `run()` in `transport.go` captured the mode-change notify channel *before* calling `setActiveMode()`. If `setActiveMode()`'s `NotifyAll()` fired (which it always does on a mode change, and could on redundant calls), it closed the very channel `select` was about to block on — an already-closed channel wakes `select` instantly, so the loop spun at 100% CPU with zero actual work to do.

**Fix**:
```go
// Before: notify captured early, self-triggered close causes spin
available, notify := self.modesAvailable()
self.setActiveMode(mode)
select { case <-notify: }

// After: channel captured AFTER mode-selection work, redundant calls skipped
available, _ := self.modesAvailable()
if bestMode != lastMode {
    self.setActiveMode(bestMode)
    lastMode = bestMode
}
_, notify := self.activeMode()
select { case <-notify: }
```
Zero added latency (still wakes on the next real notification) and structurally eliminates the self-wake regardless of what future code runs inside the loop. Diagnostic log reworded from "spurious call... likely self-wake loop" to "redundant setActiveMode(h1) — if frequent, check for 100% CPU (self-wake loop)" for operator clarity.

**Files Changed**: `transport.go`

**Status**: ✅ Merged `main` (2026-07-09). PR #248. v3.23.0-fix.26.

---

## 78. Session Save/Load — Cross-Platform Identity Transfer (PR #250, #251, #252, #253, #254)

**Purpose**: Let an operator move a provider's full identity + proxy configuration (JWT, keys, cert, proxy list) to a different machine without re-authenticating (auth codes are single-use).

**Change**:
- **Core** (`provider/main.go`, PR #250): `urnet-tools session save <file>` / `session load <file>` — bundles all 7 identity/proxy-list files from `~/.urnetwork/`, encrypted via `openssl aes-256-cbc -pbkdf2` with a prompted passphrase. `provider print-network-id <file>` (new hidden CLI subcommand) extracts the bundle's `network_id` JWT claim so `session load` can refuse to import a bundle from a different account. 6 file paths converted from `os.WriteFile` to atomic `os.CreateTemp`+`os.Rename` so `session save` is safe to run against a live, traffic-serving provider. `applyStagedSession()` runs early in `provide()`, checking for a `.session-pending` marker and atomically swapping staged files into the live directory — this is what lets `session load` work without stopping the provider first.
- **macOS** (`scripts/Provider_Install_Mac.sh`, PR #252): New native installer — `install`, `start/stop/restart/status` via `launchctl`, `hot-restart on|off`, `session save|load`, `proxy`, `hub`, `auth`, `logs`. Installs to `~/.local/share/urnetwork-provider/`, launchd plist with `KeepAlive`, strips the quarantine xattr. `release.yml` expanded to build/publish `darwin/amd64` and `darwin/arm64`.
- **Windows** (`scripts/urnet-tools.ps1`, PR #251): `hot-restart on|off` toggle with process-level `$env:` propagation so an immediate restart inherits the setting without a fresh shell.
- **Docker** (`docker/scripts/urnet-tools.sh`, PR #253): `session save|load` added, with an interactive-TTY guard that prompts if `-it` was omitted from `docker exec`. Restart is via `pkill`, relying on the start script's crash-loop restart.
- **Security hardening** (PR #254, same-week follow-up): `openssl enc -pass "pass:$var"` (visible in `ps` output) replaced with `-pass "file:$_pf"` using a temp file cleaned up immediately after. macOS installer's `cp "$0"` (fails silently under `curl | sh`, since `$0` isn't a real file path in that invocation) replaced with a GitHub raw URL download. `atomicWriteFile`'s fixed `path + ".tmp"` changed to `os.CreateTemp(dir, name+".*.tmp")` to avoid collisions under concurrent `.provider.key`/`.cert` writers. `session load --force` parsing fixed to scan all args after the file path instead of only the immediate next one. Bundle load now hard-fails if `print-network-id` returns empty (corrupt bundle JWT) instead of silently bypassing the network-ID safety gate.

**Files Changed**: `provider/main.go`, `provider/main_test.go`, `scripts/Provider_Install_Linux.sh`, `scripts/Provider_Install_Mac.sh`, `scripts/urnet-tools.ps1`, `docker/scripts/urnet-tools.sh`

**Status**: ✅ Merged `main` (2026-07-09 – 2026-07-10). PR #250, #251, #252, #253, #254. v3.23.0-fix.26.

---

## 79. Docker In-Place Updates (PR #255)

**Purpose**: Updating a Docker-deployed provider previously meant pulling a new image and recreating the container (via Watchtower or manually). `urnet-tools update` inside the running container allows an in-place binary replacement without touching the image.

**Files Changed**: `docker/scripts/urnet-tools.sh`

**Status**: ✅ Merged `main` (2026-07-10). PR #255. v3.23.0-fix.26.1.

---

## 80. Hot-Reload Lock Race + Shutdown Diagnostics (PR #260)

**Purpose**: Investigation of a live incident on a fleet node where `provider proxy remove --match=decodo --yes` caused the running provider to die with exit code 0, and separately, where config changes from the CLI were sometimes silently never picked up.

**Bug #1 — lock-file race silently dropped hot-reloads (confirmed root cause)**: `removeDeadProxies()` and `evictProxyURLAddress()` in `proxy_url_source.go` acquire `~/.urnetwork/proxy.lock`, modify config, and write the reload trigger — all before their deferred `release()` runs (Go's `defer` fires after `return` evaluates, so the trigger was written *while the lock was still held*). The running provider's own `reload()` tries to acquire that same lock; if the CLI still holds it, `acquireProxyLock()` errors and `reload()` bails out early. Since the trigger's sequence number was already bumped, the watcher's next poll sees no change and never retries — the config change is lost silently, with no error surfaced anywhere. **Fix**: call `release()` explicitly before `writeReloadTrigger()` in both functions.

**Bug #2 — provider exit during hot-reload, root cause undetermined, diagnostics added**: Log analysis showed *all* ~2000 proxies received `context canceled` during the incident, not just the ~200 targeted by `--match` — including the native/direct proxy, whose context (`nativeCtx`) is explicitly wired to be immune to hot-reload deletions. That's only possible if the **main context** itself was cancelled, not individual proxy contexts, but the expected `[provider] shutting down: main context cancelled` / `[signal] received` log lines were never seen (likely never flushed before exit). Added `debug.Stack()` capture on `ctx.Done()` in `main.go` and PID in the `[signal]` log in `util.go` so a repeat occurrence is diagnosable. Root cause of *why* the main context was cancelled remains open.

**Also added**: `🔄 [proxy] reload trigger: seq N → M` log line at trigger-detection time in the watcher goroutine — previously there was no log signal for when a reload was triggered vs. when it completed.

**Files Changed**: `provider/proxy_url_source.go`, `provider/proxy_reload.go`, `provider/main.go`, `util.go`

**Status**: ✅ Merged `main` (2026-07-13). PR #260. v3.23.0-fix.26.1.

---

## 81. Self-Healing Proxy Resource Management (PR #259)

**Purpose**: A production meltdown where thousands of dead-but-still-desired proxies caused a huge goroutine pile-up and days of sustained 100% CPU. Two layers: always-on correctness fixes (apply regardless of any toggle) and an opt-in closed-loop pressure-response system.

**Always-on fixes** (independent of any toggle):
- `proxy_url_max` now defaults to 500 (was unlimited).
- Cleanup `cleanup_scope` defaults to `"url"` (was `"none"`), base interval 6h (was 24h), with an uptime guard so proxies still warming up (report "dead" before their first successful auth) are never mass-evicted at startup.
- Dead URL-sourced proxies now give up and get evicted after 4 backoff cycles (~4h) instead of 10 (~6 days).
- The reaper now re-probes stale `ProbeOK=true` entries after 3h, demoting once-good-now-dead proxies into the existing 3-strikes blacklist path — previously a proxy that went good→dead after its last successful probe could sit in the cache indefinitely, invisible to cleanup.

**Opt-in pressure system** (`URNETWORK_SELF_HEAL=1` / `urnet-tools self-heal on`, **default off**): A monitor goroutine samples every 30s and publishes a smoothed [0,1] pressure score from `/proc/pressure/{memory,cpu}` (self-normalizing across core counts), `MemAvailable/MemTotal`, loadavg fallback, and self-signals (goroutine count, heap vs. `max-memory`). Actuators respond proportionally instead of via binary gates: URL fetch interval stretches 1×–8× with pressure (floor: a cache under 50 entries is never stretched), probe concurrency scales 50→1 workers, and cleanup/reaper cadence *shrinks* under pressure (they shed load, so overload is exactly when they should run harder). An AIMD-controlled `TargetPoolSize` (persisted to `proxy_url.json`) grows +25 while calm and cuts ×0.7 after sustained high pressure (floor 50, ceiling `proxy_url_max`); shrinks shed worst-first (dead → degraded tiers → healthy by ascending traffic) through the normal cache-removal path with a 1h re-admission backoff — shed proxies are never blacklisted, so they re-enter through a normal fetch+probe once the box recovers. The old static `proxy_load_threshold` gate and its skip-counter are removed entirely, replaced by this system.

**Files Changed**: `docker/scripts/urnet-tools.sh`, `docs/Configuration.md`, `provider/bandwidth_reporter.go`, `provider/main.go`, `provider/proxy_admission_gate.go`, `provider/proxy_failure_history.go`, `provider/proxy_probe.go`, `provider/proxy_reload.go`, `provider/proxy_url.go`, `provider/proxy_url_source.go`, `provider/resource_pressure.go` (new), `scripts/Provider_Install_Linux.sh`, `scripts/Provider_Install_Mac.sh`, `scripts/urnet-tools.ps1`

**Status**: ✅ Merged `main` (2026-07-14). PR #259. v3.23.0-fix.26.2.

---

## 82. Upstream Infrastructure Ports — Egress, Memory Budget, Contract Stats, Peer API, 532ee20c (PR #261, #262, #265, #266)

**Purpose**: Pull forward a batch of upstream `urnetwork/connect` infrastructure changes: new egress-interface abstraction, per-connection memory budgets, contract statistics tracking, a `ReceiveFunction` type change + pause-behavior fix in the Peer API, and a further upstream commit (`532ee20c`) fixing a transport mode-election bug, a hot-spin CPU issue, and a connection-eviction bug.

**Files Changed**: `egress.go`, `egress_net.go`, `egress_other.go`, `egress_windows.go`, `ip_assoc.go`, `ip_remote_multi_client.go`, `memory_budget.go`, `transfer.go`, `transfer_contract_manager.go`, `transfer_contract_stats.go`, `transfer_memory_budget.go`, `transfer_peer_manager.go`, `transport_p2p_webrtc.go`, `ip_block_action.go`, `ip_security_cfaa.go`, `transfer_control.go`, `transfer_encrypt.go`, `transport.go`, `provider/main.go`, `net_resilient.go`, `transfer_route_manager.go`, plus generated `protocol/*.pb.go` and matching test files.

**Status**: ✅ Merged `main` (2026-07-12 – 2026-07-13). PR #261, #262, #265, #266. v3.23.0-fix.26.1.

---

## 83. Go 1.26 Toolchain Bump + Repository Templates (PR #267, #268, #269)

**Purpose**: Housekeeping. Compiler bumped 1.25.x → 1.26.4 (`Dockerfile`, `go.mod`/`go.sum`, both CI workflows, `hub/Dockerfile`); core deps bumped (`pion/webrtc`, `quic-go`, `golang.org/x/*`). Standardized `.github/PULL_REQUEST_TEMPLATE.md` and `.github/RELEASE_TEMPLATE.md` added for consistent PR/release documentation going forward — the templates this very document's release notes now follow.

**Status**: ✅ Merged `main` (2026-07-13). PR #267, #268, #269. v3.23.0-fix.26.1.

---

## 84. Subnet (`sn`) Integration — Phase 1–3, Dormant (PR #272)

**Purpose**: Prep work for eventual Bittensor subnet integration. Pins `urfoundation/sn` crypto/chain packages and backports upstream `Sn*Sync` API methods. Inert — no CLI wiring lands in this PR, so behavior is unchanged until a future PR actually calls into it.

**Files Changed**: `api_verify.go`, `go.mod`, `go.sum`, `sn_deps.go` (new)

**Status**: ✅ Merged `main` (2026-07-13). PR #272. v3.23.0-fix.26.2.

---

## 85. proxy_url Cache Merge ProbeOK Regression + go-ethereum Bump (PR #274, #275)

**Purpose**: `mergeProxyURLEntries` was unconditionally setting `ProbeOK=false` on merge, even for addresses that had just passed the dual-stage API-reachability probe — discarding that result before it ever reached the cache. Net effect: the background reaper could blacklist proxies that had just been proven live, since it only sees `ProbeOK` from the cache, not the fresher in-memory probe result. Fixed to preserve the probe result through the merge. Separately, `github.com/ethereum/go-ethereum` bumped v1.16.7 → v1.17.4, clearing 5 Dependabot alerts.

**Files Changed**: `provider/proxy_url.go`, `provider/proxy_url_source.go`, `provider/proxy_url_test.go`, `go.mod`, `go.sum`

**Status**: ✅ Merged `main` (2026-07-14). PR #274, #275. v3.23.0-fix.26.2.

---

## 86. Hub Off/Set Live Reload (PR #276)

**Purpose**: `hub off`/`hub set` previously required a provider restart to take effect. All four hub commands (`link`/`unlink`/`set`/`off`) now write the same override file the provider already polls every report tick, so the change is picked up live.

**Files Changed**: `provider/bandwidth_reporter.go`, `provider/bandwidth_reporter_test.go`, `scripts/Provider_Install_Linux.sh`

**Status**: ✅ Merged `main` (2026-07-14). PR #276. v3.23.0-fix.26.2.

---

## 87. Hot-Restart Status Display Fix + Docker-Backed Hub Install (Mac/Windows) (PR #277, #278)

**Purpose**:
- `urnet-tools restart` always printed "cold restart required" regardless of actual hot-restart status — deduped the `hotRestartEnabled()` check into a shared cross-platform helper so the message reflects reality. The GitHub-rate-limit-resilient worker-download fallback (previously Linux-only) was also ported to macOS (`Provider_Install_Mac.sh`) and Windows (`urnet-tools.ps1`). Also fixed: a persisted `--tag` config silently overriding an explicitly-passed `--tag` flag on `hub update` (should be the reverse), and `hub update` on Docker resolving the *provider* image instead of the `-hub` image.
- `urnet-tools hub install`/`hub update` on macOS and Windows now deploy the hub via Docker (`docker pull`/`run` against `ghcr.io/full-bars/urnetwork-3.23-fix-hub`) since neither platform has a native hub binary. Linux gets this as an opt-in `--docker` flag (native systemd remains the Linux default). All platforms share the same `urnetwork-hub` container name and `urnetwork-hubdata` volume.

**Files Changed**: `hub/onboard.go`, `scripts/Provider_Install_Linux.sh`, `scripts/Provider_Install_Mac.sh`, `scripts/Provider_Install_Win32.ps1`, `scripts/urnet-tools.ps1`, `docker/scripts/urnet-tools.sh`, `docs/Hub-Setup.md`

**Status**: ✅ Merged `main` (2026-07-14 – 2026-07-15). PR #277, #278. v3.23.0-fix.26.3.

---

## 88. Hub CA Cert Auto-Bootstrap + Live Reload + Dashboard Basic Auth (PR #279, #281, #282)

**Purpose**:
- `hub init` now checks `URNETWORK_HUB_TOKEN`/`URNETWORK_HUB_TOKEN_FILE`/`URNETWORK_HUB_TOKEN_STDIN` on startup and, if present, fetches the CA cert from `$HUB/ca-cert?token=...` automatically before doing anything else — removes a manual bootstrap step for new hub deployments.
- The hub now watches `hub_ca.pem` via file poll and reloads the CA certificate on change without a restart, enabling live CA rotation.
- New `URNETWORK_HUB_DASHBOARD_PASS` env var gates the dashboard (`/`) and read-only API endpoints behind HTTP Basic Auth. Independent of `URNETWORK_HUB_TOKEN` (which still protects the write endpoints) — see the retired Hub Setup page in git history.

**Files Changed**: `hub/main.go`, `hub/onboard.go`, `hub/onboard_test.go`, `hub/main_test.go`, `provider/bandwidth_reporter.go`, `provider/bandwidth_reporter_ca_test.go`, `docs/Hub-Setup.md`

**Status**: ✅ Merged `main` (2026-07-15). PR #279, #281, #282. v3.23.0-fix.26.3.

---

## 89. Auto Tier 4 (Extreme) Profile (PR #280)

**Purpose**: On hosts with ≥8 GiB RAM, the provider now auto-selects a Tier 4 "extreme" performance profile matching `turbo-v8` settings, instead of requiring an operator to discover and manually opt into `tier set 4`. Manual override remains available.

**Files Changed**: `provider/main.go`, `tuning.go`

**Status**: ✅ Merged `main` (2026-07-15). PR #280. v3.23.0-fix.26.3.

---

## 90. Outage Memory Safety — GOMEMLIMIT + Degraded-Proxy Reaper (PR #293)

**Purpose**: During a sustained backend/auth outage, every proxy degrades and holds onto its ~14 goroutines and turbo-v8 buffer allocations indefinitely (the slow auth retry loop never exits) — observed at 4,001 degraded proxies × ~375KB ≈ 1.5 GiB baseline heap, with no ceiling to stop further growth.

**Fix 1 — GOMEMLIMIT for turbo profiles**: `turbo-v4`/`turbo-v8` previously set `GOGC=200` with no `GOMEMLIMIT` at all — the GC wouldn't act until the heap hit 2× the live set, and `resource_pressure.go`'s heap-pressure sensor was blind without a limit to measure against. Now turbo profiles set `GOMEMLIMIT` to 80% of available RAM whenever the operator hasn't explicitly set `--max-memory`/`GOMEMLIMIT`, matching the safety net `eco` mode already had.

**Fix 2 — degraded-proxy timeout reaper**: A background reaper runs every 3 minutes, ranks degraded proxies by lifetime contribution (`TotalRx+TotalTx` from `ProxyBandwidth` plus contracts won from `globalContractMetrics`, ascending), and cancels the `proxyCtx` of the bottom 50% if they've been degraded for more than 30 minutes — ceil-rounded so 3 proxies keeps 2, not 1. Cancelling `proxyCtx` triggers the full cleanup path (`connectClient.Close()`, buffer release, goroutine exit). Runs unconditionally (not gated on the self-heal toggle) as a structural safety floor; the 30-minute grace period lets transient blips self-heal before being killed, and ranking by contribution rather than raw downtime means the best-performing degraded proxies are always the ones kept retrying.

**Files Changed**: `provider/main.go`, `proxy_health.go`, `provider/degraded_reaper_test.go`, `proxy_health_test.go`

**Status**: ✅ Merged `main` (2026-07-18). PR #293. v3.23.0-fix.26.4.

---

## 91. Download Reliability, TOCTOU Fix, and Misc v26.4 Correctness Fixes (PR #291, #292, #294, #295, #296)

**Purpose**: A batch of smaller fixes shipped alongside the outage-safety work in entry #90.

**Change**:
- **Download reliability** (#291): Provider updates route through `dl.fullbars.xyz` first with automatic GitHub fallback; `-y`/`-f` flags added to skip the interactive restart confirmation.
- **TOCTOU tmpfile vulnerability** (#292): Update downloads switched from a hardcoded `/tmp/urnetwork-update.tar.gz` to an `mktemp`-generated unpredictable path, closing a symlink-race (CWE-377) that could let a local user redirect the extraction to overwrite an arbitrary file. Binary installation now stages and atomically replaces only on full success.
- **Dashboard contract feed typo** (#294): "Recent Contracts" matched `"[contract] acquired"` twice instead of also matching `"[contract] denied"` — every denial was invisible on the dashboard.
- **JWT NetworkId claim key** (#295): `ParseByJwtUnverified` read `claims["network_name"]` for both `NetworkName` and `NetworkId` (copy-paste bug) — `NetworkId` now correctly reads `claims["network_id"]`.
- **authBytes pool leak** (#295): `runH3` in `transport.go` was missing the `defer MessagePoolReturn(authBytes)` that `runH1` already had, leaking one pool buffer per H3 auth handshake.
- **Division-by-zero guard, logThrottle consolidation, .gitignore hardening** (#296): `contractByteCount()` guards against `ContractTransferByteSeqScale=0`; 6 hand-rolled rate-limiters in `transfer.go` consolidated into 3 `logThrottle` instances; `hub/hub_bin`, `hub.db`, `prs.json` added to `.gitignore`.

**Files Changed**: `docker/scripts/urnet-tools.sh`, `scripts/Provider_Install_Linux.sh`, `scripts/Provider_Install_Mac.sh`, `scripts/Provider_Install_Win32.ps1`, `provider/main.go`, `jwt.go`, `jwt_test.go`, `transport.go`, `.gitignore`, `transfer.go`, `transfer_contract_manager.go`

**Status**: ✅ Merged `main` (2026-07-18). PR #291, #292, #294, #295, #296. v3.23.0-fix.26.4.

---

## 92. proxy.state Ghost-Entry Pruning (PR #305)

**Purpose**: Fix a production incident where `proxy.state` accumulated entries for proxies that had been removed from the config/source but never got pruned from state, growing without bound and causing `proxy remove-dead` to re-report the same removals forever.

### 92a. Root Cause

`ProxyReloader.reload()` in `provider/proxy_reload.go` computed `removed` as `running ∖ desiredSet` — the set of addresses that were both currently running (present in the live `cancelMap`) and no longer desired. Only those addresses had their `state.Proxies` entry deleted. A dead/offline proxy's goroutine has usually already exited by the time an operator runs `proxy remove-dead` against it, so it was never in `running` to begin with — its ghost entry in `proxy.state` was never reachable by the existing prune logic, regardless of how many times `remove-dead` "removed" it.

Confirmed on a production node (v3.23.0-fix.26.4): `remove-dead` correctly shrank the config from ~1020 to 298 servers and live auth-failure churn stopped, but `proxy.state` retained 857 entries, 711 of which existed in neither the config nor the running set.

### 92b. Fix

After `desiredSet` is fully computed (config/file source merged with the URL cache), `reload()` now prunes `state.Proxies` to exactly that set, in addition to the existing running-diff removal loop (which still handles draining active sessions gracefully). Safe for URL-sourced proxies mid give-up-backoff, since `mergeProxyURLCache` keeps them in the URL cache — and therefore `desiredSet` — for their whole backoff window; only explicit eviction/blacklisting removes them.

A follow-up review finding was addressed before merge: if `proxy_url.json` fails to read for a given reload cycle (corrupt file, transient I/O — not the normal "no URL sources configured" case, which returns an empty cache with no error), `desiredSet` would silently exclude every URL-sourced address for that cycle. The prune pass now tracks whether the URL cache loaded successfully and skips pruning entirely if it didn't, so a transient read failure can't wipe state for still-desired URL proxies.

### 92c. Files Changed

- `provider/proxy_reload.go` — desired-set-wide prune pass, `urlCacheLoaded` guard, `pruned` count in the reload summary log line.
- `provider/proxy_reload_test.go` — `TestReload_PrunesGhostStateEntries_NotRunningNotDesired`, `TestReload_PreservesBackoffURLProxyState`, `TestReload_SkipsPruneOnURLCacheReadFailure`.

**Status**: ✅ Merged `main` (2026-08-02). PR #305. v3.23.0-fix.26.5. Validated on a live test deployment (500 URL-sourced proxies): an explicit `remove-dead` run pruned exactly 14/14 with zero left behind, and a spontaneous give-up/eviction cycle was separately observed pruning 7 stale entries on its own before `remove-dead` was ever invoked.

---

## 93. Ramlog Redirect Scoped to `provide`/`auth-provide` (PR #306)

**Purpose**: Found while validating entry #92 on a live test container. `URNETWORK_RAMLOGS=1` does a process-wide file-descriptor `dup2` of stdout/stderr into `/dev/shm/urnetwork.log` — but it applied to *every* invocation of the binary, not just the long-running `provide` process. Running a one-shot CLI subcommand via `docker exec` (`proxy remove-dead --preview`, `proxy summary`, `--version`, etc.) against a container with ramlogs enabled produced zero visible output: the results silently went into the ramlog file instead of the caller's terminal.

**Fix**: New `isLongRunningSubcommand()` in `provider/main.go` checks `os.Args[1]` for `provide`/`auth-provide`, excluding `-h`/`--help`/`--version` (this check runs from `init()`, before `docopt.ParseArgs` gets a chance to handle those flags and exit — without the exclusion, `provide --help` would have had its usage text redirected too). Gates all three redirect call sites: `initGlog()`'s direct path, the auto-profile slow-disk-benchmark path (which also skipped running `RunStartupAudit()` for one-shot commands as an unrelated latency win), and the auto-detected handover path. `shmlog_linux.go`'s `initSHMLogger()` also now prints a short "[ramlogs] output redirected to ..." notice to the pre-redirect stdout, before the `dup2` — visible on `docker logs`/journald for the `provide` process itself, or the caller's terminal for a one-shot command in the rare case ramlogs got enabled some other way.

**Files Changed**: `provider/main.go`, `provider/main_test.go` (`TestIsLongRunningSubcommand`), `provider/shmlog_linux.go`

**Status**: ✅ Merged `main` (2026-08-02). PR #306. v3.23.0-fix.26.5.

---

## 94. Hourly Reload Reconciler — Self-Heal Safety Net (PR #309)

**Purpose**: `ProxyReloader.reload()` only ever runs on an explicit trigger (add-source, remove-dead, proxy refresh, URL fetch merge, reaper change). A mass-failure event (e.g. a transient backend outage) can leave a batch of still-desired proxies stuck out of the running set with no future event scheduled to bring them back.

**Root Cause**: Confirmed live on ATL2 via `~/.urnetwork/proxy_health.log` (a persistent transition log, unaffected by ramlog rotation): a mass degrade event at 06:37 UTC caused ~2,500 proxies to flip to `DEGRADED` simultaneously (direct count from the health log at that timestamp). The vast majority recovered within ~40 minutes on their own. A persistent subset then logged **zero further activity for the next ~22 hours** — no new degrade, no recovery — until an unrelated operator action (adding 3 URL sources) forced a reload the following morning, at which point `reload()`'s own log line reported `+3341 added` in a single cycle. (The ~3300 figure in the original incident report was an independent estimate from a live `proxy summary` snapshot taken during triage, not derived from `proxy_health.log` — the ~2,500 degrade count, the reload's `+3341`, and that ~3300 estimate are three different snapshots/methodologies and shouldn't be read as the same measurement, though they're consistent with one large persistent cluster.) The exact mechanism by which those specific goroutines left the running set wasn't conclusively identified (operator-curated/internal proxies are coded to never give up on auth failure and retry in-place instead — see `main.go:2566-2569` — so this isn't the same path as the URL-sourced give-up/eviction flow), but the *outcome* — `running` silently drifting below `desired` with nothing to reconcile it — is independent of the exact cause and needed a fix regardless.

**Fix**: New `runReloadReconciler` (`provider/proxy_reload.go`) — a background goroutine that calls `writeReloadTrigger` once an hour, unconditionally. It goes through the same trigger-file path every other caller uses (`StartWatcher` polls and calls `reload()` on a sequence-number change) rather than calling `reload()` directly, relying on `writeReloadTrigger`'s existing serialization/debounce/coalescing — it doesn't add a new locking mechanism, and a concurrent caller can still produce a trailing duplicate trigger the same way any two existing callers could, which is harmless (an extra `reload()` cycle is a no-op when nothing changed). Deliberately cheap when nothing is wrong: if `running` already matches `desired`, `reload()` just logs `+0 added, -0 removed` and returns. Not gated behind `URNETWORK_SELF_HEAL` (unlike the pressure-proportional fetch/cleanup-interval scaling from entry #81) — same tier as `runDegradedProxyReaper`, which is also unconditional by design: safety nets in this codebase are built to not throttle themselves during exactly the conditions they exist to catch.

**Files Changed**: `provider/proxy_reload.go`, `provider/proxy_reload_test.go` (`TestRunReloadReconciler_FiresOnInterval`), `provider/main.go` (wired into `provide()`'s startup goroutine list)

**Status**: ✅ Merged `main` (2026-08-02). PR #309. v3.23.0-fix.26.5.

## 95. IPv4 Fragment-Drop Guard in `parseIpv4` (PR #311)

**Purpose**: Reject fragmented IPv4 packets before transport parsing. A non-first fragment has no transport header and a first fragment has a truncated payload — both were previously misparsed as if a transport header were present, reading garbage bytes as ports/flags. The fork had zero fragment handling before this.

**Fix**: One 16-bit load in `parseIpv4` (`ip.go`): if the MF bit or fragment-offset field (`0x3fff`) is non-zero, return without parsing. DF and the reserved bit pass. Ported from upstream `e05ecee0` (guard only — the ICMP echo path from the same commit was not ported; a SOCKS-relay provider has no use for ICMP).

**Tests**: 4 new (`ip_fragment_drop_test.go`): MF-set, non-zero offset, DF-only (must still parse), unfragmented.

**Status**: ✅ Merged `main` (2026-08-03). PR #311. v3.23.0-fix.26.6.

---

## 96. SCTP/WebRTC Tuning: ReceiveMtu, CwndCAStep, Progress Watchdog (PR #312)

**Purpose**: Three SCTP/WebRTC reliability corrections ported from upstream `aee94774` (settings only — the Android netlink/SDP changes from the same commit are not applicable).

**Changes**:
- `ReceiveMtu` 4 KiB → 1500: it's a per-packet demux buffer, not the SCTP receive window; Pion's SCTP path MTU stays under 1500 regardless, so the old value only inflated scratch buffers.
- `SctpCwndCAStep` = 4×1200: Pion's default adds one ~1.2 KiB MTU only after a complete cwnd is acknowledged; four MTUs makes recovery from independent loss competitive on higher-latency paths. Verified `SetSCTPCwndCAStep` exists at the fork's vendored `pion/webrtc` v4.2.15 — no dependency bump.
- SCTP progress watchdog (`SctpNoProgressTimeout` 10 s): lazy goroutine that starts after the first successful write and detects a blackholed association where ICE consent stays healthy but the data plane is dead, cancelling the connection. Ported without upstream's `requestImmediateReconnect()` (doesn't exist here) — uses the fork's existing `self.cancel()`-only teardown pattern.

**Files Changed**: `transport_p2p_webrtc.go`, `transport_p2p_webrtc_pc.go` (`webRtcSctpProgress`), `util.go` (`resetOrCreateTimer`), new `transport_p2p_webrtc_sctp_settings_test.go`.

**Status**: ✅ Merged `main` (2026-08-03). PR #312. v3.23.0-fix.26.6.

---

## 97. `sender_generation_id` Proto Field + Proto Source Drift Repair (PR #313)

**Purpose**: Add `sender_generation_id` to `ExchangeSignals` (disambiguates a delayed initial `WaitingForSdpOffer` from a newly restarted passive association). Inert until the peer-connection generation-reset logic lands; additive and wire-compatible with peers that don't set it. Ported from upstream `45357960` (field only).

**Also fixes proto source drift**: commit `ccada52` (Jul 11) regenerated `transfer.pb.go`/`frame.pb.go` from a different upstream `.proto` during an earlier port without landing the matching source changes. Running `make build` in `protocol/` against the stale sources would have silently deleted `NetworkPeer`, `NetworkPeersReset`, `NetworkPeersUpdate`, and the two `TransferNetworkPeers*` enum values — all live types used by `transfer_peer_manager.go`. The missing definitions were reconstructed from the already-shipping generated code and restored to `transfer.proto`/`frame.proto`; `protocol/`'s `make build` is safe to run again.

**Tests**: Marshal/unmarshal round-trips for the new field (with/without it set) and for the reconciled `NetworkPeer`/`NetworkPeersUpdate` types — proving wire serialization (protobuf-go serializes via the compiled descriptor, not struct tags alone), plus enum value pinning.

**Status**: ✅ Merged `main` (2026-08-03). PR #313. v3.23.0-fix.26.6.

---

## 98. Bound `SecurityPolicyStatsCollector` Destination Cardinality (PR #314)

**Purpose**: `resultDestinationCounts` (diagnostics map in `ip_security.go`) had no cap — on a long-running provider relaying to arbitrarily many distinct destinations, every unique (protocol, ip, port) tuple got a permanent map entry: unbounded memory growth on the diagnostics path.

**Fix**: Cap at `securityPolicyStatsMaxDestinationsPerResult = 1024` per result, final slot reserved as an overflow bucket ("other destinations"); unrecognized result values share one unknown-result bucket; zero-count updates ignored. Ported from upstream `45357960` (same commit as #313, different file). Actual diff is 67 lines — diagnostics bookkeeping only, no blocklist data touched.

**Tests**: 4 new — bound holds at 1050 distinct destinations fed in, unknown results share one bucket, zero-count no-op, overflow destination `String()`.

**Status**: ✅ Merged `main` (2026-08-03). PR #314. v3.23.0-fix.26.6.

---

## 99. Root Package Dependency Surface Reduction — `sn_deps.go` Deleted (PR #315)

**Purpose**: Remove the go-ethereum/AWS/Azure/zkVM tree from the root `connect` library package. `sn_deps.go` was four blank imports of `urfoundation/sn` packages predating real callers — its own comment said to remove it once callers imported them directly, and `provider/sn.go` (lines 38-41) now does exactly that. While the blank-import shim lived, `go mod why github.com/ethereum/go-ethereum` routed through the root `connect` package, dragging ~50 heavy dependencies (ethereum, AWS SDK, Azure SDK, gnark, c-kzg, ZK zkVM, DataDog zstd) into every consumer of the library (extender, connectctl, the Rust VPN client bindings).

**Fix**: `git rm sn_deps.go`. Nothing else — provider still has its real imports.

**Effect**: Root package 471 → 370 transitive deps; heavy deps 50 → 0; `go mod why go-ethereum` now routes via `connect/provider`, not `connect`. Provider binary size unchanged (27,016,488 B before/after — expected; the win is the library graph, not the binary). `go.mod`/`go.sum` byte-identical.

**Files Modified**: `sn_deps.go` (deleted)

**Status**: ✅ Merged `main` (2026-08-04). PR #315. v3.23.0-fix.26.7.

---

## 100. Connecting Guard in All Degraded Predicates + Dead Counters Removed (PR #316)

**Purpose**: Close the one-predicate gap left by the `IsDegraded()` fix. `RegisterProxy` reuses the existing `*proxyHealth` struct on re-registration and sets `connecting = true` without resetting the predecessor's `everUp`/`downSince` — so a freshly respawned instance inherits its dead predecessor's state. `IsDegraded()` carried the `!connecting` guard (10-line rationale comment); `DegradedProxies()` and `ProxyHealthByAddress()` had the identical predicate without it.

**Impact of the gap**: `DegradedProxies()` (feeds the URL-reaper at `provider/main.go:2179`) counted a mid-connect instance as degraded, skewing the keep/reap split (mitigated only because `reapProxies` re-verifies). `ProxyHealthByAddress()` was unmitigated — it writes `proxy.state`'s `Health` field (`provider/main.go:1749`) and the URL-source reaper's `isLive` (`provider/proxy_url_source.go:597`); a respawning proxy read as a degraded tier from the stale predecessor `downSince`, and the `isLive` check could demote or evict a proxy that was simply reconnecting.

**Fix**:
- `DegradedProxies()`: added `&& !h.connecting` to match `IsDegraded()`.
- `ProxyHealthByAddress()`: converted to a switch with `connecting` checked before `everUp`, mirroring the `IsDegraded()` guard.
- `ProxyHealthSnapshot()`: deleted dead `total`/`bwCount` counters (incremented, never read).

Deliberately NOT resetting `everUp`/`downSince` in `RegisterProxy` — that would wipe lifetime recovery stats and is a larger behavioral change.

**Tests**: 3 new (`TestDegradedProxiesExcludesConnecting`, `TestProxyHealthByAddressReportsConnectingOnRespawn`, `TestProxyHealthByAddressUpWinsOverConnecting`) + 5 follow-ups locking in dead/connecting/degraded tiers.

**Files Modified**: `proxy_health.go`, `proxy_health_test.go`

**Status**: ✅ Merged `main` (2026-08-04). PR #316. v3.23.0-fix.26.7.

---

## 101. Connecting-State Bound at One Pulse Cycle (PR #320, #322)

**Purpose**: Bound the `connecting` state, which #316 made visible but left unbounded. `connecting` is cleared only by `markProxyUp`/`markProxyDown` (`transport.go:743-752`), and neither fires on a failed dial — both are tied to an established WebSocket. So a proxy that respawned and never reconnected reported `"connecting"` indefinitely: you could not distinguish "respawned 2s ago" from "respawned 6h ago and never came back" by reading the state file.

**Fix**:
- `RegisterProxy` stamps `connectingSince = time.Now()`.
- New `connectingActive(now)` helper — `connecting` is treated as active only within `connectingStaleAfter`; zero-value (pre-bound or `RegisterProxyBandwidth`-init) counts as active so the bound doesn't retroactively break existing behavior.
- All six call sites (snapshot, heartbeat, `ProxyHealthByAddress`, `DegradedProxies`, `IsDegraded`, `NewlyDead`) use `connectingActive()`; a stale-connecting proxy falls back to a degraded tier computed from the stale `downSince` when it was previously up (`everUp`), and to `dead` when it never connected at all.
- `connectingStaleAfter` = **65 minutes** — one hourly retry pulse plus margin, explicitly coupled to the provider's `deadConfirmDelay` (`provider/main.go`, same value, comments cross-reference each other so one cannot change without the other). The original 15-minute value (in #320) was rejected as too aggressive: it made never-connected proxies read `dead` well inside the ~1h staging window that `docs/Proxy-Management.md` promises operators. Both clocks now agree. Note the two timers are independent: `deadConfirmDelay` runs from provider start and gates only the `NewlyDead` log row; `connectingStaleAfter` runs from each `RegisterProxy` call and gates state classification.
- Heartbeat and snapshot switches reordered so a fresh `connectingActive` state is evaluated **before** the inherited `everUp` (matching `ProxyHealthByAddress()`, which #316 already fixed): a previously connected proxy mid-respawn no longer counts as degraded in the health report — or as dead in the snapshot when the inherited `downSince` is older than 7 days.

**Behavioral note (verified)**: `NewlyDead` was latently dead code before #320 — its clause read `!h.connecting`, which was never false for never-up proxies, so the path could not fire. An API-equivalent test fails at pre-#320 `cb6794b` (`expected 1 NewlyDead event, got 0`) and passes at main. Now that `connectingActive()` goes false at 65m and `confirmDead` gates at 65m, it fires once per proxy that genuinely never connected within a full pulse cycle. Blast radius: one `DEAD` row in `proxy_health.log` (`provider/proxy_health_log.go:161`); nothing alerts on it.

**Tests**: 2 new — `TestNeverUpProxyReadsDeadAfterConnectingStale`, `TestNewlyDeadFiresForNeverUpProxyAfterConnectingStale` (backdate `connectingSince` symbolically, no sleeps). Plus the 3 from #320 (`TestConnectingStateExpiresToDegraded`, `TestDegradedProxiesIncludesStaleConnecting`, `TestConnectingStateResetsOnUpAndDown`).

**Files Modified**: `proxy_health.go`, `proxy_health_test.go`

**Status**: ✅ Merged `main` (2026-08-04). PR #320, #322. v3.23.0-fix.26.7.

---

## 102. Status Server Timeouts + `hub-join` Client Hardening (PR #317, #321)

**Purpose**: Two timeout/robustness gaps in the provider's HTTP surface. (1) The provider's status server was constructed with only `Addr`/`Handler` — no `ReadHeaderTimeout`, so a Slowloris-style dribbled-header client could hold connections open indefinitely on an exposed port. (2) Both `hub-join` PAKE round-trips used bare `http.Post(...)` — `http.DefaultClient`, no timeout, no context — so a blackholed hub wedged the CLI forever with no output; the same defect class already fixed once (2026-07-07 `refreshJWT` hang).

**Fix**:
- Status server: `ReadHeaderTimeout: 10s`, `IdleTimeout: 120s`, matching the hub's configuration (`hub/main.go`); `WriteTimeout` deliberately unset so the SSE stream is not killed.
- `hub-join`: one shared `http.Client{Timeout: 30s}`, both POSTs replaced, `signal.NotifyContext` so Ctrl-C aborts a wedged join; the previously-discarded KE2 response decode error is now checked and reported as a parse error instead of a confusing hex failure two lines later.
- #321 (same-night hotfix): CodeRabbit test-gen landed after #317 merged and generated `pake_handlers_test.go` against the pre-#317 `doHubJoin(hubURL)` signature, breaking the hub test package build on `main`; all call sites updated to the context signature.

**Files Modified**: `provider/main.go`, `hub/pake_handlers.go`, `hub/pake_handlers_test.go`

**Status**: ✅ Merged `main` (2026-08-04). PR #317, #321. v3.23.0-fix.26.7.

---

## 103. `go vet` Cleanliness — Unreachable Returns in `connectctl` (PR #318)

**Purpose**: `go vet ./...` reported 12 `unreachable code` findings, all the same pattern in `connectctl/main.go`: `panic(err); return` — the `return` after `panic` is dead. A permanently-dirty vet means a genuinely new finding in real code gets lost in the noise.

**Fix**: Deleted the 12 bare `return` statements following `panic(err)`. The `panic` calls themselves are untouched — `connectctl` is a developer CLI where panicking is intended behavior; converting to returned errors is a separate decision.

**Result**: `go vet ./...` fully clean — first time in the fork's history (0 findings repo-wide).

**Files Modified**: `connectctl/main.go`

**Status**: ✅ Merged `main` (2026-08-04). PR #318. v3.23.0-fix.26.7.

---

## 104. Stage-1 Table-Probe Quality Gate for URL-Source Proxy Admission (PR #342)

**Purpose**: A URL-source proxy only had to survive stage-0 admission (a SOCKS5 greeting plus an API `CONNECT`) to be trusted with real traffic. That proves the proxy is alive; it does not prove the proxy can actually reach the destinations providers need to reach. Bad or geo-restricted URL-source proxies were being admitted on aliveness alone and only shown to be useless once real client traffic started failing through them.

**Files Modified**: `ip_probe_targets.go`, `ip_probe_targets_api.go`, `ip_probe_targets_api_test.go`, `provider/proxy_probe.go`, `provider/proxy_table_probe.go`, `provider/proxy_table_probe_test.go`, `provider/proxy_table_probe_integration_test.go`, `provider/proxy_table_probe_review_test.go`, `provider/proxy_url.go`, `provider/proxy_url_source.go`, `provider/main.go`

**Change**:
- After the existing stage-0 handshake probe, each surviving proxy is graded against a sampled block of the backend's destination table (~127 health hosts, default 12 per pass), dialed through the proxy itself at `:443` with a 4s per-target timeout.
- Only proxies scoring `>= pass_bar` (default 0.6) are admitted to the auth queue; a `preferred_bar` (default 0.9) marks a higher tier used by downstream consumers.
- Follows upstream `ip_remote_multi_client_probe.go`'s design: positive evidence only (a SynAck proves the proxy's own upstream dial worked; silence never convicts, since an unreachable target for unrelated reasons shouldn't fail the proxy), resolution outside the probed channel (the box's own DNS, not the proxy's, so a proxy with broken DNS never fails a TCP probe it should pass), deterministic disjoint-block rotation across passes, and a viability abort so an aborted pass is always a decided verdict rather than an ambiguous one.
- A grade only overwrites the previous one when the pass is DECIDABLE (quorum of the requested sample answered, context not cancelled); an empty, cancelled, or resolver-gutted pass leaves the prior grade untouched — the same "the box's own DNS can never convict a proxy" guarantee applied to the grading loop itself.
- RFC 1929 auth (`host:port:user:pass`) now carries through both probe stages, so credentialed (usually paid) URL entries are graded on the same footing as free ones instead of failing auth mid-probe.
- Score/Graded/Failed persist in `proxy_url.json` cache entries, matching the backend's own data model.
- Kill switch: `~/.urnetwork/proxy_probe.json` with `{"enabled": false}` restores pre-feature behavior end-to-end. `sample_width`, `timeout_ms`, `pass_bar`, `preferred_bar`, and `enabled` are all runtime-tunable via the same file.

**Effect**: Proxies that grade below the bar never spawn, and the auth gate reports them distinctly from proxies that are simply dead — operators can now tell "alive but can't reach anything useful" apart from "dead." Needs a fleet deploy: this changes provider binary behavior and introduces a new operator-facing config file.

**How to Identify in New Upstream**:
- Search for `ip_remote_multi_client_probe.go` or destination-table probing logic in `urnetwork/connect`'s proxy admission path.
- Look for a second post-handshake admission stage gating URL-source proxies, or scoring fields (`Score`, `Graded`, `Failed`) on proxy cache entries.
- Check whether upstream's probe design still follows positive-evidence-only semantics before porting; a stricter (silence-convicts) upstream rewrite would need reconciling with this fork's DECIDABLE-only grade-overwrite rule.

**Status**: ✅ Merged `main` (2026-08-09). PR #342. v3.23.0-fix.26.8.

---

## 105. A-F Proxy Grade Tiers, Admission Funnel, and Best-Overall Eviction (PR #343)

**Purpose**: The stage-1 scores from #342 (entry 104) are a single pass/fail bar. They don't let the fleet preferentially keep its best proxies when the cache is full, or compare quality across sources when admitting new ones — a 0.61-scoring proxy and a 0.98-scoring proxy are treated identically once both clear `pass_bar`.

**Files Modified**: `proxy_probe.go`, `proxy_url.go`, `proxy_reload.go`, `provider/main.go`

**Change**:
- Letter-grade tiers layered on top of the existing stage-1 scores: A `>= 0.9`, B `>= 0.8`, C `>= 0.7`, D `>= 0.6`, F `< 0.6`.
- Best-overall cache eviction: when the proxy cache is full, eviction compares candidates across all sources by tier rather than per-source, so a full cache keeps the fleet's highest-tier proxies regardless of which source they came from.
- Admission funnel: candidates from all sources are pooled and added best-first up to the cap, instead of admitting per-source in whatever order sources happen to be processed.
- Per-cycle A-F probe grade breakdown logged, and probe-grade lines routed to both the important and disk logs.
- Fetch cycles probe only newly-seen addresses; the reaper's existing stale sweep is reused to refresh grades on already-cached proxies instead of re-probing everything every cycle.
- Cross-source duplicates are table-probed once per cycle (a live `probed` skip set), and the eviction tie-break uses the grade score.

**Effect**: Shipped. Changes which proxies survive cache pressure (best-overall rather than per-source) and adds new log lines (`admitted by tier`, `probe grade breakdown`, `cap eviction`, `reaper: refreshed grade`) that downstream log tooling and docs need to account for.

**How to Identify in New Upstream**: N/A — this is fork-native logic built on top of entry 104's stage-1 gate, which itself has no direct upstream equivalent yet. If upstream adds its own quality-tiering on top of `ip_remote_multi_client_probe.go`, compare tier thresholds and eviction policy before reconciling.

**Status**: ✅ Shipped in v3.23.0-fix.27.0 (merged 2026-08-09).

## 106. Read-Only Grading for Paid/File-List Proxies (PR #344)

**Purpose**: Proxies from `--proxy_file` / the internal config bypass the URL admission gate by construction, so the quality system (stage-1 scores, A-F tiers) had no opinion on them. Operators running paid lists had no signal on what their paid lists actually deliver.

**Files Modified**: `provider/proxy_state.go`, `provider/proxy_grade_paid.go` (new), `provider/main.go`, `provider/proxy_grade_paid_test.go` (new)

**Change**:
- Background sweep (`runPaidProxyGrader`) rides the reaper ticker and, on the same 1-3h pressure-scaled stale cadence, table-probes every tracked non-URL proxy the box serves (creds carried through RFC 1929).
- Grade persists into `proxy.state` ProxyEntry: Score/Graded/Failed/LastGraded (omitempty — same field shape as the URL store's cache entries).
- Read-only by construction: only the grade fields are written; admission, eviction, give-up, and cleanup never read them, so a graded F keeps serving exactly as it did before. Proxies without a tracker entry are skipped at collect AND apply (no ghost entries).
- Kill switch: `proxy_probe.json enabled=false` is a full skip, mirroring the fetch/reaper invariant.

**Effect**: Shipped. Every proxy the box serves now carries an A-F grade, not just URL-sourced ones. `proxy.state` grows the four grade fields per graded entry.

**How to Identify in New Upstream**: N/A — fork-native. If upstream adds non-URL grading, compare cadence and the read-only guarantee.

**Status**: ✅ Shipped in v3.23.0-fix.27.0 (merged 2026-08-09).

## 107. Provider-Aware `urnet-tools` Rewrite in Go (PR #345)

**Purpose**: The legacy `urnet-tools` (POSIX shell `Provider_Install_Linux.sh` ~4000 lines, plus a separate `urnet-tools.ps1` for Windows) resolved its target from a hardcoded path with zero awareness that other providers exist on the box — the root cause of the 08-08 pool-wipe and the 08-09 half-update. Two parallel implementations that drift (proven: box copies differ from repo copy).

**Files Modified**: `cmd/urnet-tools/main.go` (new), `cmd/urnet-docker/main.go` (new), `internal/urnettools/*` (new: cli, target, discover, update, proxy, legacy_cmds, lifecycle_cmds, release, docker, select_multi, provider, io_util, docker_actions + tests)

**Change**:
- Single Go codebase: `urnet-tools` (process/systemd variant) + `urnet-docker` (container variant). One source, cross-compiled — kills the shell↔PowerShell drift.
- Provider discovery, not path guessing: process scan + systemd units; identity is JWT-derived (network_name/network_id); paths only locate state.
- Targeting: `--unit` / `--user` / `--network` / `--network-id` / `--state-dir`. Multi-provider + no target = REFUSAL with inventory table. Conflicting selectors error. `-f` only skips confirm prompts, never picks providers.
- `--help` always prints help, never executes (the legacy `--help`-executes-clear bug class dies).
- `update`: interactive-first, latest-release fetch, sha256 digest MANDATORY (resolved from release API on `--tag`), private per-update `MkdirTemp` staging dir, atomic binary swap (dst.new + rename), restarts THE unit that is actually running (user vs system), timestamped backups, batch continues on per-provider failure.
- `optimize` platform-aware: Linux adds ephemeral-port pool + TIME_WAIT sysctls; Windows netsh dynamicport + TcpTimedWaitDelay.
- All 25 legacy subcommands dispatch (verified parity).

**Effect**: Shipped. The tool refuses to operate on an ambiguous target — operators on multi-provider boxes must specify a target. Migration is drop-in at the same path; `.ps1` and docker shell variant retired in Phase 2.

**How to Identify in New Upstream**: N/A — fork-native tooling. If upstream ships its own Go ops tool, compare targeting/discovery semantics before reconciling.

**Status**: ✅ Phase 1 shipped in v3.23.0-fix.27.0 (PR #345, merged 2026-08-09). Phase 2 (retire `.ps1` + docker shell variant) and Phase 3 (installer in Go) tracked in URN-TOOLS-GO-DESIGN.md §7.


## 108. In-Process Per-Proxy Client-JWT Renewal (PR #356)

**Purpose**: The backend (beta first, then mainnet's new token format) switched to 24-hour JWTs (exp−iat=86400, standard claims). The fork minted each proxy's client JWT once at process start and never renewed it in-process — after ~24h of uptime every proxy's token expired, audit/contract-OOB/transport auths all 401'd, and the provider silently became a black hole (registered, proxies up, no contracts, earnings decay to zero).

**Files Modified**: `provider/main.go` (`newProviderAuthClientArgsForRenewal`, `renewClientJWT`, watcher wiring), `provider/renewal_watcher.go` (new), `transfer_oob_control.go` (`SetByJwt` rotation hook + atomic 401 counter), `provider/client_jwt_store.go` (SetByJwt persistence), tests.

**Change**:
- Per-proxy watcher: renews when the client JWT's `exp` is within 12h (hourly retry) or immediately on a 401 fast-path; startup check renews an already-expired reused token.
- Renewal calls `/network/auth-client` WITH the existing `ClientId`, so the server UPDATEs the same network_client row and re-signs the same client_id/device_id — reputation preserved (a nil ClientId would mint a throwaway identity).
- Process-wide `renewalMutex` + shared auth rate limiter serialize auth-client calls on 50-60 proxy boxes; failed renewals keep the old token and retry.
- EXP-DRIVEN, not interval-driven: a no-op on backends still issuing long-lived tokens, so mainnet is unaffected.
- Revocation-watcher coordination: successful renewal stands down the pre-existing revocation watcher for that identity.

**Effect**: Shipped in v3.23.0-fix.28.0. Fixes the recurring beta 401 storms / black holes. Needs a fleet deploy to take effect on boxes.

**How to Identify in New Upstream**: Upstream has the `ApiOutOfBandControl.SetByJwt` hook + `PlatformTransport.SetAuth` but no provider dir and no renewal loop; the fork's watcher is fork-native.

**Status**: ✅ Shipped in v3.23.0-fix.28.0 (PR #356, merged 2026-08-11). Canary verified.

## 109. EncryptionMode Tri-State + Bounded TLS Establishment (PR #350, #353)

**Purpose**: Port upstream's EncryptionMode (Off/Opportunistic/Required) with fail-closed gates, and bound per-peer TLS establishment to a 60s handshake timeout (was unbounded) so departed peers cannot retain workers/goroutines.

**Files Modified**: `transfer_encrypt.go` (EncryptionMode enum, Required-mode send/receive gates, EncryptionEvent/PeerEncryptionState callbacks, RequiredCipherPollInterval), `transport.go`, `transfer.go` (`SendSequence.packMutex` → RWMutex so a parked Required-mode send cannot deadlock the handshake), tests.

**Change**: Tri-state encryption mode with a poll-driven fail-closed gate in Required mode; handshake establishment bounded by default (60s). The fork kept its own TlsTimeout default (fork deviation; upstream's parent value differs).

**Effect**: Shipped in v3.23.0-fix.28.0. Requires a fleet deploy.

**How to Identify in New Upstream**: The EncryptionMode port maps to upstream d2553e06; compare the packMutex RWMutex shape and the fork's TlsTimeout default before reconciling.

**Status**: ✅ Shipped in v3.23.0-fix.28.0 (PR #350, #353). Scope 3 (post-quantum key exchange hardening) tracked separately.

## 110. urnet-docker exec Flag Forwarding + ramlogs Container-Name Resolution (PR #349, #352)

**Purpose**: `urnet-docker exec` silently dropped unknown leading flags (an inner `-f`/`--verbose` before the executable vanished); the ramlogs hint printed a literal `<container>` placeholder that was not copy-pasteable inside a container.

**Files Modified**: `internal/urnettools/cli_docker.go` (splitExecArgs), `provider/shmlog_linux.go` (ramlogsTailHint).

**Change**:
- `exec` uses a `--` separator: everything after it forwards verbatim to the container command; unknown leading flags ERROR with a hint (never silently swallowed); a trailing target flag missing its value errors "requires a value" instead of panicking.
- ramlogs hint resolves the real container name: `URNETWORK_CONTAINER_NAME` env (opt-in), else the container ID via `os.Hostname()` when inside Docker, else a plain tail path on bare metal.

**Effect**: Shipped in v3.23.0-fix.28.0.

**How to Identify in New Upstream**: N/A — fork-native tooling.

**Status**: ✅ Shipped in v3.23.0-fix.28.0 (PR #349, #352).

## 111. Paid/Free Probe Divergence — Earn-Skip, Wider Paid Stale Window, URL Startup Cooldown (PR #357)

**Purpose**: Paid/file proxies cost the operator real money per stage-1 table probe; in steady state a paid proxy that is actively relaying traffic was still re-probed on the same cadence as free URL proxies. Divergence makes paid probe spend proportional to suspicion, and a startup cooldown closes a probe-amplification loop for crash-looping boxes.

**Files Modified**: `provider/earn_tracker.go` (new per-address delta tracker), `provider/proxy_grade_paid.go` (earn-skip, never-graded force-probe, paid stale window), `provider/resource_pressure.go` (paidStaleCalm/Hot), `provider/proxy_probe.go` + `provider/proxy_url_source.go` (probeStartupCooldown), `provider/proxy_grade_summary.go` (per-source windows + desired-set ownership), `provider/main.go` (tracker feed, empty-health-set prune), tests.

**Change**:
- Paid/file stale window 6h calm / 3h hot (vs URL 3h/1h), pressure-ramped.
- Earn-skip: a paid proxy with a positive billable delta within 15m is not re-probed; the signal is the per-address DELTA (never the raw cumulative counter — a proxy that earned once then died must not look "earning" forever); a hard 24h force-probe ceiling and never-graded-always-probe keep fail-fast honest.
- The tracker normalizes `ProxyHealthSnapshot`'s formatted `proxy[N] (addr)` keys to raw addresses (previously the keys never matched the grader's lookups — earn-skip was dead code in production); maps are pruned to the live proxy set and cleared when the health set empties.
- URL startup cooldown: first fetch + probe deferred 20s after process start; a crash-looping box (5s restarts) never re-probes.
- Grade summary: per-source freshness windows (URL vs paid) and desired-set ownership resolution (file ownership overrides a stale "url" provenance tag).

**Effect**: Shipped in v3.23.0-fix.28.1. Requires a fleet deploy — probe cadence and probe spend change on every box at redeploy time.

**How to Identify in New Upstream**: N/A — fork-native design; upstream has no per-proxy earn tracking.

**Status**: ✅ v3.23.0-fix.28.1 (PR #357).

## 112. Tool Distribution — Release Assets, Installers, and Self-Update (PR #362)

**Purpose**: The Go tool from #345 was merged but never shipped: `release.yml` built only provider+hub, the release tarballs still carried the legacy shell script as `urnet-tools`, the Docker image baked the shell variant, and the systemd installer self-copied the shell script. Docker-only users (half the user base) had no supported way to get `urnet-docker` at all. This PR wires up the distribution path the design doc (§8, §10, §11) specified but never landed.

**Files Modified**: `.github/workflows/release.yml`, `scripts/Provider_Install_Linux.sh`, `scripts/Provider_Install_Mac.sh`, `scripts/install-urnet-docker.sh` (new), `cmd/urnet-tools/main.go`, `cmd/urnet-docker/main.go`, `internal/urnettools/update.go`, `internal/urnettools/release.go`, `internal/urnettools/legacy_cmds.go`, `internal/urnettools/cli.go`, `internal/urnettools/cli_docker.go`, `docs/urnet-tools-go.md`, `docs/Docker-Deployment.md`, `CHANGELOG.md`

**Change**:
- `release.yml` now builds `cmd/urnet-tools` and `cmd/urnet-docker` for the full matrix and attaches them as standalone release assets named `urnet-tools-<os>-<arch>` / `urnet-docker-<os>-<arch>` (e.g. `urnet-tools-linux-amd64`, bare — no `.exe` even on Windows). GitHub's release API publishes a sha256 `digest` per asset, which the installers and the tool's own self-update verify.
- `Provider_Install_Linux.sh`: fresh installs and `update`/`reinstall` now fetch the Go `urnet-tools-linux-<arch>` binary, verify its sha256 against the release API digest, and install it at `bin/urnet-tools` — a one-time handoff from the shell wrapper to the Go tool. Falls back to the legacy self-copy shell script only for releases that predate the Go asset (or 386 hosts).
- `Provider_Install_Mac.sh`: same swap for `urnet-tools-darwin-<arch>` (verified via `shasum -a 256`), legacy wrapper fallback.
- `scripts/install-urnet-docker.sh` (new): standalone host-side installer for docker-only users — `curl ... | sh` detects os/arch, resolves the latest release, downloads the tool asset, verifies sha256, installs to `/usr/local/bin` (or `~/.local/bin` when not root). Same script can install `urnet-tools` with `sh -s -- urnet-tools`.
- **Tool self-update** (`update.go`): `urnet-tools update` now also refreshes the tool binary itself from the same release (digest-verified, structural check, timestamped backup, atomic rename) — a failure there is reported but does not fail the provider updates. New `self-update`/`selfupdate` subcommand updates ONLY the tool (works on boxes with zero providers). `urnet-docker update` = tool self-update (containers update by image pull).
- **Platform-aware binary checks** (`legacy_cmds.go`): the structural sanity check on downloaded binaries now accepts ELF (linux), Mach-O (darwin), and PE (windows) instead of ELF only — the old check rejected every macOS/Windows self-update, and the same latent defect existed in the provider tarball and hub download paths. The darwin magic bytes were verified against real cross-compiled binaries.
- `releaseInfo` carries the full asset list so the tool's own asset digest resolves from the same release JSON; the provider tarball digest field renamed `ProviderDigest` for clarity.

**Effect**: Every install path hands off to the Go tool where the release carries it (v3.23.0-fix.28+); older releases and 32-bit x86 hosts retain the legacy shell fallback. The Go tool keeps itself current. Docker-only users: `curl -fSsL .../install-urnet-docker.sh | sh`, then `urnet-docker update` going forward.

**How to Identify in New Upstream**: N/A — fork-native tooling.

**Status**: ✅ PR #362. Needs a fleet deploy for the installer change; new tool assets ship with the next tagged release.

## 113. Hub A-F Grade Surfacing — Report Payload, proxy_grades Store, Dashboard (PR #360)

**Purpose**: The provider boxes compute A-F grades for every proxy they serve (stage-1 table probe; paid/file-list proxies graded on the same cadence), but the hub never received them — the fleet dashboard was blind to the whole grading system, and its existing "Score" column is a different traffic-composite metric (`win% × ln(1+traffic)`). This closes the gap end-to-end.

**Files Modified**: `provider/` (report payload grade fields + `proxyGradeFor` helper + URL-store `LastGraded`), `hub/` (proxy_grades store, ingest sanitization, dashboard Grade column), tests.

**Change**:
- `proxyReport` gains `score/graded/failed/tier/last_graded` (omitempty — legacy payload shape preserved for ungraded proxies and older hubs). Grades resolved by a pure `proxyGradeFor(addr, paid, url)` helper: the paid/file store (`proxy.state`) wins over the URL store when both are graded.
- URL-store grade timestamps are honest: a real `LastGraded` field, stamped only when a genuine stage-1 grade lands; liveness-only `LastProbe` bumps never advance it.
- Hub ingests into a new `proxy_grades` table keyed `(node_id, proxy_id, hour)` — latest report in an hour overwrites (latest-wins), earlier hours stay as history; 7-day retention keeps the best-proxies join bounded.
- Ingest hardening: grade tiers sanitized to exactly A-F before the in-memory store or the DB (the field is attacker-influenced — any authenticated node's report body — and rendered into dashboard HTML); both render sites additionally HTML-escape.
- Dashboard: color-coded A-F Grade column (badges) in the Best Proxies table (sortable) and the node drawer; the existing Score column is untouched and stays labeled.

**Effect**: Shipped. The dashboard's Grade column is a NEW metric — distinct from the traffic-composite Score column; never compare them directly.

**How to Identify in New Upstream**: N/A — the fork's report/schema/hub are not shared with `urnetwork/connect`.

**Status**: ✅ v3.23.0-fix.28.1 (PR #360). Needs a fleet deploy — provider binary + hub image both change.
## 114. Resource-Leak Hunt — Per-Bucket Source-Count Refcount Fix (PR #367)

**Purpose**: A monotonic map-growth leak in the multi-client window. `addSource` incremented `sourceCount[source]` per PACKET while the bucket path set is deduped, and eviction decremented once per (bucket, path) — so a source sending N packets in one bucket left a phantom N-1 count that never reached zero, and the (destination, source) entry was never pruned. At thousands-of-proxies scale this grew `ip4DestinationSourceCount`/`ip6DestinationSourceCount` monotonically per pair, inflating window-resize sizing and ulimit warnings.

**Files Modified**: `ip_remote_multi_client.go`, `ip_remote_multi_client_test.go`.

**Change**: `addSource` now increments the source-count refcount only when the path is first added to the bucket — exactly matching what eviction subtracts. The count is a pure liveness refcount (readers only use `len()` of the inner maps), so no consumed value changes; pruning is restored.

**Effect**: Fixed. The first finding of a full leak hunt (see #116-#120); every fix in the hunt is mutation-proven (removing the guard fails the regression test).

**How to Identify in New Upstream**: The pattern is fork-native to the multi-client window; check `addSource`/`coalesceEventBuckets` for increment/decrement symmetry.

**Status**: ✅ v3.23.0-fix.28.1 (PR #367). Needs a fleet deploy.

## 115. Resource-Leak Hunt — runHandshake Worker Freed on TlsTimeout (PR #369)

**Purpose**: The handshake timeout watchdog fired `completeHandshake(timeoutErr)` at TlsTimeout but never cancelled the epoch's ctx, so `runHandshake` stayed parked in `sequenceTlsTransport.Read` (no deadline) until a rebuild or session close — a stranded goroutine per timed-out handshake against silent/departed peers.

**Files Modified**: `transfer_encrypt.go`, `transfer_encrypt_restart_test.go`.

**Change**: The watchdog now cancels the epoch ctx only when the timeout actually recorded a failure (`handshakeErr` set). `completeHandshake` can no-op through its done() gate if the handshake finished concurrently — the epoch is then established and its ctx must stay alive to serve the live cipher, so the cancel is gated on the recorded failure (race sibling). Complements the rebuild-cancel from #353 (covers the churn case where a new send arrives); this closes the silent-peer case.

**Effect**: Fixed. Stranded worker per timed-out handshake eliminated.

**How to Identify in New Upstream**: `handshakeTimeoutWatcher` in `transfer_encrypt.go` — check whether the timeout branch cancels the epoch ctx.

**Status**: ✅ v3.23.0-fix.28.1 (PR #369). Needs a fleet deploy.

## 116. Resource-Leak Hunt — update ctx Cancelled on Client Removal (PR #370 + #373)

**Purpose**: `removeClient` nulled `update.client` but never cancelled `update.ctx`, so the update's per-flow teardown goroutine stayed parked in `waitForIdleUpdate` (`time.After` up to SequenceIdleTimeout, default 120s) and could not observe the client removal until the idle timer fired. Every client removal stranded one goroutine + one timer for the full idle timeout.

**Files Modified**: `ip_remote_multi_client.go`, `ip_remote_multi_client_test.go`.

**Change**: `removeClient` — the single choke point wired as `clientRemoveCallback` for every window — now cancels each affected update's ctx, covering all removal paths (window resize, error removal, replacedClient, shuffle, batch removeClients). `waitForIdleUpdate` returns on ctx.Done and the teardown loop's updateDone check tears the flow down cleanly; the goroutine's own `defer update.cancel()` remains idempotent-safe. Follow-up #373 added a supersede guard: the teardown closure now verifies it is still the registered update for its path before committing the delete and the affinity strip (both ip4/ip6 branches), so a successor registered at the same path after cancellation is never orphaned — otherwise packets would split across exit clients and break flows.

**Effect**: Fixed. Stranded teardown goroutines/timers eliminated; successor-update clobbering (found by independent audit of #370) closed.

**How to Identify in New Upstream**: `removeClient` in `ip_remote_multi_client.go` — check whether it cancels per-update ctxs and whether the teardown delete is guarded by path-map ownership.

**Status**: ✅ v3.23.0-fix.28.1 (PR #370, #373). Needs a fleet deploy.

## 117. Resource-Leak Hunt — Zombie refs==0 Sessions under IdleTimeout==0 (PR #371)

**Purpose**: The PQE/Required path replaced a nil `EncryptionSettings` with `DefaultEncryptionSettings()`, which ships `IdleTimeout == 0`. With that value, `Release()` defers deletion while a handshake is in flight (the session must stay registered so the next send reuses it), but `Run()` only arms its `CancelIfIdle` reap loop when `0 < IdleTimeout` — so once the handshake settles (success or failure), a refs==0 session stayed registered forever: a zombie that grew monotonically per departed peer.

**Files Modified**: `ip_remote_multi_client.go`, `ip_remote_multi_client_test.go`.

**Change**: The PQE path now derives the same sequence-bounded idle horizon `DefaultClientSettings` uses (max of send/receive buffer idle timeouts) instead of adopting the 0 default, so the reap loop is armed and the session outlives the sequences that ref-hold it without leaking indefinitely. A reap-recheck-after-handshake was deliberately not chosen: it would tear down a just-established cipher and churn a fresh ClientHello on the next send, which the keep-alive comment explicitly warns against.

**Effect**: Fixed. Zombie refs==0 sessions under the PQE path eliminated.

**How to Identify in New Upstream**: `DefaultEncryptionSettings` in `transfer_encrypt.go` ships IdleTimeout 0; check every consumer that adopts it wholesale for an armed reap loop.

**Status**: ✅ v3.23.0-fix.28.1 (PR #371). Needs a fleet deploy.

## 118. Resource-Leak Hunt — Pooled Buffer Returned on SendEncryptedControl Cancel (PR #372)

**Purpose**: The `SendEncryptedControl` retry loop exited via ctx.Done (caller ctx or send-buffer ctx) without returning `ecBytes` — a message-pool buffer from `ProtoMarshal`. `Pack` only takes ownership of `Frame.MessageBytes` on success (the send sequence returns it after transmission); on every failed Pack the caller retains ownership, so each cancel-path exit leaked one pooled buffer per teardown race.

**Files Modified**: `transfer.go`, `transfer_test.go`.

**Change**: Both ctx.Done exits in the retry loop now return `ecBytes` to the pool. `MessagePoolReturn` is safe if `MarshalAppend` reallocated (cap no longer matches a pool bucket -> no-op), so the realloc corner is covered.

**Effect**: Fixed. One pooled buffer per teardown race no longer leaked.

**How to Identify in New Upstream**: `SendEncryptedControl` in `transfer.go` — check the retry loop's exit paths return the marshaled bytes.

**Status**: ✅ v3.23.0-fix.28.1 (PR #372). Needs a fleet deploy.

## 119. Resource-Leak Hunt — Cancel Unsubscribes Receive Callback (PR #374)

**Purpose**: `multiClientChannel.Cancel()` called `self.cancel()` and `client.Cancel()` but never `clientReceiveUnsub()`, unlike `Close()`. A Cancel-only path (client eviction, shuffle, replacedClient) left the channel's receive callback registered on the client, retaining the dead channel's callback chain until the next resize — a bounded but steady retention per cancelled client.

**Files Modified**: `ip_remote_multi_client.go`, `ip_remote_multi_client_test.go`.

**Change**: `Cancel()` now calls `clientReceiveUnsub()` like `Close()`. `CallbackList.Remove` is idempotent (BinarySearch miss returns silently), so a later Close unsubscribing again is a no-op.

**Effect**: Fixed. Dead clients release their callback chains immediately.

**How to Identify in New Upstream**: `multiClientChannel.Cancel` vs `Close` — check both unsubscribe the receive callback.

**Status**: ✅ v3.23.0-fix.28.1 (PR #374). Needs a fleet deploy.

## 120. Resource-Leak Hunt — Flaky Test Root Causes Closed (PR #364, #368)

**Purpose**: Two CI flakes traced to deterministic bugs rather than load, and fixed at the root so every future PR stops hitting them.

**Files Modified**: `ip_remote_multi_client_test.go`, `provider/proxy_grade_paid_test.go`.

**Change**:
- PR #364: the window-stats `-short` timeout was a fixed 300ms that only happened to span the 3-bucket minimum; the assertion silently became a coin flip under `-race` load. The timeout is now derived from `StatsWindowBucketDuration` (4x = one spare bucket over the minimum), and deterministic regression tests (synthetic buckets, no wall-clock dependency) were folded in.
- PR #368: `TestPaidProxyGrader_UndecidableKeepsPriorGrade` failed intermittently because the probe host table contains literal IPs (1.1.1.1/8.8.8.8/9.9.9.9) that `resolveProbeTarget` short-circuits via `net.ParseIP` BEFORE consulting the DNS-fail cache — a seeded fail can never make a literal IP unresolvable, so any pass whose sampled block includes one always dials it (~4.7% of passes). The test now pins the pass counter to a hostname-only block and seeds exactly that.

**Effect**: Fixed. CI is deterministic; the flake class (timing-sensitive assertions, literal-IP fixtures) documented in the audit skill.

**How to Identify in New Upstream**: Any test asserting "all sampled targets unresolvable" against a table containing literal IPs is unfixable-by-seeding; pin the pass to a hostname-only block.

**Status**: ✅ v3.23.0-fix.28.1 (PR #364, #368). No fleet deploy — test-only.

## 121. Go-Tool Gauntlet — 8 Field-Tested Fixes for the Rewritten urnet-tools/urnet-docker (PR #376)

**Purpose**: The Go tool rewrite from #345 was merged and shipped, but its delegation assumptions and CLI surface had never been exercised against a live provider. A field gauntlet on a fresh droplet against the live beta network found 8 real bugs — several of them silently breaking core fleet operations (URL proxy management, hub reporting, provider restarts).

**Files Modified**: `cmd/urnet-tools/main.go`, `cmd/urnet-docker/main.go`, `internal/urnettools/cli.go`, `internal/urnettools/cli_docker.go`, `internal/urnettools/proxy.go`, `internal/urnettools/legacy_cmds.go`, tests.

**Change**:
- **version command**: `version`/`--version`/`-v` now print the stamped tool version (previously errored "unknown command" even though main.Version is stamped via ldflags). ToolVersion package var wired from main.Version in both cmd mains.
- **report**: previously delegated to `<provider> report`, which does not exist in the provider CLI (auth/provide/proxy/wallet/claim/logs/summary) — printed auth usage, did nothing. Now writes `~/.urnetwork/report_url` in the provider's state dir, the documented override the bandwidth reporter re-reads every tick (no restart). Written 0644 so a provider running as a different user than the tool can read it (root tool + urnetwork-beta service is the fleet norm).
- **hot-restart**: previously delegated to `<provider> hot-restart` (does not exist). Now restarts the provider's systemd unit via unitCommand, behind the same confirm gate as cmdRestart (`--force`/dry-run supported through the dispatcher's global flags).
- **systemctl argv**: `unitCommandArgs` built `systemctl <action>` WITHOUT the unit name — start/stop/restart/hot-restart all failed with "Too few arguments". The unit is now always the final argument (system: `systemctl <action> <unit>`; user: `systemctl --user -M <user>@ <action> <unit>`).
- **summary**: delegated as `<provider> summary` but the provider nests it under proxy (`provider proxy summary`). cmdSimpleDelegation now builds `["proxy", sub]`.
- **proxy add-source / remove-source**: URL proxy sources (a core fleet feature) were entirely unmanageable through the Go tool. Both are now single-target delegations to `provider proxy add-source <url>` / `remove-source <url>`.
- **proxy refresh --force**: the dispatcher's parseGlobalFlags consumed `-f`/`--force` as the global force flag before cmdProxy ran, so the provider never received it — the warmup gate (exit 52) was never bypassed. cmdProxy now re-adds `--force` to the refresh opArgs when the global force flag was set.
- **proxy help**: `-h`/`--help` at ANY position in proxy args shows proxy-specific help and never executes. Previously showed root usage, was rejected as an unknown flag, or — for `proxy refresh --force -h` — reached the interactive picker and blocked on EOF.

**Effect**: Shipped. Every fix was live-verified on the droplet (version prints, report writes the file, hot-restart restarts the unit with identity reuse, summary prints the real proxy summary, add-source fetches + probes, refresh --force bypasses warmup, help never hangs). The full `update -f` flow (download → sha256 verify → backup → install → restart) also verified end-to-end. Docker container deploy (BUILD=jwt), urnet-docker exec/restart/logs verified.

**How to Identify in New Upstream**: N/A — the Go tooling is fork-native (upstream still ships the shell tool).

**Status**: ✅ v3.23.0-fix.29.0 (PR #376). Needs a fleet deploy — the Go tool binaries ship as release assets with this release.

---

## 122. TCP Stack Port — RFC 7323 Timestamps, MSS Negotiation, Initial-Window Warmup (PR #380)

**Purpose**: The provider's TCP option handling was window-scale-only. Upstream perfvar had since added RFC 7323 timestamps, MSS-aware segmentation, and an initial-window warmup path, none of which this fork carried. Without timestamps and correct MSS clamping, the stack under-negotiates against modern peers and loses the round-trip-time and PAWS protections RFC 7323 provides.

**Files Modified**: TCP option parsing and segmentation paths (unified MSS/window-scale/timestamp option parser), DataPackets segmentation, ReadBufferByteCount accounting, InitialWindowSize setting, plus new tests covering window-scale table cases, MSS+timestamp extraction, malformed-tail parsing, SynAck layouts, timestamp bytes, PureAck TSopt, and DataPackets timestamp segmentation.

**Change**:
- Unified TCP option parser reads MSS, window scale, and timestamp together, replacing the old window-scale-only parser.
- RFC 7323 timestamps negotiate from the peer's SYN and emit on every non-RST segment (SYN-ACK, data, pure ACK, FIN-ACK), backed by a monotonic clock and a reorder guard.
- Peer-MSS-aware segmentation: DataPackets clamp payload to the peer's advertised MSS (RFC 879/6691 data-only semantics), with a 536-byte floor.
- New InitialWindowSize setting: memory-budget scaled, power-of-two, clamped to 4 KiB-128 KiB. The SYN advertises the literal unscaled window per RFC 7323; the post-handshake ACK then jumps to the warmup window.
- The fork keeps its existing 4 KiB/4 MiB low-RAM window profile rather than following upstream's move to 64 KiB/16 MiB.
- ReadBufferByteCount now accounts for the timestamp option, so full IPv6 reads no longer split into a runt tail segment.

**Effect**: Shipped. This is the only provider binary code change in v3.23.0-fix.29.1. Multiple independent review passes covered the port; the existing test suite plus new tests (window-scale table across 9 cases, MSS+timestamp extraction, malformed-tail parsing, SynAck layouts, timestamp bytes, PureAck TSopt, DataPackets timestamp segmentation) all pass.

**How to Identify in New Upstream**: Compare the fork's unified TCP option parser and timestamp/MSS handling against upstream perfvar's current state. If upstream changes its low-RAM window profile again, reconcile against this fork's deliberately-retained 4 KiB/4 MiB profile before porting further.

**Status**: ✅ v3.23.0-fix.29.1 (PR #380). Needs a fleet deploy — operators must redeploy provider nodes for this change to take effect.

---

## 123. Release Tooling and Pre-Release Shakedown (PR #381-391)

**Purpose**: Release binaries shipped with no automated malware scanning, the DoH test suite could hang indefinitely on live server lookups, the gauntlet workflow (the pre-release droplet test) needed further hardening before it could be trusted as a release gate, and the shakedown's runner-to-droplet lifecycle leaked ssh sessions and swallowed the exit code.

**Files Modified**: CI workflow files for release scanning, the shakedown workflow (formerly gauntlet), a new sweeper workflow + script, DoH test files (hermetic httptest server replacing live server queries).

**Change**:
- VirusTotal scan of release binaries (#381): two-tier gate, 0-2 detections pass, 3-10 ship flagged for review, 11+ blocks the release; writes a scan report receipt with per-artifact PASS/REVIEW/FAIL table and permalinks. Fails on tag runs when the API key secret is missing.
- DoH test fix (#382): TestDohQuery/TestDohCache now use a local httptest server serving canned Google-style JSON DoH responses instead of querying live public DoH servers for a hostname that does not resolve, so the tests fail fast instead of hanging on a retry loop.
- ClamAV scan of release binaries (#383): EICAR self-test plus clamscan over all 20 release binaries, run after the VirusTotal scan as a quota-free second opinion.
- Pre-release shakedown workflow build-out (#384-390): the workflow itself on a disposable 1 CPU/1 GB DigitalOcean droplet with guaranteed cleanup; apt-get update before docker install; skip URL checks when auth failed; report review step; Discord webhook verdict posting; preflight connectivity gate; public IPv4 requirement before SSH; full-journal auth-check window fix; Wacatac.C!ml false-positive annotation; exit-status-first assertions and a self-test phase; hub coverage for systemd and docker; rename from gauntlet to shakedown.
- Shakedown lifecycle bulletproofing (#391): the test runs DETACHED via systemd-run --no-block so the ssh session returns immediately (backgrounded children previously held the pipe, the watchdog killed the session, and the exit code was swallowed showing green). The exit code survives through an rc sentinel written by atomic rename. A deterministic gate maps exit 0/1/75/124 to PASS / RELEASE_BLOCKED / ENV_BLOCKER / HARNESS_CRASH; a crash before any FAIL line cannot false-green. A new shakedown-sweeper workflow (separate file, 15-minute schedule) destroys shakedown-ci droplets older than 3 hours and reaps stale SSH keys, the backstop for runner eviction or force-kill. The droplet is tagged at create; cleanup retries delete-by-id and delete-by-tag, verifies the list is empty, and the trap covers EXIT INT TERM HUP. Polling is bounded, the report streams on every poll, a heartbeat detects a stalled script, and a concurrency group queues runs instead of cancelling. Six independent design and verification review rounds were run; every finding applied. The release pipeline also gained a syntax-check step that runs before droplet creation.
- The shakedown covers a fresh install, auth, the Go tool, the full proxy lifecycle, URL sources against real free proxies, the admission pipeline, docker, the hub under systemd and docker, hot-restart identity, update --tag, self-update, a long observation phase with resource sampling, and clean shutdown. Tier-1 failures exit non-zero and fail the job. A full run takes about 2 hours, bounded by a watchdog and job timeout.

**Effect**: Shipped. Release binaries now get two independent malware scans before publishing. The DoH test suite no longer hangs in CI. The shakedown workflow is a trustworthy pre-release gate that exercises a full fresh-install path against a live droplet before a tag ships, and the runner-to-droplet lifecycle can no longer leak a droplet or false-green a broken release.

**How to Identify in New Upstream**: N/A. This is fork-native release tooling with no upstream equivalent.

**Status**: ✅ v3.23.0-fix.29.1 (PR #381-391). CI-only, no fleet deploy needed for the pipeline itself. Entry 122's TCP port above is the deploy item in this release.

---

## 124. Provider HOME-Robustness Fix + Release Pipeline Follow-Ups (post-merge direct commits)

**Purpose**: The pre-release shakedown for v3.23.0-fix.29.1 found a provider startup panic when the HOME environment variable was unset, blocking the first release attempt. These direct commits fix that panic and also land three release-pipeline changes made after PR #381-391 merged: a scan/publish split so malware scanning never blocks publication, an adaptive shakedown wait tied to the release workflow's actual conclusion, and the v29.1 re-cut itself.

**Files Modified**: Provider client-JWT store and startup path (HOME resolution), auth and proxy-config write paths, the release workflow (scan/publish split), the shakedown workflow (adaptive asset wait).

**Change**:
- Provider HOME-robustness fix: the provider panicked with "$HOME is not defined" on every invocation when HOME was unset, breaking `--version`, one-shot commands, and the `update --tag` path in bare environments (for example, a root shell with no HOME set). HOME resolution is now safe at startup. When HOME is unavailable, the client-JWT store degrades to in-memory-only mode, so identity reuse is lost for that process but the command still runs. The auth and proxy-config write paths now return errors instead of panicking.
- Release scan/publish split: `create-release` now publishes the release immediately, without waiting on malware scans. VirusTotal and ClamAV run afterward in a separate, non-blocking scan job that appends its verdict to the release body once done. Scanning can no longer delay or gate publication.
- Adaptive shakedown asset-wait: the shakedown workflow used to wait a fixed amount of time for release assets to appear. It now waits for the release workflow's own conclusion instead, so it does not start early against a partially-published release or sit idle after the release is already ready.
- v3.23.0-fix.29.1 re-cut: the first release attempt was blocked by the HOME panic above. Once the fix landed, the release was re-cut under the same version number and shipped clean.

**Effect**: Shipped. The provider no longer panics on missing HOME. Release publication is decoupled from scan completion time. The shakedown starts exactly when a release is ready instead of guessing with a timer.

**How to Identify in New Upstream**: N/A. This is fork-native robustness and release-tooling work with no upstream equivalent.

**Status**: ✅ v3.23.0-fix.29.1 (post-merge direct commits, after PR #381-391). Needs a fleet deploy for the provider HOME-robustness fix; the release/shakedown workflow changes are CI-only.


## 125. Cross-Platform Lifecycle, urnet-docker Proxy Commands, Runner-Based Testing (v3.23.0-fix.30)

**Purpose**: Complete the cross-platform story for the Go management tools. Auto-start and auto-update now work on Windows through Task Scheduler and on macOS through launchd. The Docker tool gains host-side proxy commands. The test droplet is replaced by runner-based functional testing.

**Windows**:
- Auto-start/auto-update use Task Scheduler (weekly = Sunday midnight default, monthly = day 1). Replaces the legacy startup-folder shortcut.
- Uninstall removes scheduled tasks and deletes the JWT properly.
- State directory corrected to `%USERPROFILE%\.urnetwork` (matches the provider's actual data location).
- `safeRemoveTarget` now accepts absolute Windows paths and rejects volume roots. Previously it rejected ALL Windows paths, so uninstall could never delete anything.
- Scheduled-task names are per-provider; two providers no longer overwrite each other's tasks.
- The legacy startup-folder `.lnk` is removed when the schtasks path is taken.

**macOS** (new):
- Auto-start/auto-update use launchd agents (weekly = Sunday midnight default).
- Headless fallback: `user/<uid>` domain when no GUI session exists.
- Discovery uses pgrep because macOS has no /proc.

**Linux**:
- Auto-update timer is disabled on uninstall (was orphaned).
- cgroup-derived unit names are filtered by `isProviderUnit`.

**urnet-docker proxy commands** (host-side, Design 2):
- `proxy add/clear/remove/add-source/remove-source/refresh/remove-dead` run from the host; exec plumbing hidden.
- Multi-container targeting: interactive picker (TTY) or flags; untargeted multi-container refuses.
- Wrapper now supports add-source/remove-source; clear maps to remove-all.

**Testing**:
- Runner-based functional smokes (real auth, fail loudly) replace the droplet.
- 3-hour soaks for native + docker, 25-proxy cap, restart cycles, client-ID reuse. Both green.
- Multi-container tests: turbo-v8/auto/lowmem modes, targeting refusal.
- CI: setup-go native cache + retry; gofmt enforced; auth verification in tests.

**Image tags**: `latest` = last tagged release; `main` = current code; CI pulls `main`.

## 126. Post-Quantum Encryption Interop + urnet-tools Usage Text (v3.23.0-fix.30.2, PR #400 + #401 + #402)

**Purpose**: Make post-quantum encryption work end to end between an app and a provider. This closes a gap where an app with post-quantum encryption turned on could never complete a handshake to a fork provider and stalled at the 60-second timeout.

**PR #400 — provider enables encrypted sessions** (`provider/main.go`):
- The serving client now sets `EncryptionModeOpportunistic` instead of leaving the mode unset (`EncryptionModeOff`).
- Before, the session layer never started because the mode was off. A TLS ClientHello from an encrypted app connection was never answered.
- The mode is Opportunistic, not Required, so plaintext consumers are still served. This mirrors the stock provider build (`sdk/device_local_provider.go`).
- Helper `enableProviderEncryption` nil-checks and creates the settings, preserves cert/key fields, and never sets Required. Tests cover the mode switch, a live session layer (`TestEnableProviderEncryptionSessionManager`, mutation-verified), idempotency, and field preservation.

**PR #401 — control channel routes by handshake generation** (`transfer_encrypt.go`, `protocol/transfer.proto`):
- Added `optional bytes epoch_id = 5` to `EncryptedControl` (regenerated `transfer.pb.go`). Unset keeps legacy behavior.
- `tlsHandshakeEpoch` gains an `epochId` (a ULID minted by the TLS-client role). `epochIdOf`/`adoptEpochId` bind the responder to the initiator's generation.
- Outbound handshake and identity-proof controls are stamped with the epoch id.
- Inbound routing: `deliverHandshake(payload, epochId)` and `receivePeerIdentityProofForEpoch(payload, epochId)`. Older generations are ignored. A newer generation resets the handshake onto the newer one. A malformed nonempty epoch id is rejected outright (never downgraded to legacy).
- This ports the epoch-generation mechanism upstream `urnetwork/connect` already has (`epochId`, `adoptEpochId`, `epochIdOf`, `deliverHandshake(payload, epochId)`, `receivePeerIdentityProofForEpoch`). The fork previously had none of these.
- Scope: the port carries the epoch identity and inbound routing. It intentionally does not port upstream's `identityFailedTerminal` safeguard or the `UnknownWrapNack` subsystem, which live in a different layer. Peer controllers using the stock app SDK are wire-compatible.
- Tests: ~28 epoch/identity tests (adopt, stale/newer routing, legacy skip, malformed rejection, proto round-trips).

**Also in this release** (PR #402): `urnet-tools usage()` now lists the full command surface, grouped into core, performance, proxy, hub, and maintenance sections. Before, it showed only a few core commands.

**Verified live**: an app with post-quantum encryption turned on connected to a fork provider running both fixes. The handshake completed in milliseconds. Traffic flowed and became billable. No 60-second timeout.

**How to Identify in New Upstream**:
- Search for `epochId` in `transfer_encrypt.go` (upstream has them; the fork did not before this work).
- The provider's serving client sets `EncryptionModeOpportunistic`.

---

## 127. Busybox-Safe In-Container Updates + Nightly Self-Update Hardening (v3.23.0-fix.30.3, PR #406 + follow-up)

**Purpose**: The provider container is Alpine-based, so `mktemp` is busybox `mktemp`, which requires `XXXXXX` to be the LAST characters of the template. The in-container `urnet-tools update` used `mktemp /tmp/urnetwork-update-XXXXXX.tar.gz` — the `.tar.gz` suffix after the `X`s made busybox fail with `Invalid argument`, so every in-container update aborted before downloading. The same failure class existed in the nightly startup script's self-update path.

**PR #406 — busybox-safe staging in `urnet-tools update`** (`docker/scripts/urnet-tools.sh`):
- Replaced the broken `mktemp /tmp/urnetwork-update-XXXXXX.tar.gz` file template with one busybox-safe temp DIR: `mktemp -d /tmp/urnetwork-update-XXXXXX`, tarball placed inside as `update.tar.gz`.
- One cleanup path (`rm -rf "$tmpdir"`) removes everything on success or failure. Previously `rm -f "$tarball"` on download failure left the dir; now every path cleans up.
- `update` and `idle-update` both route through `do_update`, so both commands are covered.
- Test harness (`scripts/test_docker_update_tarball.sh`) hardened with a busybox-enforcing `mktemp` stub that rejects any template not ending in `XXXXXX` (GNU host mktemp accepts a suffix, so a regressed non-tarball template previously passed silently). New coverage: zero-byte tarballs, partial downloads overwritten by mirror, `update-pending` marker lifecycle (created on success, removed when the final `mv` fails, respects custom HOME), architecture mapping, busybox stub regression guard.

**Nightly self-update path hardening** (`docker/scripts/start_nightly.sh` `func_check_update`):
- The nightly path had the same update-failure class: reused a shared `/tmp/urn_update` dir (no per-attempt isolation), downloaded with `curl -sL` (no `-f`, so a bad HTTP response was written as an archive and mistaken for success), had no cleanup trap, and touched `update-pending` BEFORE the download/extraction succeeded — a failed update left the restart loop believing a new binary was installed.
- Now stages the whole update inside one busybox-safe `mktemp -d /tmp/urnetwork-update-XXXXXX` dir; `curl -sfL` fails on any HTTP error; every failure path (download, extract, missing binary, install) cleans the temp dir, logs `Update aborted; existing provider left untouched`, and returns without touching `update-pending`.
- The marker is written only after the binary swap and version write succeed. The `pkill` that restarts the provider runs only after the new binary is in place (previously it killed the provider before the download even started).
- Dead `TMP_DIR="/tmp/urn_update"` variable removed.

**Verified**: end-to-end in a real Alpine container. The broken template reproduces `mktemp: : Invalid argument`; the fixed `urnet-tools update` downloads the real release, swaps the provider binary, sets the marker, and reports the new version. The nightly function was exercised with a mock curl/tar across four cases (success, download fail, extract fail, metadata fail): success swaps binary + sets marker with zero temp-dir leftovers; every failure leaves the old binary and no marker, with no leaked temp dir.

**How to Identify in New Upstream**:
- Search for `mktemp /tmp/urnetwork-update` in `docker/scripts/urnet-tools.sh` and `start_nightly.sh`. The busybox-safe form is `mktemp -d /tmp/urnetwork-update-XXXXXX`.
- The nightly `func_check_update` should touch `update-pending` only after `mv` of the new binary succeeds.

## 128. Loopback-Only Diagnostics + Observability Metrics (PR #423, #424, #425)

**Purpose**: Give operators a single loopback-only place to inspect a running provider -- Go pprof CPU/heap profiles and process metrics -- without exposing anything on the public status port. Two earlier PRs (pool metrics, error tracking) were reviewed as a batch and consolidated into one PR (#425) after a big-picture review found their first form put internal metrics on the unauthenticated public status server.

**PR #423 -- loopback-only diagnostics server** (`profiling.go`, `provider/main.go`):
- `connect.EnableProfiling(addr)` starts an HTTP server that refuses any non-loopback bind (validates the host is a literal loopback IP via `net.ParseIP(...).IsLoopback()`).
- Serves `/debug/pprof/*` (index, cmdline, profile, symbol, trace).
- Opt-in, off by default: enabled only when the `URNETWORK_PPROF` env var is set to a `host:port`. Documented in `docs/Configuration.md` under Monitoring & Telemetry.

**PR #425 -- consolidated pool metrics + error tracking** (`message_pool.go`, `error_tracking.go`, `profiling.go`, `provider/main.go`):
- Message pool metrics: `PoolMetrics` atomics for hits/misses/returns/active buffers and a per-size distribution. The size-distribution map is created lazily so an unknown pool size cannot nil-deref on first use. `ActiveBuffers` is decremented on every `Put` (pooled or discarded) so the gauge does not drift upward.
- GC pauses are read via `runtime/metrics` (`/gc/cycles/total`), not `runtime.ReadMemStats`, matching the fork's existing lock-free, no-stop-the-world metric style, and read synchronously on pull so no background goroutine runs for binaries that never query metrics.
- `EnhancedMetrics()` returns a JSON snapshot: hits, misses, returns, active buffers, live pooled capacity, GC cycles, size distribution, last reset time.
- Error tracking: `RecordError(category, msg)` records a rate-limited, categorized recent-error buffer (transport/ip/proxy/webrtc) with a truncated stack capture. Rate limiting reuses the fork's existing `logThrottle` (lock-free, O(1)) rather than a bespoke limiter. The trim path is bounded by length (`len()`), fixing a cap()/len() panic the original implementation had. `ErrorMetrics()` returns copies of the buffer, so concurrent records cannot race with serialization.
- Both `/metrics/pool` and `/metrics/errors` are served on the loopback-only diagnostics listener from PR #423, alongside `/debug/pprof/*`. They are NOT on the public status server.

**PR #424 -- Docker build layer caching** (`Dockerfile`, `.dockerignore`):
- Builder stage copies `go.mod`/`go.sum` and runs `go mod download` first as a separate cacheable layer, so dependency downloads are only invalidated when the module manifests change, not on every source edit.
- Expanded `.dockerignore` to keep docs, res, and scratch files out of the build context.

**Verified**: unit tests pin the metric shape (including unknown-size pools), error buffer, rate limiting, and trim path; race-clean under `-race`; full CI (test-and-lint, build-and-push, CodeRabbit) green.

**How to Identify in New Upstream**: `profiling.go` (loopback diagnostics) does not exist upstream. `message_pool.go`'s `EnhancedMetrics`/`globalPoolMetrics` and `error_tracking.go` are fork-only. The `URNETWORK_PPROF` env var and the `/metrics/pool` + `/metrics/errors` routes on the loopback listener are fork additions.


## 129. Adaptive GC Consolidation (PR #428)

**Purpose**: Remove the separate runtime eco memory monitor and fold its host available RAM signal into one consolidated adaptive GC governor that lives in the pressure monitor. This makes the Go GC percentage knob single-writer for the whole process.

**Files Modified**: `provider/resource_pressure.go`, `provider/main.go`

**Change**:
- `runEcoMemoryMonitor` was deleted from `provider/main.go`. Its host available RAM signal now feeds the consolidated `gcGovernor` inside `runPressureMonitor` in `provider/resource_pressure.go`.
- The governor is the only writer to `debug.SetGCPercent` for the process. The old two-writers hazard (eco monitor plus static profile tuning) is gone, and the mode-split that restricted the eco monitor to small/eco boxes is removed. The governor applies to all profiles (baseline no-profile, auto Tier 1-4, turbo, eco).
- It merges process heap fraction and host available RAM and takes the tighter of the two. It only ever lowers GOGC below the captured baseline; it never raises it. Levels: `min(baseline, 50)` at heap >= 0.70, `min(baseline, 25)` at >= 0.80, and `min(baseline, 10)` plus `FreeOSMemory` at >= 0.92. Host available RAM: pressure <= 300 MiB, critical <= 150 MiB.
- A 10s heap subtick (`/gc/heap/live:bytes`) reacts to heap spikes faster than the 30s sweep, which merges the heap and host-RAM signals.
- Kill switch: `URNETWORK_ADAPTIVE_GC` set to `0`, `false`, `off`, or `no` disables the governor. It is on by default. If the operator sets `GOGC`, the governor backs off entirely and never touches the knob.
- The `~/.urnetwork/pressure_status` file now also reports `gc_state` and `heap_frac`.
- The `eco` profile still exists and still applies its static startup tuning (`applyEcoSettings` sets baseline GOGC 50 and 75% RAM GOMEMLIMIT). Only the separate runtime eco-monitor loop is retired. The consolidated governor may tighten the eco baseline further at runtime.
- Retired log lines: the `[eco] memory pressure` lines are gone, replaced by `[proxy][pressure] gcGovernor ...` lines.

**How to Identify in New Upstream**: `runEcoMemoryMonitor` no longer exists in `provider/main.go`. The adaptive GC logic lives in `provider/resource_pressure.go` as `gcGovernor`, `gcGovernorState`, and `runPressureMonitor`. The `URNETWORK_ADAPTIVE_GC` env var and the `gc_state`/`heap_frac` fields in the pressure status file are fork additions.

**Status**: Part of PR #428 on the `feat/adaptive-gc-consolidation` branch. Not yet shipped to a release. Tests cover the single-writer governor and the kill switch.

## 130. Go 1.27 Toolchain Bump

**Purpose**: Move the compiler from Go 1.26.4 to 1.27.0.

**Files Modified**: `go.mod`, all `.github/workflows/*.yml` (`go-version` pins), `Dockerfile`, `hub/Dockerfile` (builder bases), `README.md`, `docs/Project-Structure.md`.

**Change**:
- `go.mod` `go` directive changed from `1.26.4` to `1.27.0`.
- CI `go-version` pins floated from `1.26` to `1.27` across all workflows.
- Docker builder base `golang:1.26-alpine` updated to `golang:1.27-alpine`.

**Status**: PR #449. Validated on stock Go 1.27.0. Build, vet, the full `-short -race` test suite, the cross-compile matrix, and a functional smoke are all green. `go mod tidy` produced no dependency changes. The dev-only custom `greenteagc`/`nodwarf5` toolchain is not shipped because `release.yml` builds stock Go.

## 131. Cobra CLI Migration + Real Per-Command Help (PR #448, #453)

**Purpose**: Route both `urnet-tools` and `urnet-docker` command dispatch through the Cobra CLI framework. This gives every command real, discoverable help instead of a hand-written dispatch table.

**Files Modified**: `internal/urnettools/cobra.go`, `internal/urnettools/cobra_docker.go` (new), `internal/urnettools/cli.go`, `internal/urnettools/cli_docker.go`, `go.mod`

**Change**:
- PR #448 migrates the hand-written dispatch in `cli.go` and `cli_docker.go` to Cobra command trees in `cobra.go` and `cobra_docker.go`.
- Every command now answers `-h` or `--help` with a real help page. Each page has a usage line, a short description, and copy-paste examples (Cobra `Short`, `Long`, and `Example`).
- `urnet-docker proxy` is a Cobra parent command. It hides the exec plumbing and lists 12 subcommand help pages: `add`, `clear`, `remove`, `add-source`, `remove-source`, `refresh`, `remove-dead`, `health`, `traffic`, `summary`, `trim`, and `exclude`. Bare `proxy` prints that subcommand list.
- `urnet-docker exec -h` renders the target in-container command's own help.
- `--help` never executes an action.

**PR #453 adds in-place container update**: `urnet-docker update <target>` updates a running provider container in place. A target flag (`--unit`, `--user`, `--network`, or `--state-dir`) selects the container, then runs the in-container `urnet-tools update` self-update without recreating the container, behind the confirm gate. Plain `urnet-docker update` (no target) self-updates the host binary as before. The `self-update` and `selfupdate` aliases are always host-only. Verified live: an old container updated in place to the current release with the container ID unchanged.

**How to Identify in New Upstream**: `internal/urnettools/cobra.go` and `internal/urnettools/cobra_docker.go` do not exist upstream. Upstream still uses the hand-written dispatch found in the original `cli.go`.

## 132. CI Docs-Only PR Skip + Non-Blocking VirusTotal Scan (PR #452)

**Purpose**: Keep the heavy CI matrix green for documentation-only pull requests, and stop a transient VirusTotal failure from turning the scan job red.

**Files Modified**: `.github/workflows/build.yml`, `dash-compat.yml`, `tool-functional-smoke.yml`, `unix-lifecycle.yml`, `windows-lifecycle.yml`, `.github/scripts/vt-scan.py`

**Change**:
- The five heavy workflows add a `pull_request` `paths-ignore` for `**/*.md`, `docs/**`, and `releases/**`. A docs-only PR skips the heavy jobs. The labeler still always runs.
- `vt-scan.py` treats a VirusTotal upload, lookup, or analysis timeout as non-fatal. A timed-out artifact is recorded UNKNOWN in the summary report. The scan job stays green. Only a genuine malicious hit above the fail threshold fails the job. This stops a transient VirusTotal analysis timeout from turning the otherwise non-blocking scan job red.

**How to Identify in New Upstream**: the `paths-ignore` blocks on the five workflows and the UNKNOWN non-fatal branches in `vt-scan.py` are fork additions.

## 133. In-Place Container Update: Any-Image Repair + Auto-Restart (PR #455)

**Purpose**: Make `urnet-docker update` update a running provider container in place regardless of which image the container was provisioned from. Older images ship a broken in-container update routine, which previously forced operators to recreate old-image containers from a current image before they could be updated in place.

**Files Modified**: `internal/urnettools/cli_docker.go`, `internal/urnettools/docker_update_shim_test.go`

**Change**:
- The host-side `urnet-docker update` no longer blindly delegates to the container's own update script. Older images ship that script broken: a busybox `mktemp` rejects the `XXXXXX.tar.gz` template with `Invalid argument`, and `pkill -x` misses the 15-character `comm` truncation. The old path failed in-place update on old-image containers out of the box.
- The command now repairs the container's `/app/urnet-tools.sh` from the host first (`sed`, run directly via `exec.Command`, no shell layer), then the update proceeds and swaps the provider binary in place to the new release.
- Auto-restart: older container images stop when the provider process is killed (their start loop exits instead of relaunching). After the binary swap, the command checks whether the container stopped and `docker start`s it (same container, no recreate) so the provider launches on the new binary. On newer images that keep running after the swap, nothing extra happens.
- `update` now also accepts a bare container name as the target, and the update help documents both the `<container>` and `--unit` forms.

**How to Identify in New Upstream**: the host-side shim repair and the post-swap auto-restart in `internal/urnettools/cli_docker.go` are fork additions.

## 134. Post-Quantum (PQE) Session Visibility (PR #455)

**Purpose**: make it observable whether end-to-end sessions use post-quantum or classical TLS key exchange, both live and over time, so operators can see adoption of the hybrid post-quantum groups.

**Files Modified**: `pqe_tracker.go` (new), `transfer_encrypt.go`, `provider/main.go`

**Change**:
- Detect PQE from the negotiated TLS curve via `tls.ConnectionState().CurveID` (Go 1.24+). The post-quantum hybrid groups `X25519MLKEM768`, `SecP256r1MLKEM768`, `SecP384r1MLKEM1024`, and `MLKEM1024` classify as PQE.
- End-to-end session-up and session-close log lines are tagged `[pqe-<curve>]` for post-quantum sessions; classical sessions stay untagged.
- A rolling `PQETracker` owned by the `EncryptionSessionManager` tracks live plus 1h, 24h, 7d, and lifetime post-quantum and classical session-opens, exposed through `PQECounts()`.
- The provider emits a periodic `[pqe]` log line alongside the existing tick logs that reports the live counts plus the rolling open totals.

**How to Identify in New Upstream**: `pqe_tracker.go` and the `pqeDisplay`/`pqeTag` helpers in `transfer_encrypt.go` are fork additions.

---

## 135. Adaptive Paid and File Proxy Grading (PR #458)

**Purpose**: Give every tracked paid and file-list proxy a real reachability grade, so trimming and the proxy summary reflect proxy health. Before this change those proxies were never graded.

**Files Modified**: `proxy_grade_paid.go`, `proxy_grade_summary.go`, `proxy_table_probe.go`, `proxy_table_probe_integration_test.go`, `proxy_probe_adaptive_test.go`.

**Change**:
- The paid/file grading sweep now collects from the tracked `proxy.state` entries (the authoritative runtime list) and table-probes each one.
- A sweep assigns an A-F reachability grade (`[proxy][grade] paid <addr> graded <tier>`) and prints a summary line.
- Sampling is adaptive: a probe starts at `min_sample_width` (the paid grader forces 6) and only grows toward `max_sample_width` while the score stays within `pass_bar` plus or minus `border_line_band`. Clearly-good and clearly-dead proxies settle at the small width.
- A reachable-but-undecidable pass (too few sampled hosts resolvable from the box) marks the proxy pending instead of assigning a fabricated grade.
- A per-tick budget caps one 5-minute sweep at `max_paid_probes_per_tick` (default 200), oldest-stale first.
- A stage-0 one-dial SOCKS5 and API reachability gate drops a dead paid proxy before a sample block.
- Grades are applied only to the current desired set; a concurrent reload changing credentials drops the stale result. A cancelled sweep persists nothing.

**Impact**: Proxy trimming and proxy summary now see paid/file proxy health. Operators get a new `proxy_probe.json` config surface.

**How to Identify in New Upstream**: none of this exists upstream; the fork's `proxy_grade_paid.go` sweep + `proxy_table_probe.go` adaptive sampling are fork additions.

---

## 136. Tool Restart-Scope Fix (PR #459)

**Purpose**: Restore approved emoji/sectioned help and correct restart targeting for user-owned units.

**Files Modified**: `internal/urnettools/*`, `cmd/urnet-tools`, `cmd/urnet-docker`.

**Change**:
- `urnet-tools` and `urnet-docker` restore the approved emoji and sectioned per-command help output.
- A fix corrects restart targeting when a provider unit is owned by another user; the restart runs against the right unit instead of the current user's scope.

**Impact**: CLI help restores the approved styling; restarts hit the correct user unit.

---

## 137. Docker State-Dir $HOME Resolution (PR #480)

**Purpose**: Eliminate a silent split-brain between auth state and update-pending markers in any container run with `HOME != /root` (e.g. Pelican panel eggs).

**Files Modified**: `Dockerfile`, `docker/scripts/entrypoint.sh`, `docker/scripts/proxy-health.sh`, `docker/scripts/proxy-traffic.sh`, `docker/scripts/start_jwt.sh`, `docker/scripts/start_nightly.sh`, `docker/scripts/start_stable.sh`, `docker/scripts/urnet-tools.sh`.

**Change**:
- Every `docker/scripts/*.sh` resolves provider state at `$HOME/.urnetwork` instead of the hardcoded `/root/.urnetwork`. Update-pending markers already used `$HOME`; the auth path was the outlier.
- `pelican_panel.sh` and `urnet-tools.sh` were already `$HOME`-based; the eight other scripts now agree.
- `Dockerfile` keeps `VOLUME /root/.urnetwork` as the documented host mount point; the comment explains the `$HOME`-based resolution and why the volume target is unchanged for the default image (HOME=/root there).
- Default-Docker behavior is unchanged: existing volumes keep working because the image still ships with HOME=/root. The change is a no-op for `docker run`-style deployments and a correctness fix for panel/egg deployments.

**Impact**: A single source of truth for provider state across all in-container entrypoints. Pelican eggs (PR #480's second commit) can now read the panel-owned `$HOME/.urnetwork` JWT and the same proxy-health/proxy-traffic/session paths the host-side `urnet-tools` uses.

---

## 138. Pelican Panel Egg Support + PELICAN-Gated Runtime Updates (PR #480)

**Purpose**: Make the hardened provider image importable into the Pelican game-server panel as a one-click egg, and remove the runtime-update attack surface that the panel's own image-publish flow would otherwise reintroduce.

**Files Modified**: `.github/workflows/build.yml`, `docker/scripts/start_nightly.sh`, `docker/scripts/urnet-tools.sh`, `docker/scripts/test_pelican_smoke.sh`, `docker/scripts/test_pelican_gates.sh` (new), `pelican/README.md` (new), `pelican/egg-urnetwork-323fix.json` (new).

**Change**:
- **`pelican/egg-urnetwork-323fix.json`** — PLCN_v3 egg pointing at `ghcr.io/full-bars/urnetwork-3.23-fix:latest`. `BUILD` (stable/nightly/jwt) is user-editable; `USER_AUTH` user-editable; `PASSWORD` and `AUTHCODE` admin-only. `PELICAN=yes`, `ENABLE_VNSTAT=false`, and `ENABLE_IP_CHECKER=false` are hidden and non-editable in the egg — the image ships with the audit-preferred defaults pinned.
- **Runtime self-update disabled under `PELICAN=yes`**: `start_nightly.sh` short-circuits the update check (both the bootstrap and the daily watcher), and `urnet-tools update` exits 1 with a refusal message. Under a panel the published image is the single source of truth; a runtime fetch would silently swap the audited fork binary for whatever the release API serves mid-flight. Non-Pelican Docker deployments keep the #477 behavior unchanged.
- **`docker/scripts/test_pelican_smoke.sh`** — boot smoke driving `pelican_panel.sh` against a fake provider binary. Empty credentials fail fast; jwt mode routes to `auth-provide` with the code; stable mode routes through the auth loop to `provide`.
- **`docker/scripts/test_pelican_gates.sh`** — 15 behavioral gate tests (mutation-checked). `func_check_update` extracted from `start_nightly.sh` and exercised with stubbed `log/curl/wwt`: `PELICAN=yes` exits 0 with the disabled notice and zero network calls; `PELICAN` unset proceeds past the gate. `do_update` extracted from `urnet-tools.sh`: `PELICAN=yes` exits 1 with the refusal message and never reaches arch detection; unset proceeds. State-dir tests verify `proxy-health.sh` / `proxy-traffic.sh` resolve under `$HOME` and honor `URNETWORK_PROXY_HEALTH_DIR`. Egg-JSON invariants check non-empty rules arrays, known validator tokens, and unique env_variable/sort values.
- **CI**: egg JSON structure + variable-contract assertions, PELICAN gate greps, the boot smoke, and the new behavioral gate tests all run in `test-and-lint`.

**Impact**: The hardened provider is importable as a Pelican egg in one click. Under a panel, the audit chain stays intact — no runtime binary swap path. Operators running plain `docker run` (or non-Pelican compose stacks) get the same security profile as before, plus the optional PELICAN-gated posture. Requires fleet redeploy of the `:latest` image to pick up `start_nightly.sh` and `urnet-tools.sh` changes (the `PELICAN=yes` gate is no-op without the new image).

---

## 139. Pelican Egg Documentation vnStat Note Correction (PR #480)

**Purpose**: Stop describing `ENABLE_VNSTAT` as a vulnerability fix in user-facing docs; it is a preference, not a security claim.

**Files Modified**: `pelican/README.md`, `pelican/egg-urnetwork-323fix.json`.

**Change**:
- Reworded the vnStat note: the upstream-hardened image is what the egg defaults to (off); the change records the operator-preference default, not a current exposure. vnStat was patched long ago; the off-by-default posture in the egg is to keep the unauthenticated port 8080 traffic UI out of the panel deployment.

**Impact**: Documentation accuracy. No behavior change.

---

## 140. Docker Self-Update Fetches Fork Releases (PR #477)

**Purpose**: Fix silent binary swap where Docker self-update scripts fetched from upstream urnetwork instead of this fork.

**Files Modified**: `docker/scripts/start_nightly.sh`, `docker/scripts/start_update.sh`.

**Change**:
- `start_nightly.sh` updated to fetch from `full-bars/urnetwork-3.23-fix` releases instead of `urnetwork/build`.
- `start_update.sh` updated to fetch from `full-bars/urnetwork-3.23-fix` instead of `urnetwork/connect` and `urnetwork/build`.
- Added digest verification: downloaded binaries are checked against expected SHA256 before swap.
- Added `urnet-tools.sh` symlink fallback to `/app` for Pelican egg compatibility.

**Impact**: Containers running BUILD=nightly no longer silently replace the fork binary with upstream vanilla. Digest verification prevents tampered downloads.

---

## 141. CFAA Blocklist Sync (PR #478, #484)

**Purpose**: Refresh CFAA IP blocking tables from upstream regen.

**Files Modified**: `ip_security_cfaa_block.go`.

**Change**:
- PR #478: IPv4 44290→43396, IPv6 550→541
- PR #484: IPv4 42779→44882, IPv6 537→580
- Data-only refresh — passive table ships with normal release cycle.

**Impact**: Provider blocks current CFAA-mandated IP ranges. No logic changes.

---

## 142. Pelican Egg CodeRabbit Fixes (PR #482)

**Purpose**: Address 3 actionable CodeRabbit findings from PR #480 (Pelican egg support).

**Files Modified**: `docker/scripts/test_pelican_gates.sh`, `pelican/README.md`, `pelican/egg-urnetwork-323fix.json`.

**Change**:
- Fixed test harness pipe-outside-assertion bug (same class as #477 harness fix).
- Added `console` language annotation to code blocks.
- Minor documentation corrections.

**Impact**: Test reliability improved; documentation accuracy.

---

## 143. Pelican Panel Deployment Guide (PR #483)

**Purpose**: Document Pelican game-server panel deployment, configuration, and authentication modes.

**Files Modified**: `docs/Docker-Deployment.md`.

**Change**:
- New "Pelican Panel" section covering import steps, configuration variables table, authentication modes (JWT/stable/nightly), resource requirements (NET_ADMIN/NET_RAW, IP forwarding, outbound UDP), update behavior under PELICAN=yes.
- PELICAN note in Automatic Updates section.
- Corrected nightly vs stable auth mode: under PELICAN=yes, both use the same stable binary regardless of BUILD value.

**Impact**: Operators can deploy the provider image as a Pelican egg with clear documentation.

---

## 144. Proxy Slow-Retry Cap: 24h Daily Gate + 14-Day Drop (PR #485)

**Purpose**: Cap the infinite proxy retry loop that wasted goroutines and auth rate-limiter slots. One box had 356 proxies stuck for 16 days (1500+ attempts each, retrying every 15min).

**Files Modified**: `provider/proxy_slow_retry.go` (new), `provider/main.go`, `provider/proxy_auth_retry_test.go`.

**Change**:
- **Slow retry delay**: 5m/10m/15m ramp for first 3 attempts (catches brief flapping), then flat 24h daily retry (96x reduction in retry volume).
- **14-day drop ceiling**: Proxy dropped from active pool after continuous failure exceeding `slowRetryMaxDuration` (14 days). State persisted to `proxy-slow-retry.json` and survives reboots.
- **Restart storm guard**: On restart, consults persisted `LastAttemptAt` to skip fast-retry phase — prevents 356×10 unthrottled auth calls.
- **Thundering-herd semaphore**: Max 4 concurrent slow-retry auth attempts.
- **Auth-success cleanup**: Clears slow-retry state for recovered proxies.
- **Proxy refresh recovery**: Dropped proxies cleaned from `proxyCancelMap` so `proxy refresh` can relaunch them.
- **Corrupt state recovery**: Returns fresh state on unmarshal error instead of partial state.
- **Timer leak fix**: Uses `time.NewTimer` + `Stop()` instead of `time.After` for 24h waits.

**Impact**: Dead proxies are dropped after 14 days instead of retrying forever. Restart storms eliminated. State persists across reboots. Operators see clear log messages about drop/recovery status.

---

## 145. urnet-tools Update Verification Hardening (PR #486)

**Purpose**: Harden the `do_update()` function against race conditions and edge cases identified by DeepSeek V4 Pro review.

**Files Modified**: `cmd/urnet-tools/main.go` (or equivalent shell script).

**Change**:
1. PID tracking: Capture old provider PIDs before SIGTERM, wait for those specific PIDs via `kill -0`. Prevents race where startup loop respawns new process and we accidentally SIGKILL it.
2. Fixed-string grep: Ramlog version check uses `grep -aF` (not BRE regex) to avoid dots matching any character.
3. Version flag consistency: Uses `-v` instead of `--version`, matching rest of script. Adds `tr -d whitespace` for clean comparison.
4. Trap cleanup: Ensures temp files are cleaned up on all exit paths.

**Impact**: Update verification is more reliable; fewer false positives/negatives during provider updates.
---

## 146. urnet-tools Security Audit Remediation (PR #499)

**Purpose**: Remediate privilege-escalation and safety findings from a comprehensive security review of the urnet-tools management utility. The tool runs with sudo, so a discovered binary being executed, or a root-owned state directory a provider must read, were real escalation vectors.

**Files Modified**: `internal/urnettools/*.go` (many), plus new `exec_timeout.go`, `fsync_unix.go`, `fsync_other.go`, `provider_recover_nonlinux.go`, `docker_test_seam.go`.

**Change**:
- **No executing discovered binaries**: version strings now come from `debug/buildinfo.ReadFile` (ELF header) with an exec fallback under a 3s timeout. Removes the local privilege-escalation vector where a discovered binary was run to read `--version`.
- **State dir / file ownership**: `set`, `fast-auth`, `self-heal` chown created files to the provider user via `chownLikeStateOwner`; fixed a self-referential no-op so state dirs are actually owned by the provider.
- **Subprocess timeouts**: every discovery and systemctl call bounded (5s/10s) via `execWithTimeout`; fixes hangs from hung `getent`/`systemctl`/`-M` machined queries.
- **Uninstall path guard**: `uninstall` refuses well-known system directories; no longer removes arbitrary absolute paths.
- **Hub install verification**: download verifies release digest before install; uses an exclusive temp file (os.CreateTemp) so a pre-planted symlink cannot redirect the download.
- **restart safety**: bare processes are no longer SIGINT'd (which killed them); restart scope resolved via `systemctl show` instead of filesystem guesswork; ghost providers (fabricated on `-M` failure) eliminated.
- **update confirm non-TTY**: the confirm path returns an error instead of blocking on stdin forever (cron/CI-safe).
- **Architecture detection**: uses `runtime.GOARCH`, not the overridable `$GOARCH` env var.
- **Drop-in writes atomic**: transient read errors no longer wipe operator overrides; temp+rename; `%` escaped to `%%` for systemd.
- **Session bundles**: AES-256-GCM + PBKDF2-HMAC-SHA256 (600k iters) replacing unauthenticated CBC/PBKDF2 10k; v1 reader kept for migration.
- **Port range fix**: `optimize` ephemeral port lower bound raised 1024 → 10240 and persisted to `/etc/sysctl.d/`.
- **installBinary**: `os.Chown` + `lookupUserIDs` instead of shelling to `id`/`chown` via `$PATH`; fsync before/after rename.
- **Cross-platform build**: added non-Linux stubs for `lookupUserIDs` and `fsyncFile` so Windows/macOS build cleanly.
- **Loginctl linger check**: `setAutoStart` checks linger on the enable path only, and returns an error if `systemctl disable --now` fails (instead of orphaning a timer).

**Impact**: Removing the exec-based version read and the root-owned state dir closes the two critical privilege-escalation findings. Rebuild and redeploy provider nodes and update `urnet-tools` to pick up the fixes.

---

## 147. urnet-tools Reliable, Verifiable Updates (PR #497)

**Purpose**: Make provider updates trustworthy — the restart was assumed successful and a running process with a swapped-out on-disk binary was trusted as current.

**Files Modified**: `internal/urnettools/update.go`, `internal/urnettools/discover_unix.go`.

**Change**:
- **Post-restart verification**: the update restart is checked after it runs instead of assumed.
- **Stale-binary detection**: a running process whose on-disk binary was replaced (via `/proc/<pid>/exe` "(deleted)") is flagged for a redundant reinstall.
- **Provider version in status**: `urnet-tools status` shows each provider's actual running version.
- **Reinstall fixed**: the reinstall path no longer fails silently with a missing staging directory.

**Impact**: Update-fleet failure modes are now visible and recoverable instead of silently stuck.

---

## 148. Production DNS-over-HTTPS Upgrade (PR #495, #496)

**Purpose**: Mature the fork's DNS-over-HTTPS resolver from a stopgap to the upstream production implementation with a persistent, scored cache.

**Files Modified**: `provider/net_http_doh.go`, `provider/net_http_doh_test.go`, `provider/doh_cache.go` (new).

**Change**:
- **Persistent cache (#496)**: cached resolutions and per-server scores persist across restarts via server-score persistence and a warm probe.
- **Upstream P1-P3 (#495)**: server scoring, serve-stale (RFC 8767), staggered launch, single-flight coalescing, memory budget, TLS resumption, and warm-up on resolver failure.
- **Bounded DNS resolution**: per-dial context threaded into the lookup path; DNS resolution capped at 3s (a critical finding).
- **Concurrency fix**: `stateLock` restored around the stale-cache read (concurrent map race).

**Impact**: Faster, more resilient DNS across reboots; no unbounded resolution latency on a proxy-heavy node.

---

## 149. Client JWT Hot-Restart v2 (PR #494)

**Purpose**: A provider restarts with a working identity instead of re-authenticating from scratch, eliminating the cold re-auth storm and downtime on restart.

**Files Modified**: `provider/client_jwt_hotrestart.go`, `provider/client_jwt_hotrestart_test.go` (new).

**Change**:
- **Renew before restart**: expired client JWTs are renewed on startup.
- **Snapshot before restart**: identities are snapshotted before the restart and reused.
- **Network compatibility check**: identity reuse is gated on the target network matching.

**Impact**: Faster, more reliable provider restarts with preserved client identity.

---

## 150. Removed Unreliable Outage Watcher (parity)

**Purpose**: Remove the alert-webhook outage watcher that produced false outage signals, restoring parity with meso-miner.

**Files Modified**: `provider/*` (outage watcher removed), docs (stale `URNETWORK_ALERT_WEBHOOK` references removed).

**Change**:
- Removed the outage watcher feature and its webhook signaling.
- Removed stale `URNETWORK_ALERT_WEBHOOK` references from docs.

**Impact**: No false outage alerts; fewer moving parts on the provider.---

## 151. TCP-Return Retention Across Ack Timeouts (PR #506, #521)

**Purpose**: Retain in-flight packets on TCP return paths past acknowledgment deadlines rather than prematurely discarding them, protecting relay session continuity and operator billing credit during transient packet stalls.

**Files Modified**: `provider/main.go`, `transfer_contract_manager.go`, `provider/proxy_health_log.go`, `transfer_retain*.go` (new tests).

**Change**:
- **Retention State Machine**: When an ack deadline passes on a TCP return path, packets enter a retention queue instead of being dropped.
- **Memory Ceiling**: Bounded by `MaxRetainedBytes` to prevent memory bloat under downstream partition.
- **Flow Drainage**: Connection teardown (`rstFlow`) cleanly drains retained items without leaking memory.
- **Billing Precision**: Contract `unack()` reconciles debit rounding so unearned credit is never granted on backstop drops.
- **Health Telemetry**: Retention events (`retained_ack` and `retained_drop`) are recorded in the persistent health log.

**Impact**: Significantly reduced premature connection drops and preserved billable byte credits on congested provider nodes.

---

## 152. Dynamic Direct Transport Toggle (`provider direct`) (PR #510, #514, #516, #517)

**Purpose**: Enable operators to dynamically toggle the provider native direct IP transport without process restarts or disrupting active SOCKS5 proxy pools.

**Files Modified**: `provider/direct.go` (new), `provider/direct_test.go` (new), `provider/main.go`, `provider/proxy_reload.go`.

**Change**:
- **CLI Subcommand**: `provider direct on|off` toggles direct native connection state.
- **Atomic Persistence**: State is stored in `~/.urnetwork/direct_override` using atomic write-and-rename.
- **Hot-Reload Integration**: SIGHUP reload and watcher reload re-evaluates direct transport state without restarting the provider process.
- **Lifecycle & CAS Safety**: Worker goroutines use compare-and-delete tracking and synchronized `cancelMap` cleanup to eliminate race conditions.

**Impact**: Zero-downtime control over native IP egress on multi-homed or proxy-dedicated nodes.

---

## 153. Bulk Proxy Ingestion via `proxy paste` & Signal Cleanup (PR #502, #520)

**Purpose**: Streamlined, bulk ingestion of raw proxy lists from stdin, files, or HTTP(S) endpoints with automated format normalization and secure cleanup.

**Files Modified**: `provider/proxy_paste.go` (new), `provider/proxy_paste_test.go` (new), `provider/main.go`.

**Change**:
- **Format Normalization**: Ingests bare `host:port`, `socks5://host:port`, `user:pass@host:port`, and CSV (`ip,port,user,pass`).
- **Validation**: Rejects unsupported protocols (HTTP/HTTPS/SOCKS4), colon-in-credential corruption, out-of-range ports, and pseudo-IPv6.
- **Signal Handler**: Intercepts `SIGINT`/`SIGTERM` during execution to remove temporary files containing plaintext credentials, resetting signal disposition and re-raising via cross-platform `os.Process.Signal`.

**Impact**: Fast, reliable proxy loading for large fleets without credential leaks on interruption.

---

## 154. SSRF Hardening for Proxy Source URLs (PR #522)

**Purpose**: Protect provider nodes against Server-Side Request Forgery (SSRF) when fetching operator-configured proxy lists via `proxy add-source` or `proxy paste`.

**Files Modified**: `provider/ssrf_guard.go` (new), `provider/ssrf_guard_test.go` (new), `provider/proxy_url.go`, `provider/proxy_paste.go`.

**Change**:
- **Dial-Time Protection**: Resolves destination IPs before dialing and aborts connections to loopback (`127.0.0.0/8`, `::1`), link-local metadata (`169.254.0.0/16`, `fe80::/10`), private RFC1918 (`10/8`, `172.16/12`, `192.168/16`), IPv6 ULA (`fc00::/7`), and multicast.
- **Redirect Validation**: Follows up to 3 redirects, verifying each hop against the SSRF guard before issuing the next HTTP request.
- **Testing Seam**: Unexported `ssrfAllowLoopback` toggle enables loopback test endpoints during test runs without compromising production protection.

**Impact**: Prevents malicious or misconfigured proxy list URLs from targeting cloud instance metadata or internal services.

---

## 155. Multi-Hop Route Map (`pathTable`) LRU Eviction & Concurrency Protection (PR #513)

**Purpose**: Guard the multi-hop routing table against unbounded memory growth and concurrent map read/write crashes under heavy peer churn.

**Files Modified**: `ip.go`.

**Change**:
- **Concurrency Mutex**: Protected `pathTable` access with a mutex, matching the `TcpBuffer`/`UdpBuffer` pattern.
- **LRU Eviction**: Implemented bounded size cap and LRU pruning so stale peer routes are evicted when the table reaches capacity.
- **Last-Used Refresh**: Active connections continuously refresh their last-used timestamp to prevent premature eviction of active flows.

**Impact**: Eliminates memory leaks and concurrent map panics on high-churn relay nodes.

---

## 156. Usage Accounting & Time-Series History (`urnet-tools usage`) (PR #507, #521)

**Purpose**: Provide operators with transparent, granular visibility into node traffic, distinguishing billable relay bytes from protocol overhead.

**Files Modified**: `cmd/urnet-tools/`, `internal/urnettools/`, `provider/main.go`.

**Change**:
- **Traffic Differentiation**: Tracks billable relay bytes versus control-plane protocol traffic.
- **Time-Series Aggregation**: Generates rolling summary cards for `24h`, `7d`, `30d`, and `lifetime` windows.
- **Chronological Sorting**: History logs are strictly sorted and deduped across restarts.

**Impact**: Clear operational insights into earning efficiency and traffic distribution.

---

## 157. `choose_network` Presets (`main|beta`) (PR #504)

**Purpose**: Simplify backend network switching between production and test environments without memorizing complex endpoint URLs.

**Files Modified**: `internal/urnettools/`, `provider/main.go`.

**Change**:
- **Named Presets**: `choose_network main` maps to the production control endpoints; `choose_network beta` routes to the staging/test infrastructure.
- **URL Resolution**: Translates preset aliases before writing to `~/.urnetwork/network.json`.

**Impact**: Operator convenience and elimination of typo-related network misconfigurations.

---

## 158. Warm Proxy Startup Priority & Accelerated Stagger (PR #526)

**Purpose**: Eliminate validator probe cold-start penalties by prioritizing proxies with existing, valid authentication tokens upon node launch.

**Files Modified**: `provider/main.go`, `provider/proxy_warmth.go`, `provider/proxy_warmth_test.go`.

**Change**:
- **JWT Store Inspection**: Evaluates local client token cache at boot to identify previously verified warm proxies.
- **Priority Launch**: Sorts connection pool candidates to launch warm proxies first.
- **Accelerated Stagger**: Reduces connection launch stagger from 2s down to 100ms for warm proxies.

**Impact**: Slashes cold-start ramp times by up to 95%, ensuring immediate responsiveness to Subnet 25 validator bandwidth probes.

---

## 159. Subnet 25 Telemetry Engine & Operations Guide (`sn-status`) (PR #528)

**Purpose**: Give Bittensor Subnet 25 operators real-time visibility into validator ranking, top-200 tier eligibility, bandwidth credit, epoch schedules, and reward claims directly from the CLI.

**Files Modified**: `api_ranking.go`, `api_ranking_test.go`, `internal/urnettools/sn_status.go`, `internal/urnettools/sn_status_test.go`, `internal/urnettools/cobra.go`, `internal/urnettools/cobra_docker.go`, `internal/urnettools/cli_docker.go`, `provider/main.go`, `provider/sn.go`, `docs/Bittensor-Operations.md`.

**Change**:
- **SDK Bindings**: Added `NetworkGetRankingSync` (`GET /network/ranking`) and `StatsLeaderboardSync` (`POST /stats/leaderboard`) to `BringYourApi`.
- **`sn-status` Command**: Real-time dashboard displaying global rank, tier qualification, net bandwidth provided (MiB/GiB), coldkey registration (SS58/Hex), current epoch block schedule, and finalized epoch pool payout share (bps/%).
- **CLI Parity & JSON Support**: Fully supported across `urnet-tools sn-status`, `urnet-docker sn-status`, and `provider sn-status`, with `--json` output for automated monitoring.
- **Bittensor Operations Guide**: Created `docs/Bittensor-Operations.md` detailing subnet mechanics, coldkey setup, epoch timelines, and claim operations.

**Impact**: Full observability and streamlined operations for high-performance Subnet 25 miners and node operators.

---

## 160. Provider Control Socket & Offline Override Queue (PR #536, #537, #538, #539)

**Purpose**: Replace hand-edited systemd drop-ins as the way a provider's runtime settings are changed, so a setting can be applied live, without a restart, and without two processes writing the same file.

**Files Modified**: `provider/control_socket.go`, `provider/control_state.go`, `provider/pending_overrides.go`, `provider/startup_env_seed.go`, `internal/urnettools/control_client.go`, `internal/urnettools/legacy_cmds.go`, `internal/urnettools/cobra.go`, `scripts/Provider_Install_Linux.sh`.

**Change**:
- **Control socket**: the provider owns `~/.urnetwork/provider.sock` (owner-only `0600`) and is the single writer of `~/.urnetwork/provider_state.json` (atomic temp file + rename). `urnet-tools` sends `get`/`set`/`clear` over it.
- **Atomic transactions**: a `set` or `clear` holds `txMu` across its whole read, apply, persist and rollback unit, so concurrent connections cannot interleave and leave memory and disk disagreeing.
- **Offline queue**: a change made while the provider is stopped is written to `~/.urnetwork/pending_overrides.json`, flock-guarded so the Go CLI and the install script's shell helpers cannot lose each other's writes, then merged atomically on the next start and removed.
- **Key migration**: `URNETWORK_PROFILE`, `URNETWORK_RAMLOGS`, `GOMEMLIMIT` and `GOGC` moved off `override.conf` into the control state. `profile` and `ramlogs` still require the restart `urnet-tools` performs, because buffer sizing is baked into objects allocated once at startup and ramlogs is a live stdout redirect; the value is set through the socket either way.

**Impact**: One source of truth for runtime settings, readable with `urnet-tools set` and `urnet-tools status`, instead of a drop-in file that could silently disagree with what the provider was actually running.

---

## 161. Zero-Downtime HotSwap Binary Handover (PR #533, #539, #552)

**Purpose**: Replace the 20-60s stop-swap-start stall on a binary upgrade with an in-place handover to a verified candidate.

**Files Modified**: `provider/hotswap.go`, `provider/hotswap_unix.go`, `provider/hotswap_windows.go`, `internal/urnettools/hotswap.go`, `internal/urnettools/update.go`.

**Change**:
- **Candidate pre-flight then ACK-then-yield**: the candidate verifies tokens, DoH and API reachability and announces READY; the control-socket listener and coordinator session are yielded only after it confirms a mandatory TAKEOVER ACK, so there is never a window where neither process holds them.
- **Two transports**: Docker providers do an in-place PID-1 `syscall.Exec`; systemd providers use a `Type=notify` handoff with `NOTIFY_SOCKET` isolation.
- **Fails closed on unit type**: `urnet-tools` checks the owning unit's `Type=` and declines HotSwap unless it is `notify`, falling back to a normal restart. An earlier revision gated on the version string alone, so the trigger fired, the internal handoff silently aborted, and the "hotswap triggered" path skipped the restart fallback, turning every update on a pre-existing node into a permanent no-op.
- **Drain liveness gated on an actual child**: `Wait` returns immediately for a session with no child process, which left that case and `ctx.Done()` both ready in the drain select; Go chose at random, so a successful handoff could report a dead candidate and exit non-zero (PR #552).

> [!IMPORTANT]
> Only `install_systemd_units` writes `Type=notify`, and `urnet-tools update` never rewrites the unit, so **every node installed before v3.23.0-fix.31.0 still runs `Type=simple` and will decline HotSwap**. Those nodes update correctly via the restart fallback; a reinstall is required to get zero-downtime.

**Impact**: Zero-downtime upgrades on newly installed nodes, and a safe, explicit fallback everywhere else.

---

## 162. Runtime Settings Are Visible in the Provider Log (PR #553)

**Purpose**: Let an operator confirm from a node's own logs that a setting reached the running provider, rather than trusting the CLI's exit code.

**Files Modified**: `provider/control_socket.go`, `provider/pending_overrides.go`, `provider/main.go`.

**Change**:
- `set` and `clear` log the key, the new value and the value they replaced. Rejected changes and "persisted but could not apply live" log too, since a refused change is when the log most needs to explain itself.
- The startup merge names each queued override it applies instead of only reporting a count.
- `rename` and `show-ip` never touch the socket, so `providerDescription` reports the resulting dashboard label on first resolve and on every change. It is not logged per call: that function runs once per proxy per renewal and would bury a busy node's log.
- `get` stays silent, because `urnet-tools status` polls it on every invocation.

**Impact**: `⚙️ [control]` and `🏷️ [identity]` lines make configuration changes auditable from the standard logs.

---

## 163. v31.x Changes (v31.0 through v31.2)

**Purpose**: Comprehensive upgrade spanning provider control infrastructure, Windows support, observability, update verification, CI automation, and security hardening across the v31.0–v31.2 release series.

**Files Modified**: `provider/control_socket.go`, `provider/hotswap.go`, `provider/hotswap_windows.go`, `provider/metrics.go`, `provider/discovery.go`, `internal/urnettools/update.go`, `internal/urnettools/wdsi.go`, `internal/urnettools/windows.go`, `scripts/Provider_Install_Windows.ps1`, `docker/Dockerfile.nightly`, `docker/docker-compose.monitoring.yml`, and related test files.

**Change**:

- **Provider Control Plane & HotSwap (v31.0–v31.1)**: Unix domain socket control plane for live runtime setting changes without restarts. Offline pending queue for settings applied on next start. Zero-downtime HotSwap with systemd `Type=notify` migration and Docker in-place `execve` for seamless binary upgrades.

- **Windows Provider Support (v31.2)**: HotSwap via Windows named pipes with equivalent lifecycle management (start/stop/restart/logs). Go `urnet-tools` included in the Windows tarball. `schtasks`-based auto-start registration. Control-socket shutdown for graceful teardown. DACL socket hardening to restrict access to the owning user.

- **Monitoring & Metrics (v31.2)**: `/metrics` endpoint enabled by default on port 9100 in Prometheus exposition format. Throttled error counters to avoid metric cardinality explosion. Contract and lifetime metrics for provider session observability. Prometheus + Grafana Docker Compose bundle for one-command monitoring.

- **Provider Discovery (v31.2)**: state-dir deduplication resolves unit+process duplicates where the same provider appears twice. `urnet-tools config` now uses the same discovery path as `status`, eliminating inconsistent provider listings.

- **Update Verification (v31.2)**: Smarter settle loop with PID tracking to confirm the new process is actually alive. Early-exit guards prevent false failures when the update already completed. HotSwap window preservation ensures the settle check doesn't race against an in-progress handover.

- **WDSI Automation (v31.2)**: Automated Windows Defender submission staging for new binaries. Deterministic text generation for submission metadata, removing non-reproducible timestamps and paths.

- **Docker/Nightly (v31.2)**: Staging path fix so nightly builds land in the correct output directory. Tarball extraction tests run against real production code rather than stubs, catching packaging regressions before release.

- **Security Hardening (v31.1–v31.2)**: Root peer check rejects non-root HotSwap candidates. JSON error response on connection rejection for machine-readable diagnostics. Docker execve argument sanitization prevents injection through crafted binary paths.

**Impact**: v31.x brings full Windows parity, production-grade observability, resilient update verification, and tighter security boundaries — all while preserving zero-downtime upgrades on Linux.

## 164. v31.3–v31.4: Buffer-Leak Fixes and Flow-Honesty (PR #633, #640, #641, #637, #639, #635, #636)

**Purpose**: Upstream-verified fixes for the message pool, the unreliable-flight window, and the receive hold, plus a refreshed content-filtering blocklist and forward-looking release documentation.

**Files Modified**: `ip.go`, `ip_remote_multi_client.go`, `transfer.go`, `transfer_flight.go`, `message_pool.go`, `pool_leak_fix_test.go`, `transfer_hold_policy_test.go`, `transfer_mixed_lane_regression_test.go`, `releases/v3.23.0-fix.31.4.md`, `MIGRATION_PLAN.md`, `scripts/h3-workspace.sh`, and related tests.

**Change**:

- **Pooled-buffer leak fix (v31.3, PR #633)**: SendPacketWithTimeout and multi-client send paths dropped packets without returning the pooled byte buffer on channel-full, timeout, and cancellation paths. A busy relay pinned hundreds of megabytes in the message pool. Every drop/backpressure path now returns the buffer exactly once, with regression tests over the ownership contracts.

- **Forget-on-RTO (v31.4, PR #640)**: a resend timeout halved the unreliable-flight window, then the old release path grew it back through the acknowledge path on the same event, so congestion reductions never stuck. The flight controller gains forget, which drops the item's reservation without limit growth; acknowledge remains the only grower.

- **Committed-prefix receive hold (v31.4, PR #641)**: the receiver acknowledged held items on admission and then evicted already-acknowledged items when a full hold admitted an earlier arrival, and the sender learned only after two probes and the full 60-second selective-ack lease. The receiver now acks only the committed prefix that no arrival can evict; tentative items evict at zero cost. ReceiveHoldPolicy {CommittedPrefix, Evict, Refuse} selectable, with counters for commits and evictions.

- **CFAA blocklist refresh (v31.3–v31.4, PR #637)**: content-filtering ranges synced from upstream.

- **Hub deprecation notice (v31.3–v31.4, PR #635, #636)**: release notes and CHANGELOG carry a CAUTION callout; the hub subsystem is removed in the next release series.

- **H3 + miner migration plan (v31.4, PR #639)**: MIGRATION_PLAN.md documents the path to the upstream v2026 H3 transport and the Bittensor miner daemon, with the workspace scaffold script and the Phase 0.5 symbol drift verdict.

**Impact**: the v31.3–v31.4 pair removes the two most expensive silence-of-the-wire defects in the transfer layer (leaked buffers and withdrawn acknowledgements), makes congestion feedback truthful, and prepares the fork's documentation for the hub-removal and H3-migration transitions.

---

## 165. Hub Removal (v3.23.0-fix.32.0)

**Purpose**: The standalone bandwidth hub dashboard (`hub/` package) has been deprecated and removed from the codebase. The hub was an optional fleet-aggregation dashboard for multi-node environments, but maintenance burden and limited adoption no longer justify its inclusion.

**What was removed**:
- The `hub/` package (standalone dashboard server)
- Hub-specific reporting endpoints (`urnet-tools hub set`, `hub link`, `hub unlink`, `hub off`). The generic `report` command (`urnet-tools report set/off/status`) and HTTP POST reporting to any configured `report_url` or `URNETWORK_REPORT_URL` target **are preserved** — `bandwidth_reporter.go` still exists and posts to any configured fleet endpoint.
- Hub-related CLI commands: `hub init`, `hub link`, `hub unlink`, `hub test`, `hub install`, `hub update`, `hub onboard-cmd`, `hub show-password`, `hub open-port`, `hub set`, `hub off`

**Affects fork sections**: Sections 22 (Bandwidth Hub Dashboard), 28 (Hub Report Visibility & Reporter Startup Jitter), 51 (Hub Dashboard Per-Proxy Earning Column), and 64 (Hub TLS, Live Heartbeat, SSE Dashboard Push) are **archived** - retained for historical accuracy but no longer applicable.

**Alternative for fleet visibility**: Use Prometheus metrics (`urnet-tools metrics on`) and the built-in Grafana monitoring bundle for fleet-wide observability. See [Monitoring](docs/Monitoring.md).

**Status**: ✅ Shipped in v3.23.0-fix.32.0 (removed from meso-miner in commit `32080a8ccf`, first tagged `v2026.8.28-1031544720-meso`).

## Meso-miner parity work (sections 166 onward)

Sections 166 through 170 are meso-miner changes, not inherited from `full-bars/urnetwork-3.23-fix`.

## 166. Message-Pool Dial-Failure Buffer Fix (PR #126)

Rebalances meso-miner with the upstream connect fix, applied in the same batch as the 3.23-fix parity release.

**Files Modified**: `ip.go`, `ip_synack_leak_test.go`.

- **Pooled-buffer leak on upstream connect failure**: in the TCP sequence's syn-plus-ack path, when the probe connection to the upstream peer failed, the pooled packet was released without returning its byte buffer to the message pool. On a node where many dials fail, the pool grows without bound. The dial-failure branch now returns the buffer exactly once, covered by a regression test. Applying the fix to an existing node stops new leaks on its next connection; a restart reclaims the memory the old process pinned.

## 167. Live Provider Status, Runtime Internals & Reworked `top` (PR #131)

Brings the provider-side status work from the 3.23-fix v32.6 to v32.7 range, adapted to this repository's layout.

**Files Modified**: `provider/node_snapshot.go`, `provider/proxy_reload.go`, `provider/systemd_status.go`, `provider/control_socket.go`, `provider/proxy_url_source.go`, `provider/proxy_url_log.go`, `provider/important_log.go`, `provider/node_internals.go`, `internal/urnettools/top_*.go`, `internal/urnettools/snapshot*.go`, `internal/tui/graph.go`, `internal/tui/theme.go`, `message_pool_summary.go`.

### Added

- **Light control-socket commands**: `traffic`, `internals`, and `goroutines` answer without building a snapshot, so the 100ms poll stays cheap. Additive — an older provider replies "unknown command" and `top` falls back to the snapshot's own rates.
- **Billable versus total traffic**: the snapshot carries both, plus a session total, so bytes that were not billable (a direct socket) are visible rather than folded into one number. The billable and total histories are anchored on the same sample via an absolute history index, so a graph cannot draw one series ahead of the other.
- **A stated reason for `starting` and `degraded`** (`StateReason`): still resolving proxies, a source that could not be read, a source that returned nothing, or how many proxies are dead against how many are configured. `proxyStartupPhase()` and `systemdStatusLine()` read the same two atomics, so the systemd STATUS line and `urnet-tools status` cannot contradict each other.
- **The idle hint blames auth only when it explains the idleness**: a steady retry trickle on a large healthy pool is not an auth outage. Auth is blamed for a failure wave, or when most of the pool is unconnected while failures are happening; otherwise the hint states what is true and shows the numbers behind it.
- **`top` gains** a zoomable graph, a runtime panel (goroutines, heap, descriptors), a theme/graph menu, and a layout that adapts to a small terminal. The menu now persists: it writes through a settings path that the startup path sets and loads, so a chosen theme or graph style survives a restart. A theme forced by the environment is omitted from the save rather than written as the operator's choice.

### Changed

- **Four-way zero-proxy resolution**: a configured-but-empty source, an unreadable `proxy_url.json`, direct-off-with-no-source, and a settled direct-only node are told apart. **A direct-only node now reads `active` instead of `degraded`** — serving on the direct transport with no proxy source configured is a valid, completed configuration and was previously indistinguishable from a real outage.
- **The reload summary says where additions came from**: the `reloaded: +N added` line breaks the additions down by source, and URL-sourced launches get their own line.

### Fixed

- **The empty-source path drains and persists**: it previously returned before the removal pass, so a source that went empty left its proxies dialling with a stale configured count that made the status line ignore the new state. It now cancels only proxies with no live clients, hands the rest to a drain goroutine exactly as the ordinary removal path does, reconciles the state file against the desired set (a proxy whose goroutine already exited was never in the running set), and writes it. The unreadable-URL-cache case stays exempt: there the sources are unknown rather than empty, and a transient read error must not cut a working fleet.
- **A file source that cannot be read is recorded as a failure**: it left the resolution pending, so the status line read `starting: resolving proxies` and the snapshot later read it as a stuck startup. Running proxies are deliberately left alone.
- **Source URLs cannot leak their token**: every per-source log line and the operator warning take a label from `urlSourceLabels`, which strips the query, the userinfo, and credential-bearing path segments, so a source like `.../token/SECRET/list` never reaches the important log. One source no longer produces two different warning keys.
- **A no-source node stops claiming it is retrying**: that configuration has nothing to retry, and the reason now matches the systemd status line.
- **Pool reuse and growth are judged per interval**: the take and create counters are cumulative, so a tag that churned heavily once stayed flagged as low-reuse forever — a warning nothing could clear. A leak is now sustained growth across the window rather than a single burst at the end of it.

## 168. Capacity Self-Management, Smart Dialer, Baseline Recorder & Cross-Platform Memory (PR #133 to #144)

Brings the 3.23-fix v32.8 capacity, observability and dialer work to this repository, adapted to its layout. Both new behaviours that act on the pool are conservative by default: the OOM cap runs in `shadow` and the smart dialer is off. The baseline recorder is on by default and only writes a local file.

**Files Added**: `provider/oom_cap.go`, `provider/action_ledger.go`, `provider/memory_headroom.go`, `provider/resource_config_warn.go`, `provider/smart_dialer_probe.go`, `provider/baseline.go`, `provider/loop_supervisor.go`, `provider/resource_signals.go`, `provider/mempressure.go`, `provider/mempressure_darwin.go`, `provider/mempressure_windows.go`, `internal/urnettools/autopilot.go`, `internal/urnettools/baseline.go`, `net_http_smart_dialer.go`, `sysmem_linux.go`, `sysmem_darwin.go`, `sysmem_windows.go`, `sysmem_other.go`.

- **OOM-aware start cap, shadow by default** (PR #134): after a kernel OOM kill of this provider's own cgroup subtree (same boot id, higher `oom_kill` counter), the next start runs 80% of the peak running proxies. Floor: the larger of 50 and desired/4. At most 3 reductions per 24h, then it freezes; it relaxes 10% at a start a full clean day after the last change. It never writes `proxy_trim`; the tighter cap applies. The run marker carries an hourly heartbeat, which also runs while the switch is off. `urnet-tools set oom-cap on|off|shadow` or `URNETWORK_OOM_CAP`; any source saying `off` wins, and `off` forgets the standing cap.
- **Action ledger** (PR #134): every cap decision and trim result is appended to `~/.urnetwork/autopilot.jsonl` (256 KiB, newest lines kept), served as the `ledger` control command and shown by `urnet-tools autopilot log [limit]`.
- **Memory awareness** (PR #134): RAM detection walks the process's cgroup and ancestors for the tightest `memory.max` or `memory.high`. Startup logs the `effective RAM ceiling` and warns when `GOMEMLIMIT` is short for the pool's heap, the box is short for its footprint, or `GOGC` is pinned under `URNETWORK_PROFILE=auto`. A `low memory headroom` line logs after two 30s samples below the line. All advisory.
- **Trim correctness and receipts** (PR #134): shed proxies keep their state entry; the status denominator honours the cap; operator trim commands leave `received` and `applied` receipts in the important buffer and `events.log`; the cap is honoured before launching at startup.
- **Pressure, GC and HotSwap gate** (PR #134): the goroutine sensor judges per proxy from 50 running proxies up and excludes the direct transport; the auto-profile GOGC is applied once per process; a hotswap is declined when available memory is under 1.1x the running provider's RSS (outcome label `low_memory`).
- **State protection** (PR #134): an unreadable `proxy_url.json` skips the merge cycle and never cancels running URL proxies; the retention writer batches appends behind one handle and rotates before the crossing write under a lock shared with the heartbeat; `ledgerTrim` keeps the newest oversized line.
- **Smart dialer** (PR #133, #134): `smart_dialer` control key and `urnet-tools smart-dialer [status|on|off]`, off by default. With it on, weights use success ratio and error streak scaled by measured connect cost relative to the fastest working transport, and serial attempts try measured-faster transports first. A background probe (`provider/smart_dialer_probe.go`, `ClientStrategy.ProbeDialers`) measures every transport in one round and never demotes a transport with real successes. Deadline-cut proxy attempts are reported as slow (`cut_short=true`) and no longer move the shared auth rate limiter.
- **Slow-retry semaphore and source URL redaction** (PR #134): the gate also counts `genuineRetryCycles`; fetch errors, the summary lines and the SSRF guard's errors use the redacted source label instead of the raw URL.
- **Audit ring after a hotswap** (PR #135): `reconcileAuditRingAfterHandoff` waits out the drain, re-merges `audit.json` and persists unconditionally; the merge builds a deduplicated, timestamp-ordered union keeping the newest 1000; `recordAndPersist` and `forceAuditPersist` snapshot and write under one lock.
- **Snapshot traffic** (PR #136): session byte totals, the total-traffic rate and the persisted lifetime billable total, which the baseline recorder reads.
- **Baseline recorder** (PR #137, #138): `~/.urnetwork/baseline.jsonl`, 1 MiB, newest whole lines kept, rotation serialized across processes because a hot swap has a parent and a candidate running. A start mark at launch, then one sample every 15 minutes (`URNETWORK_BASELINE_INTERVAL`). Counts and totals only; an unmeasured field is omitted, not zero. `urnet-tools baseline show|mark|compare`: `show` reads the file directly so it works when the provider will not start, `mark` goes through the control socket so the provider stays the only writer, and `compare` derives the rate from the lifetime counter's delta, skips a counter that went down, excludes the post-start ramp and warns on a capacity or availability-source change. `set baseline off` stops recording without a restart; PR #138 fixes that key so it is sent as a value and the recorder actually stops.
- **Pool controller sawtooth and GC governor numerator** (PR #139): `aimdCeilingState` caps regrowth at 0.9x the pool size where pressure first forced a cut, relaxing over 24 hours; sheds rank by health tier, then persisted earnings score, then lifetime traffic; the URL target is clamped to the cap minus running paid proxies. The sweep and the subtick read the heap fraction through `heapFracFn` (live heap plus stacks), the subtick honours the CPU veto, and the critical level scavenges at most once per five minutes.
- **Loop supervisor** (PR #140): `superviseLoop` restarts the pressure monitor, pool controller and degraded-proxy reaper after a panic or unexpected return, with backoff; `resetPressureActuators` runs when the pressure monitor exits and `pressure_status` is removed. A loop that wedges without panicking is not detected.
- **Registry orphans** (PR #141): `RegisteredProxyBandwidth` returns the live entry's bandwidth or nil and never creates an entry; `clientDialer.String()` and the SOCKS5 dial path use it.
- **Resource signals** (PR #142): `provider/resource_signals.go` adds `gc` and `net` blocks to `baseline.jsonl` and the `urnet_gc_*`, `urnet_conntrack_used_ratio`, `urnet_tcp_time_wait` and `urnet_tcp_orphans` gauges. Linux only for the socket readers; omission is per counter.
- **Host memory readers** (PR #143): `sysmem_{linux,darwin,windows,other}.go` provide `HostMemoryTotalBytes` and `HostMemoryAvailableBytes`, used by `EffectiveRAMLimit` and `readMemAvailableMiB`, so the 850 MiB fallback applies only where no reader exists.
- **Windows and macOS memory pressure** (PR #144): `collectPressureSample` falls back to `readHostMemPressure` when `/proc/pressure/memory` cannot be read: macOS `kern.memorystatus_vm_pressure_level` (warn 30, critical 60 on the PSI percent scale), Windows `LowMemoryResourceNotification`, with a retry after a failed handle creation. The mappings are untested on real hardware.

**Status**: merged on `main`, unreleased.

## 169. H3 (QUIC) Transport Stack: Direct H3, DATAGRAM, Mode Stats & Baseline Series (PR #155 to #165)

Rebalances meso-miner's transport layer with the 3.23-fix H3 work, which had not crossed over at all: meso carried no per-mode transport counters, no runtime H3 gate, no DATAGRAM lane and no baseline transport series. Everything new is off by default, and H1 stays the health signal.

**Files Added**: `provider/h3_direct.go`, `transport_h3_gate.go`, `transport_mode_stats.go`, `transport_h3_datagram.go`, `transport_h3_datagram_state.go`, `transport_h3_datagram_lane.go`, `transport_h3_datagram_guard.go`, `transport_h3_datagram_errors.go`, `transport_h3_memory.go`, `transport_h3_counted.go`, plus their tests.

**Files Modified**: `transport.go`, `provider/main.go`, `provider/control_socket.go`, `provider/control_state.go`, `provider/baseline.go`, `provider/node_internals.go`, `internal/urnettools/control_client.go`, `internal/urnettools/internals.go`, `internal/urnettools/top_runtime.go`, `internal/urnettools/top_view.go`, `metrics_prometheus.go`, `protocol/transfer.proto`, `monitoring/grafana/dashboards/urnetwork-providers.json`, `go.mod`, `go.sum`.

### Added

- **H3 (QUIC) beside H1 for the direct identity** (PR #159): the engine already carried a working H3 platform transport that Auto mode never launched. With `URNETWORK_H3=on` the direct (non-proxied) identity starts it beside H1. A proxied identity never does, because `runH3` opens a host UDP socket that would bypass its proxy. H3 is auxiliary: H1 stays the health signal, so an H3 connect failure is "mode unavailable", backs off quietly up to ten minutes, and is not recorded as a backend failure or a proxy auth failure. The H3 socket's bytes count into the identity's total traffic through a `countedUDPConn` wrapper that preserves `OOBCapablePacketConn` and `ReadBatch`. The sole H3 target mode keeps the full failure accounting. No platform-side gain is proven.
- **The H3 runtime gate and per-mode transport counters** (PR #162): the `h3` control key switches H3 on and off live with no restart, a persisted `off` beats `URNETWORK_H3=on`, and clearing the key hands the decision back to `URNETWORK_H3`. `transport_mode_stats.go` counts what each transport mode carries, the `[health]` line reports it, and the H3 share is measured against the direct identity's H1 rather than against every proxy.
- **The QUIC DATAGRAM receive lane** (PR #162): a versioned bounded message layer with offer and accept negotiation, behind the default-off `h3_datagram` control key. Receive side only; everything the provider sends stays on the reliable stream. The lane reports through the health line, `/metrics` and the Internals panel.
- **The QUIC DATAGRAM send lane** (PR #165): on an H3 connection where the server accepted DATAGRAM, a dispatcher chooses the lane per message. A frame that fits one datagram goes as a datagram, anything larger goes to the reliable stream, and the stream side is bounded by message count and retained bytes so a blocked datagram send cannot hold up stream frames. Behind the default-off `h3_datagram_send` key, read per message. A full lane or a send error falls back to the stream, and a blackhole guard turns the lane off for the rest of a connection that sent datagrams and received none while the stream stayed alive.
- **The baseline transport series and its panels** (PR #162): each baseline sample records which transport carried the traffic, and the DNS and DNS-pump modes count under their own names. Eight new Grafana panels chart the series.
- **Transport rows in the Internals panel** (PR #163): `top` shows a row per transport mode and the `h3/all` byte pair in one unit. The rows appear only once the provider has reported a transport read, so a box with no H3 draws the panel it drew before.

### Fixed

- **H3 closed its connection but not its transport or socket** (PR #155): `quic-go` left the transport and its packet socket open on a non-single-use transport, so every H3 reconnect leaked one UDP descriptor, its read goroutine and the transport state. The connection now closes the connection, the transport and the socket in order, and logs an `h3 closed` line with the connection age and frame counts.
- **H3 keepalive writes were not counted and the drain watched all frames** (PR #156): the closed-line totals now include outbound keepalives, and the drain compares a separate payload counter on both sides, so an idle connection that pings itself still drains.
- **H3 empty routed messages counted as payload** (PR #157): they are now kept out of the payload write counter, matching the receive-side ping classification.

**Status**: merged on `main`, unreleased.

### Tests

- **The H3 runtime gate is covered with the gate switched off mid-dial** (PR #164): the test parks a real dial between its auth frame and the reply, flips the gate off, and checks the connection is not counted as a connect or a drop and the transport waits instead of dialling again. Removing the gate check from `transport.go` makes it fail, so it pins the behaviour rather than the harness.

**Status**: merged on `main`, unreleased.

## 170. Synchronized Parity Fixes: Proxy Identity, Trim Earnings, Installer, Update Repo & Pool Summary (PR #128 to #166)

Brings meso-miner level with the 3.23-fix provider line for the fixes merged there after the last sync, and corrects two meso-local faults that only this layout could have: the Linux installer and the `urnet-tools` update path both pulled releases from the wrong fork.

**Files Modified**: `provider/proxy_reload.go`, `provider/proxy_trim.go`, `provider/resource_pressure.go`, `provider/proxy_state.go`, `provider/proxy_earnings_store.go`, `provider/proxy_slow_retry.go`, `provider/proxy_url.go`, `provider/proxy_url_source.go`, `provider/oom_cap.go`, `provider/baseline.go`, `provider/main.go`, `provider/control_socket.go`, `net.go`, `proxy_health.go`, `message_pool_summary.go`, `transfer_contract_manager.go`, `protocol/transfer.proto`, `stun_probe.go`, `stun_tally.go`, `scripts/Provider_Install_Linux.sh`, `internal/urnettools/release.go`, `internal/urnettools/update.go`, `internal/urnettools/cobra.go`, `internal/urnettools/restore_delegate.go`, `internal/urnettools/proxy.go`, `.github/workflows/tool-functional-smoke.yml`, `docs/Monitoring.md`, `docs/urnet-tools-go.md`.

### Added

- **A STUN success aggregate in the log** (PR #153): a raw STUN binding probe per endpoint over IPv4 and IPv6, grouped by provider and aggregated as one line on an adaptive 1 or 5 minute interval, retained with the important logs. `stun.cloudflare.com` joins the ICE-gather endpoints. Probes stop on provider shutdown. Log only; no NAT or ICE behaviour changed.
- **ReportId on the close contract** (PR #154): each logical close report carries a random 16-byte identifier. It is a backward and forward compatible proto3 optional field, so an older backend ignores it, and it gives the backend a durable dedup identity for retries and out-of-band reports. No client decodes it.
- **The `set help` key list is complete** (PR #166): the `set` long text hardcoded a seven-key list that had already gone stale, and `set help` omitted the whole h3 and datagram family plus `baseline`, `proxy-audit` and `metrics-listen`. Five rows were added across PR #162 and PR #166 with value domain, default and effect, the stale list is gone, and the bare `set` listing now iterates every documented key this fork accepts. `h3-datagram-send` is supported by the CLI and the control socket, with a canonical key, a value validator and a live apply case, but PR #166 omitted it from `set help` and from the bare `set` listing.

### Changed

- **Proxy identity is the address plus the user, not the bare address** (PR #130): a shared gateway serves several accounts at one host and port, and the provider treated the bare address as the identity, so two accounts collided into one entry and flipped which one won on every reload. That looked like a perpetual credential change and rotated forever. `ProxySettings.Key()` is now the address, or the address plus the user for a shared-gateway proxy, with the password excluded so a password change stays the same identity. The health and bandwidth registry, the persisted state, earnings, slow-retry stores, the reload engine, the reaper, history pruning and the parked set all use the key; legacy bare-address entries migrate to it; address stays the dial target everywhere.
- **Trim and pool-shed rank by billable earnings, not total bytes** (PR #150, #151): total bytes include the platform's non-billable traffic, about seventeen times the billable figure on a measured box, so a proxy that moved a lot of non-billable traffic and earned nothing ranked as a protected earner. The ranking now takes the larger of this run's billable bytes and the decayed earnings score, including a proxy that is still launching and has no bandwidth record yet.
- **Log emoji markers standardized** (PR #152): a log-only pass over the operator-facing provider lines. No behaviour change.

### Fixed

- **Proxy credential rotation was perpetual for credentialed proxies** (PR #129): the recorded auth baseline shared a pointer with the live proxy settings, which the runtime mutates during its own auth flow, so the baseline drifted milliseconds after launch and every reload saw a change. The baseline is now a deep copy, and a real credential change still rotates exactly once.
- **The marker, cache, GOGC, baseline and trim fixes** (PR #145, #158): the OOM start marker is written in every mode and carries a random `start_id` so a HotSwap parent cannot overwrite its candidate's marker; a no-op update self-heals a missing `Type=` on the systemd unit; an unparseable `proxy_url.json` is moved aside to `proxy_url.json.corrupt` instead of skipping every merge cycle, and `proxy remove` on a file proxy applies again; the GC governor adopts the current GOGC while it is not tightening and never overrides an explicit `URNETWORK_BASELINE_GOGC`; the baseline start row records the version being replaced and the state reason; the URL launch line goes through the reload's deferred writer; and the trim applied line is written durably only when the cap changes or proxies are shed.
- **The pool summary under-reported a slow steady leak and underflowed on a rollback** (PR #160): the sustained-growth gate applied the whole-window floor to a half window, which doubled the rate a leak had to reach, and a counter rollback underflowed the `uint64` interval into `0% reuse over 18 quintillion takes` forever. The gate now requires half the floor, and the interval re-seeds on a rollback.
- **The Linux installer could download from the wrong fork** (PR #146): `do_install` carried a second copy of its whole body, so after a successful first pass the stale copy looked up the latest tag on the 3.23-fix repo and its mirror, and a fresh install could end with "Failed to download from both primary and mirror". The duplicate is removed, and the test harness pins the release lookup appearing once.
- **`urnet-tools` updates resolved 3.23-fix tags** (PR #147): the release API and download URLs were hardcoded to `full-bars/urnetwork-3.23-fix`, so the update timer could replace the meso provider with a 3.23-fix build and `--tag v...-meso` returned 404. Every URL now goes through one release repo constant set to `full-bars/meso-miner`.

### Tests and Docs

- **Test helpers shared, smoke runs serialized and docs staged** (PR #128, #132, #148, #149, #161): the untagged TTL tests move their TLS helpers to an untagged file so `GOOS=windows go vet .` type-checks; the smoke workflow's concurrency group becomes repo-wide so six open PRs cannot trip the shared account's sign-in limit; the capacity, dialer, baseline and memory work is documented; and the content-filtering blocklist is refreshed from upstream twice.

**Status**: merged on `main`, unreleased.

---

## 171. Combined TCP-Segment + TLS-Record Fragmentation Dialer (PR #183)

Parity port of the `fragment+segment` dialer from `full-bars/urnetwork-3.23-fix` (PR #792; upstream `urnetwork/connect` commit `3fd67304`). `net_resilient.go` and `net_http.go` are sha256-identical to the 3.23-fix port; the combined test file matches it except the build-tag split below, which follows each repo's own test conventions.

- **The combined fragmentation dialer** (PR #183): the new `fragment+segment` dialer (priority 50, minimumWeight 0.25) cuts every fragmented ClientHello record a second time, across two TCP segments at an interior byte, so a reassembling middlebox that defeats either single method cannot stitch the hello (FOCI 2025). No raw sockets needed, so it works where the ttl technique cannot (non-root Android, iOS network extension, non-Linux). It registers beside the other resilient dialers behind `ExposeServerHostNames && ExposeServerIps`, fails closed exactly like the fragment path, and changes no existing dialer's behavior. The smart dialer picks it up generically.
- **Direct connections only**: the dialer is not registered on proxied instances (`settings.ProxySettings != nil`), because behind a SOCKS proxy the proxy re-segments and the mode equals plain `fragment` while costing an extra dial per reconnect round. The segment cut is best effort on a direct socket too. Tests `TestClientStrategyDialersWithProxy` and `TestClientStrategyDialersDirect` pin the registered set.
- **Windows test coverage kept** (PR #183): unlike 3.23-fix, whose whole resilient test suite is `//go:build unix`, the combined tests here are split so the pure userspace tests stay untagged for windows CI (matching a270e78d) and only the socket-option checks carry the unix tag. `LOG_REFERENCE.md` documents the new strategy tag.

**Status**: merged on `main`, unreleased.

---

## 172. Claim Authenticates With a Client Token, Renewal Keeps the Identity (PR #190)

**Purpose**: The platform looks a payout claim up by the client in the token. A network token carries no client, so `provider claim` could only ever read an epoch with no provider artifact. Separately, a stored client token whose renewal failed for a transient reason was replaced by a brand new client, abandoning the old client id and its history.

**Files Modified**: `provider/main.go`, `provider/sn.go`, `provider/client_jwt_store.go`, `api_verify.go`, `docs/Bittensor-Operations.md`

**Files Added**: `provider/claim_credential.go`, `provider/claim_credential_test.go`, `api_sn_claim_result_test.go`, `api_sn_pool_claim_url_test.go`

**Change**:
- `provider claim` takes exactly one of `--store-client=<key>`, `--provider-jwt=<path>` or `--legacy-coldkey=<ss58>` (network token plus a `legacy_coldkey` query parameter, only for an epoch with no provider artifact). With none it refuses. A token with no client id and an expired token are refused locally. Tokens and proxy keys are never printed.
- `SnPoolClaimResult` carries the server's `error` object. The server answers a refused claim as HTTP 200 with that object and no claim fields, so without the field the message was dropped.
- `renewClientJWT` marks a renewal that failed without a platform verdict as `renewalTransientError`: a transport error, a 5xx, a 408, a 429 or a cancelled context. `provideAuth` keeps the identity at both fall-through sites and returns the error for the caller's backoff. A definite answer (`Client does not exist.`, a mismatched client id, a permanent 4xx) still mints a fresh client. The status is read from the `<code> <text>: <body>` prefix that `httpErrorFromResponse` puts on every non-200 answer.

**How to Identify in New Upstream**:
- `provider/claim_credential.go` (`resolveClaimCredential`) and the `legacy_coldkey` handling in `api_verify.go`
- `renewalTransientError`, `isRenewalTransient` and `renewalHTTPRefusal` in `provider/main.go`

**Status**: ported from 3.23-fix PR #802. `sn` carries only the renewal half; its claim still authenticates with the network token.

---

## 173. The Unsigned Network Wallet Request Is Refused Unless Allowed (PR #192)

**Purpose**: The platform is moving wallet binding to a signed consent (one coldkey signature delegated to a hotkey). Whether it still accepts the unsigned `POST /sn/wallet` is a server-side policy this binary cannot see, so the request is no longer sent by default.

**Files Modified**: `provider/main.go`, `provider/sn.go`, `docs/Bittensor-Operations.md`

**Files Added**: `provider/legacy_wallet_gate_test.go`

**Change**:
- `legacyNetworkWalletGate` is called from `provider wallet set` (exit 1 on refusal) and `provide --wallet` (prints the refusal and keeps providing). `--legacy-network-wallet` sends the unsigned request anyway.
- The signed flow is deliberately not linked into this binary. It needs the `sn` build's `crv4` package, which requires a patched Substrate client, and it would put hotkey seed handling on every fleet node. It is a one-time action per network.

**How to Identify in New Upstream**: `legacyNetworkWalletGate` in `provider/sn.go` and its two call sites.

**Status**: ported from 3.23-fix PR #804. Not applicable to `sn`, which ships the signed flow.

---

## 174. A Container Can Opt In to the Exit 75 Restart (PR #191)

**Purpose**: The thrash watchdog's self-restart exits with status 75 and was allowed only under systemd, so in a container it always declined. A container may now opt in, safely.

**Files Modified**: `provider/thrash_watchdog.go`, `docker/scripts/start_stable.sh`, `docker/scripts/start_nightly.sh`, `docker/scripts/start_jwt.sh`, `docker/scripts/pelican_panel.sh`, `docker/scripts/test_update_verify.sh`, `.github/workflows/build.yml`, `docs/Configuration.md`

**Files Added**: `docker/scripts/test_exit75_restart.sh`

**Change**:
- `thrashSupervisorKind` is the one decision used by both the exit gate and the critical-state log line. systemd (`INVOCATION_ID` or `NOTIFY_SOCKET`) restarts on 75. A container (`/.dockerenv` or `URNETWORK_CONTAINER=1`) also restarts on 75, with no opt-in: its start script treats 75 as a planned restart.
- Before exiting in a container the watchdog proves the state directory holding `thrash_cap.json` can be written and read back, otherwise the escalation is refused as `persist-failed`. The probe runs in a goroutine bounded by `thrashPersistTimeout`.
- The start scripts treat exit 75 as a planned restart (5 second sleep, failure counter and JWT untouched). `start_update.sh` and the JWT-mode function of `pelican_panel.sh` have no restart loop and are untouched.

**How to Identify in New Upstream**: `thrashSupervisorKind` and `thrashCapDirWritableBounded` in `provider/thrash_watchdog.go`; the `-eq 75` block in each start script.

**Status**: ported from 3.23-fix PR #803, also on `sn`. The container opt-in (`URNETWORK_EXIT75_OK`) was removed again: a container counts as a supervisor on its own, and self-heal is the one switch.

---

## 175. urnet-tools Runs Natively on Windows and Follows Rotated Logs (PR #185)

**Purpose**: `urnet-tools` shelled out to Unix tools on Windows (`tail`, `sudo`) and a clean Windows profile could not start the provider.

**Files Modified**: `internal/urnettools/legacy_cmds.go`, `internal/urnettools/lifecycle_start_windows.go`, `internal/urnettools/proxy.go`, `internal/urnettools/restart_escalation.go`, `internal/urnettools/select_multi.go`

**Files Added**: `internal/urnettools/log_stream.go`, `internal/urnettools/log_follow_open_unix.go`, `internal/urnettools/log_follow_open_windows.go`, and tests for each

**Change**:
- `streamLogFile` prints the last lines and then follows. It is the log view on Windows and the fallback wherever `tail` is missing. It reads from exactly where the tail stopped, so no line is skipped, and each line appears once.
- On Windows the log is opened with `FILE_SHARE_DELETE` through `syscall.CreateFile`, so a rotation, a clear or an update is not blocked. Paths longer than `MAX_PATH` get the `\\?\` prefix, which `CreateFile` does not add the way `os.Open` does.
- If the path starts naming a different file, the follower drains the old one and follows the new one from its start. A truncated log restarts from its start. A tail window that starts exactly on a line boundary keeps its first line.
- `homeForUser` resolves the account home from the account database (`os/user`, then `getent`) before `$HOME`, which is only the last resort for the invoking user. The state directory is created before the provider is launched on Windows, and the sudo checks are skipped there.

**How to Identify in New Upstream**: `internal/urnettools/log_stream.go` and `openFollowFile`.

**Status**: ported from 3.23-fix PR #795, also on `sn`. The two follow-up fixes (tail window, long paths) are on the `port/windows-log-follow-leftovers` branch. A live `urnet-tools proxy health` run against a Windows provider has not been done.

---

## 176. v34 Parity Port (PR #231, with #222, #223, #224, #228, #229, #230)

**Purpose**: Close engine parity with the modern 33.1/34 connect line. Upstream's modern transport was never a drop-in module — file-by-file copying kept pulling in the next layer — so it landed as a three-way merge of `release/34.0` into the meso line at the shared merge-base, with the Go side taken from 3.23-fix and meso's branding, docs, workflows and scripts preserved. meso now runs the same connect generation as 3.23-fix 34, and the provider batch that had been sitting on the mirror branches (`h3 auto`, the network refresh, the Docker entrypoint consolidation) comes with it. The engine slices were mirrored as their own PRs first (#222, #223, #228, #229, #230), together with the 33.1 provider batch (#224), so each is reviewable on its own and the merge carries them unchanged.

**Files Added**: `transport_family.go`, `transport_family_stats.go`, `transport_sessions.go`, `transport_authorization.go`, `transport_credential_refusal.go`, `transport_h1plus.go`, `transport_h1_progress.go`, `transport_h1_stats.go`, `stream_metrics.go`, `platform_transport_budget.go`, `egress_dial.go`, `egress_darwin.go`, `egress_resolver_linux.go`, `egress_resolver_windows.go`, `egress_resolver_other.go`, `framed_message_conn.go`, `http_upgrade.go`, `http_upgrade_close.go`, `http_upgrade_error.go`, `message_framer_xl.go`, `net_dial_udp_candidates.go`, `net_doh_family_leaf.go`, `net_http_doh_control.go`, `net_http_internal_doh.go`, `control_family.go`, `control_family_dial.go`, `ice_resolve_net.go`, `routing_class.go`, `routing_classifier_light.go`, `ip_udp_socket_poller.go`, `ip_udp_socket_poller_epoll.go`, `ip_udp_socket_poller_kqueue.go`, `ip_udp_socket_poller_unsupported.go`, `provider/family_transport.go`, `provider/h3_auto.go`, `provider/h3_mode.go`, `provider/h3_mode_apply.go`, `provider/h3_direct_default.go`, `provider/h3_packet_conn.go`, `provider/h3_proxy_set.go`, `provider/network_refresh.go`, `provider/proxy_udp_check.go`, `provider/socks5_udp.go`, `provider/proxy_target_family.go`, the claim-daemon, fleet and hotkey batch (`provider/claim_daemon.go`, `provider/claim_v2_daemon.go`, `provider/claim_*.go`, `provider/fleet*.go`, `provider/bt_*.go`, `provider/hotkey_wallet.go`), `docker/scripts/provider_common.sh`, `docker/scripts/provider_env.sh`, `docker/scripts/jwt_verify.sh`, and the operator pages `docs/Dual-Stack.md`, `docs/H3-Auto.md`, `docs/Bittensor-Claim-Daemons.md`, `docs/Bittensor-Fleet.md`, `docs/Bittensor-Hotkey-Delegation.md`, `docs/Multi-Operator.md`, `docs/design/self-healing-supervisor.md`.

**Files Modified**: `transport.go`, `message_framer.go`, `net_http.go`, `net_http_doh.go`, `net_http_doh_regional.go`, `net_extender.go`, `ip.go`, `transfer.go`, `transfer_queue.go`, `transfer_memory_budget.go`, `provider/main.go`, `provider/control_state.go`, `provider/control_socket.go`, `provider/proxy_reload.go`, `provider/network.go`, `provider/network_cmd.go`, `provider/node_internals.go`, `provider/metrics_provider.go`, `provider/thrash_watchdog.go`, `provider/liveness_watchdog.go`, `provider/loop_supervisor.go`, `provider/sn.go`, `provider/sn_fleet.go`, `internal/urnettools/control_client.go`, `internal/urnettools/restore_delegate.go`, `internal/urnettools/provider.go`, `internal/urnettools/internals.go`, `docker/scripts/entrypoint.sh`, `docker/scripts/start_stable.sh`, `docker/scripts/start_nightly.sh`, `docker/scripts/start_jwt.sh`, `docker/scripts/pelican_panel.sh`, `Dockerfile`, `LOG_REFERENCE.md`, `docs/Configuration.md`, `docs/Monitoring.md`, `docs/Installation.md`, `docs/urnet-tools-go.md`, `go.mod`, `go.sum`.

**Change**:
- **The merge itself (PR #231)**: a three-way merge of `release/34.0` at the shared merge-base, keeping the meso side's branding, docs, workflows and scripts and taking the Go side from 3.23-fix. The merged tree needs the `third_party` module replacements and the image now copies them, so a build script that only grades the root module fails until it accounts for them. Go 1.27.2 builds the result.
- **`transport_family.go` — family-pinned platform transports**: the group runs a v4 pin, a v6 pin and a family-agnostic standby for the direct identity. The standby dials only after a delay with neither pin connected and stands down as soon as one connects. A pin dials its own family url, resolves only the matching record type, uses direct dialers only, declares its family in the auth header or frame, never feeds the process-wide backend-degraded gate, is held rather than spun when the device has no path of its family, and obeys a contradicting `Force` by idling. `transport_family_stats.go` and `stream_metrics.go` add the operator accounting: per-family attempts, connects, failures, drops by close cause, session lifetimes, pinned-down and standby timers, plus stream-sequence counts, lifetimes, open-request outcomes, control frames and client TLS handshakes.
- **Dual stack for the direct native identity** (`provider/family_transport.go`, `ip_version`): the group is built once per identity launch when the identity is native, has no proxy settings, both family platform urls exist and the connect host is the one whose `-v4` and `-v6` names were verified live. A proxied identity never gets it, because a pinned transport dials from the host and would bypass the proxy. The launcher logs `[ipv6] direct identity platform transports: dualstack group` or `legacy single (reason=...)`, and the state reporter logs the `v4=... v6=... standby=... active=...` tuple only when it changes. `SetStack` re-pins the running group live, breaking before making, and the transport budget is sized at launch for the stack's transport count and does not resize live. A host with no usable global IPv6 still builds the group and parks the v6 pin, waking it on a network change.
- **H1+ framing** (`transport_h1plus.go`, `http_upgrade.go`, `framed_message_conn.go`, `message_framer_xl.go`, `h1_plus`): an H1 connection can upgrade to a framed custom carrier that keeps H1's lanes, limits and batching but encodes ready payloads once through the shared framer. It falls back to a plain websocket on any failure, is on by default, `urnet-tools set h1-plus off` turns it off, and `[h1plus] last 10m:` summarizes how every H1 dial ended.
- **Transport sessions and authorization** (`transport_sessions.go`, `transport_authorization.go`, `transport_credential_refusal.go`): a platform transport session gets a lifetime and a close cause, so "why did this connection end" is a metric instead of a log hunt; authorization and a credential-refusal hold park a refused credential instead of re-dialing into the same refusal. Transfer-side ownership arrives with the same merge: attempts are owned, budget reservations are released by their owners on every path, and retained-byte accounting is shared.
- **The control-plane family policy and the family-aware dial (PR #222)**: `control_family.go` steers the provider's own control-plane dials — the api https client, the platform websocket and the h3/quic name path — and leaves the tunnelled data plane alone, since that carries both families and picks an exit by the packet's own version. The policy is `Auto` in every shipped configuration (nothing sets `Force4` or `Force6`), so the live part is the demotion ledger: a connect-then-handshake-timeout demotes that family for 5 minutes, doubling to a 6-hour cap, cleared on any network change, refused when the other family is not usable on this device, and never recorded for a proxied dial. `control_family_dial.go` retries that failure once over the other family, which is the case Happy Eyeballs cannot see because it races only the TCP handshake. Both halves only narrow a name dial; a dial to an IP literal is left alone.
- **Egress, route manager and platform transport budget (PR #223)**: `egress_dial.go` closes the name-resolution half of self-capture — a control dial to a hostname resolves through an in-process resolver whose queries ride egress-bound sockets, so a provider that pins its sockets to the physical interface does not deadlock behind the tunnel it is building. It is inert unless a platform supplies an egress resolver; Windows supplies one whose dial hook is inert until an egress interface is set, Linux preserves the live system resolver and refreshes only a server made stale by a resolv.conf transition, and other platforms keep the resolver they had. `egress_darwin.go` adds macOS interface pinning. `platform_transport_budget.go` adds the aggregate budget the transport group admits against, with exact claim accounting, background priority for pinned transports and a make-before-break pairing so a policy migration cannot put two full working sets on the wire. The route-manager change in this PR is a test seam only: an exactly published route-state generation that integration tests use as a barrier, with no production observer installed.
- **The 33.1 provider batch (PR #224)**: `provider/h3_auto.go` adds `h3 auto`, which sizes the set of proxies that get the fallback transports from the effective memory limit and the existing pressure signal (one slot per 64 MiB, floor 2 GiB, ceiling 64, shed at 0.75 smoothed memory pressure, held between 0.30 and 0.50, grown 4 at a time below 0.30) and logs `[h3] auto:` only when the ranked set changes. `provider/h3_mode.go` and `h3_mode_apply.go` turn the `h3` key into a set of modes (`off`, `direct`, `on`, a positive count, `all`, `auto`); counts and `all` give proxies the fallback transports through their own SOCKS5 UDP relay, never from the host. `provider/proxy_udp_check.go` proves a proxy's UDP relay works and, where it can be learned, that the UDP exit address matches the TCP exit, before H3 is used through it; `provider/socks5_udp.go` is the relay. `provider/h3_direct_default.go` makes a node whose proxy resolution settles direct-only resolve `h3` to on, and `h3_datagram` / `h3_datagram_send` default on everywhere; an explicit key wins and clearing a key returns to the new default. `provider/network_refresh.go` renews the network JWT at `POST /auth/network-refresh` in one call, keeping the token's create time, roles, principal and guest mode, falling back to the legacy code-create/code-login flow only for a server that predates the route or refuses the request; a 401 is terminal. `entrypoint.sh`, `provider_common.sh` and `provider_env.sh` now own the shared startup logic and `start_stable.sh`, `start_nightly.sh` and `start_jwt.sh` are thin wrappers that select a mode and a binary flavour, with the invocation, the `BUILD` values and the volume layout unchanged and the Pelican gate read from the shared script.
- **ICE resolution and the light routing classifier (PR #228)**: `ice_resolve_net.go` binds native WebRTC address resolution to the peer generation's context, so a STUN or TURN hostname lookup is cancelled the moment that generation is retired instead of sitting parked on a socket read while `PeerConnection.Close` joins the ICE gatherer. `routing_class.go` and `routing_classifier_light.go` add the latency, throughput and bulk vocabulary plus a light classifier. It is inert: no consumer is installed and the newer generation's scoring and placement paths are not ported, so classification changes nothing about placement until something reads it.
- **The shared UDP socket lifecycle (PR #229)**: `ip_udp_socket_poller.go` with the `epoll`, `kqueue` and `unsupported` backends replaces one blocking reader, one send loop and one idle timer per UDP flow with a small fixed set of readiness workers per family. A flow is permanently assigned to one shard, so it keeps a single drain producer and its datagrams keep arrival order, and a bounded delivery queue drained by a second worker keeps a slow receive callback off the descriptor drain. It is inert: the poller is only built when `SocketReadShardCount` is set and no shipped setting sets it, and every platform without a backend keeps the established per-flow reader. The port documents the tradeoff to measure before anyone enables it — the blocking enqueue runs on the shard's single drain loop, so one slow callback couples every flow hashed to that shard.
- **The transfer memory budget core (PR #230)**: `transfer_memory_budget.go` gains a byte budget that transfer queues share across sequences, so aggregate queue memory stays flat as peers grow while a single fast peer can still borrow a deep queue. A queue keeps a guaranteed floor it never borrows against, reserves only the bytes above it and releases on every removal path, and a parented budget composes every admitted byte through its ancestors under one admission lock for the tree. It is inert on this release: `SendBufferSettings.ResendQueueBudget` and `ReceiveBufferSettings.ReceiveQueueBudget` are honored where they are set and the defaults set neither.
- **DoH internals and progressive UDP dial candidates**: `net_http_doh_control.go`, `net_doh_family_leaf.go` and `net_http_internal_doh.go` are the name half of the same generation — a protected name resolves through the in-process resolver — and `net_dial_udp_candidates.go` lets a UDP dial consume the first usable address while the other family's query is still running instead of waiting for both.
- **New provider commands**: `provider claim-daemon`, `provider claim-daemon-v2`, `provider fleet` (`manifest`, `register`, `publish`, `bind`, `sign`, `status`, `revoke`) and the wallet hotkey upkeep commands (`provider wallet hotkey challenge|set|status`), with `docs/Bittensor-Claim-Daemons.md`, `docs/Bittensor-Fleet.md`, `docs/Bittensor-Hotkey-Delegation.md` and `docs/Multi-Operator.md`. They are subcommands only: nothing runs unless an operator invokes one.
- **New control keys**: `ip_version` (`dual`, `ipv4`, `ipv6`, `legacy`) and `h1_plus` join the `h3` mode set, with `urnet-tools set ip-version` / `set h1-plus` aliases wired through `internal/urnettools/control_client.go` (canonical key, value validator, live apply) and restored across a hot swap by `restore_delegate.go`.

**Impact**: A native, unproxied provider on the verified connect host now builds a dual-stack transport group and logs it at launch; a box without global IPv6 parks the v6 pin and stays on IPv4, and `urnet-tools set ip-version legacy` returns that identity to the single transport. H1+ is on by default with a silent fallback to a plain websocket. A node that settles direct-only starts H3 without setting anything, and any box already running H3 now offers and sends DATAGRAM unless a key says otherwise. Control-plane dials gain a bounded, self-clearing family demotion that has no operator switch on this release. The shared UDP poller, the transfer queue budget and the light classifier are inert: no shipped configuration reaches them. The new provider commands are dormant unless invoked. Rollback is the usual binary swap, which also drops the dual-stack group and the H1+ carrier because the older binary never asks for them.

**How to Identify in New Upstream**: `transport_family.go` (`PlatformTransportState`, `FamilyPlatformTransportGroup`, `FamilyStackMode`), `provider/family_transport.go` (`applyIpVersion`, the dualstack decision, `group.SetStack`), `control_family.go` (`IpFamilyPolicy`, `SetControlIpFamilyPolicy`, `ControlFamilyStatus`), `platform_transport_budget.go`, `provider/h3_auto.go`, `provider/network_refresh.go`, `ice_resolve_net.go` and `ip_udp_socket_poller.go`.

**Status**: merged on `main`, unreleased.

---

## 177. v34.1 Review Follow-Ups (parity merge follow-up commits)

**Purpose**: Apply the same review follow-ups the fork shipped in `v3.23.0-fix.34.1` on top of the parity merge. Four commits, seven items: one changes the plain-DNS fallback, one closes a pool-accounting bug in the still-inert UDP poller, one fixes a field default no production caller reads, one makes a network-refresh 401 terminal, one is comment only, one is test only, and one is a shell exit-status fix.

**Files Modified**: `net_http_doh.go`, `provider/network_refresh.go`, `transfer.go`, `ip.go`, `ip_udp_socket_poller.go`, `egress_windows.go` (comment only), `docker/scripts/provider_common.sh`. Tests extended: `net_http_doh_dualstack_test.go`, `provider/network_refresh_test.go`, `transfer_pack_handoff_test.go`, `ip_udp_socket_poller_test.go`.

**Files Added**: `egress_dial_sites_test.go`.

**Change**:
1. **The plain-DNS resolver rotates per lookup, not per process**: when DoH has no answer the resolver falls back to the configured plain-DNS servers and rotates one entry per resolver attempt. That counter was shared by the whole cache and advanced once per attempt, so a concurrent lookup could move it between another lookup's two attempts and both could land on the same address family; on a node that lacks that family each such lookup then pays a wasted or timed-out attempt. Each lookup now seeds its own attempt counter from the shared one, and the shared counter advances once per lookup instead of once per attempt. Lookups still spread across the configured servers, and the attempts of one lookup walk consecutive entries. DoH stays primary, so only the plain-DNS fallback changes.
2. **The UDP shared-socket poller returns the rest of the batch when a drain is canceled**: a batch read from one socket holds one pooled buffer per fragment of an oversized datagram, and a canceled drain used to return only the packet it refused, leaving the rest of the slice counted as taken. It returns the remainder now. The poller stays inert, because nothing sets `SocketReadShardCount`.
3. **The reliable handoff timeout default is 0, not -1** (inert): `DefaultReceiveBufferSettings().ReliablePackHandoffTimeout` was -1, which reads as an unbounded wait, in a field no production caller reads. The default is 0 and the comment states the field is carried for a later wiring decision with no effect yet. Nothing about a running box changes.
4. **A network-refresh 401 is terminal and no longer falls back to code-create**: the legacy call would present the same dead token and fail the same way, so the refresh ends with an error, the current JWT stays in place and the next hourly pass retries. A 403 and the other 4xx refusals except 408, 425 and 429 still fall back; 408, 425, 429, a 5xx and a transport error stay errors. This ships together with the route itself, so meso never has a release in which a 401 retries the legacy flow.
5. **Windows egress fail-closed behaviour is documented** (`egress_windows.go`, comment only): a host with a v4 egress index and `index6 == 0` fails dials of IPv6 destinations, because the only attempted option is the v4 one and an `AF_INET6` socket rejects it. That is intentional, and no code path changes.
6. **The normal strategy dial is pinned to the same egress control** (`egress_dial_sites_test.go`, test only): dropping `NetDialer`'s `Control` field now fails the build.
7. **Docker public-IP detection no longer masks curl's exit status** (`docker/scripts/provider_common.sh`, exit status only): the declaration and the assignment are separate, so the exit status the script can see is curl's. The detected address and the log line are unchanged.

**Impact**: A running box sees only items 1, 4 and 7. Item 1 changes which plain-DNS server a single lookup tries, item 4 changes the outcome of a dead network token from a doomed legacy flow to a recorded failure, and item 7 changes nothing observable. Item 2 is a real fix in a component no shipped setting enables. Items 3, 5 and 6 change no behaviour at all — a field default nothing reads, a comment, and a test.

**How to Identify in New Upstream**: `remoteDnsNext` / `localDnsNext` and the per-lookup attempt seed in `net_http_doh.go`, the 401 branch in `provider/network_refresh.go`, `ReliablePackHandoffTimeout` in `transfer.go`, and `returnQueued` / `drainReady` in `ip_udp_socket_poller.go`.

**Status**: merged on `main`, unreleased.

## 178. v2026.10.21: Counter Persistence, Go 1.27.3, Hub Report Removal and Installer Dependencies

**Purpose**: Keep the cumulative `urnet_*_total` counters across a restart, ship the compromised-certificate block in the build, remove the code that fed the retired fleet hub, and let the Linux installer cope with a minimal host.

**Files Modified**: `proxy_health.go`, `metrics_prometheus.go`, `net_http_doh.go`, `ip_security_cfaa_block.go`, `provider/hotswap.go`, `provider/loop_supervisor.go`, `provider/metrics_provider.go`, `provider/lifetime_metrics.go`, `provider/proxy_health_log.go`, `provider/control_socket.go`, `provider/control_state.go`, `internal/urnettools/cli.go`, `internal/urnettools/cobra.go`, `internal/urnettools/cli_docker.go`, `internal/urnettools/cobra_docker.go`, `internal/urnettools/control_client.go`, `internal/urnettools/restore_delegate.go`, `docker/scripts/urnet-tools.sh`, `go.mod`, `Dockerfile`, `monitoring/grafana/dashboards/urnetwork-providers.json`, the workflows, plus tests.

**Files Added**: `metrics_persist.go`, `provider/metrics_persist.go`, `provider/proxy_delta.go`, `provider/node_name.go`, `provider/test_ca_test.go` (renamed from `provider/bandwidth_reporter_ca_test.go`), `.github/scripts/test_vt_scan.py`.

**Files Removed**: `provider/bandwidth_reporter.go` and its tests.

**Change**:
- **Cumulative counters survive a restart**: the totals behind `/metrics` are stored in `~/.urnetwork/metrics_counters.json`, written every 45 seconds and on a clean shutdown, and added back before the listener serves. `urnet_process_start_time_seconds` is new and the shipped dashboards gate their rate panels for one window after it changes. A crash or hard kill loses at most the counts since the last write.
- **HotSwap flushes the counters at both exits** (`provider/hotswap.go`): the old process writes its final totals at the end of its drain, and also when the candidate dies during the drain. The new process catches up at takeover and again after the drain window.
- **`urnet_doh_failures_total` stops resetting on every scrape** (`net_http_doh.go`, `provider/metrics_provider.go`).
- **A restored total is not read as traffic** (`provider/proxy_delta.go`): per-proxy rate and profit deltas skip a key's first sample.
- **The build is Go 1.27.3** (`go.mod`, `Dockerfile`, the workflows) for `CVE-2026-111943`: only a binary built with it carries the block on the eight compromised eMudhra intermediates.
- **The hub report code is removed**: `urnet-tools report`, `urnet-docker report`, the `report-url` and `report-interval` settings and `URNETWORK_REPORT_URL`, `URNETWORK_REPORT_INTERVAL` and `URNETWORK_HEARTBEAT_INTERVAL` are gone. A saved `report_url` is ignored on load.
- **The Linux installer copes with a minimal host**: it installs a missing downloader or JSON parser through the package manager, with a `URNET_NO_AUTOINSTALL=1` opt-out, uses `yum` when `dnf` is absent, and keeps the root prompt off a non-interactive run.
- **CI**: the VirusTotal scan covers every artifact and reports `INCOMPLETE` when one was not scanned, and release publication waits for the installer tier.
- **CFAA blocklist refresh**: IPv4 41,425 → 41,202, IPv6 548 → 593, across two upstream syncs. Data-only.

**Impact**: operators see the counters continue across a restart, a node that updates carries the certificate block, and a script that still calls a retired report command now fails. Nothing else changes provider traffic behaviour.

---

## 179. v2026.10.22: Handshake Stage Metrics, `docker stop` Forwarding, Blocklist Sync

**Purpose**: Make the post-quantum handshake observable per stage and per curve, make `docker stop` reach the provider, and pick the stable release asset for the running platform. The window is `2ee56058` (v2026.10.20) to `469b6128` (v2026.10.22), 94 non-merge commits. The v2026.10.21 items in section 178 are not repeated.

**Files Modified** (code and scripts, subset): `pqe_tracker.go`, `transfer_encrypt.go`, `provider/metrics_provider.go`, `provider/control_socket.go`, `provider/main.go`, `docker/scripts/provider_common.sh`, `ip_security_cfaa_block.go`, `ip_blocker_block.go`, `monitoring/grafana/dashboards/urnetwork-providers.json`.

**Files Added**: `docker/scripts/test_stop_forwarding.sh`, `docker/scripts/test_login_exit_code.sh`.

**Change**:
- **The handshake is counted per stage and per curve** (PRs #259, #261): the `[pqe]` line reports attempts, completed TLS, verified identities, identity failures and a per-curve histogram. `/metrics` exports `urnet_sessions_handshake_total{stage}` and `urnet_sessions_curve_total{curve}`, and the bundled dashboard gains two panels. A superseded epoch and concurrent verifiers no longer skip or double a count (#259).
- **Lifetime session counters do not fall when a proxy exits** (PR #261): a departing manager's counts fold into a provider-wide accumulator first, so `rate()` does not read a decrease as a reset.
- **`docker stop` reaches the provider** (PR #258): a shell as PID 1 ignores SIGTERM, so Docker used to SIGKILL the container at its grace timeout. The supervisor now forwards the signal and waits for a HotSwap successor. `docker/scripts/test_stop_forwarding.sh` covers it.
- **The updater selects an asset for this platform** (PR #258): the nightly path could take another platform's tarball, and stable lookup stalled on a docs-only release. Selection now matches operating system and architecture.
- **The blocklists sync together and drift is checked** (PRs #262, #265, #235, #252): the blocker table syncs with the CFAA file, and the scheduled workflow fails on drift. The final sync carries 46,733 IPv4 and 597 IPv6 CFAA entries and 164,212 blocked hosts. Data only.

**Impact**: operators see the handshake breakdown on `/metrics`, and a `docker stop` now shuts the provider down cleanly. The blocklist refresh changes what a node blocks once it runs this build.

**How to Identify in New Upstream**: the `[pqe]` line and the `urnet_sessions_*` names in `pqe_tracker.go` and `provider/metrics_provider.go`; the signal forwarding in `docker/scripts/provider_common.sh`.

**Status**: merged on `main`, tagged `v2026.10.22-1078651310-meso`.

---

## 180. v2026.10.24: Extender Role (Unproven), Chrome ClientHello Switch, Proxy and Outage Fixes

**Purpose**: Port the v2026 extender stack and the switchable Chrome ClientHello from 3.23-fix, and fix the outage-window failures of 2026-10-23. The window is `469b6128` (v2026.10.22) to `d20d24c6` (v2026.10.24), 144 non-merge commits.

**Files Modified** (subset): `ip.go`, `ip_remote_multi_client.go`, `net_http.go`, `net_http_doh.go`, `net_tls.go`, `transport.go`, `transport_h3_quic_stats.go`, `protocol/extender.proto`, `provider/main.go`, `provider/proxy_trim.go`, `provider/lifetime_metrics.go`, `provider/smart_dialer_probe.go`, `provider/memory_headroom.go`, `provider/oom_cap.go`, `provider/resource_pressure.go`, `provider/proxy_url_source.go`, `scripts/Provider_Install_FreeBSD.sh`, `hotkeywallet/store.go`.

**Files Added** (subset): `extender/`, `extenderrole/role.go`, `provider/extender_role.go`, `net_extender*.go`, `gossip/`, `res/extender_spoof.bin`, `net_tls_hello*.go`, `provider/tls_hello.go`, `provider/thrash_exit_note.go`, `internal/durablesync/`, `internal/urnettools/proxy_trim_status.go`.

**Change**:
- **The extender stack is ported and is a work in progress, not a proven role** (PRs #289, #290): the extender v2 library, the feed and gossip layer and the pinned directory candidate come from 3.23-fix. With `URNETWORK_EXTENDER` set, the role binds carriers on the direct slot (TCP 443, QUIC 443, DNS 4053). Forwards are limited to `URNETWORK_EXTENDER_ALLOWED_HOSTS`. The role has not been verified in production and does not run on the fleet. Review fixes are in #290.
- **The Chrome ClientHello is a runtime switch, off by default** (PR #289): `urnet-tools set tls-hello on|off` applies to new connections, with `URNETWORK_TLS_HELLO` as the startup default. A persisted `off` beats the environment.
- **Smaller ported subsystems** (PR #289): the blocker gate in the packet path, lag naming, a control-result and wallet-mapping API, and four dataplane leaves.
- **Proxy trim reports its cap** (PRs #282, #284): `urnet-tools proxy trim` with no count prints the cap, its source and the held-back count.
- **Lifetime counters carry their start date** (PRs #285, #287).
- **The smart dialer is restart-required and costs nothing when off** (PR #297).
- **The disk benchmark samples by time** (PR #300): a 3 s budget up to 256 MiB, in place of a fixed 16 MiB.
- **Outage fixes** (PRs #302, #294, #298, #301, #288, #296, #291): proxied H3 charges its handshake bytes and waits on the attempt budget; the degraded reaper holds when scores tie; the memory-headroom check classifies the limit by source; OOM-cap write failures are reported; the URL-proxy warm-up hold is bounded to five minutes; a planned thrash restart writes its own marker; and the `psi_some_avg60` read targets `/proc/pressure/memory`.
- **Installer and wallet fixes** (PRs #292, #293, #295): the FreeBSD installer refuses a bad binary before replacing a working one and no longer writes through a symlinked shell rc; the Windows hotkey write tolerates a directory flush that Windows refuses.
- **CFAA and blocker tables refreshed** (PR #275): 46,733 to 47,632 IPv4 entries and 597 to 619 IPv6, blocked hosts 164,212 to 164,225. Data only.

**Impact**: operators with `smart_dialer` on must restart to apply it. Nodes with `h3` set to `all`, a count or `auto` see their proxied H3 dials wait on the shared budget. The extender and ClientHello switch change nothing unless set.

**How to Identify in New Upstream**: `extender/` and `provider/extender_role.go` for the role; `net_tls_hello_gate.go` and `provider/tls_hello.go` for the switch; `transport_h3_quic_stats.go` for the H3 accounting.

**Status**: merged on `main`, tagged `v2026.10.24-1080497440-meso`. The extender role is in progress and unproven.

---

## 181. Post-November 1 Reliability and Observability

**Purpose**: Preserve the fork's egress isolation, fair transfer admission, accurate reconnect accounting, identity persistence and operator diagnostics under load and failure.

**Files Modified**: `egress.go`, `egress_windows.go`, `transfer_memory_budget.go`, `transport.go`, `control_family_dial.go`, `framed_message_conn.go`, `provider/client_jwt_store.go`, `provider/h1plus_metrics.go`, `provider/proxy_url_source.go`, `provider/proxy_trim.go`, `provider/proxy_state.go`, `proxy_health.go`, `provider/metrics_listen.go`, `provider/control_socket.go`, `provider/main.go`.

**Change**: Windows checks the actual socket family and refuses an unpinned IPv6 socket. Capacity waiters preserve eligible FIFO order and outstanding grants, including cancellation wakeups. Locally canceled H1 dials do not feed the reconnect governor; proxy failures do not strike the platform family. JWT writes log their cause, skip unchanged bytes, count completed writes and preserve legacy entries. H1+ reports failure classes. Degraded proxy cleanup tracks persisted down time, with holds for outages and trim. Metrics disable values suppress the listener, and the proxy health line no longer duplicates its down count.

**How to Identify in New Upstream**: Look for `errEgressIpv6Unpinned`, `grantedByteCount`, `flushBatchAt`, `formatH1PlusHandshakeClasses`, `restartHeldDownClock` and `metricsDisabledByEnv`.

**Status**: merged on `main` after `v2026.11.1-1087111111-meso`; not yet tagged.

## 182. Restore Extender Bind Capability After Updates

**Purpose**: Keep an opt-in Linux extender able to bind its privileged ports after a provider binary replacement or installer rollback.

**Files Modified**: `scripts/Provider_Install_Linux.sh`, `scripts/Provider_Install_Mac.sh`, `docker/scripts/provider_common.sh`, `docker/scripts/urnet-tools.sh`, `internal/urnettools/update.go`.

**Files Added**: `internal/urnettools/update_extender.go`.

**Change**: Provider swaps attempt to restore `cap_net_bind_service` and warn if it is missing or cannot be verified. The Linux installer also reapplies it on rollback. The macOS installer wrapper separately forwards options for proxy refresh and dead-proxy removal.

**How to Identify in New Upstream**: Look for `installProviderBinary` and `extenderCapabilityPresent`, and capability restoration in the installer and container scripts.

**Status**: merged on `main` after `v2026.11.1-1087111111-meso`; not yet tagged. The extender role remains unproven.

## 183. Proxied Client UDP and Lifecycle Safety

**Purpose**: Carry a proxied identity's client UDP through its proxy, report long proxy-list operations and keep lifecycle commands from removing files while a provider may still be running.

**Files Modified**: `provider/proxy_udp_egress.go`, `provider/proxy_udp_check.go`, `provider/proxy_url_source.go`, `internal/urnettools/lifecycle_cmds.go`, `internal/urnettools/start_windows_route.go`, `internal/urnettools/restart_windows_route.go`, `internal/urnettools/uninstall_process_guard.go`, `internal/urnettools/uninstall_unix.go`, the Linux and Windows installer scripts and Docker scripts.

**Change**:
- @Ryanmello07 contributed the client UDP relay in urfoundation/meso-miner#79; the full-bars meso port is #345. A confirmed missing relay or mismatched exit refuses the flow; an unknown check permits a relay attempt without a verified exit. A refused flow never falls back to the host. IPv6 destinations are refused, and either direction being idle for 120 seconds closes the flow.
- Proxy-list downloads and probes report progress. The refresh preview uses the same desired set as the reloader (#343, #346).
- Windows lifecycle commands avoid duplicate starts and protect shared profiles. Uninstall stops the target and checks its exit before removing files on Windows and Unix (#346, #347).
- Provider swaps attempt to restore the extender bind capability. The Docker helper skips it when the bounding set blocks it (#338, #340, #346). The extender remains a work in progress and does not activate for clients.

**How to identify in new upstream**: Check `dialProxiedUdp`, `proxiedUdpFlowIdleTimeout`, `runProxyURLCleanupOnce`, `uninstall_process_guard.go` and the Windows start and restart routes. Compare the release notes and changelog for the full list.

**Status**: On main after v2026.11.1-1087111111-meso; not yet tagged.

## 184. Default-On Extender, Sysctl Port Route, Live Diagnostics and Tool-First Update (v2026.11.8 to v2026.11.9)

**Purpose**: Turn the extender on by default on the direct slot, add a system-wide Linux sysctl route for TCP 443 alongside file capabilities, capture live diagnostic bundles without restarting, upgrade `urnet-tools` before updating providers, reopen replaced RAM logs, and remove three receive-loop panics.

**Files Modified**: `provider/extender_role.go`, `provider/extender_activation.go`, `provider/extender_status.go`, `provider/diag_bundle.go`, `provider/shmlog_linux.go`, `provider/shmlog_trim.go`, `transfer.go`, `internal/urnettools/extender_cmd.go`, `internal/urnettools/extender_setup.go`, `internal/urnettools/extender_platform.go`, `internal/urnettools/extender_status.go`, `internal/urnettools/diag.go`, `internal/urnettools/update.go`, `internal/urnettools/update_extender.go`, `internal/urnettools/control_peer_linux.go`, `internal/urnettools/hotswap.go`, `scripts/Provider_Install_Linux.sh`.

**Files Added**: `internal/urnettools/update_tool_first.go`, `internal/urnettools/re_exec_unix.go`, `internal/urnettools/re_exec_windows.go`.

**Changes**:
- **Default-on extender and setup hardening** (`provider/extender_role.go`, `provider/extender_activation.go`, `internal/urnettools/extender_setup.go`, `internal/urnettools/extender_platform.go`, `internal/urnettools/extender_status.go`): the provider starts the extender on the direct slot by default (`urnet-tools extender on|off|status|setup`, `URNETWORK_EXTENDER=off`). TCP 443 is required; UDP 443 and 4053 are optional, and UDP 53 is optional and user-managed (`URNETWORK_EXTENDER_DNS53=off`). Unreachable TCP 443 holds an unactivated family for the 12-hour renewal interval. Setup inspects TCP 443 occupancy, binary capabilities and firewall rules, asks before making changes unless `--yes` or `--force` is passed, preserves existing file capabilities on Linux, plans firewalld runtime and permanent rules without reload, and keeps FreeBSD setup print-only.
- **Linux sysctl route for TCP 443** (`internal/urnettools/extender_setup.go`, `internal/urnettools/extender_platform.go`, `internal/urnettools/extender_status.go`, `internal/urnettools/update_extender.go`): Linux setup offers `net.ipv4.ip_unprivileged_port_start=443` in `/etc/sysctl.d/99-urnetwork-extender.conf`, backs up any prior drop-in as `.conf.pre-urnetwork`, applies the host-wide route once when several providers share a host, binds the inspected provider across `sudo`, reports the active route in `extender status`, and skips file-capability checks during updates when active.
- **Live diagnostic bundle capture** (`provider/diag_bundle.go`, `internal/urnettools/diag.go`): `urnet-tools diag` captures heap, goroutine, summary and 30-second CPU profiles over the owner-only control socket, requires 512 MiB of free disk space, keeps five bundles and aborts on hot swap.
- **Tool-first self-update, OpenRC read-only verify and readable fallback** (`internal/urnettools/update_tool_first.go`, `internal/urnettools/update.go`, `internal/urnettools/control_peer_linux.go`, `internal/urnettools/hotswap.go`): `urnet-tools update` installs and re-execs a newer `urnet-tools` first (`URNET_TOOLS_UPDATE_REEXEC=1`), verifies unreadable running images over the peer-verified control socket, verifies OpenRC restarts with the read-only version resolver without executing the provider binary as root, demotes `Type=notify` or `Type=notify-reload` units on rollback below the HotSwap floor, and names older `Provider_Install_Linux.sh` versions in the unit-type message.
- **RAM log reopen and receive-loop panic guards** (`provider/shmlog_linux.go`, `provider/shmlog_trim.go`, `transfer.go`): RAM and state-directory important logs reopen replaced or unlinked paths safely, `urnet-tools logs` follows trimmed RAM logs, and the client receive loop returns an error on a missing path in a sealed frame, drops a cross-lane pack and heals a stale head index instead of panicking.
- **Installer approval, rollback and failure reporting** (`scripts/Provider_Install_Linux.sh`): restart confirmation reads the terminal when piped, `-y` survives `sudo`, OpenRC tree preparation fails closed, failed systemd restarts restore the previous unit and binary, and optimizer steps track completed, skipped and failed operations.

**How to Identify in New Upstream**: Check `provider/extender_role.go`, `provider/diag_bundle.go`, `internal/urnettools/update_tool_first.go`, the sysctl route helpers in `internal/urnettools/extender_setup.go`, `provider/shmlog_linux.go`, and the receive-loop checks in `transfer.go`.

**Status**: Shipped in v2026.11.8-1093260920-meso through v2026.11.9-1094055530-meso.

---

## 185. Handshake Generation Hardening, OpenBSD Support and Go 1.27.4 (v2026.11.14-1098553100-meso)

**Purpose**: Close a handshake bug where a forged generation id could wedge a peer session, add OpenBSD provider and `urnet-tools` support, stop URL proxy source cycles cleanly on shutdown, and move the build to Go 1.27.4.

**Files modified**: `transfer.go`, `transfer_encrypt.go`, `ip_blocker_pack.go`, `cmd/blocklistgen/main.go`, `provider/proxy_url_source.go`, `provider/diag_disk_openbsd.go`, `sysmem_openbsd.go`, `internal/urnettools/discover_openbsd.go`, `internal/urnettools/discover_openbsd_parse.go`, `internal/urnettools/lifecycle_openbsd.go`, `internal/urnettools/lifecycle_openbsd_rc.go`, `internal/urnettools/openbsd_managed.go`, `internal/urnettools/jwt_read_openbsd.go`, `internal/urnettools/lifecycle_bsd_cron.go`, `internal/urnettools/lifecycle_bsd_cron_unix.go`, `scripts/Provider_Install_OpenBSD.sh`, `go.mod`, `Dockerfile`, the workflows, `.github/scripts/cfaa_format_check.sh`, `.github/scripts/cfaa_sync.sh` and `.github/scripts/cfaa_sync_notify.py`.

**Changes**:
- Take a handshake generation id from a peer only through a ClientHello, ignore foreign proofs and responses, order ids only while an attempt is in flight with a positive `TlsTimeout`, and pass the wire generation through the optimistic receive path. The handshake changes derive from upstream connect commit 9383d2d8.
- Add OpenBSD amd64 and arm64 support (`sysmem_openbsd.go`, `provider/diag_disk_openbsd.go`, `internal/urnettools/*_openbsd*.go`, `scripts/Provider_Install_OpenBSD.sh`, `.github/workflows/release.yml`): process discovery, physical memory and disk diagnostics, `rcctl` lifecycle and service identity guards, symlink-safe JWT reads, hardened BSD cron auto-updates and an OpenBSD installer.
- Stop the URL proxy source fetch and probe cycle cleanly on context cancellation without marking remaining sources failed or logging false warnings (`provider/proxy_url_source.go`).
- Build the BSD cron log path with `path.Join`.
- Build with Go 1.27.4.
- Decode lossless prefix bucket blocklist tables (`ip_blocker_pack.go`), validate Frogeye feed metadata (`cmd/blocklistgen/main.go`), and make the blocklist sync run the blocker, CFAA, Telegram and security tests against the upstream tables before it opens a PR. When they fail the sync stops and the notification lists the upstream commits to port.

**How to Identify in New Upstream**: Check `transfer_encrypt.go` (ClientHello-only peer generation id adoption), `provider/proxy_url_source.go`, and `internal/urnettools/*_openbsd*.go`.

**Limits**: The blocklist tables stay at the refresh before 2026-11-13, because upstream's tables from that day use a new format and list a Telegram call reflector that upstream's own test rejects. The sync check blocks them until upstream fixes the table and this line takes the matching decoder. The handshake fix does not include upstream's receive-sequence rejection records. The OpenBSD runtime was not verified on a real OpenBSD host.

**Status**: Shipped in v2026.11.14-1098553100-meso.

---

## 186. Per-Carrier Extender Statistics and Discovery Feed/Gossip Role

**Purpose**: Give operators per-carrier request and refusal observability across the extender's TCP and UDP listeners, and allow an extender to serve the directory feed and participate in the gossip mesh behind a runtime control key.

**Files Modified**: `extender/extender.go`, `extender/extender_conn.go`, `extender/extender_handler.go`, `extender/extender_proxy.go`, `provider/extender_role.go`, `provider/extender_activation.go`, `provider/extender_manager.go`, `provider/extender_status.go`, `provider/control_socket.go`, `provider/control_state.go`, `internal/urnettools/cli.go`, `internal/urnettools/control_client.go`, `internal/urnettools/extender_status.go`.

**Files Added**: `extender/extender_services.go`, `provider/extender_discovery.go` and their tests.

**Changes**:
- **Per-carrier request and refusal accounting** (`extender/extender.go`, `extender/extender_conn.go`, `extender/extender_handler.go`, `extender/extender_proxy.go`, `provider/extender_role.go`, `provider/extender_status.go`, `internal/urnettools/extender_status.go`): TCP and UDP connections carry a carrier label (`tcp-443`, `udp-443`, `udp-4053`, `udp-53`), and the extender counts served requests and refused requests per carrier and by refusal stage in bounded atomic counters. Rate-limited refusal logs include the carrier label, active minutes log a per-carrier summary line, `urnet-tools extender status` displays the per-carrier breakdown and refusal reasons, and `/metrics` exports `urnet_extender_carrier_requests_total` and `urnet_extender_carrier_refused_total`.
- **Extender directory feed and gossip discovery** (`extender/extender_services.go`, `provider/extender_discovery.go`, `provider/extender_role.go`, `provider/control_socket.go`, `internal/urnettools/cli.go`): the extender server can swap its directory feed and gossip handlers at runtime without restarting listeners. `urnet-tools set extender-discovery on|off` (control key `extender_discovery`, environment variable `URNETWORK_EXTENDER_DISCOVERY`, off by default) enables or disables feed serving and gossip mesh participation live and persists the setting in the control state.

**How to Identify in New Upstream**: Check `CarrierStats` and refusal stage counters in `extender/extender.go`, `extender/extender_services.go`, `provider/extender_discovery.go`, and the `urnet_extender_carrier_*` metrics in `provider/extender_role.go`.

**Status**: Shipped in v2026.11.15-1099303040-meso.

---

## 187. Managed Loopback pprof Diagnostics Listener On by Default

**Purpose**: Keep a loopback-only pprof listener available by default so a stuck or high-memory provider can be profiled without a restart, while letting operators turn it off or move its loopback address live over the control socket.

**Files Modified**: `provider/main.go`, `provider/control_socket.go`, `provider/control_state.go`, `internal/urnettools/cli.go`, `internal/urnettools/restore_delegate.go`.

**Files Added**: `provider/profile_listener.go`, `provider/pprof_control.go` and their tests.

**Changes**:
- **Default loopback listener** (`provider/profile_listener.go`, `provider/pprof_control.go`, `provider/main.go`): the provider starts a loopback-only pprof listener on `127.0.0.1:6060` by default. If the preferred port is occupied (such as during a hot swap while the outgoing process is draining), `profileListener` binds a free loopback port and moves back to the preferred port once the holder releases it.
- **Live control key** (`provider/pprof_control.go`, `provider/control_socket.go`, `internal/urnettools/cli.go`): `urnet-tools set pprof off` stops the listener and `urnet-tools set pprof <ip:port>` moves it to another loopback address live and persists the choice across restarts. Non-loopback addresses are rejected. An explicit `URNETWORK_PPROF` environment variable still takes precedence when set.

**How to Identify in New Upstream**: Check `provider/profile_listener.go`, `provider/pprof_control.go`, and the `pprof` control key in `provider/control_socket.go`.

**Status**: Shipped in v2026.11.15-1099303040-meso.

---

## 188. HotSwap RAM-Log Stderr Handoff and SIGPIPE Restart Protection

**Purpose**: Prevent a hot-swapped successor from dying with `SIGPIPE` when the draining parent exits and closes its internal RAM-log pipe, and ensure systemd restarts a provider if `SIGPIPE` ever terminates it.

**Files Modified**: `provider/hotswap_unix.go`, `provider/shmlog_linux.go`, `provider/shmlog_fallback.go`, `provider/main.go`, `internal/urnettools/update.go`, `scripts/Provider_Install_Linux.sh`.

**Files Added**: `provider/sigpipe_unix.go`, `provider/sigpipe_other.go`, `internal/urnettools/sigpipe_restart.go`, `internal/urnettools/sigpipe_status.go` and their tests.

**Changes**:
- **Original stdio passed across HotSwap** (`provider/shmlog_linux.go`, `provider/shmlog_fallback.go`, `provider/hotswap_unix.go`): when `enableRamLogs` redirects stdout and stderr into its internal trimming pipe, it duplicates the original descriptors into `SavedLogStdout` and `SavedLogStderr`. `spawnCandidate` hands those saved descriptors to the candidate instead of the parent's pipe write-end. If a candidate launched by an older binary still inherits an orphaned pipe or `/dev/null` stderr while RAM logs are enabled, startup drops the broken descriptor and redirects stderr to the RAM log file.
- **Ignore `SIGPIPE` in `provide` and restart on `SIGPIPE` in systemd** (`provider/sigpipe_unix.go`, `scripts/Provider_Install_Linux.sh`, `internal/urnettools/sigpipe_restart.go`, `internal/urnettools/sigpipe_status.go`, `internal/urnettools/update.go`): the `provide` runtime calls `signal.Ignore(syscall.SIGPIPE)`. The Linux installer writes `RestartForceExitStatus=SIGPIPE` in generated systemd units and warns when a user drop-in overrides `Restart=` or `RestartForceExitStatus=`. During `urnet-tools update`, existing systemd units are inspected and reconciled with a `sigpipe-restart.conf` drop-in when `SIGPIPE` is not already covered, without restarting the provider for the drop-in alone.

**How to Identify in New Upstream**: Check `SavedLogStdout` and `SavedLogStderr` in `provider/shmlog_linux.go` and `provider/hotswap_unix.go`, `ignoreSigpipe` in `provider/sigpipe_unix.go`, and `internal/urnettools/sigpipe_restart.go`.

**Status**: Shipped in v2026.11.15-1099303040-meso.

---

## 189. Non-Blocking Go Netpoller Wait for UDP Readiness Shards

**Purpose**: Stop UDP socket readiness shards from pinning one OS thread per shard across the lifetime of the process when epoll-based readiness shards are enabled.

**Files Modified**: `ip_udp_socket_poller_epoll.go` and `ip_udp_socket_poller_epoll_threads_test.go`.

**Changes**:
- `newUdpSocketReadPoller` wraps the epoll file descriptor in an `*os.File` registered with Go's runtime netpoller and obtains its `syscall.RawConn`.
- `waitReady` calls `epollRawConn.Read` to park the goroutine on the Go netpoller until the epoll descriptor becomes readable, and performs a non-blocking `unix.EpollWait(..., 0)` inside the callback, falling back to a direct `unix.EpollWait` only if `RawConn` is unavailable. Idle shards park as goroutines rather than holding OS threads in blocking syscalls. `SocketReadShardCount` remains 0 by default in this line.

**How to Identify in New Upstream**: Check `epollFile` and `epollRawConn.Read` in `ip_udp_socket_poller_epoll.go`.

**Status**: Shipped in v2026.11.15-1099303040-meso.

---

## 190. Trim-Held Proxy Snapshot Accounting and Updater/Service Discovery Hardening

**Purpose**: Keep trim-held proxies out of the down count in status snapshots, let `urnet-tools update` verify restarts when `cap_net_bind_service` makes `/proc/<pid>/exe` unreadable, discover `urnetwork@*.service` template instances, and preserve `doas` on OpenBSD when its config cannot be read by an unprivileged user.

**Files Modified**: `proxy_health.go`, `provider/proxy_reload.go`, `provider/node_snapshot.go`, `internal/urnettools/snapshot.go`, `internal/urnettools/snapshot_render.go`, `internal/urnettools/proxy_trim_status.go`, `internal/urnettools/update.go`, `internal/urnettools/discover.go`, `internal/urnettools/lifecycle_openbsd.go`, `internal/urnettools/lifecycle_openbsd_rc.go`.

**Files Added**: `provider/trim_held.go`, `internal/urnettools/process_start_linux.go`, `internal/urnettools/process_start_other.go` and their tests.

**Changes**:
- **Trim-held proxies excluded from down counts** (`proxy_health.go`, `provider/trim_held.go`, `provider/proxy_reload.go`, `provider/node_snapshot.go`, `internal/urnettools/snapshot_render.go`): proxies parked by trim are excluded from the down count in the health snapshot, draining proxies keep their active client count until the drain completes, and the node snapshot reports the parked count separately when non-zero.
- **Restart verification for non-dumpable provider binaries** (`internal/urnettools/update.go`, `internal/urnettools/process_start_linux.go`): when file capabilities make `/proc/<pid>/exe` unreadable (`EACCES`), `verifyRestartLanded` also accepts the Linux process start time after the binary swap, the installed binary's version stamp, and the PID change as proof that the restarted process is running the new binary.
- **Template service discovery** (`internal/urnettools/discover.go`): systemd unit discovery matches `urnetwork@*.service` template instances alongside `urnetwork.service` so `urnet-tools providers`, `status` and `update` see instance units.
- **OpenBSD `doas` fallback** (`internal/urnettools/lifecycle_openbsd.go`): `openbsdPrivilegePrefix` only falls back from `doas` to `sudo` when `/etc/doas.conf` is absent (`os.IsNotExist`), leaving other inspection errors to `doas`.

**How to Identify in New Upstream**: Check `provider/trim_held.go`, `internal/urnettools/process_start_linux.go`, `urnetwork@*.service` matching in `internal/urnettools/discover.go`, and `openbsdPrivilegePrefix` in `internal/urnettools/lifecycle_openbsd.go`.

**Status**: Shipped in v2026.11.15-1099303040-meso.

---

## 191. Bucketed Host Blocker Format and Security Precedence Test Sync

**Purpose**: Update the host blocker generator and decoder to handle the lossless prefix bucket table format, validate Frogeye host feeds, emit packed tables as single string literals, and align Telegram reflector test expectations with reputation precedence.

**Files Modified**: `ip_blocker.go`, `ip_blocker_block.go`, `ip_security_cfaa.go`, `ip_security_telegram_test.go`, `blocker/main.go`, `blocker/main_test.go`, `blocker/packed_literal_test.go`, `ip_blocker_test.go`.

**Files Added**: `blocker/frogeye.go`, `blocker/frogeye_test.go`, `blocker/packed_data_test.go`.

**Changes**:
- **Lossless prefix bucket host blocker layout** (`ip_blocker.go`, `blocker/main.go`): host fingerprints retain all 48 bits of `SHA256(pepper || hostname)`. The leading byte indexes 256 buckets via 257 monotone uint32 offsets in `blockerBlockedHostBuckets`, and `blockerBlockedHostData` stores sorted 5-byte tails. The decoder validates offset monotonicity and bounds before binary searching only the matching bucket.
- **Single string literal emissions** (`blocker/main.go`, `blocker/packed_literal_test.go`): generated tables are emitted as single string literals to keep compiler type checking linear.
- **Frogeye host feed parsing** (`blocker/frogeye.go`, `blocker/frogeye_test.go`): validates host feed metadata and records, ensuring compatibility with generated provenance records.
- **Telegram reflector reputation precedence** (`ip_security_cfaa.go`, `ip_security_telegram_test.go`): `cfaaDetector` exposes `inspectReason` for static rule attribution. Test assertions in `TestTelegramCallReflectorRanges` expect an IP reputation drop (`cfaaDrop` / `SecurityPolicyReasonCfaaDropIp`) when an address in the reflector snapshot is present on an active IP blocklist.

**How to Identify in New Upstream**: Check `containsHostHash` and `blockerBlockedHostBuckets` in `ip_blocker.go`, `packHostHashes` in `blocker/main.go`, and `TestTelegramCallReflectorRanges` in `ip_security_telegram_test.go`.

**Status**: Released in v2026.11.20-1103478850-meso.

---

## 192. Unused FP2 Client Window

Removed the unused FP2 client window and peer capability recorder. The removal covers `cfeecdf2c`, `d852c93bb`, `dd972b36e`, `2b1086951` and `2b8673021`.

This also removes exported Go API: the peer capability recorder (`PeerCapabilityRecorder`, `NewPeerCapabilityRecorder`, `ClientSettings.PeerCapabilityRecorder`), `WindowTypeLimited` and the `LimitedWindow*` methods of `RemoteUserNatMultiClient`, the IPv6 and UDP availability methods of `RemoteUserNatMultiClient`, and the address family and capability types and fields (`DestinationStats.IpFamily`, `DestinationStats.Capabilities`, `ProviderCapabilities`, `FindProvidersSelect`, `MultiClientGeneratorWithCapabilities`). A program that imports these no longer builds. Each window still starts with the effective performance profile, as it did before the FP2 port.

---

## 193. Proxy UDP Coverage

The provider checks proxy UDP support in bounded background sweeps and stores recent results across restarts. Status, `top` and metrics report UDP relay coverage for online proxies. `urnet-tools set udp-probe off` stops new sweeps at the next tick while client checks remain active. A check still running after 20 seconds is treated as unknown and allowed. The state file is written in the background at most once every two seconds during normal operation, and shutdown can request an immediate flush. Client UDP and QUIC flows through a proxy are refused when the relay is confirmed unavailable or its UDP exit address differs from the TCP exit address.

**Status**: Released in v2026.11.20-1103478850-meso.

---

## 194. Status Summary and Output Modes

The `urnet-tools status` command routes through a summary model. Default output is a one-screen health summary showing version, time-boxed cached update availability, proxy pool counts, UDP coverage, extender state, unit health with SIGPIPE restart risk detection and resource utilization. `--brief` provides script exit codes: 0 for healthy, 1 for warning, 2 for broken and 3 for unreachable. Healthy `--brief` output is empty. `--json` retains the raw snapshot. `--json-summary` emits a stable schema document (`urnet-tools-status/1`) and omits `jwt_expires` when the provider has no token. `--live` refreshes the summary in place. Update checks use a cache that does not follow symbolic links. Status honors `--pid` and reports when the extender role is unavailable or not running.

**Status**: Released in v2026.11.20-1103478850-meso.

---

## 195. Extender UDP Controls and Port 53 State

Operators can configure extender UDP 443, UDP 4053 and UDP 53 carriers independently with `urnet-tools set extender-udp443|extender-udp4053|extender-udp53 on|off`. A setting change restarts the active extender role and persists across reboots. A failed control write restores the previous carrier configuration. Extender status reports the bind state and failure reason for UDP port 53. The `urnet_extender_dns53_state` metric exposes the current state. The lower sysctl unprivileged port threshold for port 53 is supported in the platform layer but is not selectable in setup yet.

**Status**: Released in v2026.11.20-1103478850-meso.

---

## 196. Gossip Visibility

Extender discovery reports dial attempts and failures, health transitions and bounded event dumps. Peer dial failures and connection drops are tracked with atomic metrics. The health evaluation prevents cap pressure from hiding a worse gossip health state. `urnet-tools extender events` displays recent mesh, dial, reject and cap events. Anomaly event dumps are bounded and rate limited.

**Status**: Released in v2026.11.20-1103478850-meso.

---

## 197. Top Display and Container Support

The top terminal dashboard is consolidated and includes proxy health heatmap dots, a configurable fading glow track, and a UDP coverage row. Panels support mouse interaction, divider dragging and theme cycling. The `u` key switches byte and rate labels between binary and decimal units. The Docker container image includes the Go top dashboard. The Docker helper detects when top is available before launching.

**Status**: Released in v2026.11.20-1103478850-meso.

---

## 198. Linux Interface Counters

The `internal/nicstat` package reads cumulative interface receive and transmit byte counters from Linux `/proc/net/dev`. Counters can reset between snapshots without breaking rate calculations.

**Status**: Released in v2026.11.20-1103478850-meso.

---

## 199. Proxy Input and Blocklist Sync

The `proxy add` parser accepts passwords that contain an `@` sign. Backend failure counts and failure timestamps are published together as one atomic snapshot to avoid tearing across reads. The CFAA blocklist sync workflow validates generated tables and commits them directly to the main branch.

**Status**: Released in v2026.11.20-1103478850-meso.

---

## 200. Proxied Egress Isolation

**Purpose**: Keep a proxied provider's host-side sockets and addresses out of its network traffic.

**Files Modified**: `ip.go`, `ip_icmp.go`, `net_http.go`, `transfer_stream_manager.go`, `transport.go`, `transport_p2p_webrtc.go` and `provider/main.go`.

**Files Added**: `transport_egress_proxy.go`, `provider/proxy_peer_egress.go` and their tests.

**Changes**:
- A provider that runs through a proxy opens no host ICMP echo socket. The NAT marks its ICMP settings as proxied and drops echo flows.
- A proxied provider client makes no peer-to-peer connections (`WebRtcSettings.DisablePeerConnections`), so no ICE candidate of the host is gathered.
- Every HTTP/1 platform dial made through a proxy sends `X-UR-Egress-Proxy: 1`. A direct slot sends nothing. The platform counts a provider that sends the header at no head tier, capture-the-flag or extender unit.

**Status**: Released in v2026.11.20-1103478850-meso.

---

## 201. Patched go-yamux and License Texts

**Purpose**: Reset only the refused stream when the gossip node's memory budget is full, and ship the license texts with every artifact.

**Files Modified**: `go.mod`, `go.sum`, `gossip/node_yamux_refusal_test.go`, `Dockerfile`, `.dockerignore`, `.github/workflows/release.yml` and `THIRD_PARTY_LICENSES.md`.

**Files Added**: `third_party/go-yamux` (go-yamux v5.1.0 with one changed function, `PATCH.md` and `refusal_test.go`) and `scripts/stage-licenses.sh`.

**Changes**:
- The vendored copy resets the incoming stream whose span or window reservation the memory manager refused. The session and its other streams stay up. A refused stream that reuses the ID of a registered stream still returns the error.
- The copy is MPL-2.0 with BSD parts. Only `session.go` differs from v5.1.0. `go.mod` replaces the module with the copy.
- Release archives carry a `LICENSES/` directory and images carry `/usr/share/doc/urnetwork/LICENSES/`.

**Status**: Released in v2026.11.20-1103478850-meso.

---

## 202. Top Redraw, Graph Axes, Heatmap Colors and Popup

**Purpose**: Make `urnet-tools top` lighter on a remote terminal, keep its graph axes meaningful and make the proxy heatmap readable.

**Files Modified**: `internal/urnettools/top_run.go`, `top_view.go`, `top_model.go`, `top_heatmap.go`, `top_menu.go`, `top_mouse.go`, `provider/proxy_cells.go`, `provider/proxy_udp_check.go` and `proxy_cells.go`.

**Files Added**: `internal/urnettools/top_fixes_1119_test.go` and `provider/proxy_cells_udp_test.go`.

**Changes**:
- The loop draws only when something changed and at most 20 times a second. A mouse move that leaves the hover as it was asks for no redraw.
- The graph axes follow the columns on screen and the live value. The held scale still rises at once for a visible burst.
- Dropped, connecting and dead proxies are orange, violet and bold red. The throughput shades stay in green to aqua.
- The hover popup shows the address (host and port), state, UDP check result, clients, bytes in the interval and age. The provider detail carries the cached UDP result.
- The UDP row names a proxy without a relay `no UDP`. The fade time menu item is `Dot fade time`.

**Status**: Released in v2026.11.20-1103478850-meso.

---

## 203. Proxy Credential Redaction, Heatmap Styles, UDP 53 Setup and Popup Traffic

**Purpose**: Keep proxy credentials out of every output, make the proxy heatmap selectable, let `extender setup` lower the UDP 53 bind threshold on request, and show lifetime traffic in the proxy popup.

**Files Modified**: `proxy_health.go`, `net.go`, `net_http.go`, `provider/proxy_state.go`, `provider/proxy_cells.go`, `provider/proxy_url.go`, `provider/proxy_paste.go`, `provider/main.go`, `internal/urnettools/top_*.go`, `internal/urnettools/extender_setup.go`, `internal/urnettools/proxy_ids.go`, `docs/Adding-Proxies.md`, `docs/urnet-tools-go.md`

**Changes**:
- Proxy passwords, user names and URL tokens no longer reach logs, status, health and audit output, error text or metrics labels. One shared check (`ProxyHostAllowed`, `ProxyPortAllowed`) decides what a displayed host may look like: a name or IPv4 address, or an IPv6 literal without a zone. Anything else shows as `<unparsable proxy address>`. `urnet-tools proxy ids` shows `(user ***)`. The proxy config file is written with mode 0600. Canary tests pass a known secret through add, import, start, status, health and audit.
- The `m` menu in `top` has a `Heatmap style` row (`Glow`, `Aurora`, `Sonar`, `Locality`, `Blocks`, `Timeline`) and a hint line under the selected item. `g` opens the goroutine list as an overlay when the Internals panel has no room.
- `extender setup --route=sysctl --udp53` sets `net.ipv4.ip_unprivileged_port_start` to 53 after a typed `yes`. `--force` does not confirm it.
- The proxy popup reads `traffic, last second` and adds lifetime billable and total traffic per direction from the persisted per-proxy counters.
- A test dials an IPv6 address, an IPv4 address and an IPv6-only name through a dual stack SOCKS5 server in both `proxy_target_family` modes.

**Status**: Released in v2026.11.20-1103478850-meso.

## 204. Proxy IPv6: Measurement, Client UDP, Extra Platform Transport and Sweep Order

**Purpose**: Let a proxy that reaches the internet over IPv6 carry IPv6. The provider measures each proxy in the background, relays client UDP to IPv6 destinations only through proxies that passed, and gives each of them one extra IPv6 platform connection so the platform sees the identity as dual stack.

**Files Added**: `provider/proxy_ipv6_probe.go` (the result type, the retry intervals, the stage 1 connect probe), `provider/proxy_ipv6_stage.go` (the three stages and the IPv4 control dial), `provider/proxy_ipv6_udp.go` (the IPv6 UDP exit learned through the SOCKS relay), `provider/proxy_dualstack.go` (the start and stop gate, the controller and the pins).

**Files Modified**: `provider/proxy_udp_check.go`, `provider/proxy_udp_sweep.go`, `provider/proxy_udp_persist.go`, `provider/proxy_udp_egress.go`, `provider/proxy_udp_identity.go`, `provider/control_state.go`, `provider/control_socket.go`, `provider/metrics_provider.go`, `provider/node_snapshot.go`, `provider/main.go`, `transport.go`, `transport_family.go`, `proxy_target_family.go`, `internal/urnettools/status_summary.go`, `internal/urnettools/snapshot.go`, `internal/urnettools/snapshot_render.go`, `internal/urnettools/top_view.go`, `internal/urnettools/top_heatmap.go`, `internal/urnettools/control_client.go`, `internal/urnettools/restore_delegate.go`.

**Changes**:
- Measurement has three stages. Stage 1 opens a SOCKS connection through the proxy to an IPv6 target and sends no data. A timeout counts as `no` only when a fresh IPv4 connection through the same proxy works. Stages 2 and 3 run after a stage 1 `yes`. Stage 2 learns the IPv6 TCP exit address and stage 3 learns the IPv6 UDP exit address through the SOCKS UDP relay. A result is `yes`, `no` or `unknown`.
- The retry interval depends on the answer. A `yes` starts at 12 hours and doubles up to 7 days. A `no` starts at 24 hours and doubles up to 7 days. An `unknown` starts at 1 hour and doubles up to 12 hours. A changed answer starts again at the base. A stage that ends on its own without a measurement waits 15 minutes (`proxyIPv6StopBackoff`). A stage that the sweep tick deadline cut short waits 5 minutes (`proxyIPv6CutShortRetry`). The result is saved with the UDP result in the existing state file, and the file format does not change.
- Client UDP to an IPv6 destination goes through a proxied identity only when its proxy passed the IPv6 checks with matching exits, the IPv4 UDP check is ok and both results are fresh. Every other proxy refuses the flow at once, as before.
- The extra platform connection is dialed through the same proxy and pinned to IPv6. The legacy connection is never touched. A controller polls every minute. It starts the extra connection after two new qualifying measurements in a row. It stops it after two failed checks, when the evidence expires (twice the result interval) or when the record disappears. The controller owns the client strategy of the extra connection and closes it on stop. Capacity pruning keeps the check entry of an identity that runs an extra connection, and a pin is released only by the controller that took it.
- The sweep checks the identity that has been due the longest, whether its UDP check or its IPv6 check is due, and an identity that was never checked goes first. A cancelled check counts as the identity's turn in memory, so the slot rotates. The batch size and the pacing do not change.
- Three live switches, all on by default: `proxy_ipv6_probe`, `proxy_udp_ipv6` and `proxy_dualstack`. `urnet-tools set proxy-ipv6-probe|proxy-udp-ipv6|proxy-dualstack on|off` changes them without a restart.
- `urnet-tools status` prints `IPv6 proxies:` and `IPv6 UDP probes:` lines. The top proxy popup shows the IPv6 state and the exit addresses. The metrics `urnet_proxy_ipv6_probes_total`, `urnet_proxy_ipv6_proxies`, `urnet_proxy_ipv6_udp_proxies`, `urnet_proxy_ipv6_transports` and `urnet_proxy_ipv6_transport_changes_total` count the measurements and the extra connections.

**Impact**: A proxy that cannot carry IPv6 behaves exactly as before. The extra connection depends on the platform name having only an AAAA record, and the provider cannot see which address family the proxy used for the name.

**How to Identify in New Upstream**: Search for `proxyIPv6Result`, `proxyIPv6Gate`, `proxiedIPv6Controller` and `proxy_ipv6_probe`.

**Status**: ✅ Shipped, pending next tagged release.

## 205. Proxy Login in the Address and Credentials-Only Log Redaction

**Purpose**: Stop a proxy password from reaching the startup list or the authentication log lines when the operator writes the login into the proxy address, and keep every other detail about a proxy visible in logs.

**Files Modified**: `net.go`, `net_http.go`, `ip.go`, `transport.go`, `provider/main.go`, `provider/renewal_watcher.go`, `provider/proxy_state.go`, `provider/proxy_udp_identity.go`.

**Changes**:
- The internal proxy config reads `host:port`, `host:port:user:pass`, `user:pass@host:port` and `scheme://user:pass@host:port`. The last two forms are split into a host, a port and a login. Before, the whole text stayed in the address and the password printed in the startup list and in the authentication lines. A line that holds a credential and that the parser cannot split is refused with a message that does not print the credential.
- `RedactProxyCredentials` removes the `user:pass@` prefix in front of a proxy address from log text, including text inside brackets, with or without a scheme. The scan is bounded and linear. It keeps the address and the rest of the line.
- Log lines about a proxy keep its slot and its address, for example `proxy[3] (203.0.113.10:1080)`, and dial errors keep the address that Go prints. The identity label in the renewal watcher no longer prints the user name.

**Impact**: Operators who wrote `user:pass@host:port` in the proxy config now get a working login. Nothing else changes in what a proxy line shows.

**How to Identify in New Upstream**: Search for `RedactProxyCredentials`, `splitProxyURLUserinfo` and `proxyKeyDisplay`.

**Status**: ✅ Shipped, pending next tagged release.

## 206. Top Pages, Transport Counters, Packet Curves and the Logo

**Purpose**: Record the top view rework, the counters it reads, and the artwork the tools draw.

**Files Modified**: `internal/urnettools/top_*.go`, `internal/urnettools/logo.go`, `internal/tui/theme.go`, `internal/brand/`, `transport.go`, `ip.go`, `proxy_health.go`, `metrics_persist.go`, `metrics_prometheus.go`, `provider/main.go`, `provider/metrics_provider.go`, `provider/node_snapshot.go`, `provider/h1plus_metrics.go`, `provider/baseline.go`, `provider/control_socket.go`, `scripts/Provider_Install_Linux.sh`.

**Changes**:
- Page 1 of top keeps the dashboard. Page 2 draws the mirrored transfer chart, pages 3 and 4 billable and total traffic by direction, and page 5 the transport mix of the last 60 seconds. The strip takes a row of its own, `p` hides it, and a page with no data from the provider is left out.
- The graphs draw a fixed 10s, 1m, 5m or 15m scale, saved as `graph.window` in `top.conf`. A scale that holds more readings than the plot has columns keeps the highest reading in each column.
- The traffic reply gains a `transports` block with `bytes_tx`, `bytes_rx`, `frames_tx`, `frames_rx` and `up` per carrier, with H1 and H1+ split. The snapshot carries the same block beside the per direction sums.
- Billable IP packets are counted per direction in `ip.go` and exported as `urnet_billable_packets_total{dir}`. The Now panel shows peak rates, and page 3 draws the packet rate as a curve of its own.
- The logo draws on the version output, the help pages, the full status view, the top splash, the empty graph watermark and the About window on `A`, and in the Linux installer welcome. Pipes and machine output never carry it.
- The default theme is unchanged. The neon theme is opt in from the `m` menu or `--theme neon`.

**Impact**: A full layout screen gains one strip row, so a page 1 screen at the same size reflows by one row. A provider that predates the counters keeps the overview and Remote pages and no direction or transport page.

**How to Identify in New Upstream**: Search for `topPages`, `topPageStripRows`, `topGraphWindows`, `spreadSeries`, `BillableRxPackets` and `internal/brand`.

**Status**: ✅ On the branch, pending the next tagged release.

---

## 207. Systemd Lingering in the Installer and in Top

**Purpose**: Record the lingering step the installer now performs, the warnings the tools print, and the fix top offers on screen.

**Files Modified**: `scripts/Provider_Install_Linux.sh`, `internal/urnettools/status_summary.go`, `internal/urnettools/cli.go`, `internal/urnettools/update.go`, `internal/urnettools/legacy_cmds.go`, `internal/urnettools/top_cmd.go`, `internal/urnettools/top_model.go`, `internal/urnettools/top_mouse.go`, `internal/urnettools/top_regions.go`, `internal/urnettools/top_run.go`, `internal/urnettools/top_view.go`, `internal/urnettools/top_linger.go`, `internal/urnettools/top_linger_banner.go`, `internal/tui/tcellui/adapter.go`.

**Changes**:
- The installer enables lingering for the service user after it enables the user unit and prints the final state in the completion summary. A rerun that finds the installed version current prints that state too. `URNET_INSTALL_LINGER=sudo` allows `sudo -n loginctl` in a non-interactive install, and `urnet-tools auto-start on` refuses to enable a user unit while lingering is off.
- `urnet-tools status` shows a Linger row and a warning line, and `update` and `restart` print the same sentence on stderr when the check fails or reads off.
- Top checks lingering for each user unit provider every 30 seconds on Linux. A full width banner above the page tabs names the user and offers the fix. A click or `L` opens a Yes/No dialog with the command, Yes runs it as the user and then with sudo, and the banner goes away only after a recheck says on.
- The tcellui adapter gains `Suspend` and `Resume` so the terminal is handed to a sudo password prompt. A sentinel chunk drains tcell's key queue before disengage, so the input goroutine cannot block there or leave pre-suspend input for the next session.

**Impact**: A provider that runs as a systemd user unit without lingering now reports it in the installer, status, update, restart and top. The top layout is unchanged while lingering is on. The fix runs only after an operator answers Yes.

**How to Identify in New Upstream**: Search for `installer_linger_summary`, `statusLingerApplicable`, `lifecycleLingerWarning`, `topLingerReading`, `lingerBannerText` and `drainBeforeDisengage`.

**Status**: ✅ On the branch, pending the next tagged release.

---

## 208. Mainnet Fleet Storage Preparation, Epoch 8 Late Binding and Authority Refusals

**Purpose**: Let operators prepare the owner-local durable-volume declaration required by mainnet `provider fleet` writes directly with the provider binary, report the effective epoch for bindings in the epoch 8 late-binding window, and give clear guidance when a mainnet runtime authority document is rejected.

**Files Added**: `provider/fleet_storage_unix.go`, `provider/fleet_storage_other.go`, `provider/fleet_native_preparation_unix.go`, `provider/storage_preparation_unix.go`, `provider/fleet_late_binding_epoch8.go`, `provider/fleet_late_binding_status.go`, `durablevolume/preparation_check_test.go`.

**Files Modified**: `provider/main.go`, `provider/fleet.go`, `provider/fleet_support.go`, `provider/fleet_mainnet_runtime.go`, `provider/fleet_recovery_evm.go`, `durablevolume/preparation.go`, `durablevolume/preparation_other.go`, `durablevolume/preparation_plan_linux.go`.

**Changes**:
- `provider fleet storage request`, `plan` and `apply` prepare `fleet-mainnet-recovery/`, `fleet-native/` and `fleet-custody/durable-volumes.json` (schema `urnetwork-owner-local-volumes-v2`) offline on Linux (`ext4`, `xfs` or `btrfs`). APFS is unsupported. `request` takes operator assertions, evidence and `--mount_path`. `plan` and `apply` take the exact file path and `sha256:` digest from the preceding step. Each step writes one JSON object to stdout. `request` and `plan` write the next command hint to stderr, and `apply` writes the flags for later fleet writes.
- Preflight validation checks both member plans, custody paths, former-writer fences (capped at 64 KiB), empty destination roots and admission floors (128 MiB available bytes and 16,384 available inodes) before enrolling either journal. `durablevolume` exposes a read-only owner-local plan check used before apply.
- `provider fleet bind` and `provider fleet status` report which settlement epoch a binding counts from, including the one-time SN25 mainnet epoch 8 late-binding window (chain 964, blocks 9,600,028 through 9,615,060 for bindings signed with `valid_from_epoch` 9, conditional on no other binding being in force for epoch 8). `status` prints `counts_from_epoch` (with a conditional fallback if the `FleetBound` event cannot be read), and `bind` prints a separate `fleet binding` line after finality.
- Mainnet runtime authority refusals in `provider/fleet_mainnet_runtime.go` name the specific input to fix and where published authority documents are listed, with the underlying error indented beneath.

**Impact**: Operators on Linux can prepare mainnet fleet storage offline without external tooling, inspect conditional epoch 8 late-binding status, and diagnose authority document mismatches quickly.

**How to Identify in New Upstream**: Search for `fleetStorage`, `fleetEpoch8LateBindingFirstBlock` and `fleetRuntimeAuthorityError`.

**Status**: ✅ Shipped, pending next tagged release.

---

## 209. Post-Quantum Encryption Declaration in Provides

**Purpose**: Let providers declare on the wire whether they serve per-peer post-quantum TLS 1.3 sessions, so the platform records the capability directly instead of inferring it.

**Files Added**: `transfer_contract_manager_post_quantum_test.go`, `transfer_encrypt_post_quantum_test.go`, `transfer_encrypt_pq_certificate_callback_test.go`.

**Files Modified**: `protocol/transfer.proto`, `protocol/transfer.pb.go`, `transfer_contract_manager.go`, `transfer_encrypt.go`.

**Changes**:
- `protocol/transfer.proto` adds `bool post_quantum_encryption = 2` to `Provide`. Older readers ignore the field, and a provide without it reads as false.
- `EncryptionSessionManager.ServesPostQuantumEncryption()` reports true only when encryption is enabled, the identity-signed certificate is configured, the TLS version interval allows TLS 1.3, and the receiver offers `X25519MLKEM768`.
- When the receiver uses the default `crypto/tls` curve list, a loopback handshake probes the active `GODEBUG` setting (such as `tlsmlkem=0`) before claiming support, retrying incomplete probes after 30 seconds. Configurations with TLS certificate callbacks or multiple static certificates withhold the claim.
- `transfer_contract_manager.go` sets `PostQuantumEncryption` on every provide message sent to the platform.

**Impact**: Clients that require post-quantum sessions can match capable providers reliably.

**How to Identify in New Upstream**: Search for `ServesPostQuantumEncryption` and `post_quantum_encryption`.

**Status**: ✅ Shipped, pending next tagged release.

---

## 210. Dead-Client Sweeper and Destination Yield Hardening

**Purpose**: Prevent false silent-client releases, unbounded yield-table growth and sweeper crashes under heavy transfer load.

**Files Added**: `ip_dead_client_sweeper_test.go`, `transfer_dest_yield_retention_test.go`, `transfer_send_buffer_held_bytes_test.go`.

**Files Modified**: `ip_dead_client.go`, `transfer.go`, `transfer_dest_yield.go`.

**Changes**:
- `ip_dead_client.go` recovers from panics inside each sweep tick so a single failed sweep cannot stop future releases.
- Acknowledgement admission and silent-client release coordinate under the destination lock with an epoch check, preventing a sweep from cancelling a sequence that just received an ack.
- No-ack carrier writes increment write counters without starting a silence timer. Fleet health counts distinct destination IDs across send buffers. Yield records retain destinations based on the newer of last send or last ack, and idle records are pruned at most once a minute per buffer even without a registered provider.
- Held resend-queue bytes are read directly from the queue total instead of decoding every queued transfer frame under the queue lock.

**Impact**: Active clients are not dropped during ack races, memory stays bounded when no provider is registered, and sweeps cost less CPU under backlog.

**How to Identify in New Upstream**: Search for `ip_dead_client.go` and `transfer_dest_yield.go`.

**Status**: ✅ Shipped, pending next tagged release.

---

## 211. Traffic Family Split, Extender Family Counters and Page 6 IPv4/IPv6 View

**Purpose**: Expose IPv4 versus IPv6 traffic splits, per-family extender relay totals, and the page 6 IPv4/IPv6 view (with `s` split view and page 1 `ipv4`/`ipv6` and `live v4`/`live v6` rows) across snapshots, live traffic replies, Prometheus metrics and `urnet-tools`.

**Files Added**: `ip_family_traffic_test.go`, `proxy_family_test.go`, `internal/urnettools/top_page_family.go`.

**Files Modified**: `proxy_health.go`, `extender/extender.go`, `extender/extender_datagram.go`, `provider/extender_role.go`, `provider/extender_status.go`, `provider/node_snapshot.go`, `provider/metrics_provider.go`, `provider/control_socket.go`, `internal/urnettools/snapshot.go`, `internal/urnettools/extender_status.go`, `internal/urnettools/top_extender.go`, `internal/urnettools/top_pages.go`, `internal/urnettools/top_view.go`.

**Changes**:
- Proxy and provider accounting tracks IPv6 bytes beside total and billable counters (`urnet_traffic_v6_bytes_total{kind,dir}`), deriving IPv4 as the difference.
- Extender carrier stats split bytes and connections by IP family (`v4`, `v6`), adding the `family` label to `urnet_extender_carrier_bytes_total` and `urnet_extender_carrier_connections`.
- `urnet-tools top` adds page 6 (IPv4 / IPv6) with an `s` split view, adds `ipv4`/`ipv6` and `live v4`/`live v6` rows with right-aligned shares to the page 1 Now panel, and keeps every extender carrier total visible when the Extender box is short.

**Impact**: Operators can monitor IPv6 traffic share and per-family extender load directly in Prometheus, `urnet-tools status` and `urnet-tools top`.

**How to Identify in New Upstream**: Search for `urnet_traffic_v6_bytes_total` and `top_page_family.go`.

**Status**: ✅ Shipped, pending next tagged release.

## 212. Proxies Heatmap Palette A and IPv6 Layer on Key h

**Purpose**: Make live proxies stand out from dead proxies by lightness as well as hue across all heatmap styles, and add a session-only IPv6 capability layer with IPv6 UDP status on key `h`.

**Files Modified**: `internal/tui/theme.go`, `internal/urnettools/top_cmd.go`, `internal/urnettools/top_model.go`, `internal/urnettools/top_run.go`, `internal/urnettools/top_view.go`, `internal/urnettools/top_heatmap.go`, `internal/urnettools/top_heatmap_neon.go`, `internal/urnettools/top_heatmap_aurora.go`, `internal/urnettools/top_heatmap_sonar.go`, `internal/urnettools/top_heatmap_locality.go`, `internal/urnettools/top_heatmap_blocks.go`, `internal/urnettools/top_heatmap_timeline.go`, `provider/proxy_udp_check.go`, `provider/proxy_cells.go`, `docs/urnet-tools-go.md`, `CHANGELOG.md`.

**Files Added**: `internal/tui/theme_heatmap_test.go`, `internal/urnettools/top_heatmap_palette_test.go`, `internal/urnettools/top_heatmap_ipv6_layer_test.go`.

**Changes**:
- Added `tui.HeatmapPaletteDepth` and `tui.HeatmapPaletteFromEnv` with truecolor, xterm 256 and ANSI 16 mappings for Palette A. Health layer colors: up UDP ok `#87FB67` (256: `119`, 16: `10`), up unchecked `#4C9A3A` (`71`, `2`), up no UDP `#EFF7BB` (`229`, `11`), connecting `#0099FF` (`33`, `12`), dropped `#007ACC` (`32`, `6`), parked `#4B5563` (`240`, `7` dim) and dead `#1C232B` (`235`, `8`). Applied across all six heatmap styles and color themes including `default` and `neon`, while `NO_COLOR`, mono, ASCII and colorblind retain their existing rendering.
- Bound key `h` to toggle the Proxies heatmap between the default health layer and an IPv6 layer (not persisted in `top.conf`; key `6` opens the IPv4 / IPv6 page). IPv6 layer colors: IPv6 yes with UDP ok `#0099FF` (`33`, `12`), IPv6 yes with UDP unchecked `#2F6F9F` (`25`, `4`), IPv6 yes with no UDP `#EFF7BB` (`229`, `11`), IPv6 no `#5B6674` (`242`, `7`), unknown or not probed `#16324D` (`17`, `6`) and dead `#1C232B` (`235`, `8`).
- Exposed `ipv6_udp` in `proxy_cell_detail` from `proxyUDPCheckStore.detailFor` and refreshed per-proxy detail lazily while the heatmap is active so both layers show per-proxy UDP and IPv6 UDP state without waiting for hover.
- Switched the legend and extra rows under the grid in the IPv6 layer to IPv6 counts and the UDP split in matching colors, keeping grid dimensions, hit testing, the per-proxy popup and the `m` menu unchanged. Updated the `?` help overlay to list key `h` and both layer color keys.

**Status**: ✅ On the branch, pending the next tagged release.

## Proxy heatmap parity update

- Aurora preserves the worst surviving proxy state when a group has a minority of dead proxies.
- Blocks partitions every proxy across its tiles, summarizes group health and activity, and exposes all represented proxies to popup hit testing. Popups refresh when a group changes and stale hit mappings clear when proxy data or provider selection resets.

## 213. Proxy Subcommand Exit Codes, Fleet Runtime Refusals and the Troubleshooting Guide

**Purpose**: Keep the supervisor exit contract to the provider runtime, name both runtimes when a mainnet fleet command refuses an authority document for the wrong one, and rebuild the operator documentation around symptoms.

**Files Modified**: `provider/main.go`, `provider/fleet.go`, `provider/fleet_mainnet_runtime.go`, `provider/fleet_runtime_catalog.go`, `provider/fleet_mainnet_admission_test.go`, `provider/fleet_runtime_catalog_test.go`, `docs/Troubleshooting.md`, `docs/HotSwap.md`, `docs/urnet-tools-go.md`, `docs/Bittensor-Fleet.md`, `docs/Bittensor-Head-Tier.md`, `docs/Bittensor-Operations.md`, `docs/Bittensor-Quick-Start.md`, `docs/Bittensor-Hotkey-Delegation.md`, `docs/Bittensor-Claim-Daemons.md`, `docs/Bittensor-Glossary.md`, `LOG_REFERENCE.md`, `CHANGELOG.md`, `releases/<tag>.md` (written at tag time).

**Files Added**: `provider/exit_codes_test.go`.

**Changes**:
- `provider proxy remove-source` exits 83, not 75, when it cannot take the proxy lock. 75 and 78 stay the supervisor contract (a planned restart or a rejected sign-in, and an expired or invalid token), and only the provider runtime produces them. A test fails if any other exit path uses 75 or 78.
- A mainnet fleet command that refuses a runtime authority document for a runtime the document does not name reports the document's runtimes and the chain's runtime, then asks for the document for the chain's runtime with the path and SHA-256 flags. A document that matches the chain but that this build cannot consume asks for a newer build and says a different document will not help. A document whose bytes, digest or fields are wrong keeps its file error, and a testnet manifest keeps its own words.
- `docs/Troubleshooting.md` is rebuilt around a symptom index, with per-command exit code tables. `LOG_REFERENCE.md` gains a Fatal exits section. The Bittensor pages are corrected against the live chain.

**Impact**: An operator script can no longer read a proxy lock failure as a restart request. A mainnet fleet refusal says which runtime to fetch, or that a newer build is needed. Troubleshooting starts from the symptom.

**How to Identify in New Upstream**: Search for the `83` in `proxyRemoveSource`, `fleetRuntimeDocumentMismatchError` and `fleetRuntimeBuildUnsupportedError`.

**Status**: ✅ Shipped, pending next tagged release.

## Handshake lifetime and certificate checks

**Purpose**: Stop the optimistic handshake path from using a session or an epoch that has closed or failed its identity check, and refuse a peer certificate chain that is empty or starts with an empty certificate instead of reading it.

**Files Modified**: `transfer_encrypt.go`, `CHANGELOG.md`, `releases/<tag>.md` (written at tag time).

**Changes**:
- `optimisticallyDeliverHandshakeForEpoch` returns nil when the session context or the epoch context is closed, or when the epoch has failed its identity check.
- `verifyPeerCertificateAgainstContract` refuses an empty chain, or a chain whose first certificate is nil, before it reads the chain.

**How to Identify in New Upstream**: Search for `e.identityFailed` in `optimisticallyDeliverHandshakeForEpoch` and `peer[0] == nil` in `verifyPeerCertificateAgainstContract`.

**Status**: ✅ Shipped, pending next tagged release.

## head-status default endpoints

**Purpose**: Let `provider head-status` answer with no endpoint flags, so a first check works on a fresh host and behind a filtered network.

**Files Modified**: `provider/head_status.go`, `provider/head_status_test.go`, `provider/main.go`, `CHANGELOG.md`, `docs/Bittensor-Fleet.md`, `docs/Bittensor-Head-Tier.md` and `FORK_CHANGES.md`.

**Files Added**: `provider/head_status_defaults.go`.

**Changes**:
- `--substrate` and `--rpc` still win when given. Without them the command reads `URNETWORK_SUBSTRATE` and `URNETWORK_RPC` (comma separated), and otherwise the public mainnet endpoints `https://lite.chain.opentensor.ai`, then `https://entrypoint-finney.opentensor.ai`, then `https://archive.chain.opentensor.ai`.
- If you omit an endpoint flag, `provider head-status` reports `<VAR> holds no usable endpoint` when the corresponding variable contains only spaces. It uses the public list when that variable is unset or empty.
- The usage line says `--substrate=<url>` and `--rpc=<url>`, because the read takes an https JSON-RPC endpoint as well as a ws one.
- The register, publish, bind, sign and revoke commands still take their endpoints explicitly.

**How to Identify in New Upstream**: Search for `HeadStatusDefaultEndpoints` and `headStatusEndpoints`.

**Status**: ✅ Shipped, pending next tagged release.

## Queued settings apply exactly once

**Purpose**: A restart, a hot swap or a kill must not apply a queued setting twice, lose it, or replay it over a newer socket command.

**Files Modified**: `provider/pending_overrides.go`, `provider/control_claim_plan.go`, `provider/control_socket.go`, `provider/control_state.go`, `internal/urnettools/pending_overrides_rejected.go`, `internal/urnettools/provider_state_read.go`.

**Changes**:
- The provider renames the queue to a claimed file, applies it, saves the values with a receipt in `provider_state.json` and deletes the file. At most 8 claimed files stay live.
- A socket `set`, `clear` or `proxy audit` applies the queued backlog first under the queue lock.
- A refused value is archived in `pending_overrides.rejected.json`, and `urnet-tools status` warns about it. `urnet-tools unset` clears a key, and `get` reads a stored value while the provider is stopped.
- The guarantee covers a process crash and does not cover a power loss.

**How to Identify in New Upstream**: Search for `claimControlQueue` and `beginQueueDrain`.

**Status**: ✅ Shipped, pending next tagged release.

## Friendly command line, head-status and claim dates

**Purpose**: Let an operator find a command, and answer "am I in the head tier" and "when can I claim" in plain words.

**Files Modified**: `provider/cli_front.go`, `provider/head_status.go`, `provider/sn_wait.go`, `provider/sn.go`, `internal/urnettools/sn_payee.go`, `internal/urnettools/sn_status.go`.

**Changes**:
- Short names `start`, `login` and `network`, `provider help <command>`, and short usage errors that never print an option's value.
- `provider head-status` is read only. A claim that is not open yet says when it can open.
- `sn-status` can show a coldkey from wallet consent and an estimated claim date. `provider sn-status` keeps the coldkey from the last claim when the wallet consent window does not cover the epoch.

**How to Identify in New Upstream**: Search for `cliAliases`, `headStatusCmd`, `claimWaitLines` and `SnPayeeAt`.

**Status**: ✅ Shipped, pending next tagged release.

## Chrome TLS ClientHello by default

**Purpose**: A Go TLS hello names the Go runtime, which a network that filters by fingerprint can single out.

**Files Modified**: `net_tls_hello.go`, `provider/tls_hello.go`, `fingerprint/`.

**Changes**:
- New connections of the normal and resilient dialers present a Chrome hello with the trust anchors extension. `tls-hello` takes `go` and `chrome`.
- A dial that fails its certificate check after sending the extension is made once more without it.
- A weekly workflow compares the hello with a current Chrome.

**How to Identify in New Upstream**: Search for `URNETWORK_TLS_HELLO` and the trust anchors extension `0xca34`.

**Status**: ✅ Shipped, pending next tagged release.

## Alt carriers, rate limits, DoH names and extender paths

**Purpose**: Help providers on filtered, slow or rate limited networks.

**Files Modified**: `provider/alt_url.go`, `net_http_rate_limit.go`, `net_http_doh.go`, `net_http_doh_tls_name.go`, `net_http_doh_regional.go`, `net_extender_path_weight.go`, `transport_pt.go`, `extender/extender.go`.

**Changes**:
- The fallback carriers connect to the `alt.` service. `URNETWORK_ALT=off` keeps the platform host.
- A 429 holds every request with the same credential, method, host and path.
- DoH resolvers addressed by IP are dialed under their operator's name, with one retry without a name. Russia has bootstrap presets.
- The extender directory orders candidates by path weight. A failed write on the DNS carrier drops one datagram. The QUIC Initial is 1200 bytes.

**How to Identify in New Upstream**: Search for `applyProviderAltUrl`, `HttpRateLimitSettings`, `DohTlsServerName` and `PathWeights`.

**Status**: ✅ Shipped, pending next tagged release.

## The Counter Store Keeps a Second Writer's Counts

**Purpose**: Keep the traffic counted by both processes of a handoff.

**Files changed**: `metrics_persist.go`, `provider/metrics_persist.go`, `proxy_health.go`. **Files added**: `metrics_store_lock_unix.go`, `metrics_store_lock_windows.go`, `metrics_store_lock_wasm.go`.

**Behavior**: a flush adds the process's own increments above a recorded baseline to the latest stored totals, under a nonblocking sidecar lock, instead of taking max per series. Catch-up adds the part of the store this process has not folded in yet and marks the imported bytes inherited, so the provider's delta accounting does not report them as new traffic. The final save waits up to 250 ms for the other process to release the store. A slot that changes identity hands its counters to the old identity's base and starts the new identity's baseline at the slot's totals, so the old bytes are not counted again under the new key. An unreadable store is left in place; an unparsable one is rebuilt.

**How to Identify in New Upstream**: search for `metricsProxyApplied`, `counterSeedValues`, `tryMetricsStoreLock` and `addProviderMetricCounters`.

## HTTP/3 Extender Framing on quic-go v0.66.0

**Purpose**: The extender's HTTP/3 dial frames its own requests and responses (`net_extender_h3_stream.go`), so it checks `Content-Length`, GOAWAY and control-stream close on quic-go v0.66.0. It helps every provider on the HTTP/3 extender path.

## NAT Flow-Open Cleanup and Packet Drop

**Purpose**: Drop packets whose new UDP or ICMP flow closes before handoff instead of opening a second flow, and retire failed shared UDP flows from both indexes and their source session.

**Files changed**: `ip.go`, `ip_icmp.go`.

**How to Identify in New Upstream**: Search for `removeSequenceWithLock` and `createdSequence` in `ip.go` and `ip_icmp.go`.

## Signed Operator List Endpoint Pins

**Purpose**: Enforce signed operator list endpoint pins across operator auth, the supervisor, and hotkey wallet commands, skip only the failing operator in hotkey wallet commands, and retry storage failures on a one-minute timer.

**Files changed**: `provider/bt_operators.go`, `provider/bt_operators_supervisor.go`, `provider/hotkey_wallet.go`.

**How to Identify in New Upstream**: Search for `operatorListSigner` and `leftOut` in `provider/bt_operators.go` and `provider/hotkey_wallet.go`.

## Memory Shed in Shadow Mode

**Purpose**: Lower a running-proxy cap when the live heap plus stacks stays at its limit and the host is short of memory, so a large pool stops driving the box into swap. The default mode only logs what it would do.

**Files changed**: `provider/mem_shed.go` (new), `provider/control_socket.go`, `provider/oom_cap.go`.

**Behavior**: After ten minutes with the live heap plus stacks at the limit and the host short of memory, the shed lowers the cap by about 5 percent (rounded up) every 5 minutes, never below 50 proxies and never more than 30 percent of the starting pool in a day. It stops for an hour when a step frees too little, freezes during a thrash escalation, and lets the pool regrow slowly once the host is calm. The cap expires a day after the last step. `urnet-tools set mem-shed on` makes the cap bind through the same path as the OOM and thrash caps. Default is `shadow`.

**How to Identify in New Upstream**: Search for `memShedDecide` and `memShedKey` in `provider/mem_shed.go`.

## Per-Proxy Metrics Series Cap and Scrape Cache

**Purpose**: Cut `/metrics` load on hosts with thousands of proxies, where every scrape exported tens of thousands of per-proxy lines and each scrape rendered it again.

**Files changed**: `metrics_proxy_series.go` (new), `metrics_cache.go` (new), `metrics_prometheus.go`, `provider/control_socket.go`.

**Behavior**: By default the top 200 recent earners get their own series (`DefaultProxySeriesLimit`). Membership is sticky, so more proxies than the limit can have series. A member leaves only after at least a day as a member, once its rank is past 125% of the limit. `urnet-tools set metrics-proxy-series <count|all>` changes the limit, and `0` exports none. Totals still count every proxy. A rendered scrape is reused for 15 seconds by default (`DefaultMetricsCacheSeconds`), concurrent scrapes share one render, and `urnet-tools set metrics-cache-seconds <0-3600>` changes the time, with `0` turning the cache off.

**How to Identify in New Upstream**: Search for `DefaultProxySeriesLimit` and `DefaultMetricsCacheSeconds`.

## Transport and Handshake Diagnostics

**Purpose**: Show why a transport is slow, failing or waiting to retry, instead of only how much traffic it carried. The Transports page in `urnet-tools top` reads the provider's transport block.

**Files changed**: `transport_observations.go` (new), `transport_mode_stats.go` (new), `provider/node_snapshot.go`, `internal/urnettools/top_transport_details.go` (new).

**Behavior**: The snapshot reports per-transport attempts, failures, last error stage, retry wait, oldest session age, datagram RX drops and the effective H3 mode, plus an end-to-end handshake summary. Counters show a per-minute rate over the window, or the total since start before a second reading.

**How to Identify in New Upstream**: Search for `hasTransportDetails` in `internal/urnettools/top_transport_details.go`.

---

## urtop System page for host CPU and memory

**Purpose**: An operator could see the provider's own CPU but not the host's load or its memory breakdown, so a busy host and a busy provider looked the same.

**Files changed**: `internal/urnettools/top_page_system.go` (new), `internal/urnettools/top_host.go` (new), `internal/urnettools/top_pages.go`, `internal/urnettools/top_model.go`, `internal/urnettools/top_demo.go`, `provider/node_snapshot.go`, `provider/node_snapshot_host_linux.go` (new), `provider/node_snapshot_resources_linux.go`.

**Behavior**: The Host page (the last page, key `0`) shows host CPU across all logical cores, a memory breakdown (total, used, available, cached, free, buffers, swap) and the provider's CPU and RSS trends. The provider reads `/proc/stat` and `/proc/meminfo` through the existing one-second cache and sends them in the optional `resources.host` block. A provider without the block shows its process graphs and a note.

**Status**: Shipped, pending the next tagged release.

---

## urtop Lanes and Gauges Pages and the cpu_window Request

**Purpose**: An operator could not see which way billable traffic ran, how much of it an extender relayed, or which part of the provider used the CPU. It helps every provider operator who reads `urnet-tools top`.

**Files changed**: `internal/urnettools/top_page_flow.go`, `top_page_flow_carriers.go`, `top_page_flow_info.go`, `top_page_panel.go`, `top_pages.go`, `top_cpu.go` (all in `internal/urnettools/`), `provider/cpuwindow/` (new), `provider/control_socket.go`.

**Behavior**: Lanes (page 2) draws OUT and BACK lanes of billable traffic, per-carrier extender lanes marked as relayed by extender (bytes only) and the CPU split. Gauges (page 3) draws dials, extender bars, H1 and H3 link and socket rows and warning lamps. The pages are renamed (Remote is Traffic, System is Host) and the number keys `1` to `9` and `0` follow the position in the strip. Both pages ask the provider for the `cpu_window` control request. The provider samples about five seconds of the Go CPU profiler, reuses the result for 15 seconds and reports tenths of a percent for `h3`, `h1`, `tls`, `proxy_dial`, `extender`, `contracts`, `gc`, `idle` and `other`. An older provider shows `Unavailable on this provider`.

**How to Identify in New Upstream**: Search for `cpu_window` in `provider/control_socket.go` and for the `provider/cpuwindow` package.

---

## Extender Lifetime Byte Tally and the Bytes Page Extender Block

**Purpose**: The provider saves what each extender port relayed, split by IPv4 and IPv6, so the count survives restarts and updates. It helps every operator who runs the extender role.

**Files changed**: `provider/extender_bytes_tally.go` (new), `provider/extender_manager.go`, `provider/extender_status.go`, `internal/urnettools/top_page_bytes_extender.go` (new).

**Behavior**: The provider writes `extender_bytes_tally.json` in its state directory. A counter that restarts counts on its own, and a corrupt file is moved aside to `.corrupt` and logged. The Bytes page shows the total relayed, the rate now, one stacked IPv4 and IPv6 bar for all ports, and one row per port. Key `e` switches between the lifetime count and the count since the provider started.

**How to Identify in New Upstream**: Search for `extenderBytesTallyFileName` in `provider/extender_bytes_tally.go`.

---

## Ed25519 Public Key Checks and the urtop Sample Clock

**Purpose**: Refuse small-order and non-canonical Ed25519 public keys from an untrusted party, and keep `urnet-tools top` rates and graphs steady when the wall clock steps. It helps every provider operator.

**Files changed**: `protocol/ed25519_public_key.go` (new), `internal/urnettools/top_sample_clock.go` (new).

**Behavior**: Extender records, transfer keys and the wire verifier call `CheckEd25519PublicKey` before they trust a key. The `top` sample clock dates each provider sample by the provider's own sample count, so the Traffic, Billable and Total graphs no longer shift by a second.

**How to Identify in New Upstream**: Search for `CheckEd25519PublicKey` in `protocol/ed25519_public_key.go`.

## Closed Route Selectors Are Released

**Purpose**: Stop a memory leak that grew with traffic and uptime.

**Files changed**: `transfer_route_manager.go`. **Files added**: `transfer_route_selector_release_test.go`.

**Behavior**: a route selector's own context is not a child of the route manager context. It is linked with `context.AfterFunc`, and the link is removed once the selector is closed and no call is in flight. Closing a writer or reader still cancels nothing, so a call in flight finishes as before. No work is added to the send and receive select.

**How to Identify in New Upstream**: search for `detach` in `transfer_route_manager.go`. Upstream cancels the selector on close instead.

---

## DoH Trusts the System Roots

**Purpose**: `httpClientWithDialerCounts` gave a DoH client with no `TlsConfig` the platform's pinned roots. None of the default resolvers chains to them, so no DoH lookup succeeded.

**Files changed**: `net_http_doh.go`. **Files added**: `net_http_doh_roots_test.go`.

**Behavior**:
- A DoH client with no `DnsResolverSettings.TlsConfig` verifies against the system roots, as upstream does. A set `TlsConfig` still wins.
- The platform connection keeps its pinned roots (`DefaultTlsConfig`).
- Lookups that use DoH alone, such as the carrier names of HTTP/3 over a SOCKS5 proxy, now get answers.
- A host with no certificate store gets the built-in public roots for DoH only (`net_http_doh_roots.go`, `golang.org/x/crypto/x509roots/fallback/bundle`). `x509.SetFallbackRoots` is not used, so no other tls client changes. The Docker image installs `ca-certificates`.

**How to Identify in New Upstream**: search for `tls.Config` in `net_http_doh.go`.

## Secure DNS: backup servers, own servers and a fallback warning (2026-12-24)

**Purpose**: Keep DNS encrypted on networks that drop the four default DoH servers, let an operator name their own, and say so when names go out in plain DNS.

**Files changed**: `net_http_doh.go`, `net_http_doh_bootstrap.go`, `net_http_doh_control.go`, `net_http_doh_tls_name.go`, `net_http_internal_doh.go`, `transport_h3_proxy_resolver.go`, `net.go`, `metrics_persist.go`, `provider/`, `internal/urnettools/`. **Files added**: `net_http_doh_roots.go`, `net_http_doh_servers.go`, `net_http_doh_plain_fallback.go`, `provider/dns_settings.go`, `testdata/doh_chains/`.

**Behavior**:
- Backups (`BackupDohServersIpv4` and `BackupDohServersIpv6`) are asked only when no primary sends a DNS response. The shipped backups go only with the shipped primaries, so a caller that replaces the primary list keeps its names on its own servers.
- Named servers (`SetUserDnsServers`) apply to running caches. Resolvers marked `fixedServers` and `DohCache.Forward` never use them.
- `testdata/doh_chains` holds each resolver's certificate chain. `TestDohRootsVerifyTheShippedResolvers` checks them against the built-in roots as of the day they were recorded. A new default or backup server needs its chain there.

**How to Identify in New Upstream**: search for `BackupDohServers` or `userDns` in `net_http_doh*.go`.

---

## Updater Safety, State Directory Warning and Operator List Signature Display

**Purpose**: keep an update from overwriting a package manager's file, and tell the operator about a lost state directory, a missed release and a moved operator.

**Files changed**: `internal/urnettools/package_manager.go`, `internal/urnettools/release_public.go`, `internal/urnettools/update.go`, `internal/urnettools/update_tool_first.go`, `provider/state_persistence.go`, `provider/release_check.go`, `provider/run_checks.go`, `provider/bt_operators.go`, `provider/bt_operators_supervisor.go`, `provider/main.go`, tests and docs.

**How to Identify in New Upstream**: search for `findPackageManager`, `sameReleaseVersion`, `startReleaseCheck` and `signed by the subnet owner's key`.
## Operator Self-Registration

**Purpose**: a new operator directory should not need a flag for its first start.

**Files changed**: `provider/operator_clientauth.go`, `provider/main.go`, `provider/cli_front.go`, `provider/bt_operators.go`, tests, `docs/Multi-Operator.md`.

**Behavior**: an operator child with a network sign-in that names no client, no `.provider.key` and no `.client_jwts.json` registers by itself.

**How to Identify in New Upstream**: search for `providerDirectoryRegistersItself`.

**Sync notes**: keep the `QuietLog()` gates around the hidden lines, keep `noteBackendRequest` at the end of `httpSerial` and `HttpParallel`, and never gate an error or state change line.

## Refused TCP returns are sent again (2027-01-01)

**Purpose**: The provider's user-space TCP never resends. A return that the client's send queue refused after `WriteTimeout` was lost, and the download on that connection stalled for good. This helps clients on slow, filtered or mobile paths.

**Files Modified**: `ip.go`, `ip_reply_key.go`, `ip_icmp.go`.

**Behavior**:
- Data, FIN, SYN+ACK and pure ACK packets from a flow's own goroutines are offered again until the send queue takes them, or the flow, client or provider ends. `ReturnSendRetryTimeout` (10 ms) is the pacing floor.
- After the origin closes or fails, the flow is canceled only when its queued packets are sent.
- A canceled flow (idle timeout, client reset, dead client sweeper, closed nat) drops what is queued and sends no reset, as upstream does.
- When the upload side ends the flow (client FIN, or a failed or timed out write to the origin), the client still gets the queued packets and the reset, one attempt each. The rest is dropped after `TcpBufferSettings.WriteTimeout`.
- After `RemoteUserNatProvider.Close`, nothing more is sent.
- A dead client is still released: the flow's idle timeout and the dead client sweeper cancel the flow.
- UDP and ICMP returns, and `RemoteUserNatProvider.Receive`, make one attempt.

**Sync notes**: upstream has its own retry (`retryReturnSend`, provider return queues) and TCP return recovery (`ip_tcp_return_recovery.go`). Take theirs when it is ported. Do not pass the flow context to `SendWithTimeout` as `Ctx`: here a canceled send cancels the whole send sequence.

