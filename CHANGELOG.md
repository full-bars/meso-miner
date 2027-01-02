## [Unreleased]

### Service errors

- **A failed service says why.** On Linux with systemd, `urnet-tools start`, `restart` and `status` now add a plain reason and one next step when systemd reports that the provider service is failing, for example when the provider file can't run or the provider ran out of memory. `update` adds them when an update fails and the service is failing too. These commands check once and do not wait, so a provider that dies after the command returns is not reported by that command. The same two lines appear in the events panel of `top`. Other systems show the same output as before.

### Extender

- **`urnet-tools extender setup` is easier.** On Linux there is no menu now. Setup shows what it will change, asks once (`Continue? [Y/n]`) and prints what works. It uses the sysctl setting, which lets other local users open ports 443 and above, and prints the undo command. It removes the file capability of an earlier setup in the same step. `--route=capability` and `--route=skip` still work. `-y` and `-f` ask nothing.
- **Setup no longer fails on the port of your own provider.** A provider that took TCP 443 during setup is reported as working. Another program on a port is named, with what to do.
- **UDP extender ports recover without a restart.** When UDP 443, UDP 4053 or UDP 53 fails to bind at start, the extender now retries the missing port every 3 minutes without interrupting carriers already serving, then refreshes status, port mapping and activation. A port refused for lack of permission logs once per state and reminds no more often than every 30 minutes.

### Updates

- **`urnet-tools` reaches the new provider right after an update.** After a zero-downtime handoff on Linux, the old provider process stays for up to 30 seconds. An update run in that window could signal the old process, report that the handoff was not confirmed, and leave the previous version running. The tool now picks the process that owns the control socket. If an older `urnet-tools` shows this, or reports `2 providers found` for one unit, wait 30 seconds and run the command again.

## [v2027.1.1-1140211060-meso] - 2027-01-01

- Settle accepted acknowledgements before closing a send sequence.
- Keep a usable UDP socket open when a retried packet fails.
### Provider traffic

- **A stalled client no longer breaks a download.** When the send queue of a client refused a TCP packet for the whole 30 second write timeout, for example on a slow or interrupted connection, the provider dropped it and the download on that connection stopped for good. The provider now sends that packet again until the send queue takes it or the connection ends. A connection that the provider closes for being idle no longer sends a reset.
- **A refused return packet gives its buffer back.** When the send queue of a client refuses a return packet, for example because the client left or the queue stayed full, the provider now releases the pooled buffers of that packet.

### Contract requests

- **Retries are spread out.** A connection that waits for a contract asks again after about 1 second, and then waits longer each time, up to about 5 seconds. Each wait varies, so connections that were refused together do not ask again together. Before, each one asked every 5 seconds.
- **A rate limit holds only the refused client.** After a 429, that client sends no contract request for about 5 seconds, and for about 10 seconds if the refusals go on. A 429 no longer counts as a platform failure, so it no longer holds the other clients. A failed control message also backs off, up to 30 seconds, where it was sent again every second.

### Secure DNS handshakes

- **A verified certificate chain is reused.** The DoH clients remember a successful chain verification for at most one hour, inside the validity time of every certificate. The server name and the server's proof of its key are still checked on every full handshake. This saves CPU. Windows, macOS and iOS with the system roots verify as before.

### API requests

- **A retried request sends its whole body.** When the provider tried an API request again on another route, the second try could carry an empty or cut body. Every try now reads its own copy.
### A second route to the platform api

- **Api requests can go through the alt service.** Beside its other routes, the provider now tries two more: HTTP/3 on UDP 443 (`alt h3`) and the same carried in DNS packets on UDP 53 and 4053 (`alt whodis`). Both go to the space's `alt.` host and keep the api's host name for the certificate. Until a route through `alt.` has worked once, it waits for the other routes: it starts after 3 seconds without an answer, or at once when they have failed. The DNS route always waits in this way. This can help where TCP 443 is blocked or reset. A test from one Linux host got answers on both routes. It was not tried on a blocked network.
- **A proxy never uses these routes.** A proxy identity opens no UDP socket and looks up no `alt.` name.
- **`URNETWORK_ALT=off` turns them off**, together with the alt host for the H3 and DNS carriers.
- **With `platform_auth on`, checked hosts do not use the alt routes**, because those routes cannot run the server check.
- **Route counts.** `/metrics` adds `urnet_api_route_requests_total`, `urnet_api_route_payload_bytes_total` and `urnet_api_route_latency_seconds`, by route and by direct or proxy. The health log adds a `[health][api]` line, and `urnet-tools status` lists the routes and names the fastest.

### DNS lookups

- **Only a real answer is an answer.** A DNS over HTTPS server that sends a sign-in page, a cut message or an answer to another question now counts as failed, and the other servers are asked. A truncated answer without a record no longer says that a name has no address. When every server sends such an answer, a platform name that has the plain DNS fallback (no connection region set, no proxy) can now be asked over plain DNS, which the local network can read. This helps on captive, filtered and censored networks.
- **Fewer connection attempts left behind.** When a lookup ends while its server is still being dialed, at most two such attempts to each server go on. This saves memory and sockets where resolvers are blocked or slow, and through slow proxies.
- **Old DNS answers are dropped when they run out.** An idle cache no longer keeps expired answers until the next lookup is stored.

### Platform post-quantum check

- **The provider checks the platform's own servers.** Each connection to `bringyour.com` or `ur.network` api and connect hosts is also checked against the pinned post-quantum roots. By default a failed check is counted and warned about (at most once per 10 minutes) and the connection goes on. `urnet-tools set platform-auth on` refuses a failed connection, also closing and dialing again the open connections that did not pass, and `off` skips the check. The check authenticates the server only: it gives no post-quantum confidentiality. The environment variable is `URNETWORK_PLATFORM_AUTH`. `urnet-tools status` shows the setting and the result, and `/metrics` adds `urnet_platform_auth_info` and `urnet_platform_auth_checks_total`. Custom api or connect urls are never checked. The default check also sends the platform a count of the check results. See `PLATFORM-AUTH.md`.
- **Enforcing comes later.** For now the check ships permissive: it warns and never refuses by default. A future release will change the default to enforcing.
- **The platform's post-quantum server check is available to PQ-on clients (log mode).** A client given a `PlatformAuthPolicy` asks the platform's api, WebSocket, H1+ and QUIC connections for a proof certified by the pinned ML-DSA-87 roots and checks it against that connection's TLS exporter. Outcomes are counted and reported, nothing is refused (`PlatformAuthRefuseFromRelease` is empty). The provider setting is described under "Platform post-quantum check" above. The pinned roots come from the owner's key ceremony. Followed api connections are keyed weakly, so a closed connection is not retained. See `PLATFORM-AUTH.md`.

### Extender

- **Every byte the extender moves is counted.** Gossip, the directory feed, probes, the visitor site, name lookups and handshakes now count too. `urnet-tools extender status` and `top` show relayed, extender services and total. The metrics are `urnet_extender_service_bytes_total` and `urnet_extender_all_bytes_total`.
- **The provider logs extender traffic every 15 minutes.** The line `[extender] traffic` shows the bytes moved in that period. These figures are not billable.
- **WebRTC carrier, on by default.** A host with no public inbound address can serve through hole punching. Turn it off with `URNETWORK_EXTENDER_WEBRTC=off`. One extender answers at most 64 sessions at once, and 8 from one source.
- **Carrier switches.** `urnet-tools set extender-tcp443`, `extender-udp443`, `extender-udp4053` and `extender-udp53` turn one carrier on or off. The `URNETWORK_EXTENDER_*` variables set the startup values. All are on by default.
- **Private extenders.** `urnet-tools extender secrets set` admits only clients that hold a shared secret. `urnet-tools extender private set <address>` points the direct slot at that extender.
- **A carrier that stops comes back by itself.** The log names the carrier and says when it serves again. A lost DNS port is named on its own. The DNS port race waits 1 second before the second port.
- **Carrier losses and recoveries** are summarized at most once every 5 minutes.
- **Router port mapping** (PCP, NAT-PMP or UPnP) asks the router to forward TCP 443, UDP 443 and UDP 4053. It is on by default. Turn it off with `URNETWORK_PORT_MAPPING=0` or `--no-port-mapping`.
- **Saved UDP 53 setting beats the environment.** A saved `extender-udp53 on` opens UDP 53 even when `URNETWORK_EXTENDER_DNS53=off` is set.

### Speed test, DNS and HTTP

- **The apps' speed test is answered by the provider.** The test addresses (198.18.0.0/15 and 2001:2::/48, TCP) are answered from memory and never dialed. Speed test bytes are not counted as internet traffic.
- **Default DoH resolvers are checked against the system roots.** Every DoH lookup was refused before, so names went over plain DNS. The Docker image ships the CA certificates.
- **Backup DoH servers** are on by default. `urnet-tools set dns-backup off` turns them off. Default DoH servers are Cloudflare, Quad9 unfiltered and DNS.SB.
- **A DoH redirect stays on the same server.** A redirect to another host, port or plain HTTP fails that server.
- **Plain HTTP stays on the proxy.** An API request does not leave the host past a SOCKS proxy, and an `https://` request that redirects to `http://` is refused.

### Identity and token

- **A repeated missing-client answer goes to the confirmation check.** A sibling client bearer does not prove that a client is gone.
- **The provider parks a slot on an expired account token.** It no longer exits. Sign in again with `urnetwork auth -f`.
- **A saved login is checked before reuse.** A login for another network or a non-matching client is not reused.

### Fixed

- **A panic no longer ends the provider.** A panic in a control command, a slot UDP loop or the sign-in renewal watcher is logged with its stack. A panic in a proxy probe keeps the last verdict.
- **A panic during an identity replacement releases its locks.** Later replacements and hot restarts no longer wait forever.
- **A closed session frees its capacity slot.** A session that left the map could be refused at the limit while a slot was free.
- **A verified visit is no longer counted as TLS only** after a restart that races a session epoch promotion.
- **The Tailscale `/metrics` check reads the answer.** A served `/metrics` on the Tailscale port is not reported as a failure.
- **Docker login panics** are logged as `PANIC: [redacted]`.
- **Uninstall removes the command links and PATH block** that the installer added.
- **A DNS-over-HTTPS lookup no longer stays registered after it ends.** The cache kept a reference to every lookup until the provider stopped. Each lookup now removes its reference when it ends (`net_http_doh.go`).
- **A proxy keeps its login when one of its auth keys becomes null.** A proxy can take its login from more than one auth key. `proxy.state` now records every key name behind the login in use. Removing one key no longer stops a healthy proxy. A removed account at the same gateway address still stops.
- **Every gossip resource limit has a value.** An omitted, zero or negative limit used to mean no limit. Each bound is filled from the role's default, and each connection has a memory cap.
- **The extender's WebRTC carrier logs only errors from the WebRTC library.** Debug detail had shown client candidate addresses in the operator log.
- **A piped secret reaches `urnet-tools` under sudo.** The login user read the piped input before sudo re-ran the command, so the secret was empty. The command now elevates first and keeps the input.
- **The direct slot keeps using the private extender.** With a private extender set, the direct slot and its token refresh no longer reach the platform directly.
- **A bad private extender file stops the direct slot.** Before, the error was logged and ignored. The direct slot and the token refresh refuse to start, and `urnet-tools status` shows the configuration error.
- **Last-resort dial routes wait 3 seconds.** They start after the main routes, unless every main route fails first. On a network where a last-resort route already won, they start at once. A network change resets this.
- **The provider log prints `avg_util=n/a` when no contract was acquired.** Before, it printed `avg_util=0%`, which read as zero use.

### Held clients

- **`urnet-tools proxy doctor` tests held proxies.** It tests held proxies (held by a cap or by the client limit) through the proxy itself: TCP connect, SOCKS5 handshake and auth, DNS through the proxy, and three small HTTP GETs with timing, about 3 KB per tested proxy. The report says which step failed and how many were tested. 20 or fewer held proxies are all tested; more are sampled at random across sources (10 percent, at least 20 and at most 50) and `--test-all` tests every one. `--dry-run` skips the tests; `--json` carries them in `held_tests`.
- **See why the client limit holds your providers.** `urnet-tools status`, `top` and the health log count the causes (network checks, reliability, unknown). `urnet-tools proxy doctor` and `proxy health` list each held proxy with its check status and next check time.

### Proxy counts

- `proxy summary`, `proxy activity` and the Windows and macOS `status` panel show the running provider's counts. They no longer count lines of `proxy_health.state`. Without a running provider they say so.
- A proxy whose login or connection attempt failed shows as "failing to log in" instead of "connecting". The `[health][proxies]` line adds `login_failing=`.
- The health verdict counts connecting and waiting proxies and says how many proxies are serving a client. The diagnostic bundle names proxies held by the trim cap apart.
- "recovered" and "lost" count dropped connections that came back and connections that dropped. First connections and platform client limit holds are not counted.
- `proxy doctor` counts a proxy as up only when the running provider says so. Proxies it only knows from the saved state are listed as "Saved proxies".
- Proxies waiting under the reconnect budget show as "waiting to reconnect" instead of "connecting".
- `proxy_health.state` counts proxies without the direct connection and lists `DEAD` where it said `NEVER UP`. A proxy down for a week is dead in every view.
- `proxy activity` no longer shows the previous run's traffic table as current. The `top` overview counts held and trim capped proxies in its total.
- The warmup line says "warmup over" and how many proxies are down or held. The top alert no longer counts proxies the trim cap keeps from starting. `status` shows the trim cap only when there is one.

### Security

- Root's `urnet-tools` and `urnet-docker` no longer count as provider builds, so a process with the provider's name cannot make an update replace them.
- Root updates of a provider in another account's home use that account's rights for backup, install, rollback and recovery. Before, any account on the host could make a root update write a file into a system directory by running a process with a chosen path.
- `urnet-tools` run as root no longer starts the account's provider binary as root to read its version.
- Root updates and provider commands refuse a root process that is not a provider build. Before, any account could start a setuid program under the name `urnetwork`, and a root update replaced that program.
- `sudo urnet-tools` on macOS runs the account's provider binary as the account, not as root. The login and update agents, and `self-heal` without a target, write to the account's home with the account's rights.
- Root changes a unit file outside the account's home only when it has the name of the unit. The account's own service manager reports that path.
- An update by root keeps the account it checked until the new file is in place, also under `sudo` on macOS and in a rollback. It changes a provider in another account's directory only when a provider build is installed there and nobody else can change the path.
- Recovery of a deleted provider binary no longer copies the program of one account into the home of another account.
- Root changes a user unit and its drop-in with the account's rights.
- A provider binary that leaves a child running can no longer hold the version check open.
- Root has its own copy of `urnet-tools`. `/usr/local/bin/urnet-tools`, `urtop` and `urlogs` are launchers that start it for root, and start the account's own copy for the account. See `docs/root-safety.md`.
- `urnet-tools extender setup` gives the port capability only to a provider build.
- The OpenRC installer links root's `urnet-tools` to root's copy also when the install is in a home, and changes the owner of the state directory only inside the service account's home.
- Root uninstall on Unix checks both removal paths before stopping the provider and keeps directory handles open so a changed link cannot redirect cleanup.
- Root uninstall with `sudo` on macOS and FreeBSD accepts the state under `$HOME` of a stopped install. A symlinked `/usr/local` or `/opt` that only root can change is followed. A relative or unclean binary path is left in place with a warning and the rest is still removed.
- Root uninstall on Unix removes a binary outside the provider's home only when it is a provider build. A process is found by its name, which any user can set.
- The fleet payout wallet check (`urnet-tools fleet wallet set` and `clear`) holds the pin lock, so a change does not land during a pin, signature or resend. The provider reads the check again before each commit. Every saved sibling slot of the same network is checked for a different wallet pin. A state file that is not a regular file stops signing.

### Provider identities

- A running slot can recover a client removed on the website. It renews the same ID first and saves a replacement before it rebuilds the session. Use `urnet-tools set identity-self-heal off` to disable replacement.
- Replacements are paced. Replacement creates are spaced about 5 seconds apart, and a slot waits 24 hours between its replacements. A clear refusal holds every slot for 5 minutes, doubling to 1 hour while refusals continue.
- A replacement needs the saved login to match the client it replaces. A renewal that another client writer displaced is refused and does not save its token.
- A repeated missing-client answer from the account sign-in goes to the confirmation check. A client bearer for a sibling client never proves that a client is gone.

- **Top 200 spots need no command.** When a network claims a Top 200 spot from the app, a chosen provider checks the fleet binding and signs it with its own client key. The fleet hotkey is never on the host. `--no-fleet-auto-sign` or `URNETWORK_FLEET_AUTO_SIGN=0` turns it off. `provider fleet leave` ends a binding, and `provider fleet reset` accepts a changed coldkey or hotkey. A running provider asks the platform about its network at random times, at most every ten minutes.

- **Private extenders.** `urnet-tools extender secrets set` makes this host a private extender that requires a shared secret and skips public activation, discovery and gossip. `urnet-tools extender private set <address>` points the direct slot's platform connection and JWT refresh at a private extender and nothing else. Secrets stay in 0600 files, never in argv, logs or status. An invalid configuration fails closed. Ordinary DNS still answers on UDP 4053 and 53 without a secret. See `docs/Extender.md`.
- **Saved UDP 53 setting beats the environment.** With a saved `extender-udp53 on` (or `URNETWORK_EXTENDER_UDP53=on`) and legacy `URNETWORK_EXTENDER_DNS53=off`, UDP 53 opens; the saved setting now wins, where before the environment did. Set `extender-udp53 off` to keep UDP 53 closed. Other hosts are unchanged.
- **WebRTC carrier, on by default.** An extender can now be reached by ICE hole punching, with the offer sent through the platform to the direct slot. It opens short-lived UDP ports and asks public STUN servers for the host's address. It opens no fixed port. A host whose TCP 443 is held by another program is now offered this way, and its UDP ports are then bound too. Direct-slot dials to other extenders can use it. Proxy slots do not. Set `URNETWORK_EXTENDER_WEBRTC=off` to turn it off.
- **A carrier that stops is brought back.** One failed accept, a failed UDP socket or a panic in one carrier no longer closes every carrier for the life of the process. Each port is rebuilt on its own, after about 1 second, doubling to 5 minutes.
- **No client address in the extender's failure output.** Refusal log lines and the failure handler carry only the kind of failure. Request details logged by the HTTP server are dropped, and a panic in a request handler logs where it happened.
- **A forward under a `*.` allowed host must be a host name.** Other text that only ends in the suffix is refused.
- A lost or rebuilt carrier updates the status, the activation and the router port mapping.
- **A refused login is not posted with again.** When the platform answers 401, the slot stops its timing reports and, on the direct slot, its activation posts. It says so once with the slot's name, and once more when a post is accepted. A renewed login posts again. An unchanged login is tried once a day. A 403 and other failures are retried as before. Before this change each such slot retried its timing report every 30 seconds. With hot restart on (the default), a restart reuses a saved login until it expires, so it does not give a new identity before then.
- **A revoked extender key is posted again after a random wait of up to 5 minutes**, so that many hosts do not post at the same moment.
- **Extender messages say whether to act.** A failed or rate limited probe and a lost gossip mesh now say that there is nothing to do or that traffic is not affected. A rate limited probe waits for the extender's `Retry-After`.
- **The camouflage name list takes less memory.** The first load and each dial that picks a name allocate far less, which counts on hosts with many proxies.
- **IPv6 traffic per proxy is saved.** The IPv6 part of each proxy's totals now survives restarts. `proxy_traffic.state` shows it in the `IPV6 BILLABLE` and `IPV6 TOTAL` columns, and the urtop IPv4 / IPv6 page shows the billable sum for proxies and, apart from it, for the direct connection. That line and the log count a failed IPv6 dial only when the proxy is known to reach IPv6. Traffic from before this version counts as IPv4.
- **Count of users' IPv6 connections through proxies.** The provider counts how many worked, failed, and were rescued because a user's IPv6 dial is now always tried. It shows on the urtop IPv4 / IPv6 page, in `/metrics` as `urnet_client_ipv6_*`, and in the important log as `[ipv6][client]`. The counts survive restarts.
- **The proxy traffic report shows IPv6 per proxy.** `urnet-tools proxy traffic` adds IPv6 billable and total columns. The totals survive restarts.
- **Fewer DNS lookups from the proxy UDP check.** The IPv4 address of the STUN server is kept for 60 seconds. An unanswered check looks it up again early.
- **Quiet log level (opt-in).** `urnet-tools set log-level quiet` (or `URNETWORK_LOG_LEVEL=quiet`) hides the successful `[net][s]select` lines, `[contract] acquired`, `closed` and `checkpointed`, `contract set`, the per-tag pool lines and the per-proxy `[traffic]` lines, live, with no restart. A `[health][backend]` summary every 5 minutes replaces them, at `quiet` only. A warning when a proxy has no good backend request shows at both levels, and at `normal` it is coalesced to at most one warning and one recovery line every 5 minutes. Errors, warnings and state changes stay. The default stays `normal`.

- **urtop shows how many bytes are moved for each billable byte.** The Total traffic panel title adds `wire 1.8× billable`, both directions together over the graph window. It is left out when almost nothing billable is moving or the title does not fit.

- **urtop shows the proxies held by the platform beside the heatmap counts.** The Health heatmap legend adds `<n> held by the platform` when the platform's client limit is holding any, hidden at zero and shortened to `<n> held` or dropped on a narrow panel so the state counts stay readable.

- **A closed SCTP association lets go of its timers.** The rtx and ack timers keep the association as their observer, and the Go runtime can hold a stopped timer and its function reaches, so a closed peer connection stayed live in memory. Closing the timers now clears the observer.
- **`urnet-tools diag --share` replaces the server's public address behind NAT.** The share archive replaced the host's network card addresses only. The address the platform sees, logged on the `activate address` line and the extender health line, stayed in the archive although `SHARE-NOTES.txt` says the server cannot be located from it. Both addresses are now replaced with server-ip stand-ins.
- **`urnet-tools optimize` sets the open files limit on a system service.** Run as root, the installer compared the unit's `User=` with root, so the limit went into the user unit's drop-in that the system service does not read, and the restart reported that the service was not running. It now finds the unit owned by the invoking user, writes the drop-in under `/etc/systemd/system/urnetwork.service.d`, reloads systemd and restarts the system service.

### Connection region and recovery

- **New `connection_region` setting.** `urnet-tools set connection-region <cn|ir|kz|ru|off>`. Off by default, live, stored only on the machine and never sent. With a region, the platform's names are looked up over DoH only, with the region's DoH servers ahead of the defaults (cn, ru). There is no plain DNS fallback, and plain servers in `dns_servers` are ignored for these names with a warning. The setting does not hide the provider: the local network still sees the platform's address, and the name in the TLS handshake unless ECH is used.
- **Iran warning for `connection-region`.** In tests from Iran in December 2026, the built-in encrypted DNS servers did not answer. With this region set, the provider may not find URnetwork. Leave the region off unless you have an encrypted DNS server that works from Iran. To add one, use its IP address, for example: urnet-tools set dns-servers https://192.0.2.10/dns-query (put your server's address in place of 192.0.2.10; its certificate must cover that address). With the region off, the provider can fall back to plain DNS, which your network can read.
- **New `connection_recovery` setting.** `urnet-tools set connection-recovery on` lets sign-in and API requests go through an extender when a direct connection fails. Off by default. The tool first says what a relay learns. Turning it off ends such requests at once. Proxy slots, platform transports and the extender activation never use it. With `--all-operators`, each operator needs its own permission.
- **An unreadable region never becomes off.** The provider still starts, uses encrypted DNS only for the platform names and says so. A region on the base install also covers the `--all-operators` children.
- **A node that cannot get online says so.** The log (once for an outage), `urnet-tools status` and `top` say what failed, which settings to try and what each one reveals.
- **Regional plain DNS lists are updated.** `ir` lists Shecan and Electro. `kz` lists Cloudflare and Quad9 (was Google). `ru` lists the NSDI recursive resolvers. `tr` and `tm` have no list. These are plain DNS servers, and `connection-region` does not use them for platform names. With `ir` or `kz`, platform names use the default DoH servers.

### Extender

- **The log says when a carrier is lost or recovered.** At most one `[extender]` line per 5 minutes counts the losses and recoveries of tcp 443, udp 443, udp 4053, udp 53 and WebRTC. A window without a change writes nothing, and pending counts are written when the provider stops.

### Monitoring

- **Every byte the extender moves is counted.** Gossip, the directory feed, probes, the site for visitors, name lookups and handshakes were in no counter. `urnet-tools extender status` and `top` show relayed traffic, extender services and the total, and keep the lifetime figures across restarts. `/metrics` adds `urnet_extender_service_bytes_total{service,carrier,direction}` and `urnet_extender_all_bytes_total{direction}`. The existing relay counters keep their meaning.
- **Menu rows can be clicked in `top`.** A click on a row steps it forward, the left arrow steps it back and a click outside the menu closes it. Before, any click closed the menu.
- **The capability scan view fills the screen.** While a scan runs, `top` draws the scan radar over the whole terminal and returns to the dashboard when the scan ends. `Esc` returns early without stopping the scan. The per proxy results refresh every 5 seconds during a scan.
- **Encryption in status and top.** `urnet-tools status`, and the `N` popup of `top`, show post-quantum, classical and TLS only figures, now and all time. A figure the provider does not report reads `unknown`. `/metrics` adds the live `urnet_peers_tls_only` gauge.
- **Proxy health metrics use live health.** `urnet_proxy_health` puts a proxy that was up only in the saved state under `last_known_up`. `urnet_proxy_saved_unreached` counts the proxies that were up at startup and not reached yet.
- **A "TLS only" count.** Peers served without end to end encryption, for example apps with post-quantum turned off, were in neither the post-quantum nor the classical count. The `[lifetime]` line now shows `tls-only=`, and `/metrics` has `urnet_peers_tls_only_total` and `urnet_lifetime_peers_tls_only_total`. It counts peers, not sessions, when a peer leaves.

### Changed

- **The default DoH servers changed.** They are Cloudflare (`1.1.1.1`, `1.0.0.1`), Quad9 unfiltered (`9.9.9.10`) and DNS.SB (`185.222.222.222`, `45.11.45.11`). Google Public DNS, OpenDNS and the filtered Quad9 address are no longer defaults. You can still name them with `urnet-tools set dns-servers`.
- **DoH prefers faster servers.** The provider keeps each server's response time in `~/.urnetwork/.doh_speeds`. A network change clears it. Slower servers are still asked at times.
- **A refused DoH server no longer delays the next one** in the extender's DNS forwarder.
- **DNS carriers fall back to the older domain.** When the preferred domain gets no answer for 1.5 seconds, the provider uses the older one for 10 minutes on that network.
- **The DNS carrier API dialer starts later.** It waits 3 seconds for the other dialers, unless they all fail first or it already won on this network.
- API clients limit concurrent HTTPS connections per host to reduce handshake bursts after network changes.
- **A signed-in operator directory registers its client by itself.** A child of `provide --all-operators` whose directory holds a network sign-in that names no client, and no client history, no longer needs `--allow-client-registration` for its first start. A missing `.provider.key` beside client history, a sign-in that names a client, or no sign-in still refuses.

- **Send window counters, peer clamp and optional growth.** A send sequence now stays within the receive window its peer advertises for 30 seconds after the peer reports holding data out of order, and the ack decoder reads that field. `/metrics` reports time blocked on the window, peer advertised windows and minimum round trips. `urnet-tools set send-window-growth on` (beta, off by default) lets a window grow on long fast paths from one 32 MiB budget, and `send-window-peer-limit off` turns the clamp off. Both keys apply live and persist.
- **Receive holds cap retained memory separately from message bytes.** The out-of-order hold still accepts message bytes up to `ReceiveQueueMaxByteCount`, while the memory it keeps (wire buffers, decoded frames and frame records) has its own limit of the larger of 16 times that value and 16 MiB, so small packs under loss are not refused before their sequence can recover. Each decoded frame record is charged 96 bytes, and a Pack with more than 64 frames is refused at decode. Full-size and 576-byte Packs are held in the same number as before.
- **A nack naming a full open contract is refused without a panic.** A no-contract peer that named such a contract fell through to the no-contract rule after the debit failed, and the head then credited a contract with no debit. The named contract is now authoritative.
- **A local plain HTTP refusal no longer counts against an extender.** A refusing route sends nothing from this host, so the refusal says nothing about the extender. The dialer now records no success or failure for it, and a healthy extender is not held or removed because of it.
- **The streaming POST follows the caller strategy.** The streaming POST ignored the caller strategy and used a default client, sending the body and token from the host past a SOCKS proxy or extender. A replayable body now follows the strategy routes like a keyed POST, and a one-shot stream uses the strategy settings dial path with the redirect policy and keeps no idle connection.
- **`urnet-tools update` never replaces a binary that a package manager owns.** A `managed-by` marker file, or winget's package folder, makes `update` and `self-update` print the package manager's command and replace nothing.
- **A version with and without the leading `v` is the same release.** `urnet-tools update` neither reinstalls a current binary nor fails the check that proves the new one runs.
- **The provider says when its state directory will not outlive its container.** It prints a framed warning at start with the volume that keeps the directory.
- **The provider says when a newer release is out and nothing installs it.** It checks two minutes after start and every six hours, and never installs anything. `URNETWORK_NO_RELEASE_CHECK=1` turns the check off.
- **`provider operators` prints the signature of the operator list.** The logs name the list serial and say when a signed list moved an operator's endpoints.
- **Numbered release candidates update in order.** Automatic updates now recognize rc10 as newer than rc9 and do not move back to rc9.

- **The port 443 question appears when `sh` is dash.** The installer read the sysctl port threshold with a shell `read`, which in dash returns only the first digit. Debian and Ubuntu users saw no offer, no setcap question and no warning. The whole value is read now. The installer tests run the script with dash where it is installed.
- **A failed or interrupted system service setup keeps the provider running.** The restart check reads the service state and main pid in one call and accepts only a real pid, so a failed restart is never reported as success. Ctrl-C at any point rolls back the system units, stops and disables them for the next boot, and enables and starts the user service again if it was running. Rollback now uses `disable --now`. When a dropped SSH session leaves sudo unable to ask for the password, rollback writes the uninstall request, which needs no sudo, and waits for the installed path unit to remove the units. If system units remain, the user service is not enabled next to the enabled system service. Rollback runs once per failed setup and an interrupt removes the temporary directory. A restart request clears a failed start state first, so repeated restarts do not hit the start limit. A failed `--system` setup warns, finishes the usual install (version file, PATH links and shell files) and then returns an error.
- **The system service needs no sudo after the install.** With `--system`, `urnet-tools restart`, `stop` and `uninstall` failed with `Access denied`. The installer now adds one root path unit for each action, and `start`, `stop`, `restart`, `auto-start`, `update` and `uninstall` work as your user. The request files are in `/var/lib/urnetwork-requests`, and the root units take `systemctl` only from `/usr/bin` or `/bin`. It also turns on lingering, so automatic updates run while you are logged out, and `auto-update` changes your user timer.
- **Setting up the system service fails safely.** A failed `sudo` step or a service that does not become active leaves your user service in place and removes what was added. A `urnetwork` system unit that is not yours is never overwritten. With a release whose `urnet-tools` cannot control the system service, the installer keeps the user service and says so.
- **An old update timer is repaired.** `urnet-tools auto-update` fixes a timer whose `Unit=` line started the provider instead of the update.
- **No false warnings after an update.** `urnet-tools update` no longer asks for `sudo setcap` when the system unit already grants port 443. On systemd 249 (Ubuntu 22.04) it no longer reports that the SIGPIPE restart setting is missing when it is set.
- **A failed sudo at the port 443 question leaves the provider running.** The installer asks for the password before it stops the user service.
- **The port 443 question sets up the system service.** On a systemd host the Linux installer now offers the same system service that `--system` sets up instead of `sudo setcap` on the binary, which an update can remove. The question is still one yes or no and asks for one sudo password. The unit runs the provider as you, not as root, with `CAP_NET_BIND_SERVICE` granted at every start. Saying no leaves the provider as it is. A low `net.ipv4.ip_unprivileged_port_start` threshold of 443 or lower is not blocked and the installer asks nothing. Where `--system` cannot work (OpenRC, no systemd init, no sudo or a container without systemd), the question keeps the `sudo setcap` route. A non-interactive or `-y` run never asks or uses sudo and prints the `--system` command instead.
- **`urnet-tools proxy doctor` reports why proxies are missing.** It is a read-only diagnosis of the state files: cached proxies that are not running, running proxies that are not up with the provider's last launch error, the binding cap, and the box time zone. Exit code 0 means no warnings, 2 means warnings (running URL proxies below the target pool size, an enforced memory cap, held or shed proxies, a corrupt cap file, or a local problem verdict such as a stopped provider or no proxy up) and 1 means the state could not be read. Each warning says in plain words what is wrong and what to do, and `--json` carries the same warnings in its `warnings` list.
- **`urnet-tools proxy doctor` says why proxies that are up earn nothing.** The first line is a verdict in plain words and the second is what to do next. It tells apart a problem on the box, a reason the platform gives, a proxy the platform is still measuring, and a proxy with nothing wrong, where only client demand decides and cannot be seen. A proxy without a traffic record never counts as fine. A terminal run asks the platform about proxies with zero billable bytes, one per second and at most 100 requests in 5 minutes, one of them for the whole account. A failed run leaves the same 5 minute gap as a finished one. It saves the window count and each answer as the run goes, so a crash or kill keeps the budget and answers, and SIGTERM stops it like Ctrl-C. It keeps the answers for 6 hours in `proxy_doctor_platform.json` (0600, no tokens, client ids or addresses), so later runs cover the rest of a pool of thousands; a verdict from answers older than 5 minutes names the age of the newest one. Causes are grouped with one action each and with the lists, domains or address ranges they apply to. A stopped provider, one that started less than 15 minutes ago and an old traffic snapshot are not judged, and a stopped provider is not asked even where discovery has no stopped row, because the doctor checks its control socket. A list URL is shown by its host only, because its path can hold a download token. The login goes only to the API the provider itself uses, and if the command line of a running provider cannot be read, nothing is sent. `--json` and output that is not a terminal show saved answers and send nothing. `urnet-docker proxy doctor` can ask too.

- Plain HTTP no longer goes around a SOCKS proxy. Released providers dialed a plain `http://` API request straight from the host, also after an `https://` answer redirected to `http://`, so the server saw the host's address and received the token in clear text. The default API URLs use `https`, so with them this needed a server that redirected to `http`. A normal route now sends plain HTTP through the proxy, extender and VLESS routes refuse it and plain `ws://`, and a redirect from `https` to `http` is not followed. Upgrade if your API URL is `http://`.
- WebRTC data channels use a vendored `pion/sctp` v1.12.2 (in `sctp/`) so the send window keeps growing in slow start when the window was what held sending back, even if the send queue is briefly empty.
- The TCP live flow count goes down again when the per-source limit evicts a flow.
- The Linux installer's `--system` option runs the provider as a system service, as your own user, that may listen on TCP port 443 for the extender. It asks for sudo once.
- The provider records 24 hours of vitals on disk, and `urnet-tools diag` shows them. `diag` now takes a light capture by default, can collect logs and stuck bundles, and can write a share archive with identifiers replaced.
- The lifetime moved total in `urtop` now shows the date it has counted from.
- `events.log` no longer gets blank lines between entries.
- On Linux, the important log now counts each minute how often the platform closed a connection for the client limit.
- `proxy.state` now says why a proxy is not running, and the important log keeps the pressure and thrash lines.
- The per-source TCP and UDP flow limit is enforced when a new flow is admitted.
- On Unix systems the state directory is now set to mode 0700 before the control socket is created in it, when the user running the provider owns the directory.
- A provider that runs the extender role behind a home router asks it to forward the extender's ports (PCP, NAT-PMP or UPnP), and replaces the mappings when the bound ports change. Turn it off with `--no-port-mapping` or `URNETWORK_PORT_MAPPING=0`.
- The extender runs connect's camouflage role on its TCP carrier, with the splice off. No key is published yet, because the bundled borrowed-name list is empty. Turn it off with `urnet-tools set extender-camouflage off`.
- `urnet-tools set extender-seed-mirrors` names HTTPS mirrors of the signed extender seed. The provider asks them only when no extender in its directory is usable and the platform does not answer. A seed does not restore the platform connection. There is no mirror by default.
- The provider measures the offset between its host clock and the platform's clock, from the platform's answers. It judges contract deadlines on platform time. The host clock itself is not changed.
- **A DoH lookup no longer follows a redirect to plain HTTP.** The DNS-over-HTTPS client followed an `https` to `http` redirect, which would send the query in clear text. It now returns the redirect response to the caller like the API clients.

- **Usage history counts a returning proxy and a restart once.** A proxy that returned under a new display ID added its saved total again, and a restart whose proxies registered at different times could write a low first row and then count the saved totals again. History now follows each identity across churn, starts each row from the saved counter totals after a restart, and counts a draining HotSwap parent's bytes once.
- **An automatic update no longer goes back a version.** When the latest release in the feed is older than the installed provider or tool, `urnet-tools update` and `self-update` leave it as it is and say so. `--tag` still goes back.
- **The release check after signing verifies the signature.** `scripts/post-tag-check.sh` checks it with the built-in public keys and compares SHA256SUMS with the release assets. The release workflow stops instead of replacing the files of a signed release.
- `urnet-tools` retries a failed signature download, says when it verified a release signature, and tells a mirror operator why a 403 stops the update.
- A half-sent TLS hello to an extender with camouflage on is held for one header timeout, not two.
- Seed mirror requests use the browser TLS hello and User-Agent, retries are spread, one mirror cannot use up the download budget, and every mirror is tried before any retry.
- **`urnet-tools diag` run with sudo reads logs with the rights of the provider account.** Root opened every log path directly, so the bundle could hold text from a file that the account receiving it may not read. Root now follows no symlink on a log, settings or vitals path, and skips a file that the owner of the state directory could not read itself. The same check covers the output file of a running process.
- **`urnet-tools diag` run with sudo writes only inside the bundle it opened.** Bundle files were created and given to the provider account by path, so a path that changed in between could move the write or the change of owner to another file. The tool now holds the bundle directory open, creates every file new, and sets the owner on the open file. It takes only the bundle name from the provider's reply, and the bundle must be in `<state dir>/diag`. If `diag` is a symlink, a stuck-provider bundle goes to the working directory and the output says why.
- **Diagnostic text no longer keeps credentials in quoted keys and authorization headers.** `urnet-tools diag` left the value of a JSON key such as `authToken` or `refreshToken`, `Basic` credentials, and a quoted secret that was cut off at the line limit. The provider and the tool now remove all of them, also inside JSON that was itself quoted. Proxy addresses stay visible.
- **An authorization header value is removed whatever its scheme.** The scrubber only knew a few scheme names, so an `Authorization` or `Proxy-Authorization` header with a scheme such as `AWS4-HMAC-SHA256`, `OAuth` or `Bot` kept the credential that followed it. The whole value now goes to the end of the line, and in JSON it stops at the closing quote so the rest of the object stays.
- **`urnet-tools diag` run with sudo refuses a hard-linked log or state file.** A hard link in the provider's directory could name a file the provider account cannot reach, and a root-run diag would read it. Root now refuses a file with more than one link; an ordinary user's own read still works.
- **`urnet-tools diag` prints the bundle path it opened.** The path from the provider's reply was printed as given, so a different prefix could be shown for a bundle opened under the state directory.
- **Collecting diagnostics from a very large log is quick.** `urnet-tools diag` and the provider read a whole log file to keep its last 3000 lines. They now read at most the last 8 MiB, and `logs.txt` says so when that held fewer lines.
- **A hot swap exit no longer waits on a stalled disk to report a failed vitals flush.** The final flush had a time limit, but the log line about its failure did not. That line now gets half a second.
- Release assets include SHA256SUMS for offline signing. `urnet-tools` updates check the signature when a release has one. A missing signature only warns, so an attacker can delete it and force digest-only verification. The installers and the Docker update scripts do not check it.
- The extender's saved pacing record keeps what the platform accepted and refused, so after a restart the port status reports the platform's answer. A record saved by an older version shows its bound ports as not checked since restart.

### Added

- **Each extender carrier has its own switch.** `urnet-tools set extender-tcp443`, `extender-udp443`, `extender-udp4053` and `extender-udp53`, or the matching `URNETWORK_EXTENDER_*` variables. All are on by default. With all four off and the WebRTC carrier off, the extender stays idle.
- **WebRTC sessions are limited.** One extender answers at most 64 sessions at once, and 8 from one source.
- **A lost DNS port is reported on its own.** The log names the port and the status keeps its error until it serves again.
- **The DNS carrier waits longer before it tries the second port.** It waits 1 second, not 250 ms. It drops a silent attempt after 2 seconds when memory is short.
- **The apps' speed test works through this provider.** The provider answers the test addresses (198.18.0.0/15 and 2001:2::/48, TCP) from memory and never dials them.

- **Backup DoH servers over IPv6.** The backup list was IPv4 only, so an IPv6-only host got no backup. AliDNS, Yandex, DNS4EU and AdGuard are now also asked over IPv6.
- **Backup DoH servers.** When the default DoH servers do not answer, the provider asks backup resolvers. Each resolver asked learns the name. They are on by default, and `urnet-tools set dns-backup off` turns them off without a restart.

- **Your own DNS servers.** `urnet-tools set dns-servers <list>` takes https DoH urls and ip addresses, comma separated. A DoH url is asked before the default servers. An ip address replaces the built-in plain DNS servers. It applies without a restart, and `off` clears it.

### Fixed

- **Adding proxies no longer turns H3 off.** A node that gains proxies while running goes back to the `h3` default, `direct` (or `on` with `URNETWORK_H3`). Before, it applied `off` until the next restart. `urnet-tools unset h3` on a direct-only node now gives `on`, the same as a restart.
- **Failed extender probes no longer flood the log.** The first failure is written once. After that, at most one line in 5 minutes counts them by cause, such as `network unreachable`, `timeout` or `refused`, for all proxies together. Before, a provider with many proxies wrote hundreds of lines a minute.
- **A large proxy pool no longer looks all dead.** A tile that holds many proxies shows live ones first. It shows `dead` only when all of its proxies are dead. The legend has the exact count of each state.
- **Held proxies are counted once.** The heat map no longer counts a proxy held by the platform as parked too.
- **The sessions row reads `sessions pqe 200 cl 12 tls 3`.**
- **Cut lines in the Extender box can be read.** Hover a cut line to see all of it. Use the mouse wheel to scroll rows that do not fit.
- **The Bytes page (key 9) shows the full Extender status** under its tables.
- **WebRTC extender traffic is counted** in status, top, metrics and the saved lifetime total. The family reads `unknown` when the peer address does not tell it.
- **The Extender box says `conns`.** The number is open connections, so one client can count more than once.
- **The status block says connected and not connected.** `urnet-tools status` shows how many proxies are connected, how many are not connected and why, and how many worked before the restart and are not back yet. `top` uses the same meaning. The direct connection is named beside the count and is not a proxy.
- **Log lines no longer count the direct connection as a proxy.** `[health]` names live proxies and direct on their own lines. It reports connection and disconnection events instead of recovered and lost counts. `[traffic] total` drops `active_proxies`. A direct connection that is down now says why.
- **Log byte units read `KiB`, `MiB` and `GiB`.** The numbers were already binary. `[health][govern]` shows `echoed` with a real unit.
- **Traffic figures are corrected.** Peaks and velocity are compared as rates. `billable_today` includes proxies that are idle on this tick. `earning=yes` needs billable bytes and a connected client. A profit line with no acquired contracts prints `avg_util=n/a`.
- **Proxy counts cover only this run.** A proxy counts as running only when this run reached it. A removed proxy leaves the saved count. A saved "up" grade without a live connection is shown apart as saved and unreached.
- **`urnet-tools top` readings are kept honest.** One slow reply no longer drops the live readings. An old or failed reading is no longer shown as live. The CPU view says why it has no sample. Figures for this run are labelled apart from lifetime totals. Heatmap popups name the last interval and the oldest session age.
- **`urnet-tools` finds providers faster** on hosts with many systemd user accounts.
- **The Now popup keeps its all-time figures.** On a short screen the encryption table in the `N` popup now gives way before the all-time bytes rows.
- **A limited extender keeps its Retry-After.** The provider waits at least as long as the extender names before it probes again, also when the extender leaves the probe window.
- **Retention telemetry no longer fills the proxy health history.** A retained item acknowledged before its ack timeout no longer logs a `retain_ack` row with a negative held time. Retention rows go to `proxy_retention.log` (rotated at 20 MB, one generation kept), so `proxy_health.log` keeps the dead, recovered and never-up history.
- **Dead default DoH servers are no longer waited for.** After the default servers gave no response, a lookup asks one of them in turn (or one per IP family on dual-stack lists), the backups about a second later, and the other defaults when the backups give no address. A slow working default still clears the down mark when its probe finishes. A "no such name" or empty reply waits for the remaining servers so a slow working default is not cut off, and one taken at a deadline is cached for at most 30 seconds.
- **A false DNS answer for a platform name is dropped.** An unspecified, loopback, link local or multicast address for a name under `bringyour.com` or `ur.network` is dropped in both DoH and plain DNS answers, and the other servers are asked. A private or ULA address from a default or backup server is used only when no server gives a public one, and is cached for at most 30 seconds without serve-stale. A private address from a server named with `dns-servers` is trusted directly.
- **`/metrics` behind `tailscale serve` no longer reads as a failure.** When another program holds the Tailscale port and forwards it to this provider, the start-up line now says `/metrics` is already reachable there. The provider checks this with one request to that address. If the request does not arrive here, the line says `could not serve /metrics`, as before.
- **An expired account token no longer stops the whole provider.** One proxy that saw the expired token made the provider exit with code 78, and the restart exited again. Now that proxy waits for a new token. Sign in again with `urnetwork auth -f`; no restart is needed. Proxies with a valid saved identity start and keep running, also after a restart. The provider still exits with code 78 at start when nothing can run. Containers with `USER_AUTH` and `PASSWORD` sign in again while the provider runs.

- **A client's IPv6 connection through a proxy is always tried.** After three failed IPv6 connections the provider refused every IPv6 connection through that proxy for 15 minutes, its clients' included. That rule now covers only the provider's own connections.

- **`urnet-tools sn-status` and `urnet-tools proxy doctor` honor `dns_backup`.** Both build their own connect strategy outside a provider, so a saved or queued off now turns the backup DoH servers off for their platform requests too.
- Windows installer: a provider or tool file that cannot be replaced now stops the install, and the old file goes back in place. Before, the installer could delete the provider or keep the old one and still report the new version. An update while the provider runs now works and says that a restart is needed.
- OpenBSD installer: the message for a link that could not be created now says that the command needs root.
- **The FreeBSD installer can update a provider that is not enabled at boot.** With `urnetwork_enable=NO` the service command refuses a plain restart, so every update of a provider started by hand failed and rolled back. `start`, `stop` and `restart` had the same problem.
- **A FreeBSD or OpenBSD update keeps the backup until the new provider has stayed up.** A new version that exited right after the start was reported as installed, and the previous binary was already deleted.
- **The FreeBSD installer stops when it cannot write the service script.** The script was overwritten in place with no check. On a full disk it ended up empty, and an empty script passes every service command, so the installer reported success while the old version kept running and nothing started at boot.
- **A FreeBSD or OpenBSD update that is interrupted goes back to the previous provider.** A dropped session between the stop and the start left the provider stopped. Every exit after the binary is replaced now puts the backup back and starts it if it ran before.
- **The macOS installer checks that the service starts, and goes back when it does not.** It waits until the old provider has stopped before it loads the new one. If launchd refuses the new version, if that version exits at once, or if the session drops, the previous binary is put back and started. `start` and `restart` report a failure.
- **A macOS update no longer writes into the running provider.** The new binary and the launchd file are written beside the old ones and renamed, so a full disk cannot leave a cut provider that never starts again.
- **The installer names the drop-in settings that a move to the system service leaves behind.** Settings such as a state directory in `~/.config/systemd/user/urnetwork.service.d/` do not apply to the system service, so the provider could start with another login and no warning.
- **The install command shown when there is no terminal keeps your options.** It dropped `-t`, `-i` and `--system`, so a pasted command could install another version or use another path.
- **A Linux install that fails or is interrupted after it stopped the provider starts it again.** A full disk, a failed setup step or Ctrl-C could leave the service stopped, and on OpenRC the message still said that the provider stays as it was.
- **An OpenRC install that stops early no longer breaks the next service start.** The old install tree in the home of the service user is removed only after the service uses the new one. A linked state directory is refused before anything is moved.
- **The OpenRC installer keeps the login when it refuses a linked state directory.** The refusal now names the directory that holds the login and the commands that move it, or a bind mount. It also accepts a link that stays inside a home that is itself reached through a symlink.
- **DoH redirects stay on the same server.** Redirects to another host or port, or to plain HTTP, fail that server.

- **A network that drops all DoH no longer stops the extender from using the system resolver.** The DoH step of a bootstrap lookup now leaves it part of the time.
- **urtop keeps polling and reading keys while the terminal stalls.** A slow or blocked terminal, such as a stalled SSH link, stopped it from doing both.
- **The sign-in challenge check accepts a challenge that names its operator.** From 2027-01-12 the server writes every sign-in challenge as `Challenge: <token> for <operator domain>`. No released command signs a sign-in challenge, so this date does not affect the wallet commands.
- **`diag --share` hides the server's address when the extender was refused.** The platform's refusal quotes the address it tried. It is now replaced like the server's other addresses.
- **The diag bundle no longer shows DoH URL paths.** A path can hold an account id. Only the host of each `dns_servers` entry is shown.
- **An interrupted install restores the previous provider.** Ctrl-C or a dropped session while the system service restarts now puts the previous binary back and restarts the service. A failed system service setup now says so when the previous provider could not be restored.
- **The Linux uninstall script stops the services first.** If the system service cannot be stopped, for example without sudo, nothing is removed. If the user service cannot be stopped, its files and the provider are kept. `uninstall` in the installer does the same.
- **A slow disk no longer holds up logging.** The client limit summary syncs its line without blocking the reader of the RAM log.
- **A stalled disk no longer holds up the last writes at exit.** Logs, state files and counters now have a time limit, at exit and at a hotswap.
- **The extender secret is no longer written to the log.** A log line could print the whole extender settings, secret included. It now shows the profile, the address and the first 8 bytes of the public key.
- **Windows: `urnet-tools` no longer waits forever for a locked settings file.** It gives up after the same wait as on Linux.
- **Usage history forgets proxies whose stored totals are gone.** The provider kept the last counters of every proxy it ever reported, even after the per-proxy stored total it could be seeded from had expired or been evicted. The heartbeat now drops a baseline once that stored total is gone, so the map stays bounded without counting seeded bytes again.
- **A failed queue restore no longer drops a queued override silently.** When a `set`, `clear` or audit change fails to save, the provider puts back the queued override it had replaced. If that restore itself fails, the reply now says so and names the keys, or names the file that keeps the original queue (`pending_overrides.json.restore.kept`). The rejected-overrides archive is now written with a file and directory fsync.
- **The 24 hours of vitals are a full 24 hours.** The minute-by-minute save cut entries short, so the history could hold less than a day, and a normal stop could lose the last minutes.
- **`diag` with an older running provider** waits long enough for its full capture again.
- **Share copies keep a proxy host** that holds this server's name.
- **A log path swapped for a FIFO** can no longer hang `diag`.
- **Narrow screens** wrap before the lifetime total's date, and an unreadable load average says so.
- **Diagnostics keep no tail of a secret** in escaped single quotes, or of a quoted value that holds a JSON pair. macOS deny entries that use the generic access bits count too.
- **Long proxy passwords are redacted whole.** A credential over 1024 bytes left its first part in the line.
- **Share copies replace every spelling of the server's IPv6 address.**
- **Installer, system service.** A failed reinstall puts the previous binary back and restarts it. Uninstall stops the service before it deletes anything. The lingering warning no longer says the provider will stop.
- **Root uninstall removes the system service units** the installer added.
- **`proxy doctor`** asks the platform nothing with `--dry-run`, does not report `shadow` over an env `on`, names the cap that actually binds, says when answers are old, and says so when most answers are unclear.
- **Updates** order upper case `RC` tags by number, and still update the tool when every provider is newer than the release.
- **Diagnostics run as root honour macOS access lists.** A file or directory whose ACL denies reading or search is left out unless the provider account owns it. The BSDs still go by the mode bits.
- **Diagnostics hide all of a quoted secret.** A value after `token=` or `password=` that sits in escaped quotes and holds a space was cut at the space, so the rest stayed in the log copy.
- **`urnet-tools diag` run with sudo follows file ACLs on Linux.** Root judged the account's access by the mode bits alone, so a file or directory whose ACL denies the account could still be read into its bundle. The POSIX ACL now decides, in both directions, and a file with an NFSv4 ACL that the account does not own is skipped. On macOS a deny entry is honoured (see above). The BSDs' ACLs are not read.
- **`urnet-tools diag --share` replaces the home directory of the provider's account.** Only the home of the user who ran the command was replaced. A share made with sudo could keep a path such as `/home/<name>/...`, which names the account. That home now reads `/home/provider-user`.
- **`urnet-tools diag` run with sudo no longer treats the state directory's group as one of the account's groups.** A log or state file that only that group could read was copied into a bundle that the account may not read. Root now looks up the account's primary and supplementary groups. When they cannot be resolved, a file the account does not own is read only if both its group and everyone may read it.
- **Diagnostic text no longer keeps the second and later values of an authorization list.** Only the first element of a JSON or Go list was removed, so a later custom or scheme-less value reached the bundle and the share archive. Every element is now removed.
- **Diagnostic text no longer keeps the end of a secret that contains a quote.** In JSON that was itself quoted, such as a logged request body, the scrubber stopped at a quote inside the value and left the rest of the token or authorization header in the bundle and the share archive. The whole value is now removed.
- **Secure DNS (DoH) works with the default resolvers.** The DoH client trusted only the two roots pinned for the platform, and no default resolver chains to them. Every secure lookup was refused, so names were resolved over plain DNS after a delay of up to a few seconds. DoH now verifies resolvers against the system roots. The platform connection stays pinned. The Docker image ships the CA certificates. A host with no certificate store (some routers and minimal containers) uses a built-in copy of Mozilla's public roots for DoH only.
- **A warning when names fall back to plain DNS.** After 5 names in a row are resolved by plain DNS with no DoH response, the provider logs `[doh]secure DNS keeps failing`, at most once in 10 minutes. `urnet_doh_plain_dns_fallback_total` counts every such name.
- **On FreeBSD and OpenBSD, setting or removing the update schedule keeps the blank lines in your crontab.** No job was lost, but the layout of the whole crontab was.
- **The provider builds on 32-bit Linux again.** The filesystem type is a 32-bit field there, and it is now converted without a sign so the known types compare right.
- **A clock that steps back corrects the active client count.** A board without a battery clock can start hours ahead and be corrected later. Clients seen before the correction no longer count as active, and a stamp more than a minute ahead of the clock is replaced.
- **Reading a setting of a stopped provider no longer follows a link or waits on a FIFO.** `urnet-tools` now reads the older per-setting files through the pinned state directory, with the same bounded reader it uses for the queued changes and `provider_state.json`.
- **A failed hot swap handoff now exits with the failure code.** When the successor of a handoff dies, the old process exits with code 1 so the supervisor starts the provider again. With a slow disk the main path could exit first with code 0, and a supervisor that restarts only on failure left the host without a provider.
- **Usage history writes no row from a draining process.** During a handoff the old process and its successor write the same history file. A lower row from the old process after one from the successor counted as a reset and added the total again.
- **Usage history keeps going after a damaged counter store.** A store that cannot be parsed is replaced by the next flush. The history now starts over from zero instead of writing no rows until the next restart. A newer or unreadable store still holds the rows back.
- **The traffic counters are written first at shutdown.** The last writes of an exit share one time limit and the counters came near its end. On a slow disk the steps before them could use the time up and lose the traffic since the last flush.
- **A provider killed on a PCP router gets its port mappings back at once.** The PCP nonce now comes from the provider's own key, the same in every run, so the router accepts the new mapping without waiting for the old lease to end. A provider without a key still uses a random nonce. This works from the second start on this version.
- **`dns-backup off` stays off after a restart.** The saved value was matched as written at start, so `OFF` turned the backup servers back on. Off in any letter case now keeps them off.
- **Extender discovery uses the default DoH servers of the other IP family before the backups.** When the default servers answer over one family only, the lookup for the other family asks those servers before a backup server, and each family remembers its own silent servers. The wait for the other family is at most 3 seconds and at most a quarter of the time left. A host whose IPv6 path is dead no longer sends these IPv6 lookups to the backups while the default servers answer over IPv4.
- **A network change clears the down mark on the default DoH servers.** The mark lasted up to five minutes after a move to another network, so working servers got half the time and slow links sent names to the backups. A lookup that began on the old network does not set the mark again.
- **A slow name does not mark the default DoH servers down.** A name whose own servers never reply was treated like a lookup where no default server answered. The mark is now set only when no default server answered any lookup since that lookup began.
- **A repeated DoH URL in `dns-servers` is asked once.** A repeated server took the launch step of the next server, so the default servers were asked later while the named one was down.
- **A `dns-servers` DoH URL that can never work is refused.** This now covers a URL that ends in a bare `?` or `#` and a port outside 1 to 65535. A saved list with such a URL is not applied, and the log shows `[control] failed to apply dns_servers`. Set the list again with a valid URL.
- **Turning the backup DoH servers off also applies to a lookup that is already running.** The backup list was read before the default servers were asked, which can take 15 seconds. A backup request already sent still finishes.
- **Answers from the backup DoH servers are cached for one minute at most.** A backup server near a censored network can return a forged address with a long TTL. The cache caps those answers like the bootstrap plain DNS fallback and does not serve them stale after that.
- **A camouflage splice lookup and dial end after 5 seconds.** The splice is off in this build, so nothing changes for a running provider yet. Before, on a network that drops all DoH, the lookup could hold the connection and its slot for 30 seconds. The DoH lookup gets half of the time, so the host resolver is still reached.
- **The macOS installer finds the launchd domain without `$UID`.** The installer runs under `/bin/sh`, where `$UID` is not guaranteed to exist. It now asks `id -u` once and uses that domain for load, unload and the service check.
- **A Linux update that stops before the service start puts the old binary back.** An exit between the binary swap and the service start restarted the service on the new half-installed binary and left the backup behind. The installer now restores the previous binary first. If that fails, it leaves the service stopped and prints the command to recover.
- **A target that refuses IPv6 no longer suppresses IPv6 through the proxy.** Connection refused, TTL expired and a failed dial to the proxy itself no longer count toward the 15 minute IPv6 suppression for that proxy.
- **While a proxy's IPv6 is suppressed, the provider stops the extra IPv6 platform transport for it.** The transport starts again only after fresh IPv6 measurements. A measurement cached before the suppression no longer counts as a fresh observation.
- **The extender refuses a TLS server name longer than 255 bytes.** No certificate is issued for it and the handshake ends with the unrecognized name alert. No host name is longer than that.
- **The extender's v1 header read has one 10 second budget.** A client that sends its header one byte at a time no longer holds the connection open by resetting a fresh timeout on each read.
- **A proxied client that stops reading is cut off after 30 seconds.** Each write to a client over a proxied request now has the 30 second proxy idle timeout on HTTP/1.1, HTTP/2 and HTTP/3. On HTTP/2 the server also ends a write that blocks on a client that stopped reading its socket.
- **HTTP/3 request headers and bodies have a 10 second budget.** The HTTP/3 server bounds request headers with the header timeout, and the handler gives the request body the same 10 second limit. A stream the extender takes over has this deadline cleared.
- **The extender's per-source limits count an IPv6 /64 as one source.** The connection, proxy, DNS and probe limits each count a whole /64 together, so one host cannot multiply a limit by using more addresses. The admission limits keep their own address ranges and exemptions.
- **Unfinished QUIC handshakes are counted and bounded.** Handshakes over every UDP carrier are counted while they are in progress. Once 64 are in progress, or half the total connection limit if that is lower, a new client must answer a Retry to prove its address. A proven address is also held to the per-source limit, and an address that is only claimed is not counted against its source.
- **The Docker nightly watcher no longer starts a second provider.** At the update time it only checks for and installs an update now. Starting the provider stays with the main loop, so a crash wait or login is not taken over by a second supervisor.
- **Three provider crashes in a row no longer delete a valid login.** The container now exits with code 1 and keeps the session, so it needs a Docker restart policy such as `unless-stopped` to start again. A run of five minutes resets the count. While the container runs, only a provider exit of 78 (login refused) clears the session. The pelican panel container now reuses a stored login at start if it is still valid.
- **A provider no longer replaces its stored client key when the file cannot be read.** A key file that exists but cannot be read is retried for a few seconds and then refuses that slot, and a key of the wrong size refuses it at once. A damaged or incomplete stored TLS certificate is moved aside with a timestamp and a new one is generated so the slot keeps serving. Identity writes are synced to disk before the rename and an unchanged key or certificate is not rewritten.
- **An aborted hot swap restores the control socket.** If the successor does not confirm the takeover, or its confirmation times out, the retiring provider kills the candidate and rebinds the control socket so `urnet-tools` and the updater can still reach it.
- **A hot swap exits non-zero when systemd was not told the new main process.** If notifying systemd of the new MainPID fails, the retiring provider exits with code 1 instead of 0, so a unit that restarts on failure brings the provider back.
- **A macOS update no longer attempts a zero downtime hot swap.** Under launchd the successor was killed when the old process exited, after the update had reported success. The update now declines the handoff and says the provider must be restarted manually after the binary is replaced.
- **A FreeBSD update uses a service restart instead of a zero downtime hot swap.** The provider runs under daemon(8), which owns the pidfile and the log redirection and does not track the successor, so the update declines the handoff.
- **The Windows autostart task has no time limit, does not stop on battery and restarts after a failure.** When autostart is turned on, the task is exported, given these settings and imported again. If the XML cannot be read in a known encoding or its command would change, the task that was created stays as it was. Turn autostart on again to update an existing task.

### Late fixes

- Settle accepted acknowledgements before closing a send sequence.
- Keep a usable UDP socket open when a retried packet fails.
- Return an error, not nothing, for a request whose deadline has just passed.

## [v2026.12.23-1132313380-meso] - 2026-12-23

- The provider checks contract deadlines against measured platform time. Queue age still uses elapsed local time.

- The provider asks named DNS-over-HTTPS resolvers before the default resolvers.

- Extender directories discard unused proof data. A provider that runs the extender role keeps the proofs it serves, also across a restart.

- Pool statistics count discarded returns. The provider can compute its security policy hash without copying the full blocklists.

### Head tier

- The head tier commands now support Finney runtimes 601 and 602 (the pinned `sn` library is updated). Registration still needs an authority document for the current runtime.

### Added

- **Advertised receive window follows the RX budget root live limit.** `ReceiveBufferSettings.AdvertisedReceiveWindowRootFloorByteCount` (default 16 KiB) scales the advertised receive window by the root budget share, bounded below by that floor, and the ACK worker resends the current advertisement when a budget resize changes it.

- **Forward sequences are capped with idle reclaim.** `ForwardBufferSettings.MaxSequenceCount` defaults to the peer-slot limit (4096 to 32768, scaled by RAM; 40 on the low-memory tier) and bounds live forward sequences. A frame to a new destination at the cap waits within its timeout while the least recently active idle sequence retires, then is refused like a full channel; sequences idle past `IdleTimeout` retire on their own.

- **Always-use-extenders strategy option.** `ClientStrategy.SetAlwaysUseExtenders(true)` restricts strategy and platform dials to extender dialers, pauses H3 carriers that require an extender path, reads the extender hint through an extender, closes pooled connections and re-dials live platform transports when enabled, and exposes `ExtenderUnreachableMonitor`. The default remains off.

- **Extender spoof resources and country tables build on first use.** Startup no longer builds those tables when a process does not use them.

- **Selectable probe coverage view in the `urnet-tools top` Proxies heatmap.** The `m` menu adds a `Heatmap view` row (`proxy.heatmap_view` in `top.conf`: `health`, `ipv6`, `linked_maps`, `probe_coverage`) to pick the health heatmap, the IPv6 layer, the three linked maps or probe coverage, remembered across runs; `h` and `x` stay session-only toggles. Probe coverage draws three stacked bars over the online proxies for IPv6 decided, UDP decided and UDP over IPv6 decided, split into yes, no, unknown and not probed/unchecked with distinct colours and glyphs, decided counts over their denominators with percentages (`<1%` for tiny non-zero shares, never `0%`), a totals line and a plain unknown/not-probed note. The heatmap stays visible beside the bars when the pane is wide enough and the view falls back to bars only at 80 columns; an older provider without IPv6 or UDP detail shows its totals and why the missing bars are absent. `urnet-tools top --demo` covers the view, and the help overlay names it.

- **Three linked maps view in `urnet-tools top` Proxies heatmap.** Press `x` on the Overview page to toggle three linked maps (Health, IPv6 capability and UDP) that share one column-major group layout and one linked cursor across keyboard arrows and mouse hover. Digits `1` through `9` count affected members (`9` means nine or more), the detail line and `Enter`/click popup give exact counts and the proxy ID range, probe coverage shows decided vs unknown vs not-probed counts, dot motion and afterglow are disabled in the linked view so glyphs stay steady, narrow terminals fall back to a compact stacked or single-map layout with a note, older providers without IPv6 or UDP detail show the Health map with a one-line note, and `urnet-tools top --demo` now supplies synthetic proxy grid and detail data so the view can be previewed offline.

- **Extender B5 probe attestation and reporter lifecycle in native providers.** Native providers run a process-lifetime `ExtenderNetworkClient` over the shared `extender_directory.json` store. Direct and proxied slots attach their own Ed25519 client key and live client JWT and keep direct and proxied probe paths separate. `ServeProbePeers` refuses peer checks before attachment and after shutdown starts, vouched peer retention keeps only room evictions and honors revocations (bounded at 256), and `ForgetGatedRecords` clears held and vouched gated keys.

- **Whodis `ww.dev.` TLD support beside `ur.xyz.`.** DNS listeners, pump state, and extender records decode and accept `ww.dev.` alongside `ur.xyz.`.

- **Platform clock measurement and API wiring.** `Id.Time()`, `BringYourApi.SetPlatformClock`, and `observeHttpDate` in `HttpPostWithStrategyRaw` track platform clock readings and wire them into `ConnectControl`.

- **Low-memory tier caps when `SetMemoryBudget <= 32 MiB`.** Scales down `DmcaSecurityPolicySettings.MaxFlows` (4096 vs 65536), `ReceiveBufferSettings.MaxPeerSequenceCount` (40 vs the peer-slot limit, 4096 to 32768 scaled by RAM), `EncryptionSettings.MaxSessionCount` (32 vs the peer-slot limit, 4096 to 32768 scaled by RAM), and `StreamBufferSettings.MaxStreamSequenceCount` (16 vs 1024). Defaults at 64 MiB and above are unchanged.

- **Configurable security stats destination cap.** `SecurityPolicyStatsSettings` (`DefaultSecurityPolicyStatsSettings`, `MemoryScaledCount(..., 128)`) bounds tracked destinations in `NewSecurityPolicyStatsCollector` and `MultiClientSettings`.

- **`urnet-tools top` adds a selectable dashboard style with the new `blend` layout.** The classic `split` layout stays the default. Pass `--style blend`, set `style = blend` in `~/.config/urnet-tools/top.conf`, or press `V` to cycle styles. In `blend` mode, Overview (page 1) shows four Scoreboard cards (`↑ TOTAL`, `↓ TOTAL`, `↑ BILLABLE`, `↓ BILLABLE`) and a two-line Extender ribbon with a compact IPv4/IPv6 split; Traffic, Billable and Total (pages 4, 5 and 6) show three-minute stacked bands; pages 2, 3, 7, 8, 9 and 0 stay unchanged. Stacked graphs draw IPv4 (`#508CEE`) below IPv6 (`#C1F28C`), guarantee at least one visible IPv6 cell whenever `v6 > 0`, add a dedicated one-row IPv6 strip on its own scale, and fall back to combined single-colour bars when the provider snapshot has nil IPv6 counters. Press `N`, `X`, `I`, `E` or `S` to toggle the Now, Extender, Internals, Events and Resources popups (`Esc` closes; `R` stays the Traffic chart toggle).

### Changed

- **Blocklist data refreshed again.** The CFAA egress table holds 48,885 IPv4 and 886 IPv6 ranges, and the blocked host set holds 182,087 hosts.

- **Each TCP and UDP flow starts with small queues.** A flow allocated its three full packet queues up front. They now hold 8 packets and grow to the same maximum the first time they fill, which saves about 24 KiB for each flow that never builds a backlog.

- **The Chrome TLS hello is now the default everywhere.** Apps and tools that never set the switch present it too. Set `tls-hello go` or `URNETWORK_TLS_HELLO=go` to turn it off.

- **Idle send sequences for control, server-role and nonzero logical data lanes retire after 120s.** `ControlIdleTimeout`, `DataLaneIdleTimeout`, and `ServerIdleTimeout` default to 120s, matching the peer receive idle timeout so reopened sequences do not lose their first pack. This fork has no logical data lanes yet, so client-role sends use lane zero and keep `IdleTimeout` (300s).

### Fixed

- **Clients that require encryption get the first reply.** The provider answered on an encryption session of its own, which was still in its handshake. Its first reply left unencrypted and such a client discarded it. The provider now answers on the session that carried the request. Contracts and counted bytes do not change.

- The provider no longer keeps a little memory for every closed internal route. Memory grew with traffic and uptime.

- A busy send sequence no longer checks its whole resend queue on every pass for expired entries.

- **Leftover extender directory temporary files are removed.** An interrupted save of `extender_directory.json` left its `.tmp` file on disk for good. The provider now removes such files at start, once they are at least one hour old and no process is writing them.

- `urnet-tools update` confirms a legacy takeover, or restores the previous binary, only on consistent evidence from the control socket.

- The Docker updater checks the staged file and the running provider. It fails when it cannot confirm the new version.

- A refused mail connection no longer pushes out a live one.

- One source holds at most 8 of the 16 fragment reassembly slots, so it cannot push out another source's fragments.

- The shakedown checks fail on an incomplete report, and check the provider that is actually running.

- The macOS and Windows installers check the provider archive against the release sha256 digest before they unpack it. A wrong digest stops the install. A release with no digest gives a warning.

- A client keeps a bounded share of the mail flow table (128 entries), and refusal markers give way to connections. A legacy takeover is confirmed only against a known earlier instance.

- **An ended TCP connection leaves no goroutine behind.** A flow woke its acknowledgement sender and socket reader before it was canceled, so one of them could wait again and stay for the life of the process. The flow is now canceled first.

- **Records of removed proxies are released.** The provider kept the source tag and the H3 launch record of every proxy it ever launched, so a pool fed from URL lists grew them for the life of the process. The heartbeat now drops them once a proxy has left the pool and finished draining.

- **A download no longer stalls when its TCP sequence number wraps.** A flow that crossed 2^32 stopped for good.

- **A provider answers TCP keepalives.** Idle connections through a provider are no longer dropped by apps that use keepalives.

- **A peer can no longer aim connectivity checks at the provider or its LAN.** Private and local ICE candidates are refused unless the peer is on your own network.

- **A failed HotSwap restores the previous binary when the old provider still answers.** `urnet-tools update` now rolls back if the last control-socket answer comes from the instance that ran before the trigger. A silent socket still leaves the installed binary in place.

- **One client cannot fill the SMTP flow table.** Each client holds at most 128 of the 1024 entries, so refused or malformed connections from one client no longer block mail connections of others.

- **Proxy IPv6 and IPv6 UDP probes classify IPv4-only and non-IPv6-UDP proxies instead of leaving them `unknown`.** Stage 1 dials up to two IPv6 targets per pass and sends no data. IPv6 routing refusal (`0x03`, `0x04`, `0x08`) is `no` immediately. A SOCKS5 ruleset refusal (`0x02`) on both probe targets is confirmed against two unrelated IPv6 destinations: reachability of either is `yes`, refusal of both is `no`, and an inconclusive confirmation stays `unknown`. When both targets fail with a CONNECT-reply timeout, hang-up (EOF, reset or Windows `WSAECONNABORTED` 10053) or `0x01` general failure after a fresh IPv4 control proves the proxy forwards traffic, it pauses and runs a second full pass of up to two targets; a success on that pass overrides the negative and records `yes`, and `no` is recorded only if that pass also fails (otherwise `unknown`). Stage 2 tries `api6.ipify.org` with fallback to `ipv6.icanhazip.com`, caches AAAA lookups for 10 minutes, reuses a fresh IPv6 TCP exit for up to 6 hours, and bounds each address attempt to 6 seconds including the proxy dial while trying one address per host per round so a slow service cannot starve the fallback. Stages 1, 2 and 3 each get their own 15-second limit, bounded by the parent context and a 45-second cap. The IPv6 stage treats a cached IPv4 UDP verdict as live proof only while it is under 5 minutes old, rechecks that expiry at dispatch and at each decision, relaxes the STUN reply source-IP check to match the expected port and 96-bit transaction ID, and bounds each STUN host lookup so a slow lookup leaves time for the fallback. Stage 3 records `udp: no` when the proxy refused `UDP ASSOCIATE` (`0x02`, `0x07`, `0x08`), or when both IPv6 STUN servers completed unanswered requests over a working UDP relay after Stage 2 learned the IPv6 TCP exit and that exit is still fresh; other relay open errors do not skip Stage 3, local socket failures are not counted as server silence, and IPv6 STUN silence without a fresh TCP exit stays `unknown`. Re-probe intervals now back off for `yes` with `udp: unknown` (`1h -> 2h -> 4h -> 12h`) and `yes` with `udp: no` (`6h -> 12h -> 24h -> 72h`) instead of retrying hourly. On pools with many IPv4-only proxies, this is expected to move most `unknown` IPv6 counts to `no`, report real `udp: no` counts for IPv6 proxies without IPv6 UDP, and reduce background probe traffic.

- **Installers check temporary space and extract only host binaries.** Linux, macOS, FreeBSD, OpenBSD, and Windows installers create a private work directory (honoring `TMPDIR`/`TEMP`), check free space against the measured release size (with a 1 GiB advisory), extract only the host's `provider` and `urnet-tools` binaries, and remove the work directory on exit.

- **CFAA reputation feeds exclude well-known exempt endpoints.** `CfaaReputationExemptAddrs` and `security/main.go` subtract published resolvers and Telegram endpoints from generated reputation feeds.

- **Non-blocking NAT send shards and per-protocol flow stats.** `LocalUserNat.runShard` sets `flowHandoffTimeout = 0` and uses `sendReportingFull` so one stalled upstream flow drops and counts in `LocalUserNatFlowStats` instead of blocking healthy flows on the same shard.

- **Bounded contract close-report concurrency and twice-share hold.** Below 64 MiB memory target, `MaxConcurrentCloseReportSyncs` is 8 (unlimited at 64 MiB+); waiting close reports use lightweight `closeReportDelivery` records (`CloseReportQueueByteCount` 2 MiB scaled to 512 KiB floor); `CloseContractWithCheckpoint` never waits on callers; and `CreateContract` pauses while unretired reports reach `CloseReportHoldByteCount` (2x share).

- **Encryption session capacity retires idle sessions instead of refusing new peers.** Reaching `MaxSessionCount` retires the least recently active idle, unreferenced, non-establishing session first.

- **Per-host API connection cap, DoH cache cleanup, single interface dump, and dial-time carrier claims.** `HttpMaxConnsPerHost` defaults to 2; `DohCache.Close()` releases held dial owners and caches DoH and plain-DNS server lists once per cache; Linux and Android read interface tables with one address dump; and `PlatformTransportBudget` claims carrier budget only when dialing (supporting `SetWithheld`).

- **Providers limit each authenticated remote client to 60 SMTP submission connections per rolling hour.** Refused connections do not count. The fixed table holds 1,024 clients and refuses a new client when full. Alternate submission ports follow the same encryption rules and limit. This line has no memory-ledger charge for the table.

## [v2026.12.21-1130490540-meso] - 2026-12-21

### Added

- **The Windows installer creates a `provider.cmd` shim next to `urnetwork.exe`.** Typing `provider` in PowerShell or cmd now invokes `urnetwork.exe` in the same directory without needing admin rights, and survives updates. Existing non-urnetwork `provider.exe` or `provider.cmd` files are left untouched by both install and uninstall.

- **The OpenBSD installer links `provider` into `/usr/local/bin` alongside `urnet-tools`.** `link_tool` now creates `/usr/local/bin/provider -> /usr/local/libexec/urnetwork-provider/bin/urnetwork` with the same not-a-symlink guard, leaving any real `provider` file untouched.

- **The FreeBSD installer links `provider` to `urnetwork` inside `$install_path/bin`.** Created as a relative symlink through `priv` on install and update, and allowed by `enforce_install_tree_perms` so updates that swap `urnetwork` continue to pass while foreign symlinks are still refused. A real file named `provider` is left alone.

- **The macOS installer links `provider` to `urnetwork` inside `$install_path/bin`.** Created as a relative symlink on install and update so `provider` resolves on PATH alongside `urnetwork`, leaving any real `provider` file untouched.

- **The Linux installer and `urnet-tools update` link `provider` next to `urnetwork`.** The docs and the release download call the program `provider`, but a machine set up by the installer only had `urnetwork`, so `provider sn-status` printed `command not found`. `provider` is now a second name for `urnetwork`, linked into `~/.local/bin` and `/usr/local/bin` with the other tools. A real file named `provider` is left alone. The uninstall step removes only links that point into the install, and now also removes the `urtop` and `urlogs` links, which it missed before.

- **Mainnet fleet runtime 600 test coverage.** `provider fleet` commands admit Finney runtime 600 (`node-subtensor/600/3/1`, enacted at block 9,751,811) when given the reviewed `runtime-600.json` authority document (SHA-256 `b7eafed4b6e3c4d5059312b072e2f25638a1a61b51073d094dd122ae7b22a3df`) via `--mainnet-runtime-authority` and `--mainnet-runtime-authority-sha256`. Added deterministic test coverage pinning admission across all seven fleet runtime purposes and refusal when an older authority document is passed.

- **`provider fleet init` creates a canonical fleet manifest locally.** Redirect its output to a file for the other fleet commands.

- **The provider answers a `cpu_window` control request with its CPU split.** The provider samples about five seconds of the Go CPU profiler, reuses the result for 15 seconds, and reports tenths of a percent for `h3`, `h1`, `tls`, `proxy_dial`, `extender`, `contracts`, `gc`, `idle` and `other`. The states are `ok`, `warming`, `busy` and `unavailable`.

- **The Lanes page in `urnet-tools top` shows OUT and BACK lanes.** It also shows per-carrier extender lanes, marked as relayed by extender, bytes only, and the CPU subsystem split.

- **The `urnet-tools top` pages have new names and keys.** The strip reads Overview, Lanes, Gauges, Traffic, Billable, Total, Transports, IPv4 / IPv6, Bytes and Host. Remote is now Traffic, System is now Host, and Flow and Panel are now Lanes and Gauges. The number keys follow the position of the page in the strip, and the tenth page is `0`.

- **The Gauges page in `urnet-tools top` shows traffic and CPU dials.** Open Gauges to see OUT requests, BACK replies, extender bytes and warning lamps.

- **The Host page in `urnet-tools top` shows CPU and memory.** It graphs the provider process and shows Linux host CPU load, memory breakdown and swap.

- **The Overview graphs in `urnet-tools top` show upload and download on one filled graph.** Billable and total traffic each draw upload above the line and download below it, filled with a colour gradient, with the peaks labelled. A 1 hour or 24 hour zoom keeps the single graphs. The resources panel shows a resident memory trend beside the `rss` figure.

- **The Bytes page in `urnet-tools top` shows the extender traffic per port with lifetime totals.** The provider now saves what each extender port relayed, split by IPv4 and IPv6, in `extender_bytes_tally.json` in its state directory, and keeps counting across restarts and updates. The page shows the total relayed, the rate now, one stacked IPv4 and IPv6 bar for all ports, and one row per port with a bar, its total, its rate, a 30 minute trend and its live connections. Press `e` on the page to switch between the lifetime count and the count since the provider started. Ports that have moved nothing yet keep their row. The IPv4 and IPv6 billable and moved sums at the top of the page are bars as well.

- **`urnet-tools top` shows the provider's CPU load.** The provider reports the CPU time its process has used, in seconds, and the time it read it. The Resources panel works out the load from the change between two readings and shows it as a percentage of one core, where 100% is one core, with a trend beside it. The CPU time itself is exported as the counter `urnet_cpu_seconds_total`, which is a total in seconds and not a load. The row is absent on Windows and with a provider that does not send the figure.

### Changed

- **Blocklist data refreshed.** The CFAA egress table holds 46,018 IPv4 and 663 IPv6 ranges, and the blocked host set holds 182,069 hosts (`1dd92e4f758`).

- **The extender port status words are shorter.** `bound, platform status unknown` is now `bound, not confirmed`, `bound, accepted by the platform` is now `bound, accepted`, and `bound, left out by the platform (probe failed)` is now `bound, probe failed`. The old words were cut off in a narrow `top` panel. A newer `urnet-tools top` still colours the older wording as a warning.

### Fixed

- **The ed25519 public key checks refuse small-order and non-canonical keys.** Extender records, transfer keys and the wire verifier now reject keys that can sign for any message and keys with a second encoding.

- **A WebRTC carrier toggle publishes through the directory version.** The toggle changed the change monitor but not the version, so a record that landed right after it waited for a later change before it was saved. It now publishes like any other change.

- **The extender byte tally counts each restarted counter on its own.** A counter that restarts no longer hides the growth of the others. A corrupt tally file is moved aside to `.corrupt` and logged, and the tally starts empty.

- **The `urnet-tools top` rates use a monotonic sample clock.** A step of the wall clock no longer bends the rate between two samples.

- **The Traffic, Billable and Total graphs in `urnet-tools top` no longer step backwards.** The graphs dated the newest sample with the local clock second, so a poll and a provider sample that fell on different sides of a second boundary shifted every sample by a second. They now date each sample from the provider's own sample count, which keeps every sample at one place on the time axis however the polls fall. The newest sample also eases in over half a second.

## [v2026.12.15-1125678280-meso] - 2026-12-15

- Retry the control socket bind during provider restarts and restore it if it stops answering.

### Added

- **The Transports page in `urnet-tools top` shows transport diagnostics.** The caption names the effective H3 mode. On a box wider than 78 columns, the table adds attempts, failures, last error, next retry, oldest session and datagram RX drop columns for each transport that reports them. Counters show a per-minute rate over the window, or the total since start before a second reading. A share under 1% shows `<1%`. The page ends with the end-to-end handshake counts since start: attempts, TLS outcomes, identity checks, PQE and non-PQE sessions, and the TLS curves.


- **Heatmap dot motion and onset flashes in `urnet-tools top`.** Busy up cells breathe faster and deeper with traffic, while idle and non-up cells stay still. An up proxy flashes white for 350 ms on traffic onset or a three-bucket jump, with a two-second per-proxy cooldown and a frame strobe guard when more than a quarter of visible up cells would flash. The `m` menu adds `Dot motion` (`proxy.motion`: `off`, `flash`, `pulse`, default `pulse`). `mono` and `ASCII` use bold, dim and reverse. A shared 150 ms redraw ticker runs only when Sonar or active heatmap motion needs it.

- **A labelled Now panel and a Bytes page in `urnet-tools top`.** The panel groups the rates under `RATE`, with now, 1m and 5m columns and a family share line, and the byte totals under `BYTES`, with session and lifetime columns. The per-proxy billable and moved sums move to the Bytes page on key `b`, under a caption that names them as proxy counter sums with their restored history.

- **Per-proxy metric series go to the top recent earners.** A host with thousands of proxies used to export tens of thousands of per-proxy lines at every scrape. By default the 200 proxies that earned the most recently now get their own series, and proxies selected earlier can keep theirs. A new earner joins at the next scrape once its rank is within the limit. Counters are cumulative totals, and a proxy that leaves and later returns has a gap in its series. The totals still count every proxy. Zero gauges for clients and session age are left out. New gauges report the tracked and exported proxies, the idle ones, and the share of recent traffic held by the lowest earners. `urnet-tools set metrics-proxy-series <count|all>` changes the limit.

- **A rendered scrape is reused for 15 seconds.** Scrapes that arrive within that time share one render, and concurrent scrapes wait for it. `urnet-tools set metrics-cache-seconds <0-3600>` changes the time, and 0 turns the cache off.

- **Memory shed in shadow mode.** When the live heap plus stacks stays at its limit and the host is short of memory for ten minutes, the shed lowers a running-proxy cap by about 5 percent (rounded up) every 5 minutes. It never goes below 50 proxies and never sheds more than 30 percent of the starting pool in a day. It stops for an hour when a step frees too little and lets the pool regrow slowly once the host is calm. The default mode only logs what it would do. `urnet-tools set mem-shed on` makes the cap bind through the same path as the OOM and thrash caps.

- **`urnet-tools top` shows operator actions in the Events panel.** A trim, a setting change or a shutdown request now appears as an event, with secrets left out. A restarted provider starts its numbering again.

### Changed

- **The page 1 throughput graphs in `urnet-tools top` draw a mirrored trace on a cube-root scale.** A small rate stays visible beside a burst. The footer reads `Cube-root scale` and `◆ peak`, and on a time window it also gives the peak rate. The trace draws in every style, ASCII and block included. A tall graph adds axis labels between the top and the middle. The value scale rises at once when a burst needs it and comes down only after the peak has stayed low for 30 seconds, or for the window when that is shorter.


- **Sonar shows a rotating radar with afterglow.** A capability scan shows its progress in a scan view and restores the chosen heatmap when it ends.

- **The `moved` figure and the proxy counter rows say what they count.** `moved` is every byte on the provider's sockets, including forwarded and control traffic, so it is expected to be larger than billable. The Bytes page dates the lifetime figures when the provider records their start, and its per-proxy rows are sums that include each record's restored history, not live readings. `urnet-tools status` prints lifetime moved on its moved row.

- **Trim breaks ties toward UDP-capable and dual-stack proxies.** When two running proxies tie on health, traffic and grade, trim sheds the one with fewer confirmed capabilities. A fresh UDP relay result and a confirmed IPv6 path count as one point each. Capability never overrides earnings or grade.

- **Go 1.27.5 and `quic-go` v0.66.0.** The module toolchain moves to Go 1.27.5, and `quic-go` updates to v0.66.0 (`go.mod`).

- **The IP security and blocker data are regenerated.** The CFAA egress table, the messaging network prefixes and the peppered blocker host set come from the same public feeds as before, with the 2026-12-13 set.

### Fixed

- **NAT flow-open failures no longer redial or leak failed flows.** A UDP datagram or ICMP echo whose new flow closes before handoff is dropped instead of opening a second flow for the same packet (`ip.go`, `ip_icmp.go`). A shared UDP flow whose open fails is removed from both flow indexes, releases its source session, and closes, including when a retry replacement fails.

- **`urnet-tools top` suspends the terminal before `sudo` and clears stale transport readings.** When `top` cannot suspend the terminal to enable lingering, it stops and shows the command for a root shell (`internal/urnettools/top_linger_banner.go`). When a provider reply has no transports block, the Transports page clears its stored readings and falls back to no-data (`internal/urnettools/top_transport_history.go`).

- **Rejected post-quantum TLS epoch configs count as TLS failures.** In required mode, an epoch whose TLS config cannot be made post-quantum now records one TLS failure on both the client and server paths instead of recording only an attempt (`transfer_encrypt.go`).

- **`urnet-tools top` transport rate format and trace live tail.** Attempt rates of 100 or more per minute print as whole numbers instead of scientific notation (`internal/urnettools/top_transport_details.go`). Changing the live tail on a throughput graph no longer redraws completed history columns (`internal/tui/graph_trace.go`).

- **Signed operator list endpoint pins.** `go.mod` drops the temporary `sn` fork replace and pins `github.com/urfoundation/sn`. Operator auth, the supervisor, and hotkey wallet commands enforce signed endpoint pins so an unsigned legacy cache cannot move operator endpoints (`provider/bt_operators.go`, `provider/bt_operators_supervisor.go`, `provider/hotkey_wallet.go`). When one operator fails its pin check, hotkey wallet commands skip it with the reason and serve the others. A pin check that fails on storage is retried on a 1-minute timer and on the next snapshot.

- **Control socket error classification.** Control write failures are marked unconfirmed instead of unavailable. Winsock network-down errors are classified as an unavailable control socket, and a classified socket error stays unavailable on the second check.

- **The extender's HTTP/3 dial works with quic-go v0.66.0.** The dial runs its own HTTP/3 request and response framing in `net_extender_h3_stream.go` and no longer uses the library's request stream. A response must match its declared `Content-Length`: a DATA frame that runs past it, or a stream that ends before it, fails the dial. A GOAWAY from the relay stops new requests on that connection, and a GOAWAY with a bad stream ID closes it. A control stream the relay closes before the response is a retryable failure. The setup streams honour the dial deadline, and closing a stream ends it with a FIN unless a write is blocked. It helps any provider on the HTTP/3 extender path, and most where the relay sends a declared `Content-Length`, a GOAWAY or a control stream close during setup.

- **Counter totals from two provider processes.** The draining process and its successor both write `metrics_counters.json` during a handoff, and the merge kept the larger of two totals, so the smaller process's traffic disappeared. A write now adds only the increments the writer counted to the latest stored totals, under a short inter-process lock, and the successor's catch-up adds what the draining process wrote instead of replacing its own counts. The final save at shutdown or handoff exit waits up to 250 ms for the other process to finish.

- **Lifetime traffic totals keep a committed floor within the same traffic epoch.** `syncTrafficEpoch` and the lifetime merge path floored counters 0 through 5 against committed minimums, but not `billable_bytes` or `moved_bytes`, so a lower-value record at an equal epoch (from a restore, hand edit or lagging peer) could roll them back. Both fields are now floored to committed minimums whenever the on-disk traffic epoch matches the local epoch (`provider/lifetime_metrics.go`).

- **Session traffic counters no longer absorb a hot-swap catch-up jump.** The snapshot sampler read raw per-proxy byte totals while the lifetime path subtracted inherited bytes, so a delayed counter catch-up after takeover added up to one flush window of the retiring parent's traffic to the successor's session billed, moved and directional rates. The sampler now reads process-local bytes with inherited totals subtracted (`provider/node_snapshot.go`, `proxy_health.go`).

- **`urtop` and `urnet-tools` explain when a running provider's control socket does not answer.** When dialing `provider.sock` fails with a missing socket or connection refused and a provider process of the same user is running, the error names the socket path and says restarting the provider rebinds it. When no provider process is running, the error says the provider is not running.

- **`urnet-tools top` keeps the Internals rows when the Extender box or an optional block changes size.** Internals keeps its minimum rows whenever the column can hold it next to a minimum Extender box. Shorter columns keep the old order.

- **`urnet-tools top` keeps the unique client counts on a short screen.** On a short panel the Now BYTES block gives up its rows first, so the client count rows stay visible. The full byte figures stay on the Bytes page.

- **A blocked extender port shows in the main health verdict and the status summary.** With the extender on and tcp 443 blocked for more than 15 minutes, the `Verdict` line ends with `Extender not listed: tcp 443 held by <process> for <time>.` The `Extender` row of `urnet-tools status` reads `unavailable: not listed, tcp 443 held by <process> for <time>`. The holder is named when the host tells it. There is no clause while the extender is off. The extender status reading gains `tcp_blocked_since_ms` and `tcp_holder`.

- **Held proxies show in the health summary.** The `[health][proxies]` line now ends with `held=N`, after the older fields. The `Verdict` line counts held slots in its total and says that N of M are on a platform client limit hold, which is not a proxy fault. Half a pool on a hold no longer reads as "all proxies up". A pool that is fully held reads `held — all N proxies are on a platform client limit hold`, not `down`. The `[profit]` line gives `reason=held` when nothing is up and slots are held, where it gave `no_proxies`.

- **Saved client identities are no longer deleted after 30 days.** The store pruned an entry 30 days after its mint time, at load and on every flush. The token lives about as long, so the identity was gone before the renewal path (`stored client JWT expired`) could renew it with the same client ID. A host reissued 489 client IDs this way. An entry whose proxy is still configured is now never pruned, however old. Parked, held, trimmed, capped and failing proxies still count as configured, and so does the direct identity. An entry whose proxy is no longer configured is kept for 90 days after it was last used or minted, then pruned. The store records a last-use time for this (`last_used_at`, stamped at most once a day in memory and saved with the next write). While the configured set is not known, for example when the URL cache could not be read, nothing is pruned. The count of pruned entries is written to the important log at load and at each flush.

## [v2026.12.11-1122111580-meso] - 2026-12-11

### Added

- **`urnet-tools usage direct` shows direct traffic.** The command displays direct-only cards and graphs from tracked hourly snapshots. The aggregate usage view includes the direct share since tracking began.

### Fixed

- **Mainnet fleet commands run on Finney runtimes 500 to 502.** The fleet path takes the chain's runtime and transaction version from the authority document. Register and publish sign with a check that older builds do not know, so they need this build on runtime 501 and 502.

- **Proxy H3 fallbacks work with `h3 max` (the old `all` still works), `h3 N` and `h3 auto`.** Selected slots use a verified SOCKS5 UDP relay and resolve carrier names through DoH over the same proxy. Memory limits cap the ranked set.

## [v2026.12.10-1121292230-meso] - 2026-12-10

### Added

- **`urtop` and `urlogs` work with `urnet-docker`.** Invoking `urnet-docker` as `urtop` or `urlogs` dispatches to `top` or `logs`. `scripts/install-urnet-docker.sh` creates those symlinks beside `urnet-docker`, skips any existing link that points elsewhere, and supports `--uninstall` removing only links that point at `urnet-docker`.

- **`urlogs` opens provider logs.** The Linux installer and `urnet-tools update` create the link beside `urtop`.

- **`provider head-status` answers the head-tier question in plain words.** The new read-only command says whether this node is in the head tier now, whether the fleet seat is registered and with which UID, whether the commitment is this manifest generation, and where the binding stands: not bound, starting in N epochs, in effect now with N epochs left before renewal, or ended. It ends with one next step and has `--json`. `--client_id` is optional and comes from the saved client identity. Without `--manifest` it answers that an ordinary pool operator is not in the head tier and has nothing to do, without reading a chain. It takes `--substrate` and `--rpc` like the other fleet reads, but both are optional: without them it reads `URNETWORK_SUBSTRATE` and `URNETWORK_RPC` (comma separated, in order), and otherwise the public mainnet endpoints `https://lite.chain.opentensor.ai`, then `https://entrypoint-finney.opentensor.ai`, then `https://archive.chain.opentensor.ai`.

- **A refused claim says when it can open.** `provider claim` now prints the epoch, its finalize block and the date that block is expected at 12 seconds a block, then the time from now, when the epoch is not final yet. The block number is exact and the date is an estimate. One settlement rpc read supplies the current block, and it is skipped when the command already knows the epoch is final.

- **`sn-status` dates the current epoch's payout.** Under `Subnet Epoch` it prints `Claimable From: about <date>`, with the same 12 second estimate. The JSON document adds `claimable_from`. The line is left out when the epoch route publishes no rpc url or the read fails.

- **Optional post-quantum client identity key in the protocol.** `ClientKey` gains a `post_quantum_key` field at 3, and the protocol defines the `ClientPostQuantumKey` message and the `ClientPostQuantumKeyKind` enum. No code reads or writes the field yet.

- **`urnet-tools unset <key>` clears a setting back to its default.** Use it where `off` is a value of its own: `tls-hello`, `h3`, `baseline` and `oom-cap`.

- **Russia bootstrap DoH presets.** A provider whose connection region is `ru` asks Yandex.DNS over DoH first for the platform's names.

### Changed

- **The provider command line has a friendly front.** A bare `provider` prints a one-screen overview instead of a panic with the whole reference. An unknown command names the nearest one, `provider help <command>` prints that command's summary, usage forms, options and examples, and a usage error prints one short message: a command typed without its required flags names them, from its usage line. `provider --help` and `provider help` still print the complete reference, and every existing invocation parses as before. `provider start`, `provider login` and `provider network` are new short names for `provide`, `auth` and `choose_network`.

- **The h1+ upgrade wait is a setting, `H1UpgradeSettings.Timeout`.** It bounds a dial's h1+ upgrade and its wait for the platform's answer; a platform transport's dials carry their own through `PlatformTransportSettings.H1Upgrade`, and a dial whose context carries none takes the default. The default is the probe as it was: five seconds, at most half the handshake timeout and half the time left to the dial's deadline. A non-positive value takes no probe, so only the caller's deadline bounds the upgrade and a slow platform answer is waited out instead of falling back to WebSocket. The platform's 101 write keeps its five second cap.

- **The overview graphs in `urnet-tools top` are mirrored.** An idle graph is a thin line on the middle row and a busy one grows up and down from it, like btop. The axis shows the top value on the first and last row and zero on the middle row. It applies to the braille style at three rows or more.

- **The Chrome hello sends the trust anchors extension and matches a real desktop Chrome.** A capture of Google Chrome 158 on Linux and Windows and Chrome 156 on macOS shows an extension (`0xca34`, the trust anchor identifiers draft) that the uTLS Chrome 133 profile does not send, so the provider's hello had an extension set that no desktop Chrome sends. The hello now carries it at a random place in the list, with the 186-byte list that the three captures share. The ML-DSA signature schemes that Chrome also offers are left out, because uTLS cannot verify them and a server that picked one would fail the dial. A live check against the platform hosts and the public DoH resolvers showed the same certificate chain with and without the extension. `urnet-tools set tls-hello go` switches to Go's hello at once. A dial that fails its certificate check after it sent the extension is made once more, on a new connection, without it, because the extension names issuers that the dial's root pool may not hold.

- **The provider shows the TLS hello and the Chrome profile age.** `urnet-tools status` has a `tls hello` row, and the metrics have `urnet_tls_hello_info{hello,chrome_version}`.

- **A weekly check compares the Chrome hello with the current Chrome.** The workflow captures a Chrome for Testing Stable build three times and opens one issue when all three differ from the committed desktop golden.

- **The Chrome TLS ClientHello is the default, and `tls-hello` takes `go` and `chrome`.** New connections of the normal and resilient dialers present a Chrome hello unless the box says otherwise. A hello from Go's own TLS stack names the Go runtime, which a network that filters by fingerprint can single out. `urnet-tools set tls-hello go` goes back to Go's hello at once, with no restart, and `chrome` returns. `on` and `off` still work (`on` is `chrome`, `off` is `go`). `URNETWORK_TLS_HELLO=go` keeps Go's hello at startup. Open connections keep their handshake, and a dial the Chrome hello cannot carry exactly keeps Go's hello.

- **Fleet runtime refusals name both runtimes.** A mainnet fleet command that refuses a reviewed runtime authority document now names the runtime the document covers and the runtime the chain runs, then asks for the document for the chain's runtime, with the path and SHA-256 flags to pass. When the document matches the chain but this build cannot consume the runtime's metadata shape, the message asks for a newer provider build and says a different document will not help. A document whose bytes, digest or fields are wrong keeps its file error, and a testnet manifest keeps its own words.

- **The fallback carriers go to the alt service.** H3, H3 over DNS and the DNS pump now connect to the platform's `alt.` host instead of the `connect.` host. `URNETWORK_ALT=off` keeps the old host. A carrier does not fall back by itself when the alt host is unreachable.

- **A 429 answer holds every request with the same credential and route.** No request of the same credential, method, host and path is sent before the `Retry-After` and a jittered backoff (1 second doubling to 1 minute) have passed. A success removes the limit.

- **Extenders on the way to the platform are preferred.** When the platform's location and the client's location are known, the extender directory orders each class of candidates by how close the extender lies to that path.

- **The addresses of a DNS answer are dialed in a random order** inside each IP family, so clients spread over all of them and one dead address no longer costs every first dial.

- **The provider can pace its returns to a sharing speed.** `RemoteUserNatProviderSettings.ShareLimiter` holds each return until the byte rate allows it. Nothing sets a rate yet, so the provider behaves as before.

- **NAT transport checksums use less CPU.** They are summed four bytes at a time. The result is the same.

### Fixed

- Status shows identities held by the platform and their retry times separately from dropped proxies.

- **URL source labels show safe paths containing `@`.** Ambiguous sources use distinct position labels, and credentials remain hidden.

- **An error message no longer prints an option's value.** `provider auth --password -secret --bogus` named `-secret` as an unknown option, and so echoed a password that starts with a dash. The word after an option that takes a value is skipped when the command names the unknown option.

- **`provider head-status` says "head tier: yes" only for a binding that counts.** The seat must be registered, the commitment must be this manifest generation, and the binding must be signed for this generation. The binding must name the registered seat. A binding for an earlier or newer manifest generation or for a seat other than the registered one shows `Head tier:   no.` even if its first epoch is still ahead. If the chain holds a newer binding for this member of a registered fleet, `Next:` names the newer manifest generation and tells you to get the current manifest file and run the command again. If you omit an endpoint flag, `provider head-status` reports `<VAR> holds no usable endpoint` when the corresponding variable contains only spaces. It uses the public list when that variable is unset or empty. The command accepts required flags before its name.

- **A stale proxy association no longer turns UDP off.** A failure reported by an association that the slot had already closed left the slot TCP only after a later check had passed. A closed endpoint now also ends a pending SOCKS5 ASSOCIATE at once. The slot publishes a failed check's verdict together with TCP only, and a proxy that refuses UDP for good keeps the long retry steps. The slot reports a UDP association failure as it opens the circuit, and the first check probes the proxy again if a failure came in while it waited.

- **Mainnet fleet commands run on chain runtime 499.** Subtensor enacted runtime 499 on Finney on 2026-12-08. The fleet path takes the chain's runtime and transaction version from the authority document, so the upgrade needs no build change: fetch `runtime-499.json` from the sn repository's `mainnet/fleet-runtime-authority/`, check its SHA-256 `21ee32adcdbcd8a4ecca649cab9152183dd7ef184eeecae8ab0cca84d769cbb7`, and pass it with `--mainnet-runtime-authority` and `--mainnet-runtime-authority-sha256`. Until then a command refuses and names both the document's runtime and the chain's runtime.

- **A proxy slot's UDP decision no longer holds up its flows, and a dead relay opens the circuit** (`provider/proxy_slot_udp.go`). Each proxy slot checks its proxy at slot start, spread by a small jitter so a fleet does not probe at one instant. Until the first answer it carries flows optimistically, with a short association bound and a small cap on unproven flows per proxy; past the cap a flow is refused at once. A check that fails, and an association that fails or drops, open the circuit: the slot is TCP only at once, every association of the slot is closed, and nothing ever falls back to a socket on the host. The slot asks again on a backoff: 10 seconds doubling to 30 minutes for a transient failure, and 30 minutes doubling to three hours for a refusal that names the command or its address type. Each failure takes one step, so the wait between probes is the wait the log line names. A slot that carries UDP checks its proxy again every 30 minutes (jittered), so a relay that stops answering is demoted without a restart, and the ladder goes back to 10 seconds only after the slot has carried UDP for 10 minutes, so a proxy that reaps an association every minute backs off instead of retrying at 10 seconds forever. There is no permanent refusal memory, and a restart starts the schedule again.

- **A queued change applies exactly once.** The provider renames `pending_overrides.json` to `pending_overrides.claimed.<seq>.<id>`, applies the batch, saves the values with a receipt in `provider_state.json` and deletes the claimed file. A kill at any point, a restart or a hot swap cannot apply a batch twice or lose it. The claim takes a sequence one past every receipt, claimed name and superseded-key record, so an older record cannot drop a newer queued value. This covers a process crash and does not cover a power loss. After a power loss that undoes the removal of a claimed file, the file can come back without its receipt. The provider replays nothing from it and stops applying queued changes at that file, and the log names it. Remove that file to continue. At most 8 claimed files stay live, and past that the new queue waits in `pending_overrides.json`. If the refusal archive cannot be written, the values still apply and the claimed file stays until the refusals are archived. The drain probes the archive once, and one line per process reports an archive that cannot be read. A kept file is retried on a later drain.

- **A queued change can no longer replay over a newer socket change.** A socket `set`, `clear` or `proxy audit on|off` applies the queued backlog first, under the queue's lock, and keeps the lock through its own save, so the acknowledged value is always the newer one. The order is recorded in `provider_state.json`, so a crash between the two, a claimed file that cannot be committed, a refusal archive that cannot be written and a claim file that cannot be read for a moment each leave the acknowledged value in place. A claimed file that is not a list of changes is reported once per start and skipped. The provider never stops because of the queue. A command is refused when the provider cannot lock the queue or list the claimed files, because then it cannot prove that no older value will replay. The error names the queue file and the state directory. A queued value takes the socket's own validation and 4 KiB cap, and a refused op is archived with its reason.

- **A proxy command no longer exits 75.** `provider proxy remove-source` exited 75 when it could not take the proxy lock. Exit 75 is the supervisor contract for a planned restart or a rejected sign-in, and systemd, OpenRC, the container start scripts and `provide --all-operators` read it. The command exits 83 now, so an operator script can no longer read a lock failure as a restart request. The other proxy subcommand codes keep their per-command meanings, and a test fails if any other exit path uses 75 or 78.

- **Summary lines once a minute.** The collector samples every 10 seconds for accurate totals, and the `[lifetime]` and `[relay]` lines inherited that rate. They print at most once a minute, and the relay rate covers the whole minute.

- **Client record privacy.** Client IDs stay in memory and expire after 24 hours of inactivity. Only the count is saved. The provider removes the old client store. An older build can discard the saved count and resume writing its old store. Brien Colwell identified and fixed the issue.

- **Direct peer connections torn down right after setup.** A late "waiting for an offer" message from the same peer could cancel a connection that had just been agreed. The connection now ignores it and still restarts for a peer that really restarted.

- **A late counter write in the same second.** An older provider process that wrote the lifetime store in the same second as its successor could be taken for a restored backup and roll the traffic total back. The store now dates its writes more finely and does not treat a whole second date from that second as older.

- **Required post-quantum encryption mode and window expansion budgets.** Required-mode sessions enforce TLS 1.3 with a post-quantum key-exchange group and fail closed when the TLS config cannot provide one. `ClientSettings.ClientKeyRegistrationRequired` publishes the client identity key through processed out-of-band control, serializes rotations and lets `ApiMultiClientGenerator.NewClient` wait on registration within the same timeout as provide setup; while it is on, `SkipClientKeyPublication` is ignored and logged. Required clients reply over a regular contract (`EncryptionControlUseCompanion` is forced off), because public providers publish no stream key and a companion request would time out. Required mode is fail-closed for the provider pool too: a consumer can be left with no usable provider and no data. A candidate still in flight when the profile turns required mode on is discarded instead of admitted. Multi-client window expansion separates candidate acquisition from pending-ping completion so required-mode providers answering within `TlsTimeout + PingTimeout` are not dropped at `WindowExpandTimeout`, while unresolved evaluations are still cleaned up when a required pass returns; default-mode passes keep their previous wait at `WindowExpandTimeout`, and a ping still pending then is admitted by its late acknowledgement as before.

- **Control connection family fallback.** A name lookup that times out no longer counts against IPv4 or IPv6, and Windows unreachable network and host errors now do.

- **Proxy removal reports reload failures.** Removing proxies now writes the reload trigger immediately, so a failed write restores forgotten state for retry.

- **Lifetime counters survive stale records.** A stale store written during a handoff no longer replaces committed counters or revives traffic from an older reset. A record written before the running process's own last save is still read as an explicit store, so a legacy file or an older backup keeps its totals. Restoring a lower lifetime store from a backup needs every provider process stopped first, because a running process can write the state it has already committed back over the restored file.

- **A name that only IPv6 can serve, while IPv6 is demoted.** The demotion narrowed the name lookup to IPv4 records, the name was not found, and nothing cleared the demotion, so that one name stayed unreachable for up to six hours. A failure of that shape now clears the demotion and dials again without family restriction. A missing name, a resolver outage and a lookup timeout still do not.

- **The provider-local dial guard at a reused NAT.** A provider that took over a NAT kept the previous provider's rule at the NAT's socket. A provider with its own security policy stored nothing, and closing a provider cleared nothing either, so the earlier rule went on refusing its traffic. The rule now follows the provider attached at the time, and a closing provider clears its own rule only.

- **`provider proxy remove-dead --degraded=<duration>` is accepted.** The help text offers a duration on the flag, but the command line parser refused that spelling. Only the bare flag worked, and it always used the 24 hour default. The command now takes the duration and removes degraded proxies older than it.

- **A removed proxy leaves `proxy.state` at once.** `proxy remove-dead` edited the proxy file, the internal config or the URL cache but left the state entry for a later reload, and no reload runs while the provider is stopped. `proxy refresh` kept listing the removed proxy. Removal now drops the entry as part of the same command. Pressure shedding keeps it, because a shed proxy can come back with its ID and history.

- **A stale proxy lock at startup.** Startup cleared a proxy lock left by the previous image after its background goroutines had started. The cleanup also removes a lock stamped at or before the process start, so a lock the new image took inside that second could be deleted under its holder and a second process could take the proxy state. The cleanup now runs before the goroutines.

- **The page 1 graphs in `urnet-tools top` fill their plot at every scale.** The Billable and Total graphs placed the window's readings on a column axis and then passed the newest reading time as the sample anchor. That anchor is a nanosecond time, and as a float64 sample index it lost its precision, so every reading fell into one bucket and the graph drew one column at its right edge. The spread series now reaches the drawer with no anchor.

- **A parked proxy no longer hides a live one in the `urnet-tools top` heatmap.** A grouped cell takes the worst state of the proxies it covers, and parked ranked above up, so a cell holding one parked and one live proxy drew as parked. Up now ranks above parked, so an active proxy stays visible in a mixed cell.

- **A control family demotion counts one incident once.** The parallel hello races several dialers through the same path, and every failure extended the live demotion, so one dead path could turn a five minute hold into forty. A strike that lands while a demotion is live is now ignored. A cancellation, an expired deadline, a refusal, a DNS failure or a certificate failure also cleared the demotion and sent the next dial back down the dead path. Now only a timeout, an unreachable network or an unreachable host clears it now.

- **The governor restores its learned baseline in shadow mode.** `InitGovernState` returned early unless the mode was enforce, so a shadow process started every restart with no persisted baseline and judged windows against the plain 20% threshold. Shadow now restores the baseline and keeps learning it, so its `baseline` and `threshold` fields match the enforce decision. The outage restart marker stays enforce-only because only enforce acts on it.

- **A proxy scan reports its outcome in the `urnet-tools top` footer.** `applyProxyScan` recorded the outcome in the event list and the menu note only, so a scan started with `S` outside the menu, or with the events panel hidden, gave no immediate feedback. All three outcome branches now set the footer notice with the same line they add to the event list.

- **A shared UDP socket is published before its registration.** Registration makes a flow visible to the read poller, which can close it, but the flow stored the socket only after registration. A registration that closed the flow left a flow that pointed at nothing. The socket is stored first and cleared when registration fails.

- **A wide character clipped at a buffer edge.** When a clone of a view started part way through a wide character, the left half stayed in the clone and drew as a dangling cell. The first cell is blanked now, as the last cell already was at the right edge.

- **Claim store keys are redacted in claim errors.** A failed claim could print the whole store key, which carries the proxy user name, in the error text. The messages now print the redacted address, and the address then the user when the key has one.

- **The cgroup task ceiling follows the process's own hierarchy.** On a hybrid cgroup host the provider read the pids limit from both hierarchies and reported the smaller one, so the snapshot could show a ceiling that did not apply to the provider. The limit now comes from the hierarchy the process belongs to.

- **Identity reset recovery.** A reset retries clearing old identities when the data file could not be replaced after the reset generation was published, and it retries a failed directory sync.

- **JWT lock retries stop at the deadline.** A retry loop slept past the shared deadline and tried again. It stops at the deadline now.

- **`sn-status` shows the coldkey that pays.** It read the coldkey only from a state file that nothing writes and from the previous epoch's claim, so a provider that had signed a wallet consent but had no payout yet printed "Not configured". The consent can supply a coldkey before the first payout. A failed wallet read produces a warning. `provider sn-status` keeps the coldkey from the last claim when the wallet consent window does not cover the epoch.

- **`urnet-tools get` shows a saved value while the provider is stopped.** It said "not set, using startup default" while the next start used the saved value. The answer now says whether it is queued or stored, and `fast-auth` prints the stored value instead of `on`.

- **A queued command the provider refuses is kept.** It goes to `pending_overrides.rejected.json` with the reason and the time, and `urnet-tools status` shows a warning row.

- **The provider checks the queue again during startup.** It reads the queue again when its control socket starts listening, including on a hot swap takeover. The provider applies an accepted live setting as soon as it reads it from the startup queue. It stores an accepted restart-only setting for the next start. If a live change fails, the provider logs the error and keeps the saved value for the next start. A setting written after that second read stays queued until the next start.

- **`URNETWORK_PROFILE=v4` and `v8` get the turbo sizes.** The short names did not match, so the window and queue sizes stayed at their defaults.

- **DoH resolvers addressed by IP are dialed under their operator's name.** A dial without a TLS server name is reset or garbled by proxies and filters that route by name, so every lookup through them failed. If the named handshake ends before the server answers, the provider tries once without a name.

- **The CN and RU DoH presets are queried in wire format.** Yandex.DNS answers a JSON query with a 404.

- **DoH lookups stay out of the waiting request's trace, and the handshake timers start after the TCP dial.** A slow dial used up the time the handshake needed.

- **A canceled H3 dial ends its sign-in at once.** A closed transport or a network change waited out the full timeout first.

- **One failed write no longer takes down an extender's DNS carrier.** The datagram is dropped and the carrier stays up. Dropped datagrams and fragments log at most one line a minute.

- **The extender's QUIC Initial packets fit the smallest path MTU.** They are 1200 bytes, so a client on a path with the minimum IPv6 MTU can finish the handshake.

### Security

- **Provider-local destinations.** Traffic from other networks can no longer use a provider to reach the provider's own addresses, its links, or the service anycast addresses. The check runs on each packet, again before the NAT opens a connection, and on extender forwards. A public IPv4 interface address is local as itself, and its interface subnet is local whole only when it is `/28` or narrower. A public IPv6 interface address is local with the `/56` around it (never narrower than its `/64`), and a wider interface prefix is kept as reported down to `/48`. A prefix wider than that adds only the `/56`. The observed-address width also defaults to `/56`. A refusal drops the packet and reports no abuse. Traffic from the same network is not restricted. Until the provider has read the host addresses once, it allows public destinations and logs one warning.

- **Handshake lifetime and certificate checks.** The optimistic receive path no longer delivers a server flight from a session or an epoch that has closed, or from an epoch that failed its identity check. A contract that commits to a TLS identity refuses a peer chain that is empty or holds an empty certificate before it reads the chain.

- **The provider-local guard learns the public IPv6 address.** The public address lookup kept an IPv4 answer only, so a host that reached the lookup service over IPv6 reported no address and the guard never covered its IPv6 egress. A second lookup over IPv6 reports that address to the guard only, and the dashboard label keeps its IPv4 form. Both addresses are reported together, so a failed lookup for one family does not drop the other. The IPv6 lookup also runs when `URNETWORK_PUBLIC_IP` is set, as it is in Docker.

- **DTLS library 3.1.14.** The WebRTC path now uses `pion/dtls` 3.1.14. The library release fixes security issues in session resumption, cookie checks and certificate checks.

- **The blocklist update signing key is compiled in.** An app that builds the updater verifies the daily signed list against it. The provider does not build the updater, so it reads the embedded and synced tables.

### Documentation

- **The troubleshooting guide is rebuilt around symptoms.** `docs/Troubleshooting.md` opens with a symptom index and then groups the entries by area: install and service, exit codes, containers, login and auth, platform timeouts, proxies, network and IPv6, updates and restarts, memory, CPU and disk, claim and wallet messages, and the extender. The exit code section lists each command's codes. `LOG_REFERENCE.md` gains a Fatal exits section: 75 and 78 are the supervisor contract and only the provider runtime may produce them, and a one-shot proxy subcommand never exits 75.

- **The Bittensor pages are corrected.** The Quick Start, Head Tier, Hotkey Delegation, Operations, Fleet, Claim Daemons and Glossary pages are checked against the live chain. The changes correct wallet command forms and the scope of the network consent, say that an expired binding returns a node to the pool only when the node is eligible, say that mainnet fleet writes and `fleet status` need a reviewed authority document that matches the current runtime while `fleet manifest` reads offline, and link the published fleet authority documents.

## [v2026.12.2-1114265350-meso] - 2026-12-02

### Fixed

- **Blocklist sync and data set versions.** The upstream tables now assign their generation time to `blockerEmbeddedVersion` from `init`. The decoder did not declare that variable, so the format check failed to build and the sync did not commit from 2026-11-29. `ip_blocker.go` now declares it. The generator stamps each data set with `blockerGeneratedVersion`, and `-version-unix` fixes it for reproduction. The sync runs again, and the built-in tables are the upstream tables generated on 2026-11-29. The code for signed network updates of the data set (`ip_blocker_update.go`, `blocker/sign` and the generator flag `-update-out`) is also in. It is inactive because its compiled key is empty.
- **First sends are counted after a successful write.** A failed first write never reached the wire but still counted as a first send. It now counts only after the write succeeds, as resends already did.
- **`urnet-docker exec` honors the container name.** `urnet-docker exec <container> -- <command>` ignored the container name. With more than one container the tool opened a picker, or failed when there was no terminal. A bare name now selects that container. A name that matches no container is an error, and so is a name combined with `--pid`. Everything after `--` still goes to the container unchanged.
- **`urnet-docker proxy exclude` help.** The command lists, adds and removes URL-fetch exclude patterns in the provider inside the container. The help now says so.
- **Help text of `urnet-tools` and `urnet-docker`.** The command help is rewritten in short sentences. Statements that the code did not match are corrected. `auth` prompts for the code when it is omitted. `set <key> off` can also clear a key. `baseline compare` takes marks or timestamp prefixes. A saved `direct on` or `direct off` takes precedence over `DISABLE_DIRECT_IP`. `get --help` showed the help of `set` and now shows its own.
- **Receive buffer replaces a sequence without holding its lock.** A newer generation of a peer's sequence waited for the old sequence to exit while it held the receive buffer lock. A receive callback that called `Close`, `Cancel`, `Flush` or `ReceiveQueueSizeAndMessageTypes` on the same client needed that lock, so neither side could continue. The wait now runs without the lock, and the state is checked again afterwards. A peer that replaces its sequence keeps its slot across the wait. `Close`, `Cancel` and `Flush` during the wait drop the pending replacement, and the sender resends. A late pack of the replaced generation is dropped while the replacement waits. A callback that never returns still holds up its own sequence.
- **Leading options in the Docker `urnet-tools`.** A global option before the command reached the shell wrapper as its first argument, so the wrapper reported it as an unsupported operation and the command did not run. The dispatcher now gives the wrapper the command first, moves an option the command parses after it, and refuses an option the command cannot take with one line that names it.
- **Help and target options in the Docker `urnet-tools`.** A bare `help`, `-h` or `--help` lists the commands the container serves instead of the Go client's menu, which names install and lifecycle commands the container refuses. `--pid` is read as a host selector, so `--pid 123 top` keeps `top` as the command and the flag is refused on wrapper commands. `--interval` is refused as a view option, and a refusal names the command without the value of any option before it.

- **Extender carrier totals in a short `urnet-tools top` box.** Per-family IPv4 and IPv6 rows under each carrier are now optional when the Extender box is short, so every carrier total stays visible.
- **Dead-client sweeper and destination yield accounting.** A panic during a dead-client sweep is contained within that tick so the sweeper keeps running. Silent release is serialized with acknowledgement admission so a client that just answered is not cancelled. No-ack carrier writes are counted without starting a silence window. Fleet health counts distinct destination IDs across send buffers. Yield records are retained by the newer of last send or last ack, and idle yield records are pruned even when no provider is registered. Held resend-queue bytes are read directly from the queue total without decoding queued frames.
- Gossip peering skips extender addresses in dial backoff and reports backoff, unavailable addresses and gate denials separately. The gossip node logs its peer ID, network, role and listen/operator address counts at startup.
- **The page 1 graphs in `urnet-tools top` fill their plot at every scale.** The Billable and Total graphs placed the window's readings on a column axis and then passed the newest reading time as the sample anchor. That anchor is a nanosecond time, and as a float64 sample index it lost its precision, so every reading fell into one bucket and the graph drew one column at its right edge. The spread series now reaches the drawer with no anchor.
- **Systemd lingering.** The installer tries to enable lingering for the service user and reports its final state. Status, update and restart warn when it is off. Auto-start refuses to enable the user unit when it is off.

### Added

- **Proxy heatmap group visibility and inspection.** Aurora keeps the worst surviving health visible when a group also contains dead proxies. Blocks distributes the proxy pool across its tiles, summarizes health and activity, and lets each tile inspect all proxies it represents. Popups refresh when a group changes and clear stale hits when proxy data or provider selection resets.
- **Lit-on-dark Proxies heatmap palette and IPv6 layer on key `h` in `urnet-tools top`.** All six heatmap styles (`Glow`, `Aurora`, `Sonar`, `Locality`, `Blocks`, `Timeline`) now use a lit-on-dark palette across the default, neon and other color themes: live up proxies use `#87FB67` (UDP ok), `#4C9A3A` (unchecked) and `#EFF7BB` (no UDP), connecting uses `#0099FF`, dropped uses `#007ACC`, parked uses `#4B5563` and dead uses `#1C232B`, with explicit xterm 256 and ANSI 16 mappings and unchanged `NO_COLOR`, mono, ASCII and colorblind paths. Pressing `h` toggles the grid between the health layer and an IPv6 layer (session-only, not persisted): IPv6 yes with UDP ok `#0099FF`, IPv6 yes with UDP unchecked `#2F6F9F`, IPv6 yes with no UDP `#EFF7BB`, IPv6 no `#5B6674`, unknown or not probed `#16324D` and dead `#1C232B`. The legend under the grid switches to IPv6 counts and the IPv6 UDP split in matching colors while hit testing, the per-proxy popup (now including `IPv6 UDP` when known) and the `m` heatmap style menu keep working in both layers.
- **Mainnet fleet storage preparation (`provider fleet storage`).** `provider fleet storage request`, `plan` and `apply` prepare `fleet-mainnet-recovery/`, `fleet-native/` and `fleet-custody/durable-volumes.json` (schema `urnetwork-owner-local-volumes-v2`) offline on Linux (`ext4`, `xfs` or `btrfs`). `request` starts from operator assertions, evidence and `--mount_path`. `plan` and `apply` consume the exact file path and `sha256:` digest from the previous step. Each step prints one JSON document to stdout. `request` and `plan` print the next command hint to stderr, and `apply` prints the flags for later fleet writes. Preflight checks both member plans, custody paths, former-writer fences (up to 64 KiB), empty planned target directories, absent member destinations (`identity`, `root.lease`, `durable-volumes.json`) and the admission floors (128 MiB and 16,384 inodes) before enrolling either journal. See `docs/Fleet-Storage.md`.
- **Epoch 8 late-binding reporting in `provider fleet bind` and `provider fleet status`.** Both commands report which settlement epoch a mainnet binding counts from, including the one-time epoch 8 late-binding window (blocks 9,600,028 through 9,615,060 on chain 964 for bindings signed to start at epoch 9, when the client has no other binding in force for epoch 8).
- **Post-quantum encryption declaration in provides.** `protocol.Provide` adds `post_quantum_encryption` (field 2), and every provide message sent by the contract manager reports whether the provider can serve per-peer post-quantum TLS 1.3 sessions (`X25519MLKEM768`). The claim is withheld when TLS 1.3 is disabled, when `GODEBUG` removes hybrid ML-KEM from the default curve list, or when TLS certificate callbacks or multiple static certificates are configured.
- **IPv4 / IPv6 split in the Now panel of `urnet-tools top`.** Page 1 adds `ipv4` and `ipv6` rows under `billable` and `total`, and `live v4` and `live v6` rows under `billed` and `moved`, each with right-aligned shares when the provider reports IP family counters and the terminal has rows to spare. Rate rows read the snapshot family block and byte rows derive both halves from the same live proxy counter reply. On shorter screens the split rows drop before Resources and Extender.

- **A URnetwork Neon color theme for `urnet-tools top`.** The `m` menu `Theme` row and `--theme neon` select it, and the choice is saved as `theme` in `top.conf`. It uses the brand palette: green `#87FB67` for traffic, pale lime `#EFF7BB` for warnings, coral `#FF6F7A` for errors and packets, and blue `#007ACC` and `#0099FF` for IPv6 and H1+. Each role carries an xterm 256 entry and a base 16 color of its own, so the accents keep their hue on a terminal without truecolor. The default theme and every saved golden are unchanged.

- **Pages in `urnet-tools top`.** Page 1 is the dashboard, page 2 the mirrored transfer chart, page 3 billable traffic by direction, page 4 total traffic by direction, and page 5 the transport mix of the last 60 seconds. Move with `]` or `[`, `PageDown` or `PageUp`, a digit, or a click on the strip. The strip is on by default and `p` hides it or shows it again.
- **An IPv4 / IPv6 page in `urnet-tools top`.** Page 6 draws billable traffic with IPv4 and IPv6 as two curves per half, upload above the centre line and download below it. IPv4 keeps the green of the other pages and IPv6 uses the URnetwork blue, with the `#` and `+` glyphs in a theme without colour. The legend, the corner averages and the peak labels carry both figures, and a share bar under the box title states the window split, for example `IPv4 78%  IPv6 22%`, or `idle` for a window with no traffic. The page appears only when the provider reports the split. `--demo` now splits its lanes by family too.
- **Split view on page 6 (IPv4 / IPv6) of `urnet-tools top`.** Press `s` on page 6 to switch between the combined chart and separate charts for IPv4 and IPv6, each with its own title row and independent scale. The two charts stack vertically when the terminal has room, arrange side by side on shorter wide screens, and fall back to the combined view when space is too tight. The choice is session only.

- **Peak rates in the Now panel of `urnet-tools top`.** The panel keeps the highest live, one minute and five minute rate for billable and for total traffic since top started. A one or five minute peak counts only once its window is full, and the cell shows a dash until then. The block is left out when the column has no rows to spare.

- **Billable packet counts.** The traffic reply and the snapshot report billable IP packets by direction, page 3 of top draws the packet rate as a curve of its own, and `urnet_billable_packets_total{dir}` exports the sum across registered proxies. Counts reset on restart. [redeploy]

- **Transport counters in the traffic reply.** The reply gains a `transports` block with bytes and frames per carrier, H1 and H1+ counted apart, and the Transports page reads it. `urnet_transport_frames_total` and `urnet_transport_payload_bytes_total` carry the same split. [redeploy]

- **`K` switches `urnet-tools top` between mouse mode and keyboard mode.** Keyboard mode leaves the terminal's own text selection alone, the footer names the mode that is on, and `--no-mouse` starts in keyboard mode. `c` copies the screen while top runs.

- **The URnetwork logo in the tools.** `urnet-tools --version`, the help pages, the full `status` view, the About window on `A` in top, the splash when top starts and the Linux installer welcome draw the wordmark and icon as block art. Pipes, `--plain`, `--json`, `--json-summary`, `--brief` and the copy file never carry it. Turn it off with `--no-logo`, `URNET_NO_LOGO=1`, or `ui.logo = off` in the top settings file.

- **IPv4 versus IPv6 traffic.** The provider counts IPv6 traffic beside the existing billable and total byte counters, receive and send, and IPv4 is the difference, so an IPv4 packet costs nothing extra. IPv6 counters are not persisted and read as zero after a restart.
- **IPv6 metrics.** `urnet_traffic_v6_bytes_total{kind="billable"|"total",dir="rx"|"tx"}` reports the IPv6 share of traffic across proxies. See docs/Monitoring.md.

- **A Docker urnet-tools dispatcher.** The image keeps the shell wrapper for the commands it already owns and routes only Go-only commands, including `top`, `direct`, `usage`, `sn-status`, `rename`, `show-ip`, `history`, `metrics`, `proxy paste` and `proxy audit`, to the Go client. The dispatcher is checked by an offline contract test in CI.
- **Proxy capability scan.** `urnet-tools proxy scan` refreshes UDP relay and IPv6 capability for every online proxy on one provider, plus the box's native egress. Press `S` in `urnet-tools top` or use the menu row. Results write to the same state file as the slow background sweep. A partial scan resumes on the next command, and the deadline never exceeds six hours. Status and top show progress and the direct result. The scan does not run the API reachability probe or the destination table probe.
- **TLS handshake cancellation metric.** `urnet_tls_handshake_cancel_total` counts TLS handshakes that were cancelled before they completed. The labels are `source` (`parent_lifetime`, `session_retired`, `control_enqueue_rejected`, `epoch_retired` or `unknown`), `role` (`client` or `server`) and `companion` (`true` or `false`). Every cancellation in a wave is counted, so a canary can watch the metric for waves.

- Proxy IPv6 capability probing. The background sweep checks proxies for IPv6 egress alongside the UDP relay check, controlled live by the `proxy_ipv6_probe` key and `URNETWORK_PROXY_IPV6_PROBE` environment variable.

- Status, top and metrics report IPv6 proxy counts and UDP relay capability. The top proxy popup displays IPv6 exit status and exit address.
- Extender carrier traffic splits by IP family (IPv4 and IPv6) in extender status, top and metrics.
- Extender carrier Prometheus metrics include the family label (v4, v6) with bounded cardinality. `urnet_extender_carrier_bytes_total` and `urnet_extender_carrier_connections` gain the `family` label, and their series without it stop. A graph or alert on the old series needs `sum by (carrier, direction)` or `sum by (carrier)`.

- Show cached proxy TCP and UDP exit addresses in the local popup.

- **Proxy IPv6 measurement.** The background UDP sweep measures IPv6 for every online proxy when its own result is due. It opens a SOCKS5 connection to an IPv6 address, and for a proxy that reaches IPv6 it learns the IPv6 TCP exit and checks the IPv6 UDP relay. The result is stored with the UDP result and survives a restart. UDP flows and H3 dials never wait for it. [redeploy]

- **A proxied identity the platform sees as dual stack.** When a proxy carries IPv6 for TCP and UDP with matching exits and its IPv4 UDP check is ok, its identity opens one extra platform connection pinned to IPv6 through the same proxy, beside the connection it already has. Matching IPv6 exits do not qualify a proxy when its IPv4 UDP check reports an exit mismatch. A proxy with no IPv4 UDP relay can still qualify on a measured IPv6 TCP exit. The platform then sees the proxy's IPv6 exit and categorizes the identity as dual stack, so clients that need IPv6 can reach it. It needs two new measurements to start. It stops after two consecutive disqualifying observations, on the first poll after the IPv4 UDP evidence or the IPv6 evidence expires, or when an operator turns the switch off. `urnet-tools set proxy-dualstack on|off` is an emergency switch, default on. `urnet_proxy_ipv6_transports` counts the identities that hold one. IPv6-only proxies are not covered yet. [redeploy]

- **Client UDP to IPv6 destinations through measured proxies.** A proxied identity relays UDP to an IPv6 destination when its proxy was measured to carry IPv6 for TCP and UDP with matching exit addresses. Every other proxy refuses the flow at once, as before. `urnet-tools set proxy-udp-ipv6 on|off` controls it, default on. [redeploy]

- **A lingering warning in `urnet-tools top`.** When a provider runs as a systemd user unit and lingering is off for its user, a full width banner says the provider stops at logout and offers the fix. A click on the banner or the `L` key opens a Yes/No dialog that shows the exact command. Yes runs `loginctl enable-linger` as the user first, and `sudo loginctl enable-linger` only after that is refused, with the terminal given back so the password prompt works. The banner goes away only when a recheck says lingering is on.

- **Peer-to-peer source metrics.** `urnet_p2p_forged_source_drops_total{kind}` counts frames dropped on a direct peer-to-peer lane that named the platform (`platform`) or this client (`self`). `urnet_p2p_source_mismatch_total{mode,outcome}` counts frames on a lane bound to one peer that named a different source, by the mode in force and by what happened to the frame: `decoded` when it was accepted, `rejected` when it could not be used, `dropped` when a policy discarded it. Both are in-process counters and are not persisted across restarts. The canary table and a troubleshooting section are in `docs/Monitoring.md`.

### Changed

- **Actionable runtime authority refusals in `provider fleet`.** When a mainnet fleet command refuses a missing, unreadable, malformed or mismatched reviewed runtime authority document, the error names the exact input to fix and where published documents are listed (`mainnet/fleet-runtime-authority`), with the underlying cause indented below.
- **The graphs in `urnet-tools top` show four fixed time scales.** They draw 10s, 1m, 5m or 15m and every scale fills the plot from edge to edge. `w` steps to the next scale and `W` to the previous one, the footer names the scale, and the choice is saved as `graph.window` in `top.conf`. The earlier behavior, where the title showed however much history fitted the width, is gone.

- **The provider waits as long as the platform front asks.** A 429 answer with a `Retry-After` header holds the next dial for that long, up to 60 seconds. It ends the dial negotiation, so no other route of the same dial is tried before the wait is over. When an address holds its cap of QUIC connections, the front closes the next one with a specific error. The provider then waits a minimum time plus a random share, so the refused connections come back apart. The wait covers the h1+, WebSocket and QUIC dial paths. A 429 without the header behaves as before.
- **Control name lookups keep time for plain DNS.** For the control domains that the internal DoH resolver protects, the encrypted resolvers get the caller's deadline minus a reserve of 2 seconds. The remaining time goes to a plain DNS fallback. Fallback answers are cached for at most 60 seconds and are never served stale after that. A miss from the fallback is not cached. The fallback asks for the fully qualified name and uses the ASCII form of an international name. The settings are `BootstrapPlainDnsDomains`, `BootstrapPlainDnsReserve` and `BootstrapPlainDnsExpiration`.

### Security

- **Stored contract MAC cutover.** The contract verifier now rejects the legacy key-only tag `HMAC(key,"")` after `NetworkEventTimeChangeHmac` (2026-09-01). An attacker without the provide secret could forge that legacy tag. Contracts signed with the current format are unaffected.
- **DNS carrier bounds.** The DNS carrier now bounds request and response sections (up to 2 questions and 16 answers for carrier traffic, with a 16-question parse ceiling for ordinary DNS), caps fragment sizes, returns an error instead of stalling the worker, and checks section counts before the parser allocates. Ordinary multi-question DNS queries of up to 16 questions still reach the other-DNS handler when one is configured. The pump header label must decode to the full 18 bytes.
- **Reserved IPv6 range subtraction.** The blocklist feed now subtracts eight more reserved IPv6 ranges (`100:0:0:1::/64`, `2001::/32`, `2001:2::/48`, `2001:10::/28`, `3ffe::/16`, `3fff::/20`, `5f00::/16`, `fec0::/10`) so feed entries that overlap them no longer cover them. This only changes which destinations the feed can exclude.
- **Per-peer resource caps.** The per-peer handshake inbox is bounded at 512 KiB. `MaxSessionCount` (live per-peer sessions) and `MaxPeerSequenceCount` (live ordinary receive sequences) default to one slot per MiB of RAM, with a floor of 4096 and a ceiling of 32768. RAM comes from the cgroup limit (v2 then v1) or the host total, and an unreadable value maps to the floor. Control sources never count and bypass them. A live peer that retries or replaces its own sequence is not refused at the limit, up to twice the limit while retiring workers exit, retiring workers count until they exit, and refused peers release their queue budget. A benchmark measured about 1.8 KB of heap per session and about 9 KB per receive sequence. The session layer defaults to off (`EncryptionModeOff`), so `MaxSessionCount` applies only when it is on. At the session cap, new peers are refused in Opportunistic and Required mode with no plaintext fallback. The receive sequence cap and the handshake bound apply in every mode.

- **Certificate verification follows the sealing epoch.** A sequence verifies the peer certificate for the epoch it seals under, and a rekey that promotes a new epoch verifies that epoch's certificate again. A send that races a promotion whose new epoch presents a certificate the contract did not commit to is refused and retried. No wire message or file changes.
- **Proxy credentials are parsed out of the address.** A proxy written as `user:pass@host:port` or `socks5://user:pass@host:port` in the internal proxy config now becomes a proxy login instead of part of the address, so the password no longer reaches the startup proxy list or the authentication log lines. Log text, status output and identity labels remove a user name, a password and URL query tokens. Log lines about a proxy keep its slot and address, and a dial error keeps the same address. [redeploy]

- **Direct peer-to-peer frames can no longer claim to be the platform or this client, or another peer.** A frame arriving on a direct peer-to-peer lane that names the platform id or this client's own id is dropped before decode and counted, with its kind labelled `platform` or `self`. A frame on a lane bound to its adjacent peer that names anyone else is dropped before decode and counted by default (`p2p-source-binding drop`), as upstream does. Production streams are direct, so legitimate frames name the bound peer, and a test with a direct stream delivers and acks every frame under `drop`. Under `count`, a peer that names 256 other sources in plaintext packs leaves 256 receive sequences and their goroutines on the node. Under `drop` it leaves none. Known limit: a multihop stream's endpoint has its lane bound to the adjacent hop while every frame names the stream's origin, so `drop` cuts streams that end at the node over a P2P leg. A test with a three-client stream shows this. Multihop over P2P needs upstream origin authentication before it can run under `drop`, and the platform builds no multihop streams today. `count` delivers and counts these frames for a node that must accept them. Relaying is not affected, because a transit hop forwards on a separate path. A frame counts `decoded` only when it passes the contract check and is delivered, so a frame that fails to parse, is discarded by the receive buffer or sequence (such as an older sequence or a sender with no contract), or is plaintext where encryption is required counts `rejected`. The kill switch `p2p-forged-source-drop off` disables only the platform and self drops: with `drop` set, a frame that is not the bound peer is still dropped, and `p2p-source-binding off` or `count` is how delivery comes back. Both settings are live via `urnet-tools set` with no restart and default to `drop` and `on`. It ports two parts of upstream connect: the forged-source drop rule from `5a71282c6` and the binding of a P2P lane to its adjacent peer from `e90fbf769`. The other parts of those commits are not in this change: the key-pin bypass fixes, the constant-time extender HMAC comparison and the session limit for undecryptable wraps.

### Performance

- **The DNS translation keeps its pending expiry timer.** It no longer moves the timer on every packet. The timer can fire early, and then the loop expires what has aged out and arms the timer again. It never fires late. This avoids the walk over the processor's timer heap that moving a pending timer caused on every packet. The wire does not change.

### CI

- **Pull requests run the provider on a real OpenBSD kernel.** The new `openbsd.yml` workflow cross-compiles the provider, `urnet-tools` and test binaries, then runs them in VMs on OpenBSD 7.9 and 8.0. It installs the generated rc.d script, drives it through `rcctl`, checks process discovery and runs the tests tagged `openbsd`. `portable-core.yml` also builds and vets `openbsd/amd64` and `openbsd/arm64`. The host memory test can require a readable total, which confirmed that `hw.physmem` reads as a 64-bit value on OpenBSD.

## [v2026.11.20-1103478850-meso] - 2026-11-20

Everything merged after `v2026.11.15-1099303040-meso`.

### Changed

- The CFAA sync commits generated tables directly to the main branch after its format checks.
- Proxied providers send platform connections through their proxy and mark them for platform accounting. Proxied identities open no ICMP echo socket or peer connections. The platform may count them at no head, capture-the-flag or extender unit.

- Removed the unused FP2 client window. No shipped binary used it. This also removes exported Go API: the peer capability recorder (`PeerCapabilityRecorder`, `NewPeerCapabilityRecorder`, `ClientSettings.PeerCapabilityRecorder`), `WindowTypeLimited` and the `LimitedWindow*` methods of `RemoteUserNatMultiClient`, the IPv6 and UDP availability methods of `RemoteUserNatMultiClient`, and the address family and capability types and fields (`DestinationStats.IpFamily`, `DestinationStats.Capabilities`, `ProviderCapabilities`, `FindProvidersSelect`, `MultiClientGeneratorWithCapabilities`). A program that imports these no longer builds. Each window still starts with the effective performance profile, as it did before the FP2 port.
- **The Docker shakedown checks no longer fail on harness bugs** (`.github/scripts/docker-shakedown.sh`). The in-container update checks passed `-f` to the shell `urnet-tools` wrapper that the Docker image ships, which does not accept that flag. The Go `urnet-tools` on a host still does. The proxy cache check read the cache with `python3`, which the image does not ship, so it always read -1. The profile startup wait was too short for a slow runner. The state handling of two checks was wrong. These repairs were made in the 3.23 line in October and are ported here. [no redeploy]

### Added

- The proxy heatmap popup shows lifetime billable and total traffic in each direction.
- Extender status reports the state and reason for DNS port 53. The `urnet_extender_dns53_state` metric reports its current state.
- Gossip diagnostics report dial attempts and failures, health transitions and bounded event dumps for anomalies.
- The proxy heatmap shows addresses on hover or click, separates the direct connection and explains the grid in help. Dense cells use stacked blocks and recent traffic fades over the afterglow interval.
- The `internal/nicstat` package reads cumulative interface receive and transmit byte counters on Linux.
- Command help text lists active flags and arguments for `status`, `top`, `providers`, lifecycle commands, updates and logs.
- **Proxy UDP coverage** (`provider/`, `internal/urnettools/`). The provider checks proxy UDP support in bounded background sweeps and records results across restarts. Status and metrics report coverage for online proxies. `urnet-tools set udp-probe off` stops background sweeps while client checks remain active. A check still running after 20 seconds is treated as unknown and allowed. The `top` dashboard also shows UDP coverage. [redeploy]
- Extender setup offers the UDP port 53 sysctl threshold as an explicit opt-in. The default remains 443.
- The container image includes the Go top dashboard. `urnet-docker top` forwards terminal color settings and stores preferences on a writable state mount when available. Reusing a named volume preserves them across container recreation. [redeploy]
- Extender discovery now defaults to on when the extender role runs. Explicit off and feed-only settings are preserved. `urnet-tools top` shows discovery state, mesh peers, feed subscribers and validated gossip messages received from peers; the carrier details panel also shows the peer ID, last receipt time and application errors. The message count includes duplicates and resets when the gossip role restarts. Earlier CLI versions cleared the override for `off`; operators who used that command and want discovery to remain off must set it again after upgrading.
- **`urnet-tools status` redesign** (`internal/urnettools/`). Default output is a one-screen health summary showing version, time-boxed cached update availability, proxy pool counts, UDP coverage, extender state, unit health with SIGPIPE restart risk detection, and resource utilization. `--brief` prints a summary when attention is needed and provides script exit codes (0 healthy, 1 warning, 2 broken, 3 unreachable). `--json` still prints the raw snapshot. `--json-summary` prints the summary as a stable schema document (`urnet-tools-status/1`) and omits `jwt_expires` when the provider has no token. `--live` (and `-l`) refreshes the summary in place with cursor home on terminals (`--interval` to adjust rate). `--detail` restores the platform status output.
- Choose the extender's UDP 443, UDP 4053 and UDP 53 carriers independently with `urnet-tools set extender-udp443|extender-udp4053|extender-udp53 on|off`. Changes restart the active extender role and persist. Status identifies disabled carriers.
- **Traffic the extender relays, per carrier** (`extender/`, `provider/`, `internal/urnettools/`). The extender counts the bytes it relays on `tcp-443`, `udp-443`, `udp-4053` and `udp-53`, on each side, with the rate, the relayed connections and a minute history. `urnet-tools extender status` prints a `Traffic` table in human units, `top` shows one row per carrier in its Extender box, and `/metrics` exports `urnet_extender_carrier_bytes_total{carrier,direction}` and `urnet_extender_carrier_connections{carrier}`. These are bytes this extender relayed, not earnings. [redeploy]
- **`urnet-tools top` can show decimal units** (`internal/tui/labels.go`, `internal/urnettools/top_model.go`). The `u` key switches every byte and rate label between binary units (KiB, MiB, GiB) and decimal units (kB, MB, GB). The graph axes follow the choice. Binary stays the default, and the choice lasts for the session. [redeploy]
- **`urnet-tools top` adds interactive diagnostics** (`internal/urnettools/`, `internal/tui/`). Resize panels with the mouse, inspect proxy health in a grid, and open alerts, resource gauges and carrier details. The Events panel groups repeated entries. Press `t` to cycle the graph history and `o` to compare providers. `--copy` saves the final screen as text, and `--plain` uses ASCII box characters. The colorblind theme adds a distinct set of colors and symbols.
- **Selectable heatmap styles** in `urnet-tools top`: press `m` to cycle between Glow (current look), Aurora, Sonar, Locality, Blocks and Timeline. The choice is saved in `top.conf` (`proxy.heatmap_style`) and degrades cleanly in mono, colorblind and ASCII themes.

### Fixed

- A refused yamux memory reservation resets the affected stream while keeping the session open.
- In `urnet-tools top`, `g` opens the goroutine list as an overlay when the window has no room for the Internals panel. It used to switch a hidden view and show nothing. Esc or a click closes it and the wheel scrolls it. The `m` menu explains the selected item in a line under the rows, including what the fade time does.

- `urnet-tools top` redraws at most 20 times a second. It used to redraw on every poll result, tick and mouse move, over a hundred times a second at a fast refresh interval, which used about 12 percent of a core and sent hundreds of kilobytes a second down a remote terminal.
- The graph axes follow the columns on screen. A burst that had scrolled off the left edge kept the axis high, so live traffic drew one pixel high.
- The heatmap gives each proxy state its own color: dropped is orange, connecting is violet and dead is bold red, and the throughput shades stay in green to aqua. The popup shows the UDP check result of the proxy. The menu item for the fade time is called `Dot fade time`.

- `urnet-tools top` advances live traffic graphs on each fast refresh and labels the visible duration.

- The provider restores previous carrier configurations if applying a control update fails.
- Gossip health calculations prevent cap pressure from masking a more critical health state.
- Status update checks ignore symbolic links, status honors `--pid`, and `--brief` suppresses output when the provider is healthy.
- Backend failure counts and timestamps are published together as one snapshot.
- A pinned IP family with no route sleeps instead of redialing. A dial that the routing refuses on every attempt (no route to host or network) holds that family for 5 minutes, doubling per refusal up to 1 hour. A network change or a connection ends the hold. Before, an IPv6 pin on a host with only ULA addresses retried every few minutes. [redeploy]
- The `[t]auth error` and `[contract]oob err` lines name the failed mode, the pinned family and the causes an exhausted request retained, such as `no route to host`. Before, they only said `http request attempts exhausted`.
- Proxy add accepts passwords containing an `@` sign.
- **Lossless prefix-bucket host blocker format and Telegram reflector test alignment** (`ip_blocker.go`, `ip_security_cfaa.go`, `ip_security_telegram_test.go`, `blocker/`). The host blocker generator and decoder support the bucketed table layout with 257 bucket offsets and 5-byte tails, preserving all 48 fingerprint bits while reducing embedded table size. Generator tests emit and verify single packed string literals and Frogeye host feed variants. The Telegram call reflector test suite aligns with upstream precedence where an address on an active IP reputation blocklist yields an IP reputation drop.
- Proxy credentials stay out of logs, status and control replies. Proxy addresses (`host:port`) remain visible; credentials (`user:pass`) and URL query tokens are redacted wherever they could otherwise appear.

## [v2026.11.15-1099303040-meso] - 2026-11-15

Changes after `v2026.11.14-1098553100-meso` through this tag. Notes: `releases/v2026.11.15-1099303040-meso.md`.

### Added

- **Per-carrier extender statistics** (`extender/`, `provider/`, `internal/urnettools/`). The extender counts served and refused requests per carrier (`tcp-443`, `udp-443`, `udp-4053`, `udp-53`) and by refusal stage with bounded atomic counters. Rate-limited refusal log lines include the carrier label, and active minutes emit a per-carrier summary line. `urnet-tools extender status` displays the per-carrier counts and refusal reasons, and `/metrics` exports `urnet_extender_carrier_requests_total` and `urnet_extender_carrier_refused_total`.
- Extender discovery serves the directory feed and can join the gossip mesh. It is off by default. Use `urnet-tools set extender-discovery on` to turn it on.
- **Loopback diagnostics are on by default.** The pprof listener starts at `127.0.0.1:6060`, loopback only, so a stuck or heavy provider can be inspected without a restart. `urnet-tools set pprof off` turns it off and `urnet-tools set pprof <ip:port>` moves it, live and persisted. An explicit `URNETWORK_PPROF` still decides the address when it is set. If the port is taken, the listener uses a free port and moves onto its own port when the holder exits.

### Fixed

- Trim-held proxies no longer count as down in the status snapshot. The live view reports the actual parked count separately and retains clients on draining proxies.
- **urnet-tools update reports "failed to update" when the restarted provider binary carries file capabilities** (`internal/urnettools/update.go`, `internal/urnettools/process_start_linux.go`). A non-dumpable provider makes `/proc/<pid>/exe` unreadable, which the updater treated as "restart did not land" and failed the update. The verifier now also accepts the process start time after the binary swap, the installed binary's version stamp, and the pid change as proof the restart landed. Tests cover the pass and fail paths.
- **urnet-tools providers/status/update only knew `urnetwork.service`** (`internal/urnettools/discover.go`). A leftover `urnetwork@ipv6.service` template instance (same binary, same state dir) was never listed, so it stayed on an old version and consumed memory. Discovery now also recognizes `urnetwork@*.service` instances. No unit is deleted or disabled; single-provider output is unchanged.
- **The installer makes the systemd provider restart after SIGPIPE.** It warns when a restart override prevents recovery.
- **A hotswap on a host with RAM logs no longer kills the new provider.** The new process inherited the old process's log pipe as its error output. When the old process finished draining and exited, the next write to that pipe ended the new process with SIGPIPE. systemd counts that as a clean exit, so a unit with `Restart=on-failure` stayed dead. The old process now hands the new one the original logging destination. A new process that still inherits an orphaned pipe from an older binary drops it at startup when RAM logs are on. The long-running `provide` command ignores SIGPIPE, so a broken log pipe cannot end it.
- **A UDP readiness shard no longer holds an OS thread** (`ip_udp_socket_poller_epoll.go`). The shards wait through the Go network poller and park as goroutines. A blocking `epoll_wait` held one thread per shard for the life of the process, which put about two thousand threads on a node that runs the shards for a thousand proxies. The shards are off by default in this line (`SocketReadShardCount` is 0), so this protects the profiles that turn them on.

### Changed

- Check systemd hotswap survival in both RAM log modes and disable the test unit start limit during rapid shakedown restarts.
- **Existing systemd units gain SIGPIPE restart protection during update.** The tool checks effective settings, installs a drop-in when needed and warns if operator settings defeat it. It does not restart the provider for this change.
- **OpenBSD service commands retain doas when its configuration cannot be inspected.** A missing configuration still selects sudo; other inspection errors are left to doas to report.
- **ClamAV gates the release** (`.github/workflows/release.yml`, `.github/scripts/clamav-scan.sh`, `.github/scripts/test-clamav-scan.sh`). The `create-release` job scans the exact files it uploads before it publishes, with definitions fetched by `freshclam` just before the scan. A detection, a scanner failure, a stale database or a failed refresh stops the release. Before this change the step reported clean without examining any file, because the runner has no signature database, and it could not fail. VirusTotal still runs after publication and never gates. [no redeploy]
- **ClamAV gates the Docker images** (`.github/workflows/build.yml`). Before a push, the job builds the image filesystem for each platform and scans it with `.github/scripts/clamav-scan.sh`, with definitions fetched just before the scan. A detection, a scanner failure or a failed refresh stops the push, so no tag moves. The push step reuses the layers from the build cache. [no redeploy]

## [v2026.11.14-1098553100-meso] - 2026-11-14

Changes after `v2026.11.9-1094055530-meso` through this tag. Notes: `releases/v2026.11.14-1098553100-meso.md`.

### Added

- **OpenBSD provider support.** Release assets, an installer and rcctl lifecycle support target amd64 and arm64. The installer uses GitHub releases directly. OpenBSD runtime testing is still pending.

### Fixed

- **A forged handshake generation id cannot wedge a peer session** **[redeploy]** (`transfer_encrypt.go`, `transfer.go`). The epoch id of a handshake sits outside the signed TLS exporter. A peer could send a ClientHello with a high id, and the responder then dropped every later ClientHello that carried a lower id. The responder now takes an id from a peer only through a ClientHello. It ignores foreign proofs and responses. It orders ids only while a handshake attempt is in flight and `TlsTimeout` is positive. The optimistic receive path now passes the wire generation on, so a foreign proof cannot skip the check.
- **The BSD auto-update cron line builds its log path with `path.Join`** (`internal/urnettools/lifecycle_bsd_cron.go`). Behavior on a BSD host does not change. The Windows lifecycle test passes again.
- **A shutdown during the URL proxy source cycle no longer fails every source** **[redeploy]** (`provider/proxy_url_source.go`). Before, a cancel that arrived while the provider read or probed its URL sources marked every remaining source failed, set the resolution status to failed and warned the operator once per source. The cycle now checks its context before each source, after a failed fetch and after each source. A cancel logs one `fetch cycle cancelled after N of M sources` line with the cause and stops the cycle. The results of finished sources are still merged, and a probe that ended because of the cancel no longer logs "all unparseable or dead" or warns. The sn line has the same logic.

### Changed

- **The build is Go 1.27.4** (`go.mod`, `Dockerfile`, the workflows). The network operator's server and the sn line already require it.
- **The blocklist sync checks the decoder before it opens a PR** (`.github/workflows/cfaa-blocklist-sync.yml`, `.github/scripts/cfaa_format_check.sh`). Upstream can change the generated table format together with its decoder, and the sync copied only the tables. The sync job now writes the tables into the tree and runs the blocker, CFAA, Telegram and security tests first. A PR opened by the workflow does not trigger CI, so that run is the test. When the tests fail, the job opens no branch and no PR, and the Discord message lists the failing tests and the upstream commits that changed the format code.

### Known limits

- The blocklist tables stay at the refresh before 2026-11-13. Upstream's tables from that day use a new format and list a Telegram call reflector (`91.108.13.57`) that upstream's own test rejects. The sync check blocks them until upstream fixes the table and this line takes the matching decoder.
- This line does not have upstream's receive-sequence rejection records, so the handshake fix covers the handshake only. Whether an invalid contract can block lower sequence ids for good here is not verified.

## [v2026.11.9-1094055530-meso] - 2026-11-09

Changes after `v2026.11.1-1087111111-meso` through this tag. Notes: `releases/v2026.11.9-1094055530-meso.md`.

### Added

- **The extender can use a sysctl route for TCP 443.** On Linux, `urnet-tools extender setup` can offer `net.ipv4.ip_unprivileged_port_start=443` in `/etc/sysctl.d/99-urnetwork-extender.conf` as an alternative to the file capability. Interactive setup asks which route to use; unattended runs pass `--route=sysctl|capability|skip`. An existing drop-in is kept as `99-urnetwork-extender.conf.pre-urnetwork` with its mode, and the printed recovery restores it. Any local user can bind ports 443 and above while the route is active. (`internal/urnettools/extender_setup.go`, `internal/urnettools/extender_platform.go`)
- **Extender status names the active port route.** `urnet-tools extender status` reports the sysctl route when it is in effect. It warns when the provider binary still has a file capability, because that makes the running process unreadable to the updater. (`internal/urnettools/extender_status.go`)
- **Extender setup stays bound to one provider across sudo.** The sudo command that setup prints names the inspected provider. The elevated run refuses to configure a different provider when root resolves one. (`internal/urnettools/extender_setup.go`)
- **The extender starts by default.** The extender helps clients in censored networks reach URnetwork. It does not earn; it works like a Tor bridge. The provider starts it on its own, with no unit file edit or drop-in. `urnet-tools extender off` turns it off and keeps it off across restarts and updates. `urnet-tools extender on` turns it back on. Both commands apply at once, with no restart. `URNETWORK_EXTENDER=off` sets the start default. A proxy cannot be an extender.
- **The extender needs TCP 443 and has optional UDP carriers.** TCP 443 is required. The extender binds it first and retries while it cannot. Its log names the process that holds the port when it can. UDP 443 (QUIC) and UDP 4053 (DNS carrier) are optional. UDP 53 is optional and user-managed; setup does not open it. The DNS ports answer ordinary DNS questions from anyone, at a strict rate limit. Firewall only the DNS ports you choose to expose.
- **`urnet-tools extender status` shows the extender state.** The command shows the ports, the IPv4 and IPv6 state with expiry, live clients, and requests served over 24 hours, 7 days and lifetime. `urnet-tools status` and `urnet-tools top` show the same block. Extender log lines start with a bridge mark (🌉). Outcome marks show the result: ✅ worked, ⛔ refused by the platform, ❌ failed, ⚠️ warning. The provider writes a `[health][extender]` line every few minutes.
- **`urnet-tools extender setup` checks and prepares the host.** It inspects TCP 443 occupancy, bind capability on the provider binary and host firewall rules. It prints the exact commands and asks before changing anything. Only explicit `--yes` or `--force` approves changes in non-interactive runs. It preserves existing file capabilities when it adds `cap_net_bind_service`. For firewalld, it plans runtime and permanent rules separately and does not reload. FreeBSD setup is print-only and untested this release; it prints sysctl commands and undo instructions without making changes. Regular providing on FreeBSD is unaffected. UDP 53 is optional and user-managed; setup does not open it.
- **Unreachable TCP 443 can hold an unactivated family for 12 hours.** When the platform cannot reach TCP 443 for a family that has not activated, the provider waits for its fixed renewal interval instead of using the 10-minute-to-6-hour refusal backoff ladder.
- **Docker needs host networking for IPv6.** `--network host` gives IPv4 and IPv6. Published ports on the default bridge give IPv4 only. In Docker, use `URNETWORK_EXTENDER=off` and restart the container to turn the extender off. Keep `/root/.urnetwork` on a persistent volume. The auth code is single-use.
- **Capture diagnostic profiles without restarting the provider.** `urnet-tools diag` requests a private bundle over the control socket. It requires 512 MiB of free space and keeps the five newest bundles. Profiles may contain sensitive data.
- **H1+ failure classes identify the failing stage.** The ten-minute summary and `urnet_h1plus_handshake_failures_class_total` separate timeouts, TLS, proxy connections, authentication, rejected upgrades, I/O and other failures. The class counts partition the existing total; do not add the two metrics together. SOCKS5 hop failures count as `proxy_connect`. ([#336](https://github.com/full-bars/meso-miner/pull/336))
- **JWT store writes explain their cause.** A rate-limited line reports the call site, operation, result, change counts, byte count and suppressed repeats without printing tokens. Unchanged serialized stores skip the disk rewrite. ([#337](https://github.com/full-bars/meso-miner/pull/337))
- **Proxied identities carry their clients' UDP through the proxy's UDP relay** **[redeploy]** (`provider/proxy_udp_egress.go`). Every proxied identity dropped all tunneled UDP (DNS, STUN, QUIC, games), because the engine's SOCKS5 dialer only does CONNECT and refused UDP before contacting the proxy. Each client UDP flow now opens its own SOCKS5 UDP association, closed with the flow. It is gated on the per-proxy UDP check that H3 already uses: a proxy with no relay or a different UDP exit refuses the flow at once and never falls back to the host's own address. IPv6 destinations are refused fast, since the check only proves IPv4, and proxied UDP flows close after 120 seconds without sends or without replies (300 before) because each one holds a connection on the proxy. TCP is unchanged. Refusals are logged as `[proxy][udp] ... client udp refused`.

### Fixed

- **The hotswap unit-type message names the old installer script** (`internal/urnettools/hotswap.go`). It says older versions of `Provider_Install_Linux.sh` wrote `Type=simple`.
- **The OpenRC verify step no longer runs the provider image as root** (`internal/urnettools/update.go`). It picks the read-only version resolver first. Before, the exec-capable resolver ran the image and only then was overridden.
- **Setup applies the sysctl route once for several providers** (`internal/urnettools/extender_setup.go`). The host-wide route was applied once per provider, which failed with "backup already exists" or backed up setup's own drop-in.
- **CI is green so the Docker image builds.** The installer test stub handles `sudo -n` and the suite no longer stops early (`scripts/test_provider_install.sh`). The hidden port holder extender test stubs provider discovery, and a new test covers the anonymous elevation target (`internal/urnettools/extender_setup_regression_test.go`, `internal/urnettools/extender_elevation_test.go`).
- **Updates can install and rerun a newer tool first.** When a newer `urnet-tools` is available, `urnet-tools update` installs it and reruns it before it updates the provider. If the install or the rerun fails, the running tool continues. A loop guard stops repeated reruns. Updates from a release before this one keep the older order. (`internal/urnettools/update.go`, `internal/urnettools/update_tool_first.go`)
- **The updater skips the file-capability check when the sysctl route is active.** Updates and rollbacks no longer warn about a missing bind capability when the live setting already allows unprivileged TCP 443. When an update installs a binary below the HotSwap floor, the updater demotes a `Type=notify` or `Type=notify-reload` unit to `Type=simple` to match it. (`internal/urnettools/update_extender.go`, `internal/urnettools/update.go`)
- **Unreadable running images get a plain notice.** When the updater cannot read the running provider's image, it prints one plain line and asks the provider for its version over the control socket. It no longer prints the raw permission error. (`internal/urnettools/update.go`)
- **Installer approval, rollback and failure reporting are safer.** The restart confirmation reads the terminal even when the script is piped, and `-y` approval survives sudo. OpenRC tree preparation fails closed before the service is installed. A failed systemd restart attempts to restore the previous unit and binary. The optimizer tracks completed, skipped and failed steps, and more failures print their recovery command. (`scripts/Provider_Install_Linux.sh`)
- **Extender carrier status distinguishes binding from platform acceptance.** Activation warnings name carriers left out by the platform. The periodic health line and status show each family's carrier state, and a later acceptance logs a recovery.
- **The client receive loop no longer panics on three peer inputs.** Each panic stopped the whole client. A missing path in a sealed frame is now an error. A pack that belongs to another lane is now dropped. A stale head index is now healed, and the sequence opens.
- **`urnet-tools logs` keeps showing new lines after a RAM log trim.** With RAM logs on, the log file is trimmed by rename. `urnet-tools logs` could stop showing new lines. The command now follows the file across a trim, without repeating a fragment. In Docker it uses `tail -F`.
- **IPv6 sockets honor the selected egress interface on Windows.** The socket family is checked and a failed IPv6 pin is returned instead of accepting an IPv4-only pin, preventing a silent tunnel loop. This code path has not been run on a Windows host in this documentation pass. ([#342](https://github.com/full-bars/meso-miner/pull/342))
- **Capacity waiters keep their place under load.** Eligible earlier waiters are protected against starvation, outstanding grants stay accounted for, and cancellation wakes followers. An impossible request or an independent child budget does not block unrelated eligible work. ([#341](https://github.com/full-bars/meso-miner/pull/341))
- **Local H1 cancellation no longer feeds the reconnect governor as a backend failure.** Proxy handshake failures also no longer strike the platform address family or trigger family retries. ([#341](https://github.com/full-bars/meso-miner/pull/341))
- **JWT batches report actual changes and completed writes.** Mixed additions, updates and removals are counted together; a write is counted only after it completes. Legacy entries without mint times survive pruning. ([#337](https://github.com/full-bars/meso-miner/pull/337), [#341](https://github.com/full-bars/meso-miner/pull/341))
- **Degraded URL proxy cleanup uses a persisted down clock.** Degraded eviction remains opt-in: an unset or invalid window removes no degraded members. The reaper backfills missing clocks and restarts the clock during an outage or trim hold. Live health informs the cleanup decision. ([#335](https://github.com/full-bars/meso-miner/pull/335))
- **Linux provider swaps restore the extender bind capability when possible.** The installer, container scripts and Go updater attempt to reapply `cap_net_bind_service` after replacing a binary; the installer also attempts it after a successful rollback. A failed or unverifiable restoration warns the operator. ([#338](https://github.com/full-bars/meso-miner/pull/338), [#340](https://github.com/full-bars/meso-miner/pull/340))
- **The macOS shell wrapper forwards proxy command arguments.** `proxy refresh` and `proxy remove-dead` now pass their options to the provider. ([#339](https://github.com/full-bars/meso-miner/pull/339))
- **Metrics disable values take effect.** `URNETWORK_METRICS=off`, `false`, `no`, `0` or `none` disables the listener; `auto` selects automatic binding. (`c61638a61`)
- **Proxy health no longer repeats the down count.** The `down` field is removed; `dead` and `degraded` remain. ([#334](https://github.com/full-bars/meso-miner/pull/334))
- **Refresh previews use the reloader's desired proxy set.** URL-cached proxies are included and an unreadable cache protects unknown desired state. ([#343](https://github.com/full-bars/meso-miner/pull/343))
- **Uninstall stops the provider and confirms exit before removing files.** Windows lifecycle commands also protect shared profiles and preserve a socket with a live listener. The PowerShell uninstaller waits for process exit. ([#347](https://github.com/full-bars/meso-miner/pull/347))
- **Capability restoration handles container and rollback limits.** The image includes capability utilities, container scripts check the bounding set and failed rollback moves do not trigger restoration. ([#346](https://github.com/full-bars/meso-miner/pull/346))

### Documentation

- **Bittensor live numbers refreshed.** Scheduled updates changed `Bittensor-Head-Tier.md`; their timestamps describe the snapshot, not a live query. (`cab156f5d`)
- **Operator guidance and tests were updated.** The docs clarify container commands, FreeBSD service accounts and the extender role. Proxy downloads and probes report progress, and release lookup tests use a local transport. ([#344](https://github.com/full-bars/meso-miner/pull/344), [#346](https://github.com/full-bars/meso-miner/pull/346))

### Known limitations (not fixed this release)

- The Docker log follower can replay retained lines.
- A hot-swap candidate can race to bind a socket that the current provider still holds.

## [v2026.11.1-1087111111-meso] — 2026-11-01

Everything merged after `v2026.10.24-1080497440-meso`. Claims below were checked against the code at the head of `main`; behaviour on FreeBSD and macOS is read from the code and has not been run on those platforms.

### Added

- **A FreeBSD provider installer, and the provider now lives in a root-owned tree** ([#309](https://github.com/full-bars/meso-miner/pull/309)): FreeBSD had no installer of its own, and the docs pointed at a script that did not cover the host. The script installs the flat per-architecture tarball the release publishes (`urnetwork-provider-<tag>-freebsd-<arch>.tar.gz`, with `provider` and a shell `urnet-tools` at the top level; the installer takes the Go `urnet-tools` from its own release asset) into `/usr/local/libexec/urnetwork-provider`, owned by `root:wheel` with group and other write removed, so the account that runs the relay cannot rewrite the binary root executes on every start, restart and update. The state directory is the one thing handed to the service user, created `0700` in that user's home because the login token and proxy state live there. Every root write goes through `priv`, which uses `sudo` when the installer is not root, and the `rc.d` script is written from one template so the root and non-root paths cannot drift. `sysrc` sets `urnetwork_enable` and `urnetwork_user` only when they are unset, so an operator's choice survives every update. Discovery learns the new path, so a stopped install is still found, and the installer and the dispatcher try `curl`, then the base system's `fetch`, then `wget`, each staying nonzero on an HTTP error status, so a caller that treats a nonzero status as "no such asset" still works. That removes the downloader requirement only. The installer needs neither `jq` nor `python3`: it reads the release metadata with `awk` when neither is installed, and the FreeBSD base system ships `awk` (see the verification entry under Fixed).

### Changed

- **The `URNETWORK_GOVERN` default is documented as `enforce`**: `parseGovernMode` in `reconnect_budget.go` treats unset, empty and unrecognised values as enforce, and `reconnect_budget_test.go` pins it. The configuration reference and `LOG_REFERENCE.md` said `shadow`, which was stale. The v2026.10.19 entry below still describes shadow; it is a dated record and is not edited here.
- **The CFAA and IP blocker tables refreshed** ([#306](https://github.com/full-bars/meso-miner/pull/306), [#308](https://github.com/full-bars/meso-miner/pull/308), [#313](https://github.com/full-bars/meso-miner/pull/313), [#329](https://github.com/full-bars/meso-miner/pull/329)): four upstream syncs since the tag. The counts below are the constants in `ip_security_cfaa_block.go` and `ip_blocker_block.go` at this head: the CFAA table has 44,467 IPv4 ranges and 271 IPv6 ranges, and the IP blocker retains 164,912 blocked-host records. The same constants at `v2026.10.24-1080497440-meso` read 41,202, 593 and 163,972. The generated files carry each feed's digest and parse counts in their provenance comment. Data only, and it takes effect when a node runs this release.
- **The contract log line separates the verb from the proxy** (71c083752): the proxy tag was joined to the verb with a single space, so the line read as one phrase. `[contract] acquired`, `denied`, `closed` and `checkpointed` now read `[contract] <verb> | proxy[<index>] (<address>)`, for example `[contract] acquired | proxy[3] (203.0.113.22:1081) size=256 KiB destination=...`, and the direct slot reads `proxy[0] (direct)`. A script that matched the old `acquired proxy[` text needs updating; `[contract] acquired` and `[contract] closed` still match as prefixes. Documented in `LOG_REFERENCE.md`.
- **`--i-am-on-my-own-workstation` is no longer a bypass** ([#322](https://github.com/full-bars/meso-miner/pull/322), changed in `0be2a806`): the override is gone from `urnet-tools wallet`. #322 made passing it an error; `0be2a806` changed that to a warning that the flag is gone and does nothing, and the command still runs. On a box that also runs a provider, the `--coldkey_seed_file` form prints a warning that a fleet node should not hold a coldkey and then carries on; it never asks and never refuses. `wallet sign` is not gated, because the seed stays in the browser extension. The `--coldkey_seed_file` warning is now a loud multi-line block on stderr, and that form skips the typed `yes`, so it runs with no terminal and no `-f`. `--dry-run` still stops before the provider.

### Fixed

- **The FreeBSD installer refuses an unverifiable `urnet-tools` and a damaged install tree** ([#314](https://github.com/full-bars/meso-miner/pull/314), a9b6203d4, 1e0c246ab): the earlier installer could not read the release digest without `jq` or `python3`, printed a warning and installed the shell `urnet-tools` instead. That fallback is gone on FreeBSD. The `urnet-tools-freebsd-<arch>` asset is installed only when its SHA-256 matches the digest the release publishes (checked with `sha256(1)`, then `openssl`); a missing digest, a failed download or a mismatch stops the install with an error, and nothing is renamed over the live binaries first. The `jq` or `python3` requirement this entry first described was lifted by the installer-verification change below, which reads the metadata with `awk` on a bare host. Before the rename the installer also makes the install tree root-owned without group or other write access and checks every file in it. A symlink inside the tree is not repaired or removed: the install stops with `symlink in install tree; refusing to repair`. The provider tarball was not digest-checked when this entry was written; the installer-verification change below adds that check.
- **FreeBSD discovery requires an execute permission the invoking user holds** ([#315](https://github.com/full-bars/meso-miner/pull/315)): discovery accepted any file with an execute bit set. It now asks the kernel with `access(2)` `X_OK`, and the root-owned `libexec` binary must also carry the other-execute bit because the service user is not its owner. The per-user execute test is skipped when run as root, and has not run on a FreeBSD host.
- **Every macOS update staged the Linux binary and then refused it** ([#323](https://github.com/full-bars/meso-miner/pull/323)): `tarRelPath` in `internal/urnettools/update.go` had a case for `windows` and one for `freebsd` but none for `darwin`, so it fell through to `linux/<arch>/provider`. The update downloaded the universal tarball correctly, extracted the Linux ELF, and the Mach-O guard refused it, so no macOS update could finish. `darwin` now maps to `darwin/<arch>/provider`, which `.github/workflows/release.yml` packs for both architectures, and a test pins both. Unit-tested only; not run on a Mac.
- **The provider's proxy state is written under one lock, in one order** (SN release port, [#317](https://github.com/full-bars/meso-miner/pull/317), 477be273, f29f7283): startup read and rewrote `proxy.state` without the cross-process proxy lock, so a concurrent clear or reload could be overwritten by the older snapshot; it now holds the lock across the read-modify-write and waits for a held lock instead of aborting the launch, after clearing the self-lock an in-place hot swap inherits. `proxy remove --match` writes the exclusion first and removes under the same lock, so a URL fetch cannot merge matching proxies back, and it aborts when the URL state is unreadable. `proxy remove --all` holds the lock across the config write, state reset and URL cache reset, reports an unreadable `proxy.state`, and signals a reload after every clear attempt. Shutdown signals the reloader to stop before it waits, with the stop channel initialised under a lock, so a queued reload no longer holds up exit until its timeout. `proxy add` to a source file keeps that file's mode and ownership, and proxy addresses with malformed or percent-encoded parts are redacted in logs. The gossip vantage stream test strengthened in the 3.23-fix half of this port pair is not part of this repo's #317, so it is not claimed here.
- **The probe asks every address before it convicts a route** ([#304](https://github.com/full-bars/meso-miner/pull/304)): each probe loop read only the first address a host resolved to, so a host whose first address failed was recorded as a proxy failure even when its second answered, and a v6-only target reached the v4 encoder, where a nil `to4` left the frame at atyp ipv4 with an all-zero destination and the proxy answered for `0.0.0.0`. The SOCKS5 frame now uses a family-aware encoder and carries the real 16-byte destination, every resolved address is asked once per loop and the host counted once, and a round where the limiter cut the address set short reports no evidence unless something positive was seen. Two dead probe hosts are replaced with reachable ones, and the reputation-class hosts stay out of the health table.
- **The URL fetch failure reason stays in the important log** ([#305](https://github.com/full-bars/meso-miner/pull/305)): the cycle summary says `N failed`, but the cause — timeout, DNS, status code — is on the per-source `fetch failed for` line, which the important log did not keep and the ring rolled out within minutes.
- **The RAM log trim stays off the writer's lock, and the descriptor swap is retried** ([#307](https://github.com/full-bars/meso-miner/pull/307)): a failed reopen left the reader on an unlinked file that nothing would trim, and the fixed temp name could be blocked in a shared `/dev/shm`. The swap is retried every pass, the temp file is unique, and the tail hints use `-F` so they follow the name after a rename.
- **The paste prompt names the key that ends input on Windows** ([#311](https://github.com/full-bars/meso-miner/pull/311)): the hint hardcoded Ctrl+D, which does nothing in a native Windows console where stdin ends on Ctrl+Z then Enter. It names both on Windows, because a pty there (Git Bash, MSYS) still ends on Ctrl+D and Ctrl+Z only suspends the process, and a unit test pins both branches. The prompt is also printed in a Git Bash or MSYS pty, which Go hands to the process as a pipe: a pipe counts as interactive only on Windows and only with `TERM` set, so a scripted run on Linux or macOS stays silent.
- **An extender source that asks again at once is answered** (db1abbcc): the in-flight slot was freed after the answer was written, so a source that answered and asked again immediately was refused as already having a query in flight. The slot is freed before the answer goes on the wire, the deferred release stays for early returns, and a test observes the slot at write time.
- **Docker startup keeps valid sessions and proxy configuration** ([#319](https://github.com/full-bars/meso-miner/pull/319)): the auth-code argument now reaches the provider (`URNETWORK_AUTH_CODE` is passed to `auth` for the first login and for re-authentication), and an invalid provider environment setting stops startup with `Invalid provider environment` before authentication. Nightly starts reuse a valid saved JWT. The nightly startup checks for and downloads a provider update before importing `/app/proxy.txt`, so a fresh nightly container has its binary before the import. The start script no longer deletes the saved `~/.urnetwork/proxy` before it looks for `/app/proxy.txt`; a mounted file is imported into a staging directory and replaces the saved configuration only if the import produced valid servers. A failed import keeps a usable saved configuration. When the import fails and no valid saved configuration exists, startup refuses to continue (`Proxy import failed and no configuration is saved`). Without a mounted `/app/proxy.txt`, startup is not blocked. With `ENABLE_IP_CHECKER=true` the checker is downloaded to a temporary file and run only if the download succeeded, so a failed fetch logs `IP checker fetch failed` instead of a false success. Docker startup does not read `URNETWORK_STATE_DIR`: an earlier change that did was reverted because the provider ignores a shell-only override, and the scripts use `$HOME/.urnetwork`.
- **The installers verify the provider archive and replace the binary by rename** ([#316](https://github.com/full-bars/meso-miner/pull/316)): the Linux and FreeBSD installers installed the provider tarball without comparing it with the release digest. Both now read the release metadata first and refuse to install when it cannot be read or does not list the provider archive, and they compare the downloaded archive with its SHA-256 digest before extracting it. A release that lists the archive without a digest is refused on FreeBSD; the Linux installer warns once and continues. The FreeBSD installer reads the metadata with `jq`, then `python3`, then `awk`, so a bare host no longer needs a parser. The replacement binary is staged beside the live one and renamed over it, a failed service restart restores the previous binary, and the version marker is written only after the service has started. The FreeBSD installer stops when it cannot keep a backup of the live binary, and `urnet-tools` self-update refuses an existing backup path instead of truncating it. Read from `scripts/Provider_Install_FreeBSD.sh`, `scripts/Provider_Install_Linux.sh` and `internal/urnettools/update.go`; not run on a bare FreeBSD host.
- **The Linux installer keeps the live binary when the backup copy fails and reports a failed rollback accurately** ([#328](https://github.com/full-bars/meso-miner/pull/328), 2ac876fd6, 20a8e86a6): a failed copy to `urnetwork.old` let the update replace the working provider anyway, so a failed restart had nothing to restore. It now aborts before the swap and removes the staged file. When the restart failed, the installer claimed the previous binary was restored even if moving the backup back failed; it now says so only when the move worked, otherwise names what remains on disk and skips the second start. Read from `scripts/Provider_Install_Linux.sh`; tests cover systemd and openrc.
- **The pelican panel script accepts `URNETWORK_AUTH_CODE`** ([#328](https://github.com/full-bars/meso-miner/pull/328), 75d33684c): the documented variable was ignored (the script read only `AUTHCODE`), so `auth-provide` ran with an empty code. It is now an alias when `AUTHCODE` is unset.
- **The Docker updater takes the version from the release tag** ([#330](https://github.com/full-bars/meso-miner/pull/330), 8146e3a98): `version.txt` received the asset URL when it was not shaped `/download/v<tag>/`, so every later check judged the box stale and re-downloaded the archive. The parsed tag is recorded and the update refuses to install without one.
- **Preset network switches warn about a stale token again** ([#324](https://github.com/full-bars/meso-miner/pull/324), 3cc1e1294): `choose_network` with a preset saved the configuration first and then compared the API URL with the one it had just written, so the notice never fired. It reads the previous selection before the write.
- **`urnet-tools logs --important` follows the newest important log** ([#324](https://github.com/full-bars/meso-miner/pull/324), b7ad8a094): it tailed only the RAM file, so a provider keeping `important.log` in the service user's state directory showed nothing, and a rotation ended the follow. It picks the newer of the two files and follows by name.
- **The FreeBSD installer never prompts for a password while adding the PATH line** ([#324](https://github.com/full-bars/meso-miner/pull/324), 9eb0d5626): root edits the service user's rc file through `su`, the service user edits it directly, and anyone else is told to make the edit by hand.
- **The FreeBSD rc.d start keeps the previous run's log** (766968be): the start ran the install over `stdout.log` every time, which truncated it, so a restart erased the last run. The log is created only when it is missing, and a failed creation stops the start.
- **The FreeBSD running check sees a provider that has not exec'd yet** (587b81f5): the daemon writes the child's pid before the child execs the provider, so the argv check found nothing and a healthy boot read as stopped. The check now accepts the pidfile pid while its argv still shows this service's `daemon(8)` command line. The process scan is deliberately limited to the service user's processes (`ps -U`): an unfiltered scan let any local user fake the provider's argv and make `start` report it running while `stop` signalled the fake, so that scan was reverted in 71075bc7.
- **Staged FreeBSD install files are removed with the privilege that created them** (d64a8fd1): a failed non-root install left a root-owned temp file behind. Removals now go through `priv_rm`, with an EXIT trap for the early exits.
- **IPv6 failures are remembered per proxy carrier** ([#331](https://github.com/full-bars/meso-miner/pull/331), a539bfce, eed8234a): an exit that cannot reach IPv6 made each v6 dial wait out its timeout. After three consecutive explicit v6 dial failures through one carrier, that carrier is not offered v6 for 15 minutes, and a skipped dial fails at once so the dial race moves to v4. A streak of failures that stops for more than 10 minutes starts over. The verdict is per carrier and only engages for explicit tcp6/udp6 dials and v6 literals (`net_carrier_ipv6.go`).
- **The FreeBSD installer installs the new `urnet-tools` only after the provider backup exists** ([#332](https://github.com/full-bars/meso-miner/pull/332), 77ae151a, 2cb32b5f): a failed backup left the new tool beside the old provider. The backup is kept through a failed exit, and a backup that cannot be removed is reported as left on disk.

### Security

- **Docker auth debug output redacts echoed credentials** ([#319](https://github.com/full-bars/meso-miner/pull/319)): with `DEBUG=true`, the login output is replaced with `[redacted]` if it contains the configured username or password, including a case-normalized echo.
- **Proxy credentials stay out of relay dial errors and error text** ([#332](https://github.com/full-bars/meso-miner/pull/332), a9398b1c, a659b408, 36ec630b): the H3 relay dial error no longer carries the proxy's credentials (`provider/h3_packet_conn.go`), and error text redacts proxy addresses and store keys. Tests pin both.
- **The FreeBSD installer's root writes are fenced** ([#309](https://github.com/full-bars/meso-miner/pull/309)): the state-directory `chown -R -h` recursed into a tree the service user owns, where a hard link to a root-owned file would have been handed to that user — `-h` only guards symlinks. The chown now owns the top directory only and warns about anything inside owned by someone else. The `cd` also sat in its own subshell, so the recursive chown and chmod ran as root in whatever directory the installer was started from; the `cd` and both writes now happen in one subshell that requires `pwd -P` to match the service home before touching anything. `urnet-tools` is removed, and the failure reported, when it cannot be chowned to `root` instead of leaving a root-executed binary owned by the invoker, and `urnet-tools update` no longer hands the libexec tree back to the service user after a swap. Root's auto-update cron now schedules only the root-owned staged tool and logs under `/var/log/urnetwork`, because the old line ran the invoker's executable and logged into the service user's home. The running check scans only the service user's processes, so a local user cannot fake the provider's argv and make `start` report already running while `stop` signals the fake. `stdout.log` is kept only when `stat -f '%HT %l %Su'` says it is a regular file with one link owned by the service user; a fifo, a hard link or a foreign owner is removed before `daemon(8)` opens it as root.

### CI

- **The FreeBSD owner-execute test runs as an unprivileged user** ([#325](https://github.com/full-bars/meso-miner/pull/325), ccc31aa3): as root, `access(2)` reports `X_OK` for any execute bit, so the test skipped in CI and the rule had no executing coverage. The workflow now runs it a second time as `nobody`, on a copy of the test binary in `/tmp`, and requires the root run to skip with its stated reason and the `nobody` run to pass.
- **The FreeBSD test invocation uses the supported `su` form** (1c93a95d): FreeBSD passes the arguments after the login to the caller's shell, so the unprivileged run never reached the test. The test gets a writable temporary directory, so a skipped or failed run still fails the job.
- **The installer tests for the group-writable, gate-failure and `stdout.log` paths run in CI** ([#325](https://github.com/full-bars/meso-miner/pull/325), d39259dc): the group-writable `urnet-tools` check, the non-root gate path, a gate failure that keeps the live binary and version, and the fifo or hard-linked `stdout.log` replacement.
- **The openrc and wget installer tests run in CI** (8c56b8ff): 14 installer tests that the other fork already ran are now in this harness, covering the openrc root-owned tree, the staged tool, state-directory symlinks, wget flags, the systemd restart fallback and the sudo package commands.
- **The shellrc falsification test pins a commit in this repo** (875e424d): the falsification step read the pre-fix installer from a commit that is not in this repository's history, so CI failed under `REQUIRE_FALSIFICATION=1`. It now pins the parent of `69006d0a0c`, which is `609948fca84a` and an ancestor of `main`.

- **The release-helper stubs and the version-from-tag test** ([#327](https://github.com/full-bars/meso-miner/pull/327), bf3efc9c3, 9913dfde6): the installer harness stubs the release helpers it now calls, and the updater version-from-tag test runs in CI and covers the missing-jq skip.

### Documentation

- **vnStat is described as retired everywhere** ([#333](https://github.com/full-bars/meso-miner/pull/333), 97342d5b): the README, configuration, Docker, multi-container and Pelican pages no longer describe a traffic UI on port 8080. `ENABLE_VNSTAT` is still accepted and only logs a warning.
- **The `/metrics` port is 9100** (f6eb3151): several pages said 9091. The provider tries 9100 to 9103, and 9091 appears nowhere in the Go code.
- **The FreeBSD pages describe the tree the installer creates** ([#309](https://github.com/full-bars/meso-miner/pull/309), d63d33e7): `docs/FreeBSD.md` says the provider is root-owned under `/usr/local/libexec/urnetwork-provider` with only the state directory in the service user's home, lays out the six-step service-user order, and tells a root-shell install to name an account that already exists — the installer refuses to run the service as root and never creates the account. It also says what a bare host needs before it installs: `fetch`, which the base system has, and no JSON parser, because the installer reads the `urnet-tools` digest with `awk` when `jq` and `python3` are absent; the Installation page names FreeBSD wherever it lists platforms and uses the `fetch` form.
- **The proxy guides show paste as the interactive flow it is** ([#310](https://github.com/full-bars/meso-miner/pull/310)): pasting a proxy list, the key that ends the prompt on each platform, and the file-backed alternative are documented in `docs/Adding-Proxies.md` and the proxy-management page.

## [v2026.10.24-1080497440-meso] — 2026-10-24

### Added

- **The v2026 extender stack, as a work in progress that is not proven** ([#289](https://github.com/full-bars/meso-miner/pull/289), [#290](https://github.com/full-bars/meso-miner/pull/290)): the extender v2 library and server, the feed and gossip composition layer and the pinned directory candidate, ported from 3.23-fix. With the switch set, the role binds its carriers on the direct slot (TCP 443, then QUIC 443 and DNS 4053). It has not been verified in production and is not active on the fleet; the release notes for this tag say the same. It is opt-in with `URNETWORK_EXTENDER`, and forwards are limited to the hosts listed in `URNETWORK_EXTENDER_ALLOWED_HOSTS`. A node that sets neither is unchanged.
- **The TLS ClientHello is a runtime switch** (`tls_hello`, [#289](https://github.com/full-bars/meso-miner/pull/289)): `urnet-tools set tls-hello on|off` makes the normal and resilient dialers present Chrome's TLS ClientHello instead of Go's on new connections, live and without a restart, with `URNETWORK_TLS_HELLO` as the startup default. It affects new connections only: an open session keeps the handshake it made and follows the setting the next time it dials. The Chrome hello is **off by default** while it soaks, so a box that never sets the key keeps Go's hello exactly as before; a persisted `off` beats `URNETWORK_TLS_HELLO=on`, and clearing the key hands the decision back to the environment. The provider logs `[control] applied tls_hello=<v> (was <old>)` on each change. A fingerprint drift harness gates the dialers' hellos in CI.
- **Smaller subsystems ported with the extender stack** ([#289](https://github.com/full-bars/meso-miner/pull/289)): the blocker gate in the packet path (the host lookup runs only after an IP miss, with IPv6, UDP, mid-connection and setter-race tests), an opt-in blocklist generator, lag messages and naming, a control-result and wallet-mapping API, and four dataplane leaves: egress TTL realism (inactive at the zero mode), H3 datagram auth compatibility, request-scoped redirect, and DoH dial observation.
- **`urnet-tools proxy trim` with no count reports the cap** ([#282](https://github.com/full-bars/meso-miner/pull/282), [#284](https://github.com/full-bars/meso-miner/pull/284)): it prints the cap in force and its source, the configured pool before the cap, how many proxies the cap holds back, and the running counts. `urnet-tools status` carries the same as a `trim` row on the live block whenever a cap applies, and `status --json` gains `configured`, `trim_cap`, `trim_cap_source` and `trim_reported` in the `proxies` block. The cap is read from the provider snapshot first, so an unreadable `proxy_trim` file cannot hide a cap the provider is enforcing; the file is used when the provider is stopped or predates the fields. The reload records the selection only when `proxy_url.json` was readable, so an unreadable cache cannot understate the pool.
- **The lifetime counters carry the date they began** ([#285](https://github.com/full-bars/meso-miner/pull/285), [#287](https://github.com/full-bars/meso-miner/pull/287)): the `[lifetime]` and `[pqe]` all-time lines and the `since-start` figures now print their start, and `/metrics` exports `urnet_lifetime_start_timestamp_seconds` and `urnet_lifetime_start_approximate`. A store written before this change keeps its totals and is pinned to its load time, flagged approximate, with the wording `start approximate, totals include earlier history`.

### Changed

- **The smart dialer costs nothing while it is off, and is now restart-required** ([#297](https://github.com/full-bars/meso-miner/pull/297)): the off state still cost a goroutine, a context and a timer per proxy, so a node with thousands of proxies carried thousands of idle goroutines. The start function is gated, so while the preference is off there is none. Because the loop only exists when the preference was on at start, `smart_dialer` is reclassified restart-required: `set smart_dialer on` is persisted and takes effect at the next start, the CLI says so, and `set` prints the same "takes effect at the next start" wording for `profile` and `ramlogs`, which never applied live. The default is unchanged: off.
- **The disk benchmark samples by time, not a fixed 16 MiB** ([#300](https://github.com/full-bars/meso-miner/pull/300)): the benchmark stopped at a fixed 16 MiB, which an NVMe writes in about 20 ms, so the rate reported at startup and in `urnet_disk_*` was a burst figure that moved between runs. The 3 s budget now governs, up to 256 MiB: microSD is unchanged at about 20 MiB, eMMC samples about 240 MiB, NVMe the 256 MiB ceiling in about 85 ms. The result carries its duration, so the log reads `900.0 MB/s (256 MB written in 85 ms)`. The container guard, IO-pressure skip, space cap, per-device cache and hung-write watchdog are unchanged.
- **The CFAA and IP blocker tables refreshed** ([#275](https://github.com/full-bars/meso-miner/pull/275)): 46,733 to 47,632 IPv4 entries and 597 to 619 IPv6 entries, with blocked hosts moving from 164,212 to 164,225. Data only; it takes effect once a node runs this release.

### Fixed

- **A silent platform edge cost proxied H3 nodes about 16 Mbit/s that the governor could not see** ([#302](https://github.com/full-bars/meso-miner/pull/302)): with `h3` set to `all`, a count or `auto`, every proxy identity's H3, H3-over-dns and dns-pump carriers redial on their own timer, and a dial the edge never answers runs the whole QUIC retransmit ladder, about 33 KB. The governor counted no QUIC bytes and dropped canceled dials, and H3 never waited on the attempt budget, so the node stayed at `verdict=ok` while it spent a flat 15.5 to 16.4 Mbit/s for about 15 hours. H3 attempts now carry their handshake bytes, a canceled attempt's bytes count toward the failed-byte breaker without counting as an attempt, and a proxied identity's H3 waits on the shared budget like its H1. Nodes on the default `h3 direct` were not affected.
- **The degraded reaper culled half the pool when the scores could not rank it** ([#294](https://github.com/full-bars/meso-miner/pull/294)): `scoreDegradedProxies` ranks by lifetime bytes and contracts, and when the platform is unreachable neither moves, so every candidate tied and the reaper still dropped half the pool (249 of 498 proxies on one node in the 2026-10-23 outage). A round where every candidate scored the same, or there are too few to rank, now holds off instead of culling.
- **The memory-headroom warning fired too late on a host whose RAM it could not read** ([#298](https://github.com/full-bars/meso-miner/pull/298)): `EffectiveRAMLimit()` returns 850 MiB with the source `fallback default, host memory unreadable` when it cannot read host memory, which the headroom threshold turned into its 150 MiB floor. The limit is now classified by its source, never its value: an unreadable host gets the 400 MiB cap, a real 850 MiB host keeps the floor, and the note explaining the threshold goes to the persisted log once.
- **A failed OOM-cap state write was discarded** ([#301](https://github.com/full-bars/meso-miner/pull/301)): that state carries the cap and the clean-window clock, so a lost write could let the next start read a stale window and relax the cap straight after a fresh OOM kill, and the applied path could ledger a cap that nothing enforces. Both branches now report the failure in the warnings, and the applied path leaves the timeline to the last cap that really was persisted.
- **URL-sourced proxies waited up to an hour behind proxies that never sign in** ([#288](https://github.com/full-bars/meso-miner/pull/288)): warmup counted every registered proxy, so a file list with dead entries held the ratio below 90% and the only exit was the 60 minute backstop, which also parked the URL fetcher. On one node that held the pool draining from 481 to 420 across a restart. The hold is now bounded to five minutes from process start.
- **A thrash restart was reported as a rejected sign-in** ([#296](https://github.com/full-bars/meso-miner/pull/296)): exit code 75 has two producers, and the supervisor only knew the failed-sign-in one. The planned-restart paths now write a one-shot `thrash_exit.<pid>` marker that the supervisor consumes for the child it reaped. Only the operator log line changes; exit code 75 and the restart behaviour are unchanged, and `docs/Troubleshooting.md` lists both causes.
- **`psi_some_avg60` never appeared in the host baseline** ([#291](https://github.com/full-bars/meso-miner/pull/291)): the reader asked for a resource file named after the line instead of `/proc/pressure/memory`, so the read errored and the field was omitted on every node.
- **A stale lifetime start rolled forward on idle restarts** ([#287](https://github.com/full-bars/meso-miner/pull/287)): the legacy-store migration did not mark the store dirty, so a node that moved no counters re-pinned a later date on each restart. A year-one timestamp now reads as unknown, not as an exact start.
- **The FreeBSD installer gets three fixes** ([#292](https://github.com/full-bars/meso-miner/pull/292)): a symlinked home or state directory is refused before the download, a binary that is not a non-empty executable is refused before it replaces a working one, and the release tag no longer needs python3 (jq, then python3, then a sed extraction).
- **A hotkey wallet write reported failure on Windows** ([#293](https://github.com/full-bars/meso-miner/pull/293)): after the rename the write flushed the parent directory, which Windows answers with access denied, so a write that had landed was reported failed. The flush goes through `internal/durablesync`, which absorbs only the errnos that mean the platform has no directory flush. Unix keeps the same fsync.
- **Extender review findings** ([#290](https://github.com/full-bars/meso-miner/pull/290)): the feed read deadline is set before the cancellation hook, a zero connect timeout stays unbounded on the HTTP/3 carrier and now aborts when the context ends, issued-key pruning runs only on an epoch change, retired servers' counts fold into the cumulative counters once, and VLESS response-header parsing can resume after a read timeout without losing the payload.

### Security

- **The FreeBSD installer no longer writes through a symlinked shell rc** ([#295](https://github.com/full-bars/meso-miner/pull/295)): the installer runs as root and appends a PATH line to a file in a directory the service user owns, and both the append and the `chown` followed a symlink. A symlinked rc is now refused with a warning and the install carries on. A real file is rebuilt in a `mktemp` file beside it, keeps its mode, and is renamed into place.

### CI

- **The scheduled live-numbers commits are signed** ([#286](https://github.com/full-bars/meso-miner/pull/286)): the hourly job committed without a signing key, so every refresh landed unsigned. It now imports a dedicated signing key from the `CI_GPG_PRIVATE_KEY` secret, signs both commits, runs `git verify-commit` before each push, and stops when the secret is missing or a commit is unsigned. The key expires on 2027-10-23, at which point the job fails loudly.
- **The installer shell-rc symlink test runs in CI** ([#299](https://github.com/full-bars/meso-miner/pull/299)): `scripts/test_provider_install_shellrc_symlink.sh` never ran in CI. It now runs with full history, and fails, not skips, when its falsification pin is missing under `REQUIRE_FALSIFICATION`, so a shallow checkout cannot turn it into a silent pass.
- **The live-numbers script and workflow are updated** ([#276](https://github.com/full-bars/meso-miner/pull/276), [#277](https://github.com/full-bars/meso-miner/pull/277)): the page carries the time the numbers were read, the RPC retry also catches read-phase resets and short reads, the price lookup logs each failing source and retries both with backoff, and the wiki mirror runs on every refresh.

### Documentation

- **Bittensor pages say where the numbers come from** ([#278](https://github.com/full-bars/meso-miner/pull/278), [#277](https://github.com/full-bars/meso-miner/pull/277)): the chain figures come from a scheduled job, every dollar amount is an estimate from an external price feed, and GitHub can delay scheduled jobs by hours, so the last-changed line is the freshness signal. The oracle row describes the address check, and the Fleet note says an edited manifest needs a new generation and a publish.
- **Wiki links open the wiki page** ([#280](https://github.com/full-bars/meso-miner/pull/280)): links carried a `.md` suffix and redirected to raw markdown. In-wiki links now point at the wiki pages and repo-relative targets at blob URLs.
- **The Docker wrapper is labelled optional but recommended** ([#283](https://github.com/full-bars/meso-miner/pull/283)).
- **The v2026.10.22 release notes were corrected** ([#274](https://github.com/full-bars/meso-miner/pull/274), [#279](https://github.com/full-bars/meso-miner/pull/279), [#281](https://github.com/full-bars/meso-miner/pull/281)): duplicated sections merged, the previous release named, and the stop caveat now cites the container stop harness and the shakedown's X3 check.
- **Release notes for this release** ([#303](https://github.com/full-bars/meso-miner/pull/303)).

## [v2026.10.22-1078651310-meso] — 2026-10-22

### Added

- **Cumulative monitoring counters survive restarts and handoffs** ([#236](https://github.com/full-bars/meso-miner/pull/236), [#240](https://github.com/full-bars/meso-miner/pull/240), [#241](https://github.com/full-bars/meso-miner/pull/241)): monotonic `/metrics` totals are restored before the listener serves, retained across proxy churn and flushed by the HotSwap parent before it exits. Process-start data lets dashboards avoid reading a restored total as a traffic spike.
- **PQE handshake stages and negotiated curves are exposed** ([#259](https://github.com/full-bars/meso-miner/pull/259), [#261](https://github.com/full-bars/meso-miner/pull/261)): the log and `/metrics` distinguish attempts, completed TLS, verified identities and identity failures, and report the negotiated curve. The `[pqe]` line reports `attempts`, `tls_ok`, `verified` and `identity_failed` with a per-curve histogram, `/metrics` carries `urnet_sessions_handshake_total{stage=...}` and `urnet_sessions_curve_total{curve=...}`, and Grafana gains panels for both series.

### Fixed

- **`docker stop` now reaches the provider** ([#258](https://github.com/full-bars/meso-miner/pull/258)): a shell as PID 1 has no default action for SIGTERM, so the provider never heard the stop and Docker SIGKILLed the container at the grace timeout. The supervisor now forwards termination signals and waits for a HotSwap successor.
- **The updater selects a stable asset for this platform** ([#258](https://github.com/full-bars/meso-miner/pull/258)): the nightly updater could pick another platform's tarball; asset selection now matches the operating system and architecture, and stable-release lookup no longer stalls on a docs-only or unflagged release.
- **The exported DoH failure counter no longer resets on scrape** ([#236](https://github.com/full-bars/meso-miner/pull/236)): the scrape now reads a cumulative total while the health heartbeat keeps its interval count.
- **A completed handshake could go uncounted** ([#259](https://github.com/full-bars/meso-miner/pull/259)): a superseded epoch returned before the count, and a failed identity proof could be counted by every concurrent verifier. Both count once now.
- **Lifetime session counters dropped on proxy exit** ([#261](https://github.com/full-bars/meso-miner/pull/261)): a `_total` could decrease and `rate()` read it as a reset. A departing manager's counts fold into a provider-wide accumulator first.
- **The deny-list drift guard matched a literal pipe** ([#263](https://github.com/full-bars/meso-miner/pull/263)): it now matches the old inline list as a fixed string.

### Removed

- **The retired hub's reporting commands and settings** ([#245](https://github.com/full-bars/meso-miner/pull/245)): bandwidth and heartbeat reporters, their CLI commands and configuration keys are gone; existing saved report URLs are ignored so old state still loads.

### Security

- **Go 1.27.3 is required for release builds** ([#238](https://github.com/full-bars/meso-miner/pull/238)): the toolchain includes the certificate-verifier fix for the compromised eMudhra intermediates; already-built binaries need a rebuild to pick it up.
- **The CFAA and IP blocker tables were refreshed together** ([#235](https://github.com/full-bars/meso-miner/pull/235), [#252](https://github.com/full-bars/meso-miner/pull/252), [#265](https://github.com/full-bars/meso-miner/pull/265)): the final sync carries 46,733 IPv4 and 597 IPv6 CFAA entries and 164,212 blocked hosts, up from 41,202 IPv4 entries, 593 IPv6 entries and 163,972 blocked hosts. Data only. The scheduled job pulled one file, so the blocker table drifted unseen; both generated tables now sync, and a check fails on drift ([#262](https://github.com/full-bars/meso-miner/pull/262)).

### CI

- **The installer matrix gates publication**: the real installer runs against a fake release on four distributions, and the release waits for that tier.
- **The artifact scan reports incomplete coverage** ([#237](https://github.com/full-bars/meso-miner/pull/237)): the scanner retries rate limits, handles large artifacts and reports a per-file error instead of a false pass when a scan is incomplete.
- **Restart checks now restart the provider and compare identities** ([#270](https://github.com/full-bars/meso-miner/pull/270), [#272](https://github.com/full-bars/meso-miner/pull/272)): soak and smoke tests use the same state directory and fail if a proxy identity changes. They used to run `urnet-tools hot-restart -f`, which is not a command, and the trailing `|| echo` turned that failure into a pass. They now terminate the provider, start it from the same state directory, compare the ids from `urnet-tools proxy ids`, and fail when a slot's id changed.

### Documentation

- **Bittensor operator guidance was refreshed** ([#239](https://github.com/full-bars/meso-miner/pull/239), [#249](https://github.com/full-bars/meso-miner/pull/249), [#251](https://github.com/full-bars/meso-miner/pull/251), [#260](https://github.com/full-bars/meso-miner/pull/260)): the quick start, head-tier and operations pages clarify claim versions, consent scope and current rollout caveats. The v1 and v2 claim triggers, the quoted challenge message, the stopped-daemon caveat for unsigned v1 claims and the consent scope are corrected in #260.
- **Live SN25 costs and Hot-Restart behavior are documented** ([#256](https://github.com/full-bars/meso-miner/pull/256), [#268](https://github.com/full-bars/meso-miner/pull/268), [#269](https://github.com/full-bars/meso-miner/pull/269), [#271](https://github.com/full-bars/meso-miner/pull/271)): the head-tier and quick-start pages show a live cost snapshot with the time it was taken and a link to the live copy, refreshed hourly by a scheduled job. The new guide explains client identity reuse and the supported toggle command; the docs now use `urnet-tools set` for the toggle instead of `hot-restart on`, which does not exist.
- **The v2026.10.21 changes are documented where operators look** ([#253](https://github.com/full-bars/meso-miner/pull/253)): `FORK_CHANGES.md`, `LOG_REFERENCE.md`, the HotSwap page and the install docs now carry the counter persistence, the swap behaviour and the install detail.
- **Release notes for this release** ([#264](https://github.com/full-bars/meso-miner/pull/264), [#267](https://github.com/full-bars/meso-miner/pull/267), [#273](https://github.com/full-bars/meso-miner/pull/273)).

## [v2026.10.21-1077734740-meso] — 2026-10-21 (`urfoundation/meso-miner` tag)

### Added
- **Cumulative metrics counters persist across restarts**: the counters behind `/metrics` (`urnet_*_total`) are stored in `~/.urnetwork/metrics_counters.json` and restored before the listener serves, so a restart, reboot or update no longer resets a 24-hour attribution window to zero. The store is separate from `lifetime_metrics.json`; writes are atomic, every 45 seconds and on shutdown, and skipped when nothing changed. The bundled dashboard gates its rate panels for one window after a start-time change so a restored total is not read as a spike.

### Fixed
- **`urnet_doh_failures_total` no longer drops to zero on every scrape**: the exported counter was fed by a read that swaps the count to zero for the health heartbeat, so a scrape saw the series fall back to zero. A cumulative counter now backs it.
- **The HotSwap parent flushes the counters before it exits**: the drain path exits without running the normal shutdown block, so the promoted candidate could restore a value up to one interval old. The parent now flushes its final counters at the end of the drain, and the candidate still catches up after the drain window.

### Security
- **The CFAA endpoint blocklist is refreshed from upstream**: 41,425 to 41,202 IPv4 entries and 548 to 593 IPv6 entries. Data only; it takes effect once a node runs this release.
- **Go 1.27.3 blocks the eight compromised eMudhra intermediates (`CVE-2026-111943`)**: `go.mod`, the Dockerfile builder and every `setup-go` pin Go 1.27.3, so binaries built from this release carry the denylist. A binary built before it may continue trusting the intermediates, although an updated operating-system trust store may already reject them.

### CI
- **Every release artifact is scanned**: the VirusTotal job covers the full published set, gives a duplicate artifact the verdict of its source, honors an HTTP-date `Retry-After` with a capped wait, and runs its own tests in lint.
- **The installer tier gates publication**: a job runs the real installer on four distributions and the release refuses to publish when it fails.

### Removed
- **The retired fleet hub's report commands and settings**: `urnet-tools report`, `urnet-docker report`, the `report-url` and `report-interval` settings, `URNETWORK_REPORT_URL`, `URNETWORK_REPORT_INTERVAL` and `URNETWORK_HEARTBEAT_INTERVAL` and the reporters behind them are gone. Nothing received the reports once the hub was removed. A saved `report_url` is ignored, so a node that had one still starts.

### Changed
- **Docs rewritten for meso-miner**: a plain start-here, a Bittensor quick start, the head tier, a glossary, project-structure pages that match the real tree, and the Hub and report-URL pages removed. The changelog backfills `2026.9.9` and `2026.8.28`.

---

## [v2026.10.20-1076956260-meso] — 2026-10-20

### Added

- **The v34 parity port brings the modern 33.1/34 connect generation into meso** ([#231](https://github.com/full-bars/meso-miner/pull/231)): a three-way merge of the fork's `release/34.0` at the shared merge-base, with the Go side taken from 3.23-fix and meso's branding, docs, workflows and scripts preserved. `transport_family.go` is family-pinned platform transports and the group that runs them: the direct identity runs a v4 pin, a v6 pin and a family-agnostic standby, and a pin dials only its own family, declares its family in the auth header or frame, never feeds the process-wide backend-degraded gate, is held rather than spun on a device with no path of its family, and idles under a contradicting Force. `transport_sessions.go` gives a session a lifetime and a close cause, `transport_authorization.go` and `transport_credential_refusal.go` park a refused credential instead of re-dialing into the same refusal, and `transport_family_stats.go` and `stream_metrics.go` add per-family and per-stream accounting. Transfer-side attempts are owned, and budget reservations are released by their owner on every path.
- **The direct native identity becomes a dual-stack transport group** ([#231](https://github.com/full-bars/meso-miner/pull/231)): `provider/family_transport.go` builds the group when the identity is native, has no proxy settings, both family platform urls exist and the connect host is the one whose `-v4` and `-v6` names were verified live, logging `[ipv6] direct identity platform transports: dualstack group` or `legacy single (reason=...)`; a proxied identity never gets it. The new `ip_version` control key (`urnet-tools set ip-version dual|ipv4|ipv6|legacy`) re-pins the running group live, breaking before making, where `legacy` is one family-agnostic transport. A host with no usable global IPv6 still builds the group and parks the v6 pin until a network change, and IPv4 stays primary and is never demoted.
- **H1+ framing and the name and dial internals arrive with the merge** ([#231](https://github.com/full-bars/meso-miner/pull/231)): an H1 connection can upgrade to a framed custom carrier that keeps H1's lanes, limits and batching but encodes ready payloads once through the shared framer; it falls back to a plain websocket on any failure, is on by default, `urnet-tools set h1-plus off` turns it off, and `[h1plus] last 10m:` summarizes how every H1 dial ended. The DoH internals resolve a protected name through the in-process resolver, and progressive UDP dial candidates consume the first usable address while the other family's query is still running instead of waiting for both.
- **The control-plane family policy and the family-aware dial** ([#222](https://github.com/full-bars/meso-miner/pull/222)): `control_family.go` steers the provider's own control-plane dials (the api https client, the platform websocket and the h3/quic name path) and leaves the tunnelled data plane alone. The policy is `Auto` in every shipped configuration, so the live part is the demotion ledger: a dial that connects and then times out in its handshake demotes that family for 5 minutes, doubling to a 6-hour cap, cleared on any network change, refused when the other family is not usable on the device and never recorded for a dial that went through a proxy. `control_family_dial.go` retries that failure once over the other family. Both halves only narrow a name dial; a dial to an IP literal is left alone.
- **Egress resolution, macOS pinning and the platform transport budget** ([#223](https://github.com/full-bars/meso-miner/pull/223)): `egress_dial.go` resolves a control dial's hostname through an in-process resolver whose queries ride egress-bound sockets, so a provider pinned to the physical interface does not deadlock behind the tunnel it is building. It is inert unless a platform supplies an egress resolver: Windows supplies one whose dial hook is inert until an egress interface is set, and Linux keeps the live system resolver and refreshes only a server made stale by a resolv.conf transition. `egress_darwin.go` adds macOS socket pinning, and `platform_transport_budget.go` is the aggregate budget the transport group admits against, with exact claim accounting, background priority for pinned transports and a make-before-break pairing. The route-manager change here is a test seam only: an exactly published route-state generation, with no production observer installed.
- **The 33.1 provider batch: `h3 auto`, UDP relay checking, the network refresh and the consolidated Docker entrypoint** ([#224](https://github.com/full-bars/meso-miner/pull/224)): `h3 auto` sizes the set of proxies that get the fallback transports from the effective memory limit and the existing pressure signal (one slot per 64 MiB, floor 2 GiB, ceiling 64, shed at 0.75 smoothed pressure, held between 0.30 and 0.50, grown 4 at a time below 0.30) and logs `[h3] auto:` only when the ranked set changes; `h3` is now a set of modes (`off`, `direct`, `on`, a positive count, `all`, `auto`). A proxy's UDP relay is proved, and where it can be learned its UDP exit is matched to its TCP exit, before H3 is used through it (`provider/proxy_udp_check.go`, `provider/socks5_udp.go`). `provider/network_refresh.go` renews the network JWT at `POST /auth/network-refresh` in one call, keeping the token's create time, roles, principal and guest mode, and falls back to the legacy code-create/code-login flow only for a server that predates the route or refuses it; a 401 is terminal. `entrypoint.sh`, `provider_common.sh` and `provider_env.sh` own the shared startup logic and `start_stable.sh`, `start_nightly.sh` and `start_jwt.sh` are thin wrappers, with the invocation, the `BUILD` values and the volume layout unchanged.
- **The ICE resolver and the light routing classifier** ([#228](https://github.com/full-bars/meso-miner/pull/228)): `ice_resolve_net.go` binds native WebRTC address resolution to the peer generation's context, so a STUN or TURN hostname lookup is cancelled when that generation is retired instead of sitting parked on a socket read while `PeerConnection.Close` joins the gatherer. `routing_class.go` and `routing_classifier_light.go` add a latency, throughput or bulk class and a light classifier; it is inert, because no consumer is installed and the newer generation's scoring and placement paths are not ported.
- **The shared UDP socket lifecycle** ([#229](https://github.com/full-bars/meso-miner/pull/229)): `ip_udp_socket_poller.go` with its `epoll`, `kqueue` and `unsupported` backends replaces one blocking reader, one send loop and one idle timer per UDP flow with a small fixed set of readiness workers per family, keeps a flow on one shard so its datagrams keep arrival order, and drains a bounded delivery queue on a second worker so a slow receive callback stays off the descriptor drain. It is inert: the poller is only built when `SocketReadShardCount` is set and no shipped setting sets it. The port documents the tradeoff to measure first — the blocking enqueue runs on the shard's single drain loop, so one slow callback couples every flow hashed to that shard.
- **The transfer memory budget core** ([#230](https://github.com/full-bars/meso-miner/pull/230)): `transfer_memory_budget.go` is a byte budget that transfer queues share across sequences, so aggregate queue memory stays flat as peers grow while a single fast peer can still borrow a deep queue. A queue keeps a guaranteed floor it never borrows against, reserves only the bytes above it, releases on every removal path, and a parented budget composes every admitted byte through its ancestors under one admission lock for the tree, so children with overlapping ceilings cannot overdraw the root. It is inert: the reserved settings are honored where they are set and the defaults set neither, so no shipped configuration builds a budget.
- **The receive window is advertised** ([#219](https://github.com/full-bars/meso-miner/pull/219)): `Ack` gains `receive_window_byte_count` (proto field 8, additive and backward compatible) and the provider sizes it from its receive queue, which is what the platform's modern-provider gate looks for beside post-quantum encryption; an older peer ignores the field.
- **Contract lifecycle logs carry the proxy identity** ([#226](https://github.com/full-bars/meso-miner/pull/226)): `ProxyDescription` appears in the contract create and close lines, so one contract can be traced to the proxy that served it.
- **The 33.1/34 provider commands are subcommands only** ([#231](https://github.com/full-bars/meso-miner/pull/231)): `provider claim-daemon`, `provider claim-daemon-v2`, `provider fleet` and the wallet hotkey upkeep commands (`provider wallet hotkey challenge|set|status`), with their docs. Nothing runs unless an operator invokes one.
- **A failed attempt is charged to the DNS address it used**: addresses that stall repeatedly are skipped for a few minutes and one address is pinned for each connect attempt, so one bad address of a resolved set no longer costs every proxy a timeout.
- **The DNS-over-HTTPS resolver uses its IPv6 endpoints only on hosts with working global IPv6**.
- **An observe-only client for the signed backend-health feed**: off by default, it records what it would tell the governor and never acts.
- **The provider captures goroutine and heap profiles on the way into a stall**: a provider that runs away on memory stops answering within minutes, so there was never any evidence of what had piled up. It now samples its goroutine count and its heap against the soft limit every 10 seconds and, on a build-up (1.5 times the 30-minute low and at least 20,000 goroutines, heap at 90%, heap at 120%), writes `summary.txt` (the biggest goroutine stacks), the full goroutine profile, a heap profile and the numbers to `~/.urnetwork/incidents/`. At most 6 a day, newest 8 kept, disk only. `URNETWORK_INCIDENT_CAPTURE=0` turns it off.
- **The combined TCP-segment + TLS-record fragmentation dialer** ([#183](https://github.com/full-bars/meso-miner/pull/183)): parity port of the 3.23-fix `fragment+segment` dialer ([#792](https://github.com/full-bars/urnetwork-3.23-fix/pull/792)). The new dialer cuts every fragmented ClientHello record a second time, across two TCP segments at an interior byte, so a middlebox that reassembles either layer alone cannot stitch the hello. It needs no raw sockets, so it works where the ttl reorder technique cannot. It registers at the resilient tier (priority 50) for direct connections only, not behind a SOCKS proxy where the proxy re-segments the stream and the mode would equal plain `fragment`, and the segment cut is best effort. It fails closed exactly like the fragment path, and changes no existing dialer's behavior.
- **A swap-thrash watchdog with a supervised restart** ([#180](https://github.com/full-bars/meso-miner/pull/180)): memory pressure alone does not say "thrashing". The watchdog senses PSI memory `full`, swap activity, page refaults and direct reclaim, and tracks one state: `calm`, `under-pressure`, `thrashing`, `critical`. It first freezes pool growth; when the condition persists it restarts the provider by exiting with status 75, which the shipped unit (`Restart=on-failure`) turns into a supervised restart. The restart is capped at 3 per 24 hours with a growing backoff, is skipped while a hot-swap is in flight, and refuses to act when the swap belongs to another process. A restart leaves a thrash cap in `~/.urnetwork/thrash_cap.json` so the next start begins leaner — about 60% of the previous running count, at least one proxy, and no new cap when nothing was running before the restart. It rides the existing self-heal switch; with self-heal off it senses and logs but never restarts anything.
- **`urnet-tools status` prints the pressure summary sentence**: the live block's pressure row shows the provider's one-sentence summary (the `summary` the provider persists to `~/.urnetwork/pressure_status`), instead of only the score. Older providers keep the bare score.
- **The installer warns when a restart-policy override weakens the watchdog**: a drop-in with `Restart=no`, `Restart=on-success`, `Restart=on-abnormal`, `Restart=on-watchdog` or `Restart=on-abort`, a `RestartPreventExitStatus` listing 75, or a `SuccessExitStatus` marking 75 a success under `Restart=on-failure` would leave a detected thrash unrecovered; the installer now says so. The policy itself is never rewritten.

### Fixed

- **The network-switch notice only prints when the effective network changes** ([#227](https://github.com/full-bars/meso-miner/pull/227)): `--reset` is decided before the write, and an unreadable config counts as changed.
- **The plain-DNS resolver rotates per lookup, not per process** (34.1): the fallback counter was shared by the whole cache and advanced once per attempt, so a concurrent lookup could move it between another lookup's two attempts and both could land on the same address family; each lookup now seeds its own attempt counter from the shared one, which advances once per lookup. DoH stays primary, so only the plain-DNS fallback changes.
- **The remaining v34.1 review follow-ups**: `DefaultReceiveBufferSettings().ReliablePackHandoffTimeout` is 0 instead of -1, in a field no production caller reads, so nothing about a running box changes; a network-refresh 401 is terminal and no longer falls back to code-create; the Windows egress fail-closed behaviour is documented in a comment with no code change; and Docker public-IP detection no longer masks curl's exit status.
- **The shared UDP poller returns the rest of a datagram batch when a drain is canceled** (34.1): a canceled drain used to return only the packet it refused and leave the rest of the slice counted as taken. The poller stays inert.
- **The normal strategy dial is pinned to the egress control** (34.1, test only): dropping `NetDialer`'s `Control` field now fails the build.
- **The Docker build log no longer doubles the version prefix** ([#220](https://github.com/full-bars/meso-miner/pull/220)).
- **A provider that is alive but stalled is now restarted** (found on a 2 GiB single-core canary that sat wedged for hours, 90 percent CPU, no log output, self-heal reading "calm"): the garbage collector, running against a heap far over its soft limit with part of it swapped out, left no goroutine able to make progress, so none of the in-process responders ran and systemd saw a healthy unit. Two changes. A unit that sets `WatchdogSec=` is now fed `WATCHDOG=1` only while the pressure monitor keeps ticking; after 10 quiet minutes the ping stops, a lean start cap is recorded (60% of the running proxies, in the thrash restart ring), and systemd restarts the provider. And the thrash watchdog counts a heap at least 1.4 times its soft limit on a box short of free RAM as severe on its own, so the supervised restart can fire in the minutes before the stall, while PSI still reads calm. The feed starts at READY with a 30 minute startup grace, follows the self-heal switch and the thrash restart budget (3 per 24 hours), keeps a standing cap instead of compounding it, and takes the cap back out if the stall resolves itself. A heap-runaway episode on a box without PSI now relaxes when the heap recovers. The watchdog is off unless the unit sets `WatchdogSec=`; see the Configuration page.

- **A failed renewal replaced a client identity** ([#190](https://github.com/full-bars/meso-miner/pull/190)): when a stored client token had expired and renewing it failed, `provideAuth` minted a new client and abandoned the old client id and the history attached to it, even when the failure was only a timeout or a dropped connection. A renewal that fails without a platform verdict (a transport error, a 5xx, a 408 or a 429, a cancelled context) is now transient: the identity is kept and the caller's backoff retries. A definite answer (the client does not exist, a mismatched client id, a permanent 4xx) still mints a fresh client as before.
- **`provider claim` hid the platform's refusal** ([#190](https://github.com/full-bars/meso-miner/pull/190)): the platform answers a refused claim as HTTP 200 with an error object, and the client had no field for it, so the message was dropped and the command ended in `claim has no no_id`. It now prints the platform's own message, for example `No claimable epoch.`.
- **`urnet-tools` did not run on Windows** ([#185](https://github.com/full-bars/meso-miner/pull/185)): the log views ran `tail -n 20 -f`, which Windows does not have, `urnet-tools start` set the provider's working directory before the state directory existed so Windows refused to launch it, and the sudo checks had no Windows branch. The commands now run natively. A native Go follower prints the last lines and then streams new output, and it is the fallback wherever `tail` is missing. It opens the log with delete sharing, so a rotation, a clear or an update is no longer blocked by a sharing violation. If the path starts naming a different file, the follower finishes the old one and follows the new one from its start, and a truncated log is followed from its start. It also opens paths longer than `MAX_PATH`, and a 64 KiB tail window that starts exactly on a line boundary keeps its first line.

- **Three `provider claim` rough edges** (follow-ups to the claim credential change): `--legacy-coldkey` now refuses an expired network token locally instead of sending it and reading an opaque server refusal; `--store-client=<address>` now finds the identity at that address even when the store key carries a proxy user (it refuses, without echoing usernames, when several accounts share the address); and a platform refusal prints `claim: the platform refused: <message>` and exits 1 instead of panicking with a stack trace.

### Changed

- **A direct-only node now runs H3 by default** ([#224](https://github.com/full-bars/meso-miner/pull/224)): a node whose proxy resolution settles as direct-only resolves `h3` to on, because the one-socket-set-per-proxy-identity argument does not apply when there is exactly one identity. `h3_datagram` and `h3_datagram_send` default on everywhere, as upstream offers and sends datagrams by default. An explicit key always wins, clearing a key returns to the new default, and a node that never settles direct-only and never sets `h3` is unchanged.
- **The dropped bucket is labeled on its own, and the idle hint reads again** ([#169](https://github.com/full-bars/meso-miner/pull/169)): the live status and `top` view called the was-up-now-down bucket `down`, the same word the whole-pool figure uses for dead plus dropped. The breakdown bucket is `dropped` now, matching the proxy health report, so `down` has one meaning. The idle hint no longer calls every offline proxy dead. Labels and wording only; the reaper inputs are unchanged.
- **The provider's operator logs are readable sentences** ([#180](https://github.com/full-bars/meso-miner/pull/180)): the pressure regime, pool target, trim receipt and apply, reload summary, health verdict, auth limiter and GC governor lines say what happened in plain words, with machine counters kept in a trailing `(...)` for grep. The new `[health] Verdict:` line summarizes state in one sentence. Dialer and connect lines are unchanged.
- **`provider claim` needs an explicit client credential** ([#190](https://github.com/full-bars/meso-miner/pull/190)): the platform looks a claim up by the client in the token, and serves a network token only for an explicit legacy read of an epoch with no provider artifact. Claim takes exactly one of `--store-client=<key>` (a client token from the identity store), `--provider-jwt=<path>` (a client token in a file) or `--legacy-coldkey=<ss58>` (the network token plus a coldkey). With none it refuses and says why, because a node holds hundreds of identities and only one that served traffic has a payout. A token without a client id, and an expired one, is refused locally. Tokens and proxy keys are never printed. Scripts that called `provider claim` without options must now choose a credential.
- **`provider wallet set` and `provide --wallet` refuse the unsigned network wallet request** ([#192](https://github.com/full-bars/meso-miner/pull/192)): the platform is moving wallet binding to a signed consent, and whether it still accepts the unsigned request is a server-side policy the binary cannot see. Both now refuse unless `--legacy-network-wallet` is given, and the message names the app or web account route. `provide --wallet` still starts providing after printing the refusal. A running provider that does not pass `--wallet` is unaffected.

### Fixed

- **A failing auxiliary H3 no longer retries in lockstep or spins**: its failure wait is spread by 20% either way, has a one second floor so an unset reconnect timeout cannot make a tight dial loop, and is cut short when the H3 gate is switched, so turning H3 off parks the transport at once.

### CI

- **Both shakedowns run together with a jittered mint** ([#225](https://github.com/full-bars/meso-miner/pull/225)): CI only.

---

## [v2026.10.19-1075696970-meso] — 2026-10-19

### Added

- **A reconnect governor and a connect-attempt budget protect against reconnect storms during backend outages** ([#208](https://github.com/full-bars/meso-miner/pull/208), [#209](https://github.com/full-bars/meso-miner/pull/209)): a provider runs one transport per proxy, and when the backend slows or fails every one of them redials at once. The governor observes connect outcomes, separates failures that are the proxy's from failures that are the platform's, and judges each window against the host's own baseline. While the backend is failing the budget meters connects (with a byte breaker, recovery priority for the proxies that earned before the outage, and shedding under memory pressure), and sessions that die young are held back before they redial. It defaults to shadow on this line: it observes and logs `[govern]` lines without delaying a connect. `URNETWORK_GOVERN=enforce` acts and `URNETWORK_GOVERN=off` disables it.
- **The outage-protection data plane bounds retransmission and releases dead clients** ([#208](https://github.com/full-bars/meso-miner/pull/208)), with a shadow-by-default rollout path.
- **OpenRC lifecycle and installer support** ([#202](https://github.com/full-bars/meso-miner/pull/202)), with completed OpenRC and FreeBSD platform guides ([#203](https://github.com/full-bars/meso-miner/pull/203)).

### Changed

- **The startup disk audit is bounded and honest** ([#210](https://github.com/full-bars/meso-miner/pull/210), [#213](https://github.com/full-bars/meso-miner/pull/213)): the benchmark is bounded, safe and skipped where it cannot help, deep state directories are measured, and an unmeasurable state directory is no longer reported as a full disk.
- **The macOS and FreeBSD installers do a single GitHub download with retries** instead of a duplicate fallback path.

### Fixed

- **The governor is hardened against the cases it used to miss** ([#218](https://github.com/full-bars/meso-miner/pull/218)): a per-host attempt cap when almost every attempt fails in classes the verdict ignores, a crash loop shorter than the startup grace counted as an outage restart, sustained early deaths after a fresh start counted, no probe-harder doubling right after a bytes or verdict cut, and the eviction threshold and heap-over-limit exception documented and enforced.
- **A slow backend no longer deletes saved client identities** ([#218](https://github.com/full-bars/meso-miner/pull/218)): a plain timeout counted as an auth failure, so a backend episode evicted identities and re-minted them; now only an explicit refusal (HTTP 401 or 403) counts, never while the backend is degraded, and automatic eviction is off unless `URNETWORK_EVICT_REVOKED_IDENTITIES=1`.
- **The hourly reconnect pulse is skipped while the backend is degraded** ([#209](https://github.com/full-bars/meso-miner/pull/209)): a pulse that reset every stalled transport's backoff sent every failing proxy back to the struggling backend together.
- **Diagnostics no longer judge goroutine growth during the startup ramp** ([#198](https://github.com/full-bars/meso-miner/pull/198)), so a busy start stops reading as a leak.
- **Retained sequences whose destination acknowledges nothing are ended** ([#204](https://github.com/full-bars/meso-miner/pull/204)) instead of being held forever.
- **Resends are bounded by a retry budget** ([#205](https://github.com/full-bars/meso-miner/pull/205)).
- **The retained-byte budget is charged and released with the same amount** ([#206](https://github.com/full-bars/meso-miner/pull/206)), so accounting cannot drift under churn.
- **A container provider restarts on exit 75 without an opt-in** ([#199](https://github.com/full-bars/meso-miner/pull/199)), and the start scripts treat 75 as a planned restart rather than a crash.
- **A stalled container provider is recovered too** ([#200](https://github.com/full-bars/meso-miner/pull/200)).

### Security

- **IPv4-mapped IPv6 destinations are judged by the IPv4 tables, and special-use IPv6 ranges are refused** ([#211](https://github.com/full-bars/meso-miner/pull/211)).
- **CFAA blocklist refreshed** ([#201](https://github.com/full-bars/meso-miner/pull/201), [#212](https://github.com/full-bars/meso-miner/pull/212), [#214](https://github.com/full-bars/meso-miner/pull/214)–[#217](https://github.com/full-bars/meso-miner/pull/217)), matching the 33.0 cutoff. Data only: port policy and verdict semantics are unchanged.

### Maintenance

- **Go 1.27.2 is required to build from source.**

---

## [v2026.10.6-1064547980-meso] — 2026-10-06

### Added

- **H3 (QUIC) beside H1 for the direct identity, behind `URNETWORK_H3`** ([#159](https://github.com/full-bars/meso-miner/pull/159)): the engine already carried a working H3 platform transport that Auto mode never launched. With `URNETWORK_H3=on` the direct (non-proxied) identity starts it beside H1. A proxied identity never does, because H3 opens a host UDP socket that would bypass the proxy. H3 is auxiliary: H1 stays the health signal, so an H3 connect failure reads as "mode unavailable", backs off quietly up to ten minutes, and is not counted as a backend failure or a proxy auth failure. The H3 socket's bytes count into the identity's total traffic. Costs one extra platform connection per box. No platform-side gain is proven.
- **The H3 runtime gate and per-mode transport counters** ([#162](https://github.com/full-bars/meso-miner/pull/162)): H3 can be switched on and off live with no restart, a persisted `off` beats `URNETWORK_H3=on`, and clearing the key hands the decision back to `URNETWORK_H3`. The provider now reports what each transport mode carries, and measures the H3 share against the direct identity's H1 rather than against every proxy. `urnet-tools set h3 on|off`, or `URNETWORK_H3` as the startup default.
- **The QUIC DATAGRAM receive lane** ([#162](https://github.com/full-bars/meso-miner/pull/162)): a versioned bounded message layer with offer and accept negotiation, behind the `h3_datagram` control key. Receive side only and off by default. Everything the provider sends still goes on the reliable stream.
- **The QUIC DATAGRAM send lane** ([#165](https://github.com/full-bars/meso-miner/pull/165)): on an H3 connection where the server accepted DATAGRAM, a dispatcher chooses the lane per message. A frame that fits one datagram goes as a datagram, and anything larger goes to the reliable stream. The lane falls back to the stream when it is full, when a send errors, or when a blackhole guard trips. Behind `urnet-tools set h3-datagram-send on|off`, default off, read per message so it takes effect at once.
- **The baseline transport series and its panels** ([#162](https://github.com/full-bars/meso-miner/pull/162)): every baseline sample records which transport carried the traffic, and the DNS and DNS-pump modes count under their own names. Eight new Grafana panels chart the series.
- **Transport rows in the Internals panel** ([#163](https://github.com/full-bars/meso-miner/pull/163)): `top` shows what each transport mode carries, with the `h3/all` byte pair rendered in one unit. The rows appear only once the provider has reported a transport read, so a box with no H3 and no DNS modes draws exactly the panel it drew before.
- **ReportId on the close contract** ([#154](https://github.com/full-bars/meso-miner/pull/154)): each logical close report now carries a random 16-byte identifier. It is a backward and forward compatible proto3 optional field, so an older backend ignores it, and it gives the backend a durable dedup identity for retries and out-of-band reports. No client decodes it.
- **A STUN success aggregate in the log** ([#153](https://github.com/full-bars/meso-miner/pull/153)): a raw STUN binding probe per endpoint over IPv4 and IPv6, grouped by provider and aggregated as one line on an adaptive 1 or 5 minute interval. `stun.cloudflare.com` joins the ICE-gather endpoints. Log only; no NAT or ICE behaviour changed.
- **Live traffic, runtime internals and a reworked `top` view** ([#131](https://github.com/full-bars/meso-miner/pull/131)): the live status block separates billable from total traffic, so bytes that were not billable, a direct socket for instance, are visible instead of folded into one number. Session totals follow proxies being removed or respawning rather than jumping. `top` gains a zoomable graph, a runtime panel (goroutines, heap, descriptors), a theme and graph-style menu, and a layout that adapts to a small terminal. The provider answers three new light control-socket commands, `traffic`, `internals` and `goroutines`, so the 100ms poll no longer rebuilds a full snapshot, and an older provider is detected and falls back to the snapshot's own rates.
- **A stated reason for the node's state** ([#131](https://github.com/full-bars/meso-miner/pull/131)): `starting` and `degraded` now say why. The reasons are still resolving proxies, a source that could not be read, a source that returned nothing, or how many proxies are dead against how many are configured.
- **An OOM-aware start cap, shadow by default, with a kill switch** ([#134](https://github.com/full-bars/meso-miner/pull/134)): after a kernel OOM kill of this provider's own cgroup subtree since the previous start (same boot, higher `oom_kill` counter; a reboot is never blamed), the next start runs 80% of the peak running proxies instead of the load that just died. The cap never goes below the larger of 50 and a quarter of the desired pool, takes at most three reductions per 24 hours and then freezes, relaxes 10% at a start that comes a full clean day after the last change, and clears at the desired size. It never writes your `proxy trim` file; the tighter of the two caps applies. The default is `shadow`, which decides and logs and enforces nothing. `urnet-tools set oom-cap on|off|shadow` or `URNETWORK_OOM_CAP` switches it, any source saying `off` wins, and `off` forgets a standing cap so it cannot rebind when the switch goes back on.
- **An action ledger and `urnet-tools autopilot log [limit]`** ([#134](https://github.com/full-bars/meso-miner/pull/134)): every OOM-cap decision and every trim result is appended to `~/.urnetwork/autopilot.jsonl` (time, actor, action, from, to, mode, reason; capped at 256 KiB, newest lines kept). `autopilot log` shows it as a timeline, marks shadow decisions `[shadow]`, and prints the current `oom-cap` value. A provider that predates the `ledger` control command answers with an explanatory error.
- **Trim commands leave a receipt in the log** ([#134](https://github.com/full-bars/meso-miner/pull/134)): `[proxy][trim] received: cap=N (was X); R running, D desired, applying` once per change, an `applied:` result line even when nothing needed shedding, and `received: cap cleared`. These capacity lines also reach the important buffer and the disk event log, so they survive a reboot.
- **A low memory headroom log and startup memory warnings** ([#134](https://github.com/full-bars/meso-miner/pull/134)): host or cgroup available memory below the larger of 150 MiB and 10% of RAM, capped at 400 MiB, for two consecutive 30 second samples logs `[proxy][resources] low memory headroom`, and `recovered` once it sits clearly above the line again. At startup the provider warns when the finite `GOMEMLIMIT` is short for the heap the pool needs or the box is short for the whole-process footprint, flags a `GOGC` pinned under `URNETWORK_PROFILE=auto`, and logs one `effective RAM ceiling` line naming the limit in force. All advisory: the provider never changes these values.
- **`urnet-tools smart-dialer [status|on|off]`** ([#133](https://github.com/full-bars/meso-miner/pull/133), [#134](https://github.com/full-bars/meso-miner/pull/134)): transport scoring carried a hardcoded 500 ms latency baseline that assumed what the network costs. With the smart dialer on, weights come from success ratio and error streak, then scale by measured connect cost relative to the fastest transport that works on this network, and serial attempts try measured-faster transports first. It never removes a transport, failures keep their authority, and below a sample floor the existing order stands. A background probe gives every transport connect-only attempts so the alternatives get measured, and a failed probe never demotes a transport with real successes. Off by default, live, persisted and re-applied at startup. With it off, scoring is exactly what it was.
- **Billable and total traffic in the node snapshot** ([#136](https://github.com/full-bars/meso-miner/pull/136)): the snapshot now carries session byte totals, the total-traffic rate and the persisted lifetime billable total next to the billable rate. Session totals accumulate the same per-tick deltas the rates use, so a proxy that is removed or respawns never adds or subtracts bytes.
- **A built-in baseline recorder** ([#137](https://github.com/full-bars/meso-miner/pull/137), [#138](https://github.com/full-bars/meso-miner/pull/138)): every provider keeps a small local record of how it behaves in `~/.urnetwork/baseline.jsonl` (1 MiB, newest whole lines kept), a start mark at launch and then one sample every 15 minutes. On by default with no setup, so an upgrade can be judged against what the box did before it. Counts and totals only, never proxy addresses, usernames or passwords, and a field that could not be measured is omitted rather than written as zero. `urnet-tools baseline show|mark|compare`; `compare` derives the rate from the lifetime counter's delta, excludes the post-start ramp from both sides, prints `insufficient data` for a short segment and warns when capacity changed. `urnet-tools set baseline off` stops recording at once and keeps the file, and `URNETWORK_BASELINE_INTERVAL` changes the interval.
- **The pressure monitor, pool controller and degraded-proxy reaper are supervised** ([#140](https://github.com/full-bars/meso-miner/pull/140)): a panic in any of them used to end that loop for good, leaving the last pressure score, a tightened GOGC and a shrunk memory budget in force. They now restart with exponential backoff, and the pressure monitor puts its score, memory budget and GOGC back to neutral whenever it exits and removes its `pressure_status` file. A shutdown during the backoff does not count a restart. `urnet_loop_restarts_total` and `urnet_loop_up` show it per loop.
- **GC state, conntrack fill and TCP socket states are recorded** ([#142](https://github.com/full-bars/meso-miner/pull/142)): `baseline.jsonl` and `/metrics` carry GOGC in force, whether the governor is tightening, the GC CPU share, conntrack fill, TIME_WAIT and orphaned sockets. Observation only, the socket readers are Linux only, and a value the box cannot supply (including one of the two socket counters on its own) is left out instead of written as zero.
- **Host memory is read on Windows and macOS** ([#143](https://github.com/full-bars/meso-miner/pull/143)): RAM detection and the available-memory reader only knew `/proc/meminfo`, so Windows and macOS fell back to a fixed 850 MiB. macOS now reads `hw.memsize` and approximates available memory from the page counters, Windows uses `GlobalMemoryStatusEx`, and other platforms keep the fallback. Linux is unchanged and cgroup ceilings still win. The macOS figure is an approximation that has not been run on real hardware.
- **A memory pressure signal on Windows and macOS** ([#144](https://github.com/full-bars/meso-miner/pull/144)): when `/proc/pressure/memory` cannot be read, macOS reads the kernel's memory-pressure level and Windows its low-memory notification, mapped onto the `psi_mem` percent scale. A failed Windows handle creation is retried on the next sample. Linux is unchanged. The level mappings are judgement calls not yet exercised on real hardware.

### Changed

- **A node that deliberately runs with no proxies now reads `active`, not `degraded`** ([#131](https://github.com/full-bars/meso-miner/pull/131)): serving on the direct transport with no proxy source configured is a valid, completed configuration, and was previously indistinguishable from a real outage. A configured source that came back empty still reads degraded, and so does a node whose direct transport is off with nothing to serve.
- **The idle hint blames auth only when it explains the idleness** ([#131](https://github.com/full-bars/meso-miner/pull/131)): a steady trickle of auth retries on a large healthy pool is no longer reported as an auth outage. Auth is blamed for a failure wave, or when most of the pool is not connected while failures are happening; otherwise the hint states what is true and shows the numbers behind it.
- **The reload summary says where additions came from** ([#131](https://github.com/full-bars/meso-miner/pull/131)): the `reloaded: +N added` line breaks the additions down by source, and URL-sourced launches get their own line instead of being folded into a bare count.
- **A hotswap is declined when the box cannot hold two providers** ([#134](https://github.com/full-bars/meso-miner/pull/134)): the candidate runs while the old provider drains, so both are resident. Available memory must be at least 1.1 times the running provider's RSS, bounded by cgroup headroom, otherwise the update falls back to a plain restart and the `urnet_hotswap_outcomes_total` label is `low_memory`.
- **RAM detection honours the unit's own cgroup limit** ([#134](https://github.com/full-bars/meso-miner/pull/134)): it walks the process's cgroup and its ancestors and takes the tightest `memory.max` or `memory.high`, so `MemoryMax=` and `MemoryHigh=` on a systemd unit are seen, and reclaimable page cache is not counted as used. Under `URNETWORK_PROFILE=auto` a unit limited below the host's RAM now selects a smaller tier.
- **The goroutine pressure sensor judges per proxy** ([#134](https://github.com/full-bars/meso-miner/pull/134)): a fixed goroutine ramp held any large healthy pool at pressure 1.00. It now scores goroutines per proxy from 50 running proxies up, keeps the absolute ramp for smaller pools, and does not count the direct transport.
- **Proxy identity is the address plus the user, not the bare address** ([#130](https://github.com/full-bars/meso-miner/pull/130)): a shared gateway can serve several accounts at one host and port. The provider treated the bare address as the identity, so two accounts collided into one entry and flipped which one won on every reload, which looked like a perpetual credential change and rotated forever. The identity key is now the address plus the user for a shared-gateway proxy, with the password excluded so a password change stays the same identity. Health, bandwidth, earnings, the reaper, history pruning and the parked set all follow the new key, and legacy bare-address entries migrate to it. Address remains the dial target everywhere.
- **Trim and pool-shed rank by billable earnings, not total bytes** ([#150](https://github.com/full-bars/meso-miner/pull/150), [#151](https://github.com/full-bars/meso-miner/pull/151)): total bytes include the platform's non-billable traffic, which on a measured box is about seventeen times the billable figure. A proxy that moved a lot of non-billable traffic and earned nothing ranked as a protected earner, and a small real earner could be shed ahead of it. The ranking now reads what each running proxy earned, taking the larger of this run's billable bytes and the decayed earnings score, including a proxy that is still launching and has no bandwidth record yet.

### Fixed

- **A proxy auth baseline is now a deep copy** ([#129](https://github.com/full-bars/meso-miner/pull/129)): the recorded baseline shared a pointer with the live proxy settings, which the runtime mutates during its own auth flow. The baseline drifted within milliseconds of launch, so every reload compared a mutated baseline against a fresh parse, saw a change, and rotated. Only credentialed proxies showed it. A genuine config change still rotates exactly once.
- **H3 closes its transport and socket when a connection ends** ([#155](https://github.com/full-bars/meso-miner/pull/155)): `quic-go` left the transport and its packet socket open on a non-single-use transport, so every H3 reconnect leaked one UDP descriptor, its read goroutine and the transport state. The connection now closes the connection, the transport and the socket in order, and logs an `h3 closed` line with the connection age and frame counts.
- **H3 counts keepalive writes and keeps the drain on payload** ([#156](https://github.com/full-bars/meso-miner/pull/156)): the closed-line frame totals now include outbound keepalives, and the drain compares payload reads only, so a connection that pings itself still drains.
- **H3 keeps empty routed messages out of the payload counter** ([#157](https://github.com/full-bars/meso-miner/pull/157)): empty routed messages no longer count as payload writes, matching the receive-side ping classification.
- **The pool summary catches a slow steady leak and survives a counter rollback** ([#160](https://github.com/full-bars/meso-miner/pull/160)): the sustained-growth gate applied the whole-window floor to a half window, which doubled the rate a leak had to reach before it was reported. A counter rollback underflowed the interval and reported `0% reuse over 18 quintillion takes` forever. The gate now requires half the floor, and the interval re-seeds on a rollback and reports nothing for that dump.
- **The OOM marker, proxy cache, GOGC baseline, baseline start row and trim receipt fixes** ([#158](https://github.com/full-bars/meso-miner/pull/158)): a HotSwap parent and its candidate record starts in the same second, so the run marker now carries a random `start_id` and only its writer refreshes it; an unparseable `proxy_url.json` is moved aside to `proxy_url.json.corrupt` instead of skipping every merge cycle, and `proxy remove` on a file proxy applies again; the GC governor adopts the current GOGC while it is not tightening and never overrides an explicit `URNETWORK_BASELINE_GOGC`; the baseline start row records the version being replaced; and the trim applied line is written durably only when the cap changes or running proxies are shed.
- **The OOM start marker, systemd unit repair, baseline state reason and URL launch line** ([#145](https://github.com/full-bars/meso-miner/pull/145)): the OOM start marker is written in every mode, a no-op update self-heals a missing `Type=` on the systemd unit, a baseline sample records the state reason, and the URL launch line goes through the reload's deferred writer.
- **A source that goes empty stops the proxies it used to supply** ([#131](https://github.com/full-bars/meso-miner/pull/131)): the reload returned before the removal pass, so the old proxies kept dialling and the stale count made the status line ignore the new empty-source state. A proxy with live clients is now drained rather than cut, and the state file is reconciled and written on that path.
- **A file source that cannot be read is reported as a failure** ([#131](https://github.com/full-bars/meso-miner/pull/131)): it left the resolution pending, so the status line read `starting: resolving proxies` and the snapshot later read it as a stuck startup. Running proxies are left alone.
- **A proxy source URL cannot leak its token into the logs** ([#131](https://github.com/full-bars/meso-miner/pull/131)): the per-source log lines and the operator warning now use a redacted label that strips the query, the userinfo, and credential-bearing path segments. A source like `.../token/SECRET/list` no longer reaches the important log, and one source no longer produces two different warning keys.
- **A no-source node stops claiming it is retrying** ([#131](https://github.com/full-bars/meso-miner/pull/131)): that configuration has nothing to retry, and the reason now matches the systemd status line.
- **Pool reuse and growth are judged per interval** ([#131](https://github.com/full-bars/meso-miner/pull/131)): the take and create counters are cumulative, so a tag that churned heavily once stayed flagged as low-reuse forever, a warning nothing could clear. A leak is now sustained growth across the window rather than a single burst at the end of it.
- **Self-management correctness fixes ported with the stack** ([#134](https://github.com/full-bars/meso-miner/pull/134)): the OOM kill switch really turns the feature off instead of reverting to `shadow`, and takes effect at once; the marker heartbeat runs while it is off, so the first real kill after re-enabling is not refused as stale; an unreadable `proxy_url.json` is skipped instead of wiping the cache, grades and blacklist, and no longer cancels running URL proxies; the retention writer batches appends behind one handle and rotates before the write that would cross the limit; the action ledger keeps an oversized newest line instead of zeroing the file; trim keeps a shed proxy's state, the status denominator honours the trim cap, and the cap is honoured before launching at startup; the auto-profile GOGC is applied once per process.
- **A slow give-up could mislabel a later genuine failure** ([#133](https://github.com/full-bars/meso-miner/pull/133)): an attempt cut off by the connect deadline is reported as slow (`cut_short=true`) and no longer moves the shared auth rate limiter, each slow cycle restarts the retry ladder, and proxy-path symptoms (TLS handshake timeout, connection reset) are no longer blamed on API reachability.
- **The slow-retry semaphore was skipped after a genuine give-up, and source URL tokens could reach the log** ([#134](https://github.com/full-bars/meso-miner/pull/134)): the semaphore gate now also counts genuine retry cycles, so a box with many failing proxies cannot send them all at the auth API together. A source URL that failed to parse, a transport failure, two summary lines and the SSRF guard's errors no longer repeat the raw URL; they use the redacted source label. Refusal behaviour is unchanged.
- **A hotswap could leave the audit trail without the new process's entries** ([#135](https://github.com/full-bars/meso-miner/pull/135)): the old process persists its ring again at the end of its drain, and that write could land after the successor's merged persist. The successor now waits out the drain, merges again and persists. The reconcile builds a deduplicated, timestamp-ordered union and keeps the newest 1000, and every persist snapshots and writes under one lock so an older snapshot cannot land after a newer one. Audit trail only; traffic was never affected.
- **The pool controller sawtoothed on boxes with self-heal on** ([#139](https://github.com/full-bars/meso-miner/pull/139)): after a pressure cut it regrew by 25 every five minutes into the same wall. It now caps regrowth at 90% of the pool size where pressure first appeared, relaxing over 24 hours and then released, ranks pressure sheds by the persisted earnings score, and clamps the URL target to the running-proxy cap minus running paid proxies.
- **The GC governor chased its own tail** ([#139](https://github.com/full-bars/meso-miner/pull/139)): the sweep measured memory by a figure that follows the heap goal, which moves with the GOGC the governor writes. The sweep and the 10 second subtick now share one measure (live heap plus goroutine stacks), the subtick honours the CPU veto, and entering the critical level forces a full GC at most once per five minutes.
- **A draining proxy could recreate its own registry entry** ([#141](https://github.com/full-bars/meso-miner/pull/141)): a late log line or dial after unregister created an address-less entry nothing removes, inflating the proxy count and the figures derived from it. Those paths no longer create entries.

### Maintenance

- **The Linux installer no longer downloads from the wrong fork** ([#146](https://github.com/full-bars/meso-miner/pull/146)): `do_install` carried a second copy of its whole body, so after a successful first pass the stale copy looked up the latest tag on the 3.23-fix repo and its mirror, and a fresh install could end with "Failed to download from both primary and mirror". The duplicate is removed, and the test harness now asserts the release lookup appears once and no 3.23-fix URL remains.
- **`urnet-tools` updates come from the meso-miner repository** ([#147](https://github.com/full-bars/meso-miner/pull/147)): the release API and the download URLs were hardcoded to `full-bars/urnetwork-3.23-fix`, so the update timer resolved tags that never matched a `-meso` version and could replace the meso provider with a 3.23-fix build. Every URL now goes through one release repo constant set to `full-bars/meso-miner`.
- **Log emoji markers standardized** ([#152](https://github.com/full-bars/meso-miner/pull/152)): a log-only pass over the operator-facing provider lines (contract acquired and closed, expiry, provide ping, out-of-band, pressure and OOM, hotswap, the Ready banner, the lifetime ledger). No behaviour change.
- **CFAA blocklist syncs** ([#128](https://github.com/full-bars/meso-miner/pull/128), [#132](https://github.com/full-bars/meso-miner/pull/132)): refreshed the content-filtering blocklist from upstream. The set of blocked destinations changed, so a node relays a slightly different set of destinations than before.
- **TLS test helpers shared with the untagged tests** ([#148](https://github.com/full-bars/meso-miner/pull/148)): the untagged TTL tests used helpers defined only in the unix-tagged file, so `GOOS=windows go vet .` failed to type-check the package. The helpers move to an untagged file, unchanged. Linux and darwin behaviour is unchanged.
- **The H3 runtime gate is covered with the gate switched off mid-dial** ([#164](https://github.com/full-bars/meso-miner/pull/164)): the test parks a real dial, flips the gate off, and checks the connection is not counted as a connect or a drop and the transport waits instead of dialling again.
- **Docs** ([#149](https://github.com/full-bars/meso-miner/pull/149), [#166](https://github.com/full-bars/meso-miner/pull/166)): the capacity, dialer, baseline and memory work is documented in the CHANGELOG, FORK_CHANGES and the release notes, and `set help` now lists the h3, h3-datagram, baseline, proxy-audit and metrics-listen keys with their value domains, defaults and effects. The bare `set` listing now prints all documented keys this fork accepts.

### CI

- **Smoke runs serialize per repository** ([#161](https://github.com/full-bars/meso-miner/pull/161)): every smoke job signs in against the live API with the shared account, and the concurrency group was per branch, so six open PRs authenticated at once and tripped the sign-in limit. Every job that lost the race failed as if the code were broken. The group is now repo-wide, so one smoke run exists at a time and a queued run waits. A queued run is cheaper than a red board on unrelated PRs.

---

## [v2026.9.22-1052862940-meso] — 2026-09-22

### Fixed

- **Message-pool buffer leak on connect failure** (<https://github.com/full-bars/meso-miner/pull/126>): the upstream-connect failure path released the pooled packet without returning its buffer to the pool. It now returns the buffer exactly once, with a regression test. Restart a provider to reclaim memory the leak already took.

### Maintenance

- **Deterministic test suite** (<https://github.com/full-bars/meso-miner/pull/124>).
- **Security blocklist sync** (<https://github.com/full-bars/meso-miner/pull/125>).

---

## [v2026.09.21-1790052822-meso] — 2026-09-22 (tag belongs to `full-bars/sn`; the work below is meso's)

### Added

- **Audit ring now records lifecycle events** (<https://github.com/full-bars/meso-miner/pull/118>): `urnet-tools history` previously showed only `set` and `clear` config changes. It now also records process start (with the version), the hotswap handoff, and control-socket shutdown. After an update the sequence reads `hotswap` on the retired process, and the successor's ring shows `start` plus the merged `hotswap` (`start` then `hotswap` on spawned candidates, `hotswap` then `start` on the Docker execve path).
- **Audit entries survive hotswap** (<https://github.com/full-bars/meso-miner/pull/118>): the parent flushes the audit ring at the handoff commit point, before the takeover message, on every handover path (systemd, Windows, Docker). The successor merges the ring from disk after takeover, with timezone-safe deduplication, so the last control-socket commands before an update are not lost. The parent quiesces its control socket at the same commit point, so a command accepted after the flush cannot vanish in the parent's memory; it falls back to the pending-overrides queue, which the successor merges.
- **Live node snapshot and a live block in `urnet-tools status`** (<https://github.com/full-bars/meso-miner/pull/114>): the provider keeps a snapshot of the node, cached for about a second, and serves it over the control socket as `snapshot`. It carries the billable rate now and as 1 and 5 minute averages with a 10 minute history, active clients and sessions, the proxy pool by status, pressure, memory, descriptors and goroutines, the restart reason, and a flowing, idle, degraded or starting verdict with a hint when idle. `urnet-tools status` shows it as a live block, `urnet-tools status --json` prints it for scripts, and a host with several providers gets a one-line summary of each.
- **Restart reason** (<https://github.com/full-bars/meso-miner/pull/114>): `urnet-tools update`, `hotswap` and `restart` record why the provider is about to restart, and the provider reports it after it starts (`update`, `hotswap`, `manual`, `clean`, `unclean` or `first-start`) in the snapshot and as `urnet_restart_reason`.
- **Resource metrics and alert rules** (<https://github.com/full-bars/meso-miner/pull/114>): `urnet_mem_limit_bytes`, `urnet_rss_bytes`, `urnet_open_fds` and `urnet_fd_limit` (the last three on Linux); `UrnetworkNodeDown` and `UrnetworkRestartLoop` Prometheus alerts on by default in the Monitoring bundle, plus four commented-out fleet-specific ones. See `docs/Monitoring.md`.
- **`urnet-tools top`, a live full-screen view of a provider** (<https://github.com/full-bars/meso-miner/pull/115>): the last 10 minutes of throughput as a graph, current and average rate, clients, the proxy pool, memory and descriptors, and recent events such as restarts and state changes. It reads only the provider's control socket (the live snapshot above) and changes nothing. Also available as `urtop`, a link the installer and `urnet-tools update` now create. Keys: `q`, `Esc` or `Ctrl-C` quit; `Tab` and `Shift-Tab` switch provider; `+` and `-` change the refresh rate; `?` shows help. When the provider does not answer (stopped, or an older build) the screen stays up, shows `DISCONNECTED` with the reason and a countdown, and resumes by itself. It needs an interactive terminal; use `status` for scripts.
- **HotSwap how-to and measured costs** (<https://github.com/full-bars/meso-miner/pull/109>): new `docs/HotSwap.md` covering requirements, the update flow, what you will see, and measured costs (connection ramp, memory, drain).
- **Design proposal: per-client make-before-break HotSwap handover** (<https://github.com/full-bars/meso-miner/pull/111>): `docs/design/hotswap-make-before-break.md` plans a handover that keeps every client connected throughout. A proposal only, no code.
- **Bandwidth and heartbeat reporters ported, legacy ps1 scripts retired** (<https://github.com/full-bars/meso-miner/pull/103>).
- **Automated proxy audit and quality enforcement** (<https://github.com/full-bars/meso-miner/pull/116>): `urnet-tools proxy audit on|off|status|release`, parking proxies that grade as junk; status reports parked and paused honestly.
- **Control unitless providers** (<https://github.com/full-bars/meso-miner/pull/119>): lifecycle and settings commands work against bare or containerized providers without a systemd unit, state-dir rows are deduplicated, and `urnet-tools get` reads one setting.
- **File-backed proxy add and paste fixed** (<https://github.com/full-bars/meso-miner/pull/113>): comments and blank lines survive, lock-guarded deduplication, keyed credentials preserved.
- **Security blocklist sync** (<https://github.com/full-bars/meso-miner/pull/117>): refreshed the content-filtering blocklist from upstream — a net reduction of about 6,400 IPv4 ranges and 32 IPv6 prefixes after upstream pruning. The shipped file is the sync-time upstream snapshot; upstream has since moved.

### Security

- **Container-discovery ghost hardening, round 2** (<https://github.com/full-bars/meso-miner/pull/106>): containerized providers no longer appear as host providers (cgroup classification when the mount namespace is unreadable); provider state is read and written through descriptor-pinned handles that walk from the kernel-attributed owner home without following symlinks; state-dir arguments are validated against the owner captured in the same process scan; `docker cp` output is decoded from the tar stream and size-capped; Docker commands have deadlines and the exec fallback rejects option injection; session load and save, the pending-overrides lock, self-heal, hotswap counters, the direct toggle, the reload trigger and the unit backup and replace paths no longer re-resolve a user-controlled pathname as root; a recovered provider binary is chmod'ed and chown'ed on the open file descriptor.

### Fixed

- **HotSwap unit migration was a silent no-op** (<https://github.com/full-bars/meso-miner/pull/109>): the installer writes a unit with no `Type=` line and `update` only rewrote an explicit `Type=simple`. A unit with no `Type=` now gets `Type=notify` and `NotifyAccess=all`.
- **HotSwap declines up front when the running provider has no notify socket** (<https://github.com/full-bars/meso-miner/pull/109>): no SIGUSR2 abort and rollback; new decline label `needs_restart`.
- **pprof diagnostics reappear on every hotswap** (<https://github.com/full-bars/meso-miner/pull/109>): the candidate retries the diagnostics bind until its parent releases the port.
- **`urnet-tools` is on PATH** (<https://github.com/full-bars/meso-miner/pull/109>) for non-interactive shells, zsh and root: the installer links the binaries into `~/.local/bin` and `/usr/local/bin` and writes PATH blocks; `urnet-tools update` repairs older installs.
- **Proxy credential rotation on re-paste** (<https://github.com/full-bars/meso-miner/pull/107>): pasting an address with different credentials rotates the running proxy instead of silently keeping the old credentials; every duplicate entry for an address is scanned before an add is skipped.
- **Docker idle-update poll is bounded** (<https://github.com/full-bars/meso-miner/pull/106>): a hung Docker daemon can no longer stall the idle wait past its own timeout.
- **Message-pool leak attribution** (<https://github.com/full-bars/meso-miner/pull/107>): per-call-site leak tags are on by default, name the acquiring call site, and are race-detector safe.
- **Interactive delegated subcommands wire stdin** (<https://github.com/full-bars/meso-miner/pull/105>): `proxy remove-dead`, `remove`, and `trim` read your answer instead of timing out on piped runs.
- **Stale docs links and CI targets fixed** (<https://github.com/full-bars/meso-miner/pull/102>).

### Changed

- **Provider status uses a sliding severity scale** (<https://github.com/full-bars/meso-miner/pull/118>): `active` at 90% or more of configured proxies live, `partial` at 70-89%, `degraded` at 50-69%, `critical` below 50% (including zero), with the exact percentage always rendered and clamped at 100. A healthy node with a small dead tail of proxies no longer reads as `partial` forever.
- **Start entries persist immediately on normal boots** (<https://github.com/full-bars/meso-miner/pull/118>): only a hotswap successor defers its start entry until the takeover merge; a regular boot keeps writing to disk at once.
- **HotSwap is no longer described as zero-downtime.** Measured on a live node, a hotswap removes the 2 to 3 second window with no provider process, but proxy connections still ramp back over about 30 s, the same as a restart. See `docs/HotSwap.md`.

### Maintenance

- **CFAA blocklist syncs** (<https://github.com/full-bars/meso-miner/pull/101>, <https://github.com/full-bars/meso-miner/pull/104>, <https://github.com/full-bars/meso-miner/pull/108>).
- **Parity completion and release prep** (<https://github.com/full-bars/meso-miner/pull/94>, <https://github.com/full-bars/meso-miner/pull/112>).

### CI

- **Ship-release hands off to the tag-triggered pipeline** (<https://github.com/full-bars/meso-miner/pull/99>, <https://github.com/full-bars/meso-miner/pull/100>).

---

## [v2026.9.18-1049118720-meso] — 2026-09-18

### Added
- **Full parity port (PR #92, #93, #94)**: provider runtime (zero-downtime HotSwap, UNIX control socket with live overrides, Prometheus `/metrics` endpoint, dynamic state overrides, earnings-aware proxy prioritization, audit ring buffer, systemd `Type=notify`), the complete urnet-tools CLI (`config`, `hotswap`, `history`, `lifecycle`, `metrics`, `profile`, `proxy_ids`, `ramlogs`, `dashboard`), all fork test suites, and the Prometheus/Grafana monitoring bundle.
- **Transfer engine parity (PR #93)**: transfer flight tracking with forget-on-RTO congestion semantics, selective-ack ordering and provable-hole wake, WebRTC data channel hardening, route-manager concurrency fixes.
- **Shakedown parity (PR #96)**: `shakedown.sh`/`docker-shakedown.sh` aligned with the release state and extended with the fork's full Q-Z coverage (drop-in merge-order matrix, settings-survive-update, hotswap decline/engage, failure injection, MemoryMax sweep, 5000-proxy stress, multi-provider).
- **`VT_JSON_FILE` machine-readable export in `vt-scan.py` (PR #95)**: JSON write failures now fail the scan instead of silently skipping WDSI staging.

### Fixed
- **Docker publish GHCR-only (PR #97)**: the Docker Hub login leg had no credentials on this repo and failed every main push; the GHCR image (`ghcr.io/full-bars/meso-miner`) is the registry the fleet and installers pull from.
- JWT build mode autodetect: passing an auth code positionally (or `URNETWORK_AUTH_CODE`) selects jwt mode automatically; explicit `BUILD=` still overrides.

---

## [v2026.9.9-1788917009-meso-hub] — 2026-09-08 (hub variant)

The hub-carrying build of the parity port in `v2026.9.9-1788916951-meso`. Its own commits, on top of the 3.23-fix v30.9 port (`518d454c`), are below. Commits are cited because this line's PR numbers do not cover them.

### Added

- **Warm-client proxies start first** (`dc30abed`): proxies with a warm client id start ahead of the rest, with an accelerated stagger.
- **Provider, `urnet-tools` and `urnet-docker` flags agree** (`c930259c`): the three share the flag set ported from 3.23-fix.

### Fixed

- **Dropped-item contracts settle before their sequence closes** (`b4cbef9e`).
- **The SSRF guard covers hostname dial targets** (`5a542dab`).
- **Refused-share forgiveness uses a saturating counter** (`88eb639a`), not a single bit.
- **The usage graph** (`f3e6a2e5`, `8f3bad59`, `1e0223f7`): UTC truncation, every post-restart segment summed in a bucket, and flags honored after the `usage` subcommand.
- **The paste signal handler is registered before plaintext credentials are written** (`381310b4`).
- **The direct-toggle directory and file take the state directory owner** (`db9a03dd`).
- **Startup validates the FHS PATH defaults and flushes retention events on exit** (`3020f790`).

### Security

- **CFAA blocklist synced from upstream** (`2838cc8b`, `bc992a24`, `8eb6e564`, `05e5b135`): the last sync in the tag carries 43,479 IPv4 and 438 IPv6 entries.

---

## [v2026.9.9-1788916951-meso] — 2026-09-09

Full parity with the 3.23-fix v30.9 line: warm proxy prioritization, `sn-status`, and security hardening. The same code was also published as `v2026.9.9-1788917009-meso-hub`, a variant that kept the old hub; the hub has since been removed.

---

## [v2026.8.28-1031582360-meso] — 2026-08-28

Fixes the endless retry loop on dead proxies, makes Docker self-update fetch from this repository, and adds Pelican egg support. The earlier build of the same day, `v2026.8.28-1031544720-meso`, has the same code (its own section follows). See `releases/v2026.8.28-1031582360-meso.md`.

---

## [v2026.8.28-1031544720-meso] — 2026-08-28

The first tag of 2026-08-28. Its code is identical to `v2026.8.28-1031582360-meso`: the only later commits touch `.github/` and `releases/`. `f6697a6e` limits the VirusTotal scan to the six provider binaries, `20887cff` signs release tags with a dedicated GPG key, and `b662cedd` sets the signing key for `git tag -s`. The release notes are `releases/v2026.8.28-1031544720-meso.md`.

---

## Inherited from urnetwork-3.23-fix (carried by the parity port)

## [v3.23.0-fix.31.4]

### Fixed
- **Flight window no longer grows back on a resend timeout (PR #640)**: a timeout halved the unreliable-flight window, but the old release path handed the timed-out item to the acknowledge path, which grew the window back on the same event. Timeouts now only shrink the window; delivery evidence is the only thing that grows it. On lossy routes the congestion reduction sticks and recovery is consistent.
- **The receiver no longer acknowledges items it can still evict (PR #641)**: held items were acknowledged on arrival and then quietly evicted when a full hold had to admit an earlier arrival. The sender learned of the withdrawal only after two acknowledgement-tail probes and the full selective-ack lease. The receive hold now commits a prefix that no later arrival can evict; tentative items above the boundary are held unacknowledged and evicted at zero cost, so a removal costs the sender a resend instead of a stalled lease.

### Changed
- **CFAA blocklist refreshed (PR #637)**: content-filtering ranges synced from upstream.
- **Hub deprecation notice (PR #635, #636)**: release notes carry a CAUTION callout. The hub is removed in the next release series.

### Other
- **H3 + miner migration plan (PR #639)**: added `MIGRATION_PLAN.md` and `scripts/h3-workspace.sh`. No behavior changes.

## [v3.23.0-fix.31.3]

### Fixed
- **Pooled buffers returned on every drop path (PR #633)**: `SendPacketWithTimeout` and the multi-client send paths dropped packets without returning the pooled byte buffer on channel-full, timeout, and cancellation paths. A busy relay leaked buffers into the message pool until it pinned hundreds of megabytes. All drop and backpressure paths now return the buffer exactly once, with regression tests covering the ownership contracts.

### Changed
- **CFAA blocklist refreshed**: content-filtering ranges synced from upstream.
- **Hub deprecation notice (PR #635)**: release notes now carry the initial deprecation callout.

## [v3.23.0-fix.31.2]

### Added
- **Zero-Downtime HotSwap on Windows (PR #613, #614)**: the in-place binary handover now works on Windows with SIGUSR2-equivalent process signaling and `execve` replacement; Docker containers can hot-swap the provider binary without restarting the container, with `/metrics` state carried across the handover.
- **Windows lifecycle management (PR #616)**: `urnet-tools` now supports `start`, `stop`, `restart`, and control-socket shutdown on Windows via Task Scheduler and named-pipe control, bringing feature parity with the Linux systemd lifecycle.
- **Go `urnet-tools` in Windows release tarball (PR #617)**: the Windows tarball now ships the compiled Go `urnet-tools` binary alongside the provider; legacy `urnet-tools.ps1` updater removed in favor of the Go-based self-update path.
- **Automated WDSI submission bundle (PR #618)**: every release now produces a ready-to-submit WDSI (Windows Driver Signing Infrastructure) bundle automatically, removing manual preparation steps.
- **Metrics reachable out of the box (PR #620)**: `/metrics` endpoint is now enabled by default and reachable without requiring manual `URNETWORK_PPROF` opt-in, so Prometheus scraping works immediately after install.
- **Prometheus and Grafana monitoring bundle (PR #621)**: a ready-to-deploy monitoring stack ships with the release, including a Prometheus configuration that scrapes the provider's `/metrics` endpoint and a Grafana dashboard with pre-built panels for provider health, transfer throughput, proxy tiers, and contract metrics.

### Fixed
- **`/metrics` Prometheus parse errors (PR #619)**: fixed metric name and label formatting so the `/metrics` endpoint parses cleanly under Prometheus's text exposition format without scrape errors.
- **Root allowed through control-socket peer check (PR #622)**: root callers are no longer rejected by the Unix socket peer credential check; non-root rejections now send a structured JSON error response instead of a bare message.
- **`config` command discovery path (PR #623)**: `urnet-tools config` now resolves providers using the same discovery logic as `status`, eliminating mismatches where `status` found a provider but `config` could not.
- **Docker nightly staging path and update settle delay (PR #624)**: corrected the tarball extraction path in the nightly Docker build and increased the post-update verification settle delay so slow-starting providers are not falsely flagged as failed.
- **Throttled errors counted in Prometheus counter (PR #626)**: errors suppressed by the rate limiter were not incrementing the Prometheus error counter, so dashboards under-reported error rates during sustained failure storms.
- **Three shakedown root-cause fixes (PR #627)**: addressed three distinct failure modes discovered during automated shakedown runs — incorrect script exit handling, missing prerequisite checks, and stale state between shakedown sections.
- **`urnet-tools` provider deduplication by state dir (PR #628)**: when multiple unit files pointed at the same provider state directory, `urnet-tools` listed the same provider multiple times; units are now deduped by canonical state directory path.
- **Docker nightly tarball extraction regression (PR #629)**: added a regression test and fixed the extraction path handling for nightly tarballs inside Docker containers.
- **Smarter update verification loop with PID tracking (PR #630)**: the post-update verification now tracks the new process by PID instead of relying on a fixed settle delay, so it detects both success and failure faster and avoids false negatives on slow starts.
- **HotSwap Docker execve arg sanitization (PR #614)**: Docker `execve` arguments for in-container HotSwap are now sanitized, preventing injection of untrusted values during the binary handover.
- **`gofmt` compliance for `connect.go` (PR #612)**: formatted `connect.go` to pass the `gofmt` CI gate.

### Changed
- **Release engineering hardening (PR #617, #618, #629)**: Windows packaging cleaned of legacy updater remnants; WDSI bundle automated; Docker nightly extraction regression-tested to prevent silent packaging regressions.

---

## [v3.23.0-fix.31.1]

### Added
- **`urnet-tools history` command**: exposes the provider's 1000-entry command audit ring via the control socket. Supports `--limit` and `--cursor` for pagination. Fixed wire-format mismatch (`int64` vs `time.Time` serialization) that broke every invocation.
- **HotSwap unit migration (PR #611)**: `urnet-tools update` rewrites a `Type=simple` unit to `Type=notify` when the binary it installs sends `READY=1` at startup (v31.0+), so the following update can hot swap; the migrating update itself uses a normal restart. The unit follows the installed binary: installing anything older, or a binary whose version cannot be read, demotes it back to `Type=simple`, as does a HotSwap rollback to such a binary. A `Type=notify` unit is therefore never left paired with a binary that cannot signal readiness, the skew #546 kept the installer on `Type=simple` to avoid. Unit, temp and backup files are written with `O_NOFOLLOW`. Non-fatal: a failed migration logs a note and falls back to restart.
- **HotSwap operator-facing decline messages (PR #611)**: every HotSwap decline point now tells the operator what went wrong in plain language and what to do about it, instead of technical jargon. Covers version too old, Type=simple, Windows, and missing NOTIFY_SOCKET.
- **HotSwap decline metrics (PR #611)**: new `urnet_hotswap_outcomes_total{reason="..."}` Prometheus counter tracking HotSwap success and decline outcomes by reason (version_old, unit_not_notify, windows, takeover_failed, etc.). Written atomically by `urnet-tools` and scraped by the provider's `/metrics` endpoint.
- **`ParseByteCount` human suffixes (PR #610)**: `urnet-tools set gomemlimit` now accepts common formats (`1536M`, `2G`, `512MB`, `1g`, `2tib`) in addition to the original lowercase iB variants. Spaces stripped, longest-suffix-first matching.
- **`urnet-tools set metrics on|off` (PR #611)**: when `URNETWORK_METRICS` is unset, the listener starts on the first free loopback port in `127.0.0.1:9100-9103`. Set `URNETWORK_METRICS` to serve it on another interface. A persisted `on` is applied at boot.
- **Proxy earnings priority ranking (PR #611, from #601)**: proxy launch order now considers earnings history — high-earning URL proxies are promoted into the trusted launch group alongside file proxies. Sort order: warmth first, then provenance, then earnings. Exploration quota interleaves 1 unproven proxy per 5 trusted cold proxies to prevent starvation.

### Fixed
- **`urnet-tools history` wire-format mismatch**: `AuditEntry.Timestamp` was `int64` on the client but the provider sends `time.Time` (RFC3339 string), causing JSON unmarshal failure on every invocation.
- **`urnet-tools set metrics on` no-op**: `applyMetricsLive` required `URNETWORK_METRICS` env var at boot — if unset, the server never started and `set metrics on` silently did nothing. Now auto-starts the metrics server on a free loopback port.
- **HotSwap declined on every systemd node**: installs run `Type=simple`, so HotSwap always declined. The unit is now migrated during update when the installed binary supports it. The migration runs in the `urnet-tools` performing the update, so on a 31.0 node run `urnet-tools self-update` before `urnet-tools update` to migrate on the upgrade to 31.1.
- **Proxy earnings priority inversion**: cold promoted URL proxies could jump ahead of warm unpromoted URL proxies because provenance was checked before warmth. Sort order corrected to warmth-first.
- **Proxy earnings starvation**: unproven URL proxies could be permanently starved behind cumulative cold-proxy ramp delays. Added exploration quota.
- **Contract retry wait**: the wait is recomputed from its baseline before every retry, so it follows denials that async `CreateContract` callbacks record between retries and drops back once a contract succeeds or the denial state expires.
- **Adaptive proxy `ParallelBlockSize`**: `getAdaptiveBlockSize()` now guards against zero/negative values.
- **`consecutiveErrors` overflow**: capped at 20 to prevent unbounded growth.
- **`writeStateFile` double close**: the fd was closed directly and again by the `*os.File` wrapping it, whose finalizer later closed whatever descriptor had reused the number. Surfaced as intermittent "bad file descriptor" test failures.
- **HotSwap counter file symlink write**: `urnet-tools` (root) wrote `.hotswap_declines.json.tmp` into the provider-owned state dir with `os.WriteFile`, which follows symlinks. Now written with `O_NOFOLLOW`.
- **Contract denial backoff cycled instead of climbing**: denial state expired 2 minutes after the last denial, shorter than the 120s+ tiers, so the count reset before reaching the cap. State now survives backoff + 2 minutes. A frame carrying several errors counts as one denial.
- **Adaptive probe batch shared across proxies**: the success window was process-wide, so one proxy's failing path resized every proxy's batch. Now one window per client strategy; the batch halves when healthy and never exceeds the configured `ParallelBlockSize`.
- **`gogc` "off" could disable GC**: a set carrying `OFF` (any casing the CLI did not rewrite to a clear) called `SetGCPercent(-1)`. Only `disabled` turns collection off; the CLI clear match is case-insensitive.
- **Persisted `metrics on` ignored at boot**: without `URNETWORK_METRICS`, a saved `on` was never re-applied at startup, so `set metrics on` did not survive a restart. The auto-selected listener is now held open from probe to serve.
- **Denial backoff overflow**: a very large denial count overflowed the shift and returned no backoff.
- **Serial dialer ordering race**: dialer health is snapshotted before sorting, with one comparator shared by both evaluation paths.
- **Unit migration hardening**: a symlinked unit file is refused, and files root writes into a user's unit directory are handed to that directory's owner.
- **Test harness global mutation**: `withGlobalEarningsStore` now uses `t.Cleanup` to restore state.

### Changed
- **CFAA blocklist sync (PR #609)**: refreshed Computer Fraud and Abuse Act IP blocklists from upstream definitions.
- **HotSwap decline messages**: all 5 decline points now include operator-facing guidance with actionable next steps instead of technical error strings.
- **Proxy warmth test expectations**: updated to reflect warmth-first sort order.

### Test Coverage
- 62 new test functions covering denial backoff, proxy selection and ordering, adaptive probe batching, HotSwap unit migration, counters and declines, the control socket (`gogc`, metrics at boot), earnings launch ranking, `ParseByteCount`, the audit wire format, and the `writeStateFile` descriptor fix.

---

## [v3.23.0-fix.31.0]

### Added
- **Provider Control Plane & Daemonization (Flagship)**: Decoupled provider service execution from interactive CLI sessions; added a background supervisor, a local Unix domain socket control plane (`~/.urnetwork/provider.sock`, `provider/control_socket.go`) and client protocol in `urnet-tools` for live runtime configuration management without restarts or brittle shared-file locks. Atomic set/clear, single-owner `provider_state.json`, and cross-process flocking.
- **Offline Pending Configuration Queue**: Seamless fallback queue (`~/.urnetwork/pending_overrides.json`) for `urnet-tools set` invocations when the provider is offline, atomically merged and applied one-shot on startup.
- **Zero-Downtime HotSwap (Docker only in practice)**: In-place binary handover with control-socket/listener transfer, mandatory TAKEOVER-ACK-then-yield, graceful drain, SIGUSR2/`urnet-tools hotswap` + Docker PID-1 in-place `execve` and systemd `Type=notify` handoff, and automatic rollback if the candidate fails to take over.
- **Public IP Autodetection & Dashboard Rename (PR #534)**: Automatic detection of public IPv4 address with caching, 60s TTL, concurrent request deduplication, and opt-out (`~/.urnetwork/disable_ip_autodetect` / `urnet-tools ip-detect off`); added `urnet-tools rename` to set custom dashboard display labels dynamically.
- **Systemd Environment Key Migration**: Unified `URNETWORK_PROFILE`, `URNETWORK_RAMLOGS`, `GOMEMLIMIT`, and `GOGC` under control-socket configuration, eliminating manual `override.conf` requirements.
- **urnet-tools Multi-Provider UX (one provider per OS user)**: implicit current-user scope on ordinary commands; `providers` / `providers --all` inventory; cross-user `--user`/`--unit` commands self-elevate under `sudo <full binary path>`; `-y`/`--yes` aliases `--force`; `optimize` self-elevates and applies atomically with rollback; actionable manage-time refusals; control-socket liveness in `status`.
- **JWT Refresh Transfer Stats Logging**: Step 3/3 of JWT auto-refresh parses `paid_bytes_provided` and `unpaid_bytes_provided` from `GET /transfer/stats` and logs account balances in human-readable units inline (`unpaid: X, paid: Y`).
- **CFAA Blocklist Synchronizations (PR #540, #542)**: Automated synchronization of Computer Fraud and Abuse Act IP blocklists with upstream definitions.
- **Unified configuration, v2 schema (PR #575)**: the provider becomes the single source of truth for every setting. A v2 envelope, backward compatible with v1, records where each setting came from (socket, env, pending, legacy, default); a `status` socket command returns all of it with that metadata, and `urnet-tools config` renders it as a table or JSON. Mutation goes through one API so values and their metadata cannot drift, and persistence syncs the file and its parent directory.
- **Prometheus `/metrics` endpoint (PR #565)**: eleven `urnet_*` metrics covering uptime, connections, proxy pool by status, per-proxy bytes and clients, errors by category, contracts by result, and Go runtime memory and goroutines. No new dependencies; the text format is generated directly. Mounts on the loopback diagnostics server, with `URNETWORK_METRICS` binding it on the Tailscale address for remote scraping.
- **`urnet-tools config`, `history`, `profile`, `metrics`, `dashboard` (PR #568)**: settings with their sources, the provider's 1000-entry command audit ring, the tuning profile, a live toggle for the metrics endpoint without a restart, and a terminal status panel. `set` now warns when a key needs a restart to take effect.
- **Control socket hardening (PR #573)**: `SO_PEERCRED` checks the connecting UID against the provider's on Linux, a five-second per-line read deadline closes the slowloris shape, requests are capped at 64 KiB and values at 4 KiB, and protocol version negotiation rejects anything newer than it understands rather than parsing it hopefully.
- **Server-side control validation and restart flagging (PR #566, #572)**: all fourteen keys are validated at the server, so a raw socket client cannot persist a value that breaks the next start. Each response carries a `needs_restart` flag computed from whether the key has a live side effect, so it cannot go stale. `v4` and `v8` are accepted as turbo aliases.
- **Phased startup banner and Ready summary (PR #571, #577)**: boot messages are collected into phases with per-phase results and timings over 100 ms, closed by a single `✅ Ready` line carrying version, profile and proxy count. Suppressed under systemd and by `URNETWORK_STARTUP_BANNER=0`.
- **Version stamp for `-trimpath` builds (PR #579)**: `-trimpath` strips `-ldflags` out of Go build info, so `main.Version` cannot be read back out of a release binary. The release workflow now embeds `URNET_VERSION_STAMP=<version>` as program data, which survives, and the tool scans for it without executing the file. Works on a stopped provider, a cross-architecture binary, and any release build, and is what lets a v30.9 tool verify an upgrade to v31.
- **Provider version over the control socket (PR #578, #580)**: a running provider answers a `version` request with its own build string, the only source reporting what the process is rather than inferring it from the filesystem. Falls back to `/proc/<pid>/exe` and then on-disk build info, which matters because `update` swaps the binary before the HotSwap preflight runs and a rename over a running binary leaves that path naming a deleted file.
- **Conntrack tuning in `optimize` (PR #569)**: both settings are host-wide and persist via /etc/sysctl.d. The one-hour established timeout is deliberate: a proxy node churns connections, and at the kernel default of five days the table fills with entries for peers that are long gone. Idle connections elsewhere on the box that do not send keepalives can be reaped after an hour. `nf_conntrack_max` was never set, leaving the 65,536-entry kernel default, which is far too low for a proxy box. It is now scaled to host RAM across six brackets, from 131,072 under 1 GB to 4,194,304 above 32 GB, with `nf_conntrack_tcp_timeout_established` cut to an hour. Skipped cleanly when the module is not loaded, persisted to `/etc/sysctl.d/99-urnetwork.conf` with rollback.
- **Heartbeat build line (PR #595)**: `[health][build]` leads every five-minute heartbeat tick with version, profile and node name, so a log tail can be tied to a build after the startup banner has scrolled out of the RAM log window.
- **Message-pool health verdict (PR #592, #595)**: an aggregated pool line in the heartbeat reporting `ok`, `warming`, `watch` or `leak` in plain language, keyed on the outstanding low-water mark and all-time allocation count rather than a return percentage, which cannot detect a leak proportional to throughput. Needs an hour of uptime before the floor tracking is meaningful, which `warming` states with a countdown. Documented with worked examples in `LOG_REFERENCE.md`.
- **`urnet-tools proxy ids` (PR #593)**: shows the `client_id` the platform assigned to each proxy, including the `direct` transport. Bearer tokens in the client-JWT store are never printed.
- **Proxy resolution state in systemd `STATUS=` (PR #591)**: reloads publish the configured proxy count and a resolution state; a failed or empty fetch publishes the failure with its reason and emits a rate-limited operator warning. Operator-facing only, and `READY` stays decoupled from health.

### Fixed
- **ICE IPv6 Host Candidate Guard**: Gated synthetic IPv6 host candidates behind `egressIPv6Usable()` send probes to prevent blackholed cellular routes on Android from stalling ICE connection negotiation.
- **Memory Target & GC Tuning at Startup**: Persisted `gomemlimit` and `gogc` applied at bootstrap and runtime via debug APIs.
- **systemd `Type=notify` start/restart wedge (PR #543, #546)**: the provider signalled `READY=1` only once a proxy had authenticated, so a `Type=notify` unit waited on a readiness signal that arrived late or never and `systemctl start`/`restart` hung. READY is now sent when the provider is self-managing.
- **Provider version on `-trimpath` release builds (PR #547)**: `urnet-tools` could not resolve the version from a stripped release binary, so `update --tag` reported the wrong version and refused to align an install to a requested release.
- **HotSwap drain misreporting a successful handoff (PR #552)**: the liveness monitor armed even when no child process backed the session, where `Wait` returns immediately; that case and `ctx.Done()` were both ready and Go chose at random, so a successful handoff could exit non-zero as a dead candidate.
- **Profile defaults clobbering persisted `gomemlimit`/`gogc`**: applying a profile overwrote values an operator had set explicitly.
- **Installer `json_escape` emitting unquoted JSON**: corrupted `pending_overrides.json`; queueing an override under `sudo` also left the file owned by root.
- **The weekly auto-update timer had never completed an update (PR #581, #583)**: `ExecStart` was a bare `urnet-tools update`, systemd hands a oneshot unit `/dev/null` on stdin, and the version prompt was gated only on `!force`, so every run exited 1 on the refused read. The two confirmation gates ignored the interactive decision the target pickers already used, so one run could skip the picker as non-interactive and then demand a prompt. A single `unattendedUpdate()` decision now drives all of them: force, a systemd `INVOCATION_ID`, or stdin on `/dev/null` skip prompts, while other non-interactive stdin still refuses, so a pipe or a pty-less SSH session cannot silently auto-confirm. Concurrent updates of one binary are serialised by an flock. Not a v31 regression; the install script has written that `ExecStart` since before v3.23.0-fix.30.9.
- **HotSwap had never engaged on a release build (PR #578)**: `update` swaps the binary before the preflight runs, and a rename over a running binary leaves `/proc/<pid>/exe` naming a deleted file, so the preflight read an empty version and declined with a reason naming a version that was never the problem, returning before the unit-type check ran.
- **A sentinel-update unit appeared as a provider (PR #576)** and **discovery now corroborates units against `ExecStart` (PR #562)**.
- **The HotSwap decline reason was lost on the update path (PR #560)**, so a fallback to restart reported the fallback without saying why.
- **Profile commands with no arguments print current status (PR #564)** rather than erroring on the empty argument.
- **HotSwap handed off to the binary it replaced (PR #588, #594)**: the handoff resolved its image with `os.Executable()`, which follows the inode rather than the path, so once the updater moved the running binary to a backup it spawned the backup. The old build came up, announced READY, the parent drained, and the operator saw a clean zero-downtime swap that changed nothing. `updateProvider` skips the unit restart when the trigger succeeds, so the fallback that would have worked was bypassed precisely because the handoff "worked". Not a regression. The install path is now captured at init and the candidate is validated with `syscall.Access(X_OK)` as a regular executable file. A provider on an earlier build cannot be HotSwap-upgraded onto this one; restart the unit once.
- **Version resolution defeated by `+dirty` pseudo-versions (PR #587)**: Go 1.27 with `-trimpath` emits `v0.0.0-<ts>-<hash>+dirty` in build info. The filter rejected `+incompatible` but not `+dirty`, so the pseudo-version passed as real, short-circuited the version-stamp scan, and `hotSwapVersionOK` declined a valid candidate.
- **Empty version in the batch confirmation gate (PR #584, #585)**: `confirmGateMulti` now records the version running before an unattended swap, and falls back to reading the binary when the in-memory provider struct carries no version.
- **RAM log trim replaced kept history with NUL padding (PR #596)**: the five-second trimmer read with `ReadAt` on a write-only descriptor, so the read always failed with `EBADF`; the error was discarded and the zero-filled buffer was written back as the preserved history. Both the main and the important buffer were affected, the latter 97% padding. Measured on a live node, 3.5 MB of NUL bytes preceded the first real line. Not a regression, and never covered by a test.
- **`urnet-tools logs` followed stored state, not the provider (PR #597)**: the RAM-log decision came from the control-state chain alone, while the provider decides from `URNETWORK_RAMLOGS` in its environment. The two disagreed whenever the variable arrived via a unit body, a drop-in, an `EnvironmentFile=`, or `docker -e`, streaming an almost-empty journal while the provider wrote to `/dev/shm` twice a second.
- **Two unthrottled error lines (PR #598)**: `completeHandshake failed` (487 lines in 6m25s on a node with 1160 proxies) is now throttled per reason class rather than per client, since a per-client throttle on a busy box is no throttle at all; `[c]audit send error` is throttled globally. Both carry an `(N suppressed)` count.
- **Lossy carriers stalling the reliable lane (PR #586)**: ports upstream's WebRTC lane-gating fix. A full unreliable resend queue stalled the whole send sequence while a reliable relay lane sat idle. Unreliable flight limits are decoupled from the global resend-queue gate, acknowledgement RTT samples from unreliable transports are excluded from the RTT window, and ICE UDP connections get a 4 MB socket buffer. Running the port live surfaced three further defects fixed here: a flight reserve stranded on zero-byte acknowledgements, a message-pool double return in the multi-route write helpers, and a nil-map panic from a shadowed declaration in route selection that this change made reachable.
- **Phantom providers from non-provider siblings (PR #599)**: discovery fell back to matching any `urnetwork-*` unit name when `ExecStart` could not be read, so an unrelated unit appeared as a second provider and made every command on a single-provider box ambiguous. A name-only match now also requires a `.urnetwork` state directory.

### Changed
- **`urnet-tools ip-detect` is now `urnet-tools show-ip`**: the old name described the mechanism rather than the effect and read as a diagnostic that would report the IP, and sat awkwardly beside `direct`, which is about the address the provider serves on. `ip-detect` and `ipdetect` remain as aliases.
- **Settings changes are logged at the provider**: `set`, `clear`, the startup merge of queued overrides, and dashboard-label changes now emit log lines, so an operator can confirm from the node's own log that a change registered with the daemon. `get` stays silent because `status` polls it on every invocation.
- **`urnet-tools help` lists `hotswap`**: registered since PR #533 but never shown in the usage text.
- **Tuning help text corrected**: `turbo`, `auto`, `eco` and `lowmode` described writing a systemd drop-in; they have written the control-socket key since the v31 migration.

### Release Engineering
- **Pre-release shakedown sections Q-Z (PR #544)** and a **Docker Shakedown workflow (PR #545)** covering the v31 daemon and container surfaces.
- **Shakedown runs to completion (PR #550)**: section L read an unassigned variable, which under `set -u` aborted the suite silently, so every section after it had never executed. Both shakedown workflows now surface the script's raw output on failure and warn on a report with no SUMMARY.
- **CI wall clock roughly halved (PR #551)**: race suite sharded across three runners, lint parallel to the tests, retry no longer masking genuine failures, and concurrency groups on the three workflows that lacked them.
- **Manual shakedown dispatch can target a release (PR #548)**.
- **Shakedown failures across four surfaces (PR #558)**: Docker architecture selection, `--tag`, restart verification and hotswap. Plus a Docker shakedown that raced image publication (PR #555) and review findings on both workflows (PR #557).
- **Two tests fixed (PR #559, #563)**: an exec race in the discovery fallback test, and an auto-update test that mutated the host it ran on.
- **A test that passed only in CI (PR #589)**: `TestCurrentProviderNetworkID` redirected `HOME` but not the package-level client-JWT store, which is initialised at load time from the real home directory, so it failed on any machine that had ever run a provider.
- **`sn-status` error contract and flake (PR #590)**: `FetchSnStatus` always returned a nil error, so a total API outage surfaced as zero-value assertion mismatches. It now errors when both independent calls fail while preserving partial results, and each call gets its own timeout budget instead of sharing one across three.
- **Update timer unit passes `-y` (PR #583)**: makes the non-interactive intent explicit in the file an operator reads.

---

## [v3.23.0-fix.30.9]

### Added
- **TCP-return retention across ack timeouts (PR #506, #521)**: in-flight packets on TCP return paths are retained past ack deadlines instead of being prematurely dropped, protecting relay session continuity and operator billing credit during transient network stalls. Retained items are bounded by `MaxRetainedBytes` and cleanly drained on flow resets (`rstFlow`).
- **Retention health telemetry (PR #506, #521)**: structured `retained_ack` and `retained_drop` events written to the persistent health log (`proxy_health_log.go`) via a buffered, thread-safe writer.
- **Bulk proxy ingestion via `proxy paste` (PR #502, #520)**: operator command accepting raw proxy lines from stdin, files, or HTTP(S) URLs. Auto-detects and normalizes `host:port`, `socks5://`, `user:pass@host:port`, and CSV formats.
- **Signal-safe proxy-paste temp cleanup (PR #520)**: unlinks plaintext temporary proxy-paste files on `SIGINT`/`SIGTERM` with cross-platform process signaling (`os.Process.Signal`) and restores default signal disposition.
- **SSRF guard on proxy sources (PR #522)**: dial-time and redirect-time verification blocking all operator-supplied URLs from reaching loopback, link-local metadata (`169.254.169.254`), private RFC1918, IPv6 ULA, and multicast addresses.
- **Dynamic direct transport toggle (`provider direct`) (PR #510, #514, #516, #517)**: CLI command (`provider direct on|off`) to enable or disable native direct IP transport on demand without restarting SOCKS5 proxies. State is persisted atomically to `~/.urnetwork/direct_override`.
- **Usage & traffic accounting (`urnet-tools usage`) (PR #507, #521)**: aggregate traffic accounting distinguishing billable relay bytes from control-plane protocol overhead, with rolling time-series summaries (`24h`, `7d`, `30d`, `lifetime`).
- **`choose_network` presets (PR #504)**: fast target switching using `main` and `beta` network presets.
- **Persistent DoH cache (PR #496)**: cached DNS resolutions and per-server scores persist across restarts, so a reboot no longer cold-starts the resolver.
- **Upstream production DoH optimizations P1-P3 (PR #495)**: server scoring, serve-stale (RFC 8767), staggered launch, single-flight coalescing, memory budget, TLS resumption, and warm-up on resolver failure.
- **Client JWT hot-restart v2 (PR #494)**: expired client JWTs are renewed on startup and identities are snapshotted before restart, gated on network compatibility. A provider restarts with a working identity instead of re-authenticating from scratch.
- **Warm proxy priority on startup (PR #526)**: evaluates local client JWT store on boot and prioritizes warm, previously-authenticated proxies during startup selection to minimize validator probe latency.
- **Accelerated startup stagger for warm proxies (PR #526)**: reduces connection launch stagger from 2s to 100ms for known-warm proxies, slashing cold-start ramp times by up to 95%.
- **Network ID conflict guard (PR #526)**: hardens `AnyNetworkID` against mismatched network identity state, ensuring strict network identity consistency.
- **Subnet 25 telemetry & status dashboard (`sn-status`) (PR #528)**: live Bittensor Subnet 25 miner and node telemetry displaying global ranking, top-200 tier eligibility, net bandwidth provided (MiB/GiB), registered coldkey (SS58 & Hex), subnet epoch lifecycle, and finalized epoch merkle pool payout share (basis points & percentage). Available across `urnet-tools sn-status`, `urnet-docker sn-status`, and `provider sn-status`.
- **JSON machine telemetry output (`--json`) (PR #528)**: machine-readable JSON output for `sn-status` across all CLI tools for automated monitoring, scraping, and alerting fleets.
- **Subnet 25 ranking API client bindings (PR #528)**: Go SDK methods `NetworkGetRankingSync` (`GET /network/ranking`) and `StatsLeaderboardSync` (`POST /stats/leaderboard`) on `BringYourApi`.
- **Bittensor operations guide (`docs/Bittensor-Operations.md`) (PR #528)**: operator guide covering Subnet 25 mining mechanics, coldkey registration, epoch lifecycle, top 200 cutoff requirements, reward claims, and CLI monitoring workflows.
- **Go-native `idle-update` (PR #525)**: polls billable throughput rate before updating in place, ensuring active client sessions aren't severed, with configurable `--timeout` ceiling and `--threshold`.
- **Docker CLI parity (PR #525)**: `urnet-docker direct`, `urnet-docker usage`, and `urnet-docker proxy paste` delegating to in-container commands.
- **Tilde home path expansion (PR #525)**: expands `~` in `--file` and positional arguments across CLI tools and shells.
- **CFAA blocklist sync (PR #527, #530, #532)**: refreshed Computer Fraud and Abuse Act IP blocklists from upstream definitions (IPv4: 48,427 entries, IPv6: 453 entries).
- **Automated CFAA blocklist sync CI/CD (PR #529, #531)**: daily automated GitHub Actions cron workflow and repository dispatch trigger that monitors upstream `urnetwork/connect` for blocklist updates, verifies lookup table integrity, and opens automated pull requests with Discord webhook notifications.
- **Provider version in `urnet-tools status` (PR #497)**: each provider's actual running version is shown.
- **Subprocess timeouts (PR #499)**: every discovery and systemctl call is bounded (5s/10s) so a hung process cannot wedge the tool.

### Changed
- **`pathTable` LRU eviction & bounds (PR #513)**: multi-hop route table in `ip.go` guarded with mutex locking, bounded size cap, and LRU pruning to eliminate unbounded memory growth under peer churn.
- **DNS negative-cache bounded pruning (PR #513)**: replaced unbounded negative DNS caching with periodic sort-based eviction.
- **Message pool metrics & refcount safety (PR #505, #521)**: converted pool size distribution mutex (`sizeDistMu`) to `sync.RWMutex` and added bounds checking against buffer counter underflows/overflows.
- **urnet-tools security audit remediation (PR #499, #505, #509)**: version strings are read from Go build info when recorded; discovered binaries are still executed as a 3s-timeout `--version` fallback when build info lacks a version (e.g. `-trimpath` builds); `set`/`fast-auth`/`self-heal` chown created state files to the provider user instead of leaving them root-owned; secure hub install verification via release digest and exclusive temp download; `runtime.GOARCH` arch detection; atomic drop-in writes with `%%` escaping.
- **Reliable provider updates (PR #497, #503)**: post-restart verification reads running process image via `/proc/<pid>/exe`; redundant reinstall for stale on-disk binaries.
- **Direct reloader lifecycle (PR #514, #517, #521)**: compare-and-delete CAS tracking and clean `cancelMap` cleanup prevent orphaned cancellation tokens or race conditions during rapid reload cycles.
- **Bounded DNS resolution (upstream)**: DNS lookups capped at 3s and abort on the winning server.
- **Source comments cleanup (PR #518, #519)**: removed stale review-process references and AI attributions for clean codebase hygiene.

### Fixed
- **Contract billing debit rounding (PR #521)**: fixed `unack()` debit rounding to ensure packets discarded at the retention backstop ceiling are never erroneously credited as acknowledged billable transfer.
- **Cross-platform build compatibility (PR #520)**: replaced POSIX-only `syscall.Kill` with standard `os.Process.Signal` for clean Windows (`GOOS=windows`), macOS (`GOOS=darwin`), and Linux compilation.
- **SSRF test fixture loopback isolation (PR #522)**: added unexported `ssrfAllowLoopback` toggle to allow local `httptest.NewServer` mock fixtures during test runs without relaxing strict production guards.
- **Direct toggle `<state>` argument parsing (PR #517)**: fixed docopt command parsing to properly recognize positional state arguments.
- **Root PATH sanitization (PR #517)**: preserved accessible executable directories in system search paths while preventing ancestor directory traversal.
- **Uninstall path guard (PR #499)**: `uninstall` refuses to delete well-known system directories; no longer removes arbitrary absolute paths.
- **Update confirm no longer hangs (PR #499)**: the non-TTY confirm path returns an error instead of blocking on stdin forever (cron/CI-safe).
- **Chown of state dir (PR #499)**: `chownLikeStateOwner` no longer a self-referential no-op; the provider's state dir is correctly owned.
- **DoH concurrent-map race (PR #499 / upstream)**: `stateLock` restored around the stale-cache read.
- **14 parity findings resolved (PR #523)**: fixed CodeRabbit-confirmed findings from meso-miner parity port audit across provider core, memory allocation, and connection management.

### Removed
- **Unreliable outage watcher**: the alert-webhook-based outage signaling feature was removed (parity with meso-miner). It produced false outage signals.

---

## [v3.23.0-fix.30.8]

### Added
- **Pelican panel egg support (PR #480)**: the hardened provider image is now importable into the Pelican game-server panel as a one-click egg (`pelican/egg-urnetwork-323fix.json`, PLCN_v3). `BUILD` (stable/nightly/jwt) and `USER_AUTH` are user-editable; `PASSWORD` and `AUTHCODE` are admin-only. `PELICAN=yes`, `ENABLE_VNSTAT=false`, and `ENABLE_IP_CHECKER=false` are hidden and non-editable in the egg, pinning the audit-preferred defaults.
- **Pelican boot smoke (PR #480)**: `docker/scripts/test_pelican_smoke.sh` drives `pelican_panel.sh` against a fake provider binary. Empty credentials fail fast, jwt mode routes to `auth-provide` with the code, stable mode routes through the auth loop to `provide`. Runs in `test-and-lint`.
- **Pelican behavioral gate tests (PR #480)**: `docker/scripts/test_pelican_gates.sh` adds 15 mutation-checked tests covering the PELICAN update gate in `start_nightly.sh`, the `urnet-tools update` refusal, the `$HOME`-based state-dir resolution in `proxy-health.sh` / `proxy-traffic.sh`, and the egg-JSON invariants (non-empty rules arrays, known validator tokens, unique env_variable and sort values). Wired into CI as its own step.

### Changed
- **Pelican-gated runtime update policy (PR #480)**: under `PELICAN=yes`, `start_nightly.sh` short-circuits the update check (bootstrap and daily watcher) and `urnet-tools update` exits 1 with a refusal message. The published image is the single source of truth under a panel; a runtime fetch would silently swap the audited fork binary for whatever the release API serves mid-flight. Non-Pelican Docker deployments keep the v3.23.0-fix.30.6 behavior unchanged.

### Fixed
- **Docker state-dir split-brain (PR #480)**: all `docker/scripts/*.sh` now resolve provider state at `$HOME/.urnetwork` instead of the hardcoded `/root/.urnetwork`. Update-pending markers already used `$HOME`; the auth path was the outlier. Any container run with `HOME != /root` (e.g. Pelican eggs) would have silently split auth and marker state across two directories. Default-Docker behavior is unchanged (the image still ships with HOME=/root); the fix is a no-op for `docker run` and a correctness fix for panel/egg deployments.
- **Pelican egg vnStat note (PR #480)**: reworded the vnStat description in `pelican/README.md` and the egg JSON. The off-by-default posture in the egg is an operator-preference default, not a current-exposure claim; vnStat was patched long ago.

## [v3.23.0-fix.30.7]

### Added
- **Paid and file-list proxy grading (PR #458)**: the provider now table-probes every tracked paid and file-list proxy and assigns an A-F reachability grade. Before this release those proxies were never graded. Trimming and the proxy summary could not see their health. A per-sweep summary line reports how many proxies were graded and how many are pending. Proxies are only demoted on positive evidence, never on silence.
- **Adaptive sample sampling (PR #458)**: a probe starts small (min_sample_width) and grows toward max_sample_width only while a proxy's score stays borderline (within pass_bar plus or minus border_line_band). Clearly-good and clearly-dead proxies settle at the small width and spend almost no probe bandwidth.
- **Honest pending status (PR #458)**: a proxy the probe reaches but cannot decide (too few of the sampled hosts resolvable from the box) is marked pending instead of being assigned a fabricated grade.
- **Per-tick probe budget (PR #458)**: one 5-minute scoring sweep probes at most max_paid_probes_per_tick proxies (default 200). Oldest-stale probes are scored first.
- **Stage-0 liveness gate (PR #458)**: paid proxies get a one-dial SOCKS5 and API reachability check before a sample block.
- **Restored emoji and sectioned help (PR #459)**: `urnet-tools` and `urnet-docker` restore the approved emoji and sectioned per-command help.

### Changed
- **Probe configuration JSON (PR #458)**: proxy probe settings now read from `~/.urnetwork/proxy_probe.json` with keys `enabled`, `sample_width`, `min_sample_width`, `max_sample_width`, `timeout_ms`, `pass_bar`, `preferred_bar`, `border_line_band`, `max_paid_probes_per_tick`, and `stage0_liveness`.
- **Restart targeting for user-owned units (PR #459)**: a fix corrects restart targeting when a provider unit is owned by another user. The restart runs against the right unit instead of the current user's scope.
- **Suite test hardening (PR #460)**: the provider test suite replaces a fixed-wait flake with an adaptive wait and makes a paid-grader test hermetic. No production behavior change.

---

## [v3.23.0-fix.30.6]

### Added
- **Real per-command help (PR #448, #453)**: `urnet-tools` and `urnet-docker` now route through the Cobra CLI framework. Every command prints real per-command help with `-h` or `--help`. Each help page has a usage line, a short description, and copy-paste examples. The `urnet-docker proxy` command is a parent with 12 subcommand help pages. `urnet-docker exec -h` renders the in-container command's own help. `--help` never executes an action.
- **In-place container update (PR #453, #455)**: `urnet-docker update <target>` updates a running provider container in place. A target flag (`--unit`, `--user`, `--network`, or `--state-dir`) or a bare container name selects the container, then runs the in-container `urnet-tools update` self-update without recreating the container, behind the confirm gate. In-place update now works on any container image. A host-side repair fixes an in-container update script that older images ship broken (a busybox `mktemp` bug and a `pkill` name-truncation issue), then swaps the provider binary. If the swap stops the container (older images stop instead of relaunching), the command auto-restarts the same container so the provider comes back on the new binary. Plain `urnet-docker update` still self-updates the host binary only. The `self-update` and `selfupdate` aliases always update the host binary only.
- **Post-quantum session visibility (PR #455)**: the provider detects whether an end-to-end session uses post-quantum or classical TLS from the negotiated curve in the TLS connection state. The post-quantum hybrid curves `X25519MLKEM768`, `SecP256r1MLKEM768`, `SecP384r1MLKEM1024`, and `MLKEM1024` tag session-up and session-close log lines. A periodic `[pqe]` provider log line reports live post-quantum and classical session counts plus opens over 1h, 24h, 7d, and lifetime.

### Changed
- **Go 1.27.0 toolchain bump (PR #449)**: Compiler bumped from Go 1.26.4 to 1.27.0. Updates the `go` directive in `go.mod` to `1.27.0`, floats the CI `go-version` pins to 1.27 across all workflows, and moves the Docker builder base to `golang:1.27-alpine`. Validated under 1.27.0 with a clean `go build`, `go vet`, the full `-short -race` test suite, the complete cross-compile matrix (including 386 and mips/mipsle/mips64/mips64le), and a functional smoke. `go mod tidy` required no dependency changes.
- **CI skips heavy jobs on docs-only PRs (PR #452)**: the build, dash-compat, tool-functional-smoke, unix-lifecycle, and windows-lifecycle workflows skip their heavy jobs on pull requests that touch only `**/*.md`, `docs/**`, or `releases/**`. The labeler always runs. VirusTotal upload, lookup, and analysis timeouts are now non-fatal. A timed-out artifact records UNKNOWN in the summary instead of failing the scan job. Only a genuine malicious hit over the threshold fails the job.

---

## [v3.23.0-fix.30.4] — 2026-08-22

### Added
- **Restored urnet-tools command suite (PRs #438, #439, #440, #441)**:
  - **`auth <code> [-f]`**: restored provider authentication delegation to provider binary `auth-provide`/`auth`. Bypasses global flag parsing so `-f` forces JWT overwrite; drops privileges to run as the target user when invoked by root. (PR #439)
  - **`choose-network <api> <connect>` (or `choose_network` / `--reset`)**: restored custom backend network endpoint switching. Persists to `~/.urnetwork/network.json`. (PR #439)
  - **`fast-auth [on|off|status]`**: restored management of the `~/.urnetwork/fast_auth` rate-limiter bypass marker with input validation and confirm gating. (PR #439)
  - **`set [help | <key> <val> | <key> off | <key>]`**: restored runtime tuning overrides in the provider state dir for the 7 keys read live (`node-name`, `report-interval`, `proxy-url-max`, `proxy-url-refresh`, `cleanup-scope`, `cleanup-interval`, `fast-auth`). Confirm-gated state writes with value validation. (PR #439)
  - **`session save <file>` & `session load <file>`**: restored encrypted provider identity export and import (AES-256-CBC bundle with PBKDF2/SHA-256). Features non-interactive password refusal/prompting, no-clobber protection, automated timestamped pre-load state backup (`~/.urnetwork.bak.<timestamp>`), same-account verification with `--allow-different-account` override, and state file chowning to the target owner. (PR #440)
  - **Hub command family (`hub init`, `link`, `unlink`, `test`, `onboard-cmd`, `show-password`, `open-port`, `update`)**: fully restored in pure Go. `hub init` sets up the hub service with password/salt validation; `hub link <url>` pairs providers with interactive CA verification and SHA-256 fingerprint pinning (TOFU with InsecureSkipVerify on initial fetch, verified against pinned CA/fingerprint) and confirm-gating on identity change; `hub test` verifies TLS chains against `hub_ca.pem` or pinned fingerprints; `hub onboard-cmd` generates URL-escaped one-liners; `hub open-port` manages firewall rules with confirm gates; `hub unlink` and `hub update` manage pairing and lifecycle. (PR #441)
  - **`self-heal [on|off|status]`**: restored CLI management for the `~/.urnetwork/proxy_self_heal` pressure-monitor marker. (PR #438)
  - **Linux `systemctl status` view**: Linux `status` command now renders live `systemctl status` (user or system unit) for systemd-managed providers, with graceful table fallback for bare processes. (PR #438)
- **Persistent proxy trim (`urnet-tools proxy trim <N>`) (PR #442)**: provider-side hard cap holding running proxies to `<N>`. Sorts all proxies by the A-F reachability grade (`score/graded/failed/tier/last_graded` across both file and URL cache sources) and sheds worst-graded proxies first (dead -> never-graded -> F -> D -> C -> B -> A), using billable traffic as a secondary tiebreaker to preserve earning proxies. Persists cap to `~/.urnetwork/proxy_trim` across restarts and reloads; clamps AIMD controller `TargetPoolSize` to prevent controller fighting; blocks over-budget additions during fetch/reload while preserving history. Supports `--preview` / `-n` / `--dry-run` and reset (`proxy trim off` or raising limit). (PR #442)
- **Persisted default provider target (`urnet-tools default`) (PR #436)**: added `default set <target>`, `default show`, and `default clear` commands to persist a preferred provider selector in `os.UserConfigDir()/urnet-tools/default`. Automatically resolves multi-provider invocations without repetitive targeting flags while logging a visible notice to stderr. Explicit flags (`--unit`, `--network`, etc.) and `--all` always take precedence. (PR #436)
- **Loopback-only diagnostics and profiling (`URNETWORK_PPROF`) (PR #423)**: opt-in diagnostics listener on loopback IP (e.g. `127.0.0.1:6060`) serving Go standard pprof profiles (`/debug/pprof/*`). Non-loopback IPs and hostnames are rejected. (PR #423)
- **Message pool metrics & categorized error tracking (PR #425, #426)**: loopback endpoints `/metrics/pool` and `/metrics/errors` exposed when `URNETWORK_PPROF` is active. Pool metrics track hits, misses, returns, active buffers, capacity, GC cycles, and per-size distribution. Error tracking captures rate-limited recent errors with truncated stack traces across transport, IP, proxy, and WebRTC layers. (PR #425, #426)
- **Adding Proxies documentation (PR #430)**: comprehensive per-OS guide covering proxy loading, formatting (`host:port` vs `host:port:user:pass`), Windows PowerShell traps (hidden `.txt.txt` extensions, quoting), and Docker host-side (`urnet-docker proxy add`) vs in-container (`--proxy_file`) usage. (PR #430)
- **urnet-docker command suite expansion & feature parity (PR #445)**: expanded host-side `urnet-docker` to full parity with `urnet-tools`. Adds first-class container lifecycle (`start`, `stop`, `restart`, `logs` with RAMLOGS `/dev/shm` streaming), authentication (`auth`, `fast-auth`, `choose-network`), runtime configuration (`set`, `report`, `self-heal`), observability (`summary`), session export/import (`session save/load`), hub management (`hub`), and proxy controls (`proxy add`, `clear`, `remove`, `refresh`, `add-source`, `remove-source`, `remove-dead`, `health`, `traffic`, `trim <N>`, `exclude`). Expands discovery to recognize upcoming `meso-miner` container naming. (PR #445)
- **Emoji and sectioned help menu styling (PR #437)**: restructured help output into clean, emoji-decorated sections: Core Commands, Session & defaults, Performance & Tuning, Proxy Management, Hub Management, Maintenance, Targeting rules, and Force options. (PR #437)
- **Windows and macOS status panel styling (PR #409)**: styled status UI rendering on Windows and macOS matching native terminal aesthetics. (PR #409)

### Changed
- **Adaptive GC governor consolidation (PR #428, #429)**: retired the separate eco runtime monitor loop and consolidated all dynamic GC tuning into a single `gcGovernor` in `resource_pressure.go` active across all profiles. The governor is the single writer to Go runtime `GOGC`, tightening GOGC below profile baseline based on the tighter of process heap fraction and host available RAM. Includes a 10s live-heap subtick to catch spikes fast. Controlled by `URNETWORK_ADAPTIVE_GC` (on by default); backs off if `GOGC` is explicitly set by operator. Pressure status reports `gc_state` and `heap_frac`. Eco profile retains static startup baseline (GOGC 50, 75% RAM GOMEMLIMIT). (PR #428, #429)
- **Universal finite memory limit (PR #427)**: guarantees a finite memory limit across every provider execution path and profile (tier 1/2 `--max-memory`, cgroup limits, host available RAM boundaries), eliminating unbounded memory paths on constrained hosts. (PR #427)
- **Flag targeting syntax (`--flag=value`) (PR #433)**: `urnet-tools` and `urnet-docker` now accept both `--flag=value` and `--flag value` across all targeting selectors (`--unit`, `--user`, `--network`, `--network-id`, `--state-dir`, `--match`). (PR #433)
- **Docker installer routing and PATH handling (PR #432)**: served standalone installer at `dl.fullbars.xyz/urnet-docker.sh` with GitHub raw fallback; automatically appends non-root install directory to `~/.bashrc` PATH; warns on unrecognized flags or extra positional arguments. (PR #432)
- **Docker build layer caching (PR #424)**: optimized Dockerfile builder stage by isolating `go.mod`/`go.sum` download into a dedicated cacheable layer and slimming the build context. (PR #424)

### Fixed
- **Proxy trim earning protection and F-tier eviction (PR #447)**: restructured proxy trim eviction hierarchy to protect active billable client traffic (`traffic > 0`) against idle proxies (`traffic == 0`). Confirmed failing F-tier nodes are evicted before untested/probationary ungraded proxies, and smaller earners shed before larger earners to preserve maximum operator revenue. (PR #447)
- **Same-user privilege rejection in journalctl, systemctl, and optimize (PR #446)**: resolved `Using the --machine= switch requires root privileges / Operation not permitted` on Linux non-root operations (`logs`, `restart`, `status`, `update`, `uninstall`). Centralized user-session dispatch in `systemctlUserArgs()` and `journalctlArgs()` to omit `-M` when targeting units owned by the current user. Decoupled `optimize` from provider discovery so host kernel sysctls can be applied on unconfigured nodes; auto-escalates via sudo when available. (PR #446)
- **Windows CI test pipe buffer deadlocks (PR #446)**: fixed 10-minute timeout hangs on Windows runners by draining `os.Pipe()` buffers concurrently across all test capture helpers. (PR #446)
- **Proxy remove data loss fix (PR #434)**: fixed a critical bug where `proxy remove` without `--all` previously forwarded an unconditional wipe; now correctly passes target addresses and `--match` patterns. `proxy add-source`, `remove-source`, and `remove-dead` now properly honor `--dry-run`. (PR #434)
- **urnet-tools reinstall recursion (PR #434)**: fixed `urnet-tools reinstall` self-recursion by delegating cleanly to `updateProvider`/latest. (PR #434)
- **Provider binary discovery on Windows and macOS (PR #435)**: fixed case-sensitive binary matching on Windows and enabled multi-path probing for `provider_beta` and `urnetwork` binaries across macOS and Windows; standardized `isPrivileged` execution seam. (PR #435)
- **Deleted binary handling on discovery and update (PR #433)**: stripped `(deleted)` suffix from `/proc/exe` discovery to prevent phantom binary paths; skipped backup staging when the running provider binary was already unlinked. (PR #433)
- **Windows installer architecture selection and uninstall (PR #408)**: corrected single per-arch asset selection on Windows; handled flat tarball extraction layout; fixed uninstaller path filter to match exact installed binary. (PR #408)
- **Connect NAT shard buffer test race (PR #443)**: fixed test-side data race in `ip_smtp_seam_test.go` by retaining pooled seam packets until asynchronous NAT shard processing completes. (PR #443)
- **Upstream monitor compact diff representation (PR #410, #431)**: replaced 60KB raw diff truncation with structured GitHub API deltas and introduced a fork-aware manifest to eliminate false-positive porting alerts. (PR #410, #431)
- **CI review workflow stability (PRs #411, #413-#417, #419, #420)**: repaired PR head SHA resolution, OAuth action triggers, and YAML indentation across review workflows before pruning non-functional triggers. (PRs #411, #413-#417, #419, #420)

### Security
- **CFAA IP security blocklist sync (PR #412)**: synchronized provider egress firewall tables with upstream feed (commit 6813e788), expanding IPv4 prefix coverage from 43,299 to 44,225 and IPv6 prefix coverage from 431 to 513. (PR #412)
- **Cross-user state and privilege isolation (PRs #439, #440, #441)**: delegated provider commands drop privileges to match target user; session save/load and hub link enforce strict file permissions (0700 state dir, 0644 trust files) and chown state assets to the unit owner; single-stdin password reader avoids TTY leakage. (PRs #439, #440, #441)

## [v3.23.0-fix.30.3] — 2026-08-19
### Added
- **Busybox-safe mktemp for in-container updates**: `urnet-tools update` now uses `mktemp -d /tmp/urnetwork-update-XXXXXX` (directory template, busybox-compatible) instead of the broken `.tar.gz` suffix template that failed with `Invalid argument` on Alpine images. One `rm -rf` cleans up. Test harness hardened with a busybox-enforcing `mktemp` stub that rejects any template not ending in `XXXXXX`. New coverage: zero-byte tarballs, partial downloads overwritten by mirror, update-pending marker lifecycle, architecture mapping, busybox stub regression guard. (PR #406)
- **Nightly self-update path hardened**: `start_nightly.sh` `func_check_update` stages the update in a busybox-safe temp dir, uses `curl -sfL` (fails on HTTP errors), cleans up on every failure path, and writes `update-pending` only after the binary swap + version write succeed. Previously it reused a shared `/tmp/urn_update`, downloaded with `curl -sL`, and set the marker before download/extraction completed; a failed update left the restart loop believing a new binary was installed. The metadata fetch is also guarded so a transient API or network failure cannot trip the script's `set -e` and kill the provider supervision loop; the check skips that attempt. The new binary is staged on the target filesystem and atomically renamed into place, and the version-file and restart-marker writes are checked so a partial install cannot falsely signal a restart.
- **Full semver docker tag on release pushes**: CI workflow preserves the full semver tag (e.g., `v3.23.0-fix.30.3`) instead of truncating to the minor segment. Operators can pull the exact release they deployed. (PR #405)

### Changed
- **Default-provider selection completed**: `urnet-tools` now detects the current OS user on Linux, Darwin, and Windows (`currentUserName` cross-platform), discovers the provider running under that user, and auto-selects it for read-only commands (`logs`, `status`, `summary`). Gated by a real privilege check: root callers never auto-default; unprivileged callers only auto-default when exactly one reachable provider belongs to them. Surfaces selection reason (e.g., `auto-selected: sole provider for user alice (pid 1234)`). Falls back to explicit `sudo <binary>` hint when an unprivileged user has `sudo` available but the target provider is owned by another account. Test seams cover privilege guard, fallback message, and cross-platform username resolution. (PR #404)

## [v3.23.0-fix.30.2] — 2026-08-18
### Added
- **Post-quantum encryption now works end to end**: the provider enables its encrypted session layer on the serving client (PR #400), and the control channel routes encrypted handshakes by generation id (PR #401). An app with post-quantum encryption turned on completes the handshake instead of stalling at the 60-second timeout. The provider stays Opportunistic, so plaintext apps are unaffected.

- **urnet-tools usage text**: the help output now lists the full command surface (performance, proxy, hub, and maintenance commands) instead of only the core commands. (PR #402)

## [v3.23.0-fix.30.1] — 2026-08-17
### Added
- **SMTP policy layer**: port 25 stays local-only; ports 465 and 587 require TLS. Owner-scoped eviction, one RST per rejected flow, and hostname-shaped EHLO/HELO arguments (PR #392).
- **CFAA IP blocklist sync**: tables updated from upstream's feed sources (PR #395).
- **Go tools fixes**: stopped-provider discovery restored, auto-update timers create/remove correctly, bare container-name targets accepted, cross-user provider discovery, and false-positive dashboard units excluded (PRs #393, #396, #399).
### Fixed
- **Smoke-test harness**: proxy refresh waits for started_at; gh API 5xx retries in the labeler (PRs #397, #398).
### Changed
- **Documentation restructure**: configuration tables, guide navigation, troubleshooting matrix (PR #394).

## [v3.23.0-fix.30] — 2026-08-16
### Added
- **urnet-docker host-side proxy commands**: `proxy add`, `clear`, `remove`, `add-source`, `remove-source`, `refresh`, and `remove-dead` now run from the host. The exec plumbing is hidden. Example: `urnet-docker proxy add ~/proxies.txt`.
- **macOS lifecycle support**: auto-start and auto-update use launchd agents. A headless fallback covers servers without a login session. Discovery uses pgrep because macOS has no /proc.
- **Runner-based functional testing**: smoke tests run real auth and real providers on free Linux runners, replacing the test droplet for tool testing.
- **Soak tests**: native and containerized providers each run a three-hour soak with a capped proxy pool, restart cycles, and client-ID reuse checks.
### Fixed
- **Windows uninstall could never delete anything**: the safety guard rejected all Windows paths. It now accepts absolute drive paths and rejects volume roots.
- **Windows auto-start/auto-update now use Task Scheduler** instead of the legacy startup-folder shortcut. Uninstall removes the scheduled tasks.
- **Windows state directory corrected**: now matches where the provider actually stores data.
- **Proxy clear worked only in the shell wrapper**: the tool now maps clear to remove-all.
- **Container wrapper supported only some proxy commands**: add-source and remove-source are now accepted.
- **Linux uninstall orphaned the auto-update timer**: the timer is now disabled on uninstall.
- **Build cache flake stalled image builds**: replaced with setup-go native cache and a retry.
### Changed
- **Docker image tag model is explicit**: `latest` means the last tagged release. `main` tracks the current code. CI tests pull `main`.
- **CI no longer false-passes**: tests verify provider authentication and fail loudly instead of swallowing errors.
## [v3.23.0-fix.29.1] — 2026-08-14

### Added

**RFC 7323 TCP timestamps, MSS negotiation, and initial-window warmup** (#380): the provider's TCP stack ports upstream perfvar's option handling. A unified option parser now reads MSS, window scale, and timestamp together, replacing the old window-scale-only parser. Timestamps negotiate from the peer's SYN and emit on every non-RST segment (SYN-ACK, data, pure ACK, FIN-ACK), backed by a monotonic clock and a reorder guard. DataPackets now clamp payload to the peer's advertised MSS (RFC 879/6691 data-only semantics, 536 floor). A new InitialWindowSize setting scales with the memory budget, is power-of-two, and clamps between 4 KiB and 128 KiB; the SYN advertises the literal unscaled window per RFC 7323, then the post-handshake ACK jumps to the warmup window. The fork keeps its existing 4 KiB/4 MiB low-RAM window profile rather than following upstream's move to 64 KiB/16 MiB. ReadBufferByteCount now accounts for the timestamp option so full IPv6 reads no longer split into a runt tail segment. Multiple independent reviews covered the port; new tests span the window-scale table (9 cases), MSS+timestamp extraction, malformed-tail parsing, SynAck layouts, timestamp bytes, PureAck TSopt, and DataPackets timestamp segmentation. Needs a fleet deploy. This is the only provider binary change in this release.

**VirusTotal scan of release binaries** (#381): release binaries are scanned before publishing with a two-tier gate. Zero to two detections pass (the known stripped-Go false-positive band), three to ten ship but are flagged for review, eleven or more block the release. The scan writes a report receipt with a per-artifact PASS/REVIEW/FAIL table and VirusTotal permalinks.

**ClamAV scan of release binaries** (#383): an EICAR self-test plus a clamscan pass over all 20 release binaries, run after the VirusTotal scan as a quota-free second opinion.

**Pre-release shakedown workflow** (#384-391): the gauntlet workflow is rebuilt and renamed to shakedown. It runs on a disposable 1 CPU/1 GB DigitalOcean droplet with guaranteed cleanup (trap plus job timeout), and covers a fresh install, auth, the Go tool, the full proxy lifecycle, URL sources against real free proxies, the admission pipeline, docker, the hub under systemd and docker, hot-restart identity, update --tag, self-update, a long observation phase with resource sampling, and clean shutdown. Tier-1 failures exit non-zero and fail the job; tag-triggered runs test the exact release being cut. The range along the way adds an apt-get update before the docker install, skips URL checks when auth failed, adds a report review step, posts the run verdict to a Discord webhook, adds a preflight connectivity gate, requires a public IPv4 before SSH, fixes the auth-check window to read the full journal, annotates Wacatac.C!ml as a confirmed false positive, and adds hub coverage for both systemd and docker. PR #391 bulletproofs the runner-to-droplet lifecycle: the test runs detached via systemd-run, the exit code survives through an atomic-rename sentinel, a deterministic gate maps 0/1/75/124 to PASS/RELEASE_BLOCKED/ENV_BLOCKER/HARNESS_CRASH, a separate 15-minute sweeper workflow destroys orphaned droplets older than 3 hours and reaps stale SSH keys, polling is bounded, the report streams each poll, a heartbeat detects a stalled script, and a concurrency group queues runs instead of cancelling. The lifecycle went through six rounds of independent review. A full run takes about 2 hours, bounded by a watchdog and job timeout.

### Fixed

**Provider panicked when HOME was unset**: the pre-release shakedown found a startup panic, "$HOME is not defined," on every invocation when the HOME environment variable was missing. This broke `--version`, one-shot commands, and the `update --tag` path in bare environments, such as a root shell with no HOME set. The client-JWT store now degrades to in-memory-only mode when HOME is unavailable; identity reuse is lost for that process, but the command still runs. The auth and proxy-config write paths now return errors instead of panicking. This fix blocked the first v3.23.0-fix.29.1 release attempt; the release was re-cut once the fix landed.

**DoH tests hung on live server lookups** (#382): TestDohQuery and TestDohCache queried live public DoH servers for a hostname that does not resolve, so the retry loop hung. A local httptest server now serves canned Google-style JSON DoH responses, and the tests fail fast instead of retrying forever.

## [v3.23.0-fix.29.0] — 2026-08-14

### Added

**Hub A-F grade surfacing** (#360): the provider's report payload now carries each proxy's grade (`score/graded/failed/tier/last_graded`, omitempty), the hub ingests it into a new `proxy_grades` store (latest-wins per node+proxy per hour, 7-day retention), and the dashboard renders a color-coded A-F **Grade** column — distinct from the existing traffic-composite **Score** column. URL-store grade timestamps are honest: a real `LastGraded` field stamped only on genuine stage-1 grades, never on liveness-only probes. Grade tiers are sanitized to exactly A-F at ingest plus HTML-escaping at both render sites (stored-XSS hardening). Needs a fleet deploy — provider binary + hub image both change.

**urnet-tools/urnet-docker tool distribution + self-update** (#362): The Go tool rewrite from #345 is now actually shippable. `release.yml` builds `cmd/urnet-tools` and `cmd/urnet-docker` for the full matrix and attaches them as release assets (`urnet-tools-<os>-<arch>` / `urnet-docker-<os>-<arch>`, bare — no `.exe` even on Windows); `Provider_Install_Linux.sh` and `Provider_Install_Mac.sh` install the Go binary (sha256-verified against the release API digest) instead of self-copying the shell script, with a legacy fallback for releases that predate the asset; docker-only users get a standalone host-side installer (`scripts/install-urnet-docker.sh`, `curl ... | sh`, digest-verified). `urnet-tools update` now also refreshes the tool binary itself; new `self-update`/`selfupdate` subcommands update only the tool (works on boxes with zero providers); `urnet-docker update` self-updates the tool. The structural check on downloaded binaries is now platform-aware (ELF/Mach-O/PE) so self-update works on macOS and Windows, not just Linux. Needs a fleet deploy for the installer change; the new assets ship with the next tagged release.

**Paid/free probe divergence + earn-skip** (#357): stage-1 table probing splits into two cadences. Paid/file proxies move to a wider stale window (6h calm / 3h hot vs the URL 3h/1h) and are skipped entirely when they show a positive billable delta within the last 15 minutes — earn-skip — with a hard 24h force-probe ceiling and never-graded proxies always probed, so fail-fast can never be starved. The first URL fetch + probe pass is deferred 20s after process start, so a crash-looping box can never re-fetch/re-probe on every restart. The grade summary's stale ratio picks its freshness window per entry source. Needs a fleet deploy — probe cadence and probe spend change on every box at redeploy time.

### Fixed

**Earn-skip dead in production** (#357): the earn tracker stored per-address earning state under `ProxyHealthSnapshot`'s formatted `proxy[N] (addr)` keys while the paid grader looked up raw addresses — keys never matched, so earn-skip never fired and every paid proxy was always probed. Keys are now normalized on ingest and lookup, the tests drive the tracker through the real snapshot API, and per-address state is pruned to the live proxy set (and cleared when the health set empties).

**Resource-leak hunt — six findings + one audit follow-up fixed** (#367, #369, #370, #371, #372, #373, #374): a full pass over the multi-client window and encryption layer closed every confirmed leak. Source-count refcount now increments once per unique (bucket, path), pruning phantom (destination, source) map entries that grew monotonically at thousands-of-proxies scale (#367). The handshake timeout watchdog cancels the epoch ctx when the timeout records a failure, freeing the parked `runHandshake` worker against silent peers (#369). `removeClient` cancels each affected update's ctx so teardown goroutines wake immediately instead of stranding on the 120s idle timer — with a follow-up supersede guard so a successor update registered after cancellation is never clobbered by the stale teardown delete (#370, #373). The PQE path derives a sane encryption IdleTimeout (max of send/receive buffer idle) instead of adopting the 0 default, arming the reap loop and eliminating zombie refs==0 sessions (#371). `SendEncryptedControl` returns its pooled buffer on both cancel-path exits instead of leaking one per teardown race (#372). `Cancel()` now unsubscribes the receive callback like `Close()`, releasing dead clients' callback chains immediately (#374). Every fix is mutation-proven and independently reviewed (Sonnet + Opus passes). Needs a fleet deploy — provider binary behavior changes.

**CI flake root causes closed** (#364, #368): the window-stats `-short` timeout is now derived from the bucket duration (was a fixed 300ms coin flip under `-race` load), and the paid-grade undecidable test pins the pass counter to a hostname-only probe block (literal-IP targets in the host table bypass the DNS-fail cache by design, so ~4.7% of passes always dialed one). CI is deterministic; test-only, no fleet deploy.

**Go-tool gauntlet — 8 bugs found + fixed by live field testing** (#376): the rewritten Go `urnet-tools`/`urnet-docker` was gauntlet-tested on a fresh droplet against the live beta network. Found and fixed: no version command (added `version`/`--version`/`-v`); `report`/`hot-restart` delegated to non-existent provider subcommands (now write `~/.urnetwork/report_url` / restart the unit, with a confirm gate + `--force` on hot-restart); systemctl argv omitted the unit name (start/stop/restart/hot-restart failed with "Too few arguments"); `summary` delegated to the wrong flat form (now the provider's nested `proxy summary`); `proxy add-source`/`remove-source` missing entirely (URL sources now manageable); `proxy refresh --force` didn't forward `--force` (warmup gate never bypassed); proxy `--help` at any position showed root help or hung (now proxy-specific help, never executes). The report_url override is written 0644 so a provider running as a different user can read it. Needs a fleet deploy — the tools ship as release assets with this release.

## [v3.23.0-fix.28.0] — 2026-08-12

### Added

**In-process per-proxy client-JWT renewal** (#356): the beta backend (and mainnet's new token format) mints 24-hour JWTs; previously each proxy's client JWT was minted once at startup and never renewed in-process, so after ~24h of uptime every proxy's token expired, all auths 401'd, and providers silently became black holes. The provider now renews each proxy's client JWT 12h before expiry (hourly retry, immediate on 401), re-signing the SAME client_id through `/network/auth-client` so server-side reputation is preserved; a process-wide mutex + shared rate limiter prevent API stampedes; a no-op on backends still issuing long-lived tokens.

**EncryptionMode tri-state port (scope 2)** (#350): Off/Opportunistic/Required mode with fail-closed gates; bounded per-peer TLS establishment (60s handshake timeout default, was unbounded) (#353).

**urnet-docker exec flag forwarding** (#349, #352): a `--` separator forwards inner flags verbatim; unknown leading flags error instead of being silently dropped; the ramlogs hint resolves the real container name; `urnet-docker logs` follows the right provider.

### Fixed

**window-stats test flake under -short** (#354): deterministic bucket span.

## [v3.23.0-fix.27.0] — 2026-08-09

### Added

**A-F proxy quality tiers + best-overall cache eviction** (#343): every URL-source proxy that survives the stage-1 gate is assigned a letter grade (A >= 0.9, B >= 0.8, C >= 0.7, D >= 0.6, F < 0.6); all sources' candidates pool into a single best-first admission funnel up to the cap; the cache evicts lowest-grade entries when full; the fetch cycle probes only new addresses while the reaper's stale sweep refreshes cached grades.

**Read-only grading for paid/file-list proxies** (#344): a background sweep grades every non-URL proxy the box serves with the same stage-1 table probe on the same 1-3h stale cadence, persisting Score/Graded/Failed/LastGraded into `proxy.state`. Read-only by construction — grades never gate admission, evict, or feed give-up/cleanup.

**Periodic A-F grade summary + grades.log history** (#346): every 5 minutes (configurable via `proxy_grades.json interval_sec`) the provider logs a running tier snapshot — per-source A-F breakdown, changes vs the previous round, median/p95/min score stats, next-probe countdown — and per-proxy tier changes emit delta lines into the important buffer and a durable per-day history at `~/.urnetwork/grades/` (retention default 7 days).

**Provider-aware `urnet-tools` rewritten in Go** (#345): the fleet ops tool is now a single Go codebase (`urnet-tools` for process/systemd, `urnet-docker` for containers) that discovers real running providers, identifies each by its JWT network identity, refuses ambiguous targets with an inventory table, and gates destructive ops behind a confirm prompt. All 25 legacy subcommands dispatch with verified parity.

### Breaking Changes

- **`urnet-tools` is now a Go binary** (#345): drop-in at the same path; operators on multi-provider boxes must now specify a target (`--unit` / `--user` / `--network` / `--network-id` / `--state-dir`) — the tool refuses to guess.

### Added

**A-F letter-grade proxy quality tiers** (#343): Every URL-source proxy that survives the stage-1 gate is assigned a letter grade (A >= 0.9, B >= 0.8, C >= 0.7, D >= 0.6, F < 0.6). Best-overall cache eviction keeps the highest-tier proxies when the cache is full; all sources' candidates pool into a single A-to-F admission funnel (best-first up to the cap); the fetch cycle probes only new addresses while the reaper's stale sweep refreshes cached grades; a per-cycle A-F grade breakdown is logged. Cross-source duplicates are probed once per cycle; the eviction tie-break uses the grade score. Seven review passes (two CodeRabbit rounds plus independent passes) closed the fetch-logging phantom lines, cross-source duplicate probing, reaper-refresh herd, and eviction-tie-break gaps. Needs a fleet deploy.

**Read-only grading for paid/file-list proxies** (#344): Proxies from `--proxy_file` / the internal config bypass the URL admission gate by construction and were previously invisible to the quality system. A background sweep now grades every non-URL proxy the box serves with the same stage-1 table probe on the same 1-3h stale cadence, persisting Score/Graded/Failed/LastGraded into `proxy.state` (omitempty — same field shape as the URL store). Read-only by construction: only the grade fields are written; admission, eviction, give-up, and cleanup never read them, so a graded F keeps serving exactly as it did before. `proxy_probe.json enabled=false` skips the sweep entirely. Needs a fleet deploy.

### Changed

**Provider-aware `urnet-tools` rewritten in Go** (#345): The fleet ops tool is now a single Go codebase (`urnet-tools` for process/systemd, `urnet-docker` for containers) instead of the ~4000-line POSIX shell script plus a separate PowerShell variant. Discovers actual running providers (process scan + systemd units), identifies each by its JWT network identity, refuses ambiguous targets with an inventory table, and gates destructive ops behind a confirm prompt (`-f` for machines, never for provider selection). All 25 legacy subcommands dispatch with verified parity. Update is interactive-first with mandatory SHA-256 digest verification; the staging dir is a private per-update `MkdirTemp`; the hub install sanity-checks ELF magic instead of executing the downloaded binary; `optimize` is platform-aware (Linux ephemeral-port pool + TIME_WAIT sysctls, Windows netsh/reg equivalents). **Breaking for multi-provider boxes**: the tool now refuses to guess — scripts must specify `--unit`/`--user`/`--network`/`--network-id`/`--state-dir` when the box is ambiguous. Needs a fleet deploy.

## [v3.23.0-fix.26.8] — 2026-08-09

### Added

**Stage-1 table-probe quality gate for URL-source proxy admission** (#342): A URL-source proxy only had to survive stage-0 (a SOCKS5 greeting plus an API `CONNECT`) to be admitted, which proves the proxy is alive but not that it can actually reach the destinations providers need to reach. Every surviving proxy is now dialed at `:443` against a sampled block of the backend's ~127 health hosts (default 12 per pass, 4s per-target timeout), and only proxies scoring `>= pass_bar` (default 0.6, with a 0.9 "preferred" tier) go on to the auth queue. Design follows upstream `ip_remote_multi_client_probe.go`: positive evidence only (a SynAck proves the proxy's own upstream dial; silence never convicts), resolution outside the probed channel (the box's own DNS, so a proxy with broken DNS never fails a TCP probe), deterministic disjoint-block rotation, and a viability abort so an aborted pass is always a decided verdict. A grade persists only for DECIDABLE passes (quorum of the sample answered, context not cancelled) — an empty, cancelled, or resolver-gutted pass leaves the prior grade untouched, so the box's own DNS can never convict a proxy. RFC 1929 auth (`host:port:user:pass`) now carries through both probe stages so credentialed, usually paid, URL entries are graded on the same footing as free ones. Proxies graded below the bar never spawn, and the auth gate reports them distinctly from proxies that are simply dead. A kill switch (`~/.urnetwork/proxy_probe.json` with `{"enabled": false}`) restores pre-feature behavior end-to-end; `sample_width`/`timeout_ms`/`pass_bar`/`preferred_bar`/`enabled` are all runtime-tunable. Score/Graded/Failed now persist in `proxy_url.json` cache entries, matching the backend's own data model. Two rounds of CodeRabbit review plus an independent Opus 5 pass closed a kill-switch accounting bug, an inert regression test (now mutation-verified), a cache-growth bound, and credentialed-proxy admission handling. Needs a fleet deploy — this changes provider binary behavior and introduces a new operator-facing config file.

### Fixed

**TTL fix for the inert reorder dialer** (#340): The reorder technique alternates a connection's socket TTL between 0 and its native value to force retransmits and out-of-order arrival at the TLS ClientHello. `IP_TTL` only accepts 1-255; Linux rejects 0 with `EINVAL`, and `SetSocketTtl` discarded that error, so on Linux the TTL never moved and the reorder/fragment+reorder dialers delivered plain fragmentation while reporting themselves as reorder dialers. Every fleet node runs Linux, so the technique has been inert in production for the fork's entire life. The low TTL is now set to 1 (in range, still dropped at the first L3 hop, the loss the technique needs), and `SetSocketTtl`'s error is now returned so a future out-of-range value fails loudly instead of silently. Two previously-vacuous test assertions are now real; 8 tests ported from upstream; 34 resilient tests pass, race clean. Activates a mechanism that has cost nothing on Linux for the fork's whole life and now costs something real — deliberately dropped segments in the ClientHello flight, quantified upstream at 12 dropped blocks of 24 on the reorder-only path. Needs a fleet deploy; worth staging on one node before rolling fleet-wide.

### CI

**Fixed truncated AI summaries, bound model calls, made the portability verdict fork-aware** (#341): Tier-1 summaries were piped through `tail -1`, keeping only the final chunk of the model's streamed JSON output — measured at 6.6% retention (143 of 2153 characters) on a representative run, so every summary that shipped was cut down to whatever fragment happened to land in the last chunk. The accept guard that was supposed to catch bad summaries couldn't distinguish a real summary from a fragment; it now requires at least 400 characters and a parseable verdict tag, applied at 12 sites. A wedged model call could hang the job for up to 6 hours with nothing timing it out; all four call sites are now wrapped in `timeout 120`. The portability rubric was a closed allowlist with no way to say "the fork shares this code"; `[MUST PORT]` now has to lead with a shared-code citation, and `[NO ACTION]` has to give a positive reason instead of defaulting to it. The truncation, guard, and timeout fixes are deterministic and verifiably correct; the rubric fix is a prompt change, measured at improving one diff's verdict accuracy from 2-of-4 to 5-of-5 correct on a single test case, and is deliberately biased toward false positives (flagging something as portable when it isn't) rather than false negatives. No deploy implications — this only touches the CI monitoring pipeline, not the provider binary.

## [v3.23.0-fix.26.7] — 2026-08-06

### Fixed

**Resilient TLS leaked fds, stranded the socket TTL, and could corrupt a stream** (#339): Both TCP reorder branches in `net_resilient.go` acquired a descriptor via `tcpConn.File()` and never closed it, so every failed write leaked one. The socket TTL those branches lower to force retransmits was restored only on the success path, leaving a failed connection at the lowered value for the rest of its life. A mid-fragment write failure returned `0, err` while the buffer still held the full record and earlier fragments were already on the wire, so a resend re-entered `Write`, re-fragmented from the start, and duplicated bytes into the TLS stream; `Off()` separately discarded any partially buffered record instead of draining it. The TTL is now read and restored through `SyscallConn` rather than a dup'd descriptor (no fd to leak at all), each restore is scoped to the branch that lowered it, an indeterminate write drops the buffer and disables the layer so a retry goes direct, `Off()` drains first, and the extender connection is closed on failures after the mode switch. Carries upstream `connect`'s fail-closed resilient TLS implementation into the fork. 1,138 lines of new tests including an fd-growth assertion over repeated failed writes.

**A canceled dial is no longer counted as a backend failure** (#332): Both auth sites counted every `connect()` error as a backend failure, including context cancellation from this process's own teardown. Closing a multi-client window cancels many transports mid-dial at once, and that burst tripped the degraded threshold with fresh timestamps, so the next session started already gated and skipped its first `CreateContract` per sequence. This fork keeps the window-expansion gate upstream removed, so a teardown-manufactured outage also blocked the next window from expanding. `RecordProxyAuthFailure` sat on the same error, marking healthy proxies as auth-failed and feeding them to the dead-proxy reaper. Both now sit behind a `ctx.Err()` carve-out. The open-coded bookkeeping is replaced with `noteBackendFailure`/`noteBackendSuccess` under a mutex, which also fixes two latent defects: the timestamp and counter were separate stores, so a concurrent success landing between them left a positive count with a zero timestamp that reads as healthy; and an aged-out failure streak was extended rather than discarded, so one new failure could read as a full outage on the strength of two events an hour old. Ports the review fixes from urnetwork/connect#192.

**Contract metrics: unbounded retention, corrupt windows, and a 160-minute "24h"** (#328): `provider/contract_metrics.go` had no test coverage and three compounding defects. Every proxy index kept a ~15.4 KB bucket ring forever with nothing to free it, and indices are monotonic per unique address, so churn-heavy boxes grew without bound. The ring advanced one slot per epoch change regardless of gap size, so an idle proxy's stale counts read as recent. And the `24h:` status row covered 960 × 10s, clamped, which is 160 minutes. Now: `retire()` on proxy teardown nils the rings while keeping the registry entry and lifetime atomics (deleting would zero a returning proxy's totals and make a proven-good proxy a reaper candidate) and invokes the previously discarded `AddContractStatusCallback` unsubscribe; buckets carry their own epoch so `window()` stops at the first out-of-range bucket; and two rings (fine 10s × 420, coarse 10min × 144) make the 24h row truthful while cutting per-live-proxy footprint from 15.4 KB to 6.7 KB.

**Hub rollup test flake** (direct to main): the hourly-rollup tests used timestamps that could straddle an epoch-hour boundary and failed at the top of the hour. Pinned mid-hour.

**Root package dependency surface reduced** (#315): `sn_deps.go` deleted. The file was four blank imports of `urfoundation/sn` packages whose own comment said to remove them once real callers existed — `provider/sn.go` now imports all four directly. While it lived, it forced the go-ethereum/cloud-SDK tree into the root `connect` library package: every consumer (extender, connectctl, bindings) compiled and linked the entire Ethereum + AWS/Azure + ZK toolchain. After deletion the root package drops from 471 to 370 transitive dependencies, and `go mod why go-ethereum` routes via `provider` instead of `connect`; library consumers no longer pay for what only the provider binary uses.

**`connecting` guard missing from two of three degraded predicates** (#316): `IsDegraded()` had the guard, `DegradedProxies()` and `ProxyHealthByAddress()` did not. `RegisterProxy` reuses the existing health struct on respawn, setting `connecting = true` without resetting the predecessor's `everUp`/`downSince`, so a proxy that was simply reconnecting read as a degraded tier — and the URL-source reaper's `isLive` check could demote or evict it mid-respawn. All three predicates now agree on the guard, and the dead `total`/`bwCount` counters in `ProxyHealthSnapshot()` were removed.

**Stale `connecting` state now bounded at one pulse cycle** (#320, #322): `connecting` is cleared only by `markProxyUp`/`markProxyDown`, neither of which fires on a failed dial, so a proxy that respawned and never reconnected reported `"connecting"` indefinitely. `RegisterProxy` now stamps `connectingSince`, and past the bound a previously connected proxy falls back to the degraded tier (a never-connected one to `dead`), so a hung respawn reads differently from a fresh one. The bound is 65 minutes, one hourly retry pulse plus margin, explicitly coupled to the provider's `deadConfirmDelay` and the ~1h staging window the docs promise operators — a never-connected proxy only reads as `dead` after a full pulse cycle, not during normal deployment ramp. The heartbeat report and snapshot now also evaluate the fresh `connecting` state before the inherited `everUp` (as `ProxyHealthByAddress()` already did), so a previously connected proxy mid-respawn no longer counts as degraded or dead while its new connection attempt is running. This also switched on a latently dead path: `NewlyDead` previously could never fire for never-up proxies (its `!connecting` clause was never false), and now logs one `DEAD` row to `proxy_health.log` per proxy that genuinely never connected within a pulse cycle; nothing alerts on that row.

**Status server timeouts** (#317): The provider's status HTTP server had no timeouts; a dribbled-header client could hold connections open indefinitely on the exposed port. `ReadHeaderTimeout: 10s` and `IdleTimeout: 120s` now match the hub's configuration, with `WriteTimeout` deliberately unset so the SSE stream is not killed.

**`hub-join` client hardening** (#317): Both PAKE join round-trips used `http.DefaultClient` — no timeout, no context — so a blackholed hub wedged the CLI forever with no output. They now share a 30s-timeout client with contexts, so Ctrl-C aborts a wedged join and a hung hub fails cleanly; the discarded KE2 response decode error is now checked and reported. A same-night hotfix (#321) repaired the test call sites after the PAKE signature churn.

**`go vet ./...` fully clean** (#318): 12 unreachable `return` statements after `panic(err)` removed from `connectctl/main.go` (connectctl is a developer CLI where panicking is intended; the panic calls themselves are unchanged). Vet now reports zero findings repo-wide, the first time in the fork's history, so genuinely new findings can no longer hide in the noise.

### Performance

**Hot-path verbose logging no longer allocates** (#329): The provider ships with `-v=0`, but an unguarded `V(n).Infof()` still constructs and heap-boxes its arguments on every call. Measured against the glog-backed logger at a disabled level, the per-inbound-message site in `Client.run` cost 128 B and 5 allocations per message; the per-packet sites in `ip.go` cost 32 B and 1 allocation. A central fix in `log.go` is impossible, since arguments escape at the call site and `Verbose` is an interface, so the only remedy is per-call-site guards. 35 Tier-1 sites now carry inline `if v := log.V(n); v.Enabled()` blocks (17 in `ip.go`, 16 in `transfer.go`, 2 in `ip_remote_multi_client.go`) and benchmark at 0 B, 0 allocations. Tier-2 per-connection sites were deliberately left alone. No log level, message text, or format string changed; output is byte-identical at any verbosity.

**Capped multiplicative resend backoff** (#331): The fork's resend path backed off only while `isBackendDegraded()` and shifted uncapped as `ScaledRtt() << min(sendCount, 6)`, reaching 64s at `sendCount=6` with a 1s RTT despite a defined-but-ignored `MaxResendInterval` of 8s. Adopts upstream's formula, which backs off on every repeated resend rather than only during outages, caps at `MaxResendInterval`, and offsets from the first resend so the first transmission stays at plain `ScaledRtt()`. The unconditional form matters when acks are delayed by queueing rather than lost: a flat timeout re-sends the whole in-flight window each interval, and the duplicates feed the congestion that delayed the acks. Extracted into a pure `resendBackoff()` helper so the formula is unit-testable; `isBackendDegraded()` and its other gating points are untouched. This is a backport, not a port; the fork's version would be a regression upstream.

### Documentation

**Contract docstrings across the transfer stack** (#333, #334, #335, #336, #338): Roughly 400 lines documenting invariants that were previously only discoverable by reading the implementation. Covers the transfer data plane (client, send sequence, receive sequence), the contract manager lifecycle, queue and provide-key contracts, the route manager, multi-route selector and transport weights, the RTT window, stream manager and control sync contracts, and the net/io message pool, dialing and framing contracts. No behavior change. The CodeRabbit review of #333 is what surfaced the three `net_resilient.go` defects fixed in #339.

**`LOG_REFERENCE` refresh** (#327): Documents the pulse `connecting` field, hub bootstrap lines, and `proxy_health.log` rows.

### CI

**PR auto-labeling** (#326, #337): Every PR is labeled along two axes, area from changed paths via `actions/labeler`, and type from the conventional-commit prefix already used in PR titles, plus `upstream-port` when the title mentions upstream. Porting from `urnetwork/connect` is a recurring category in this fork with no way to filter for it before now. `needs-fleet-deploy` and `security` remain manual because they are judgement calls not derivable from a diff. #337 orders the type labeler after the area labeler to close a race where the two could overwrite each other. The workflow triggers on `pull_request` rather than `pull_request_target`, so the write-scoped token is never exposed to an untrusted head ref, and the PR title reaches the script through `env:` rather than `${{ }}` interpolation, so an attacker-controlled title cannot be spliced into the shell.

**gofmt sweep and gate** (#324): 29 drifted files formatted, pure alignment across var blocks, struct literals and spacing, 92 insertions and 94 deletions with no semantic change. A new `Check gofmt` step in `test-and-lint` fails the build if `gofmt -l .` prints anything, so formatting cannot silently drift back.

**Verbose-log gate blind spots closed** (#330): The gate protecting #329 had two holes. A format string shared between a guarded site and an unguarded allowlisted site meant un-guarding the guarded one would pass CI silently; the gate now enforces disjointness between the allowlist and the guarded sites, making the whole class self-policing. And the extractor's `(?m)^[^/]*` matched across newlines, mis-attributing lines and leaving 15 sanctioned formats unchecked entirely, so the allowlist held 41 entries against a true 55. Both fixed, with the gate watched in the passing state and both failing states.
## [v3.23.0-fix.26.6] — 2026-08-03

### Fixed

**Fragmented IPv4 packets dropped in `parseIpv4`** (#311): A non-first fragment has no transport header and a first fragment has a truncated payload; both were previously misparsed as if a transport header were present, reading garbage bytes as ports/flags. Any packet with the MF bit set or a non-zero fragment offset is now rejected before transport parsing. DF-only and unfragmented packets are unaffected. Ported from upstream `e05ecee0`.

**SCTP/WebRTC reliability tuning** (#312): `ReceiveMtu` corrected from 4 KiB to 1500 (it's a per-packet demux buffer, not the SCTP receive window); `SctpCwndCAStep` set to 4 MTUs for faster recovery from independent loss on higher-latency paths; new lazy SCTP progress watchdog tears down blackholed associations where ICE consent stays healthy but the data plane is dead. Ported from upstream `aee94774` (settings only). No pion dependency bump needed (`SetSCTPCwndCAStep` verified at vendored v4.2.15).

**`SecurityPolicyStatsCollector` destination cardinality bound** (#314): `resultDestinationCounts` was unbounded — every unique (protocol, ip, port) tuple got a permanent map entry on long-running providers. Now capped at 1024 destinations per result with the final slot as an overflow bucket ("other destinations"); unrecognized result values share one unknown-result bucket; zero-count updates ignored. Ported from upstream `45357960`.

### Added

**`sender_generation_id` proto field** (#313): Added to `ExchangeSignals` to disambiguate a delayed initial `WaitingForSdpOffer` from a newly restarted passive association. Inert until the peer-connection generation-reset logic lands; additive and wire-compatible with peers that don't set it. Ported from upstream `45357960` (field only).

**Proto source drift repaired** (#313): Commit `ccada52` (Jul 11) regenerated `transfer.pb.go`/`frame.pb.go` from a different upstream `.proto` without landing matching source changes; a `make build` regen would have silently deleted `NetworkPeer`, `NetworkPeersReset`, `NetworkPeersUpdate`, and the `TransferNetworkPeers*` enum values (all live, used by `transfer_peer_manager.go`). Definitions reconstructed from the shipping generated code and restored to the `.proto` sources; `protocol/` `make build` is safe to run again.

### Out of scope (deferred)

- ICMP echo path (upstream `e05ecee0`): client-facing, provider relays TCP via SOCKS.
- Android/cellular P2P (`759a5a7d`, `aee94774` Android bits): mobile-gated; fork lacks `ProviderStreamPolicy`/`DegradedMode` prerequisites.
- Lifecycle/budget overhaul (`45357960` remainder, `fe8dee32` full perf split): needs a dedicated diff session against the fork's divergent `message_pool.go`/`memory_budget.go`.

## [v3.23.0-fix.26.5] — 2026-08-02

### Added

**`urnet-tools idle-update`** (#301): Waits for billable traffic to drop below a threshold (default 5 KiB/s, `--threshold`) and stay there for a sustained window (default 5 min, `--window`) — verified with a second, tighter polling pass — before applying a pending provider update, instead of updating immediately and cutting off active sessions. `--window 0` updates immediately. Fails closed if `billable_rate` isn't available yet, and rejects `--threshold`/`--window`/rate values outside Bash's signed-int64 range.

**Cloudflare Worker sources versioned in-repo** (#304): `dl`, `dl-fullbars`, `geo`, and `provider-redirect` — previously dashboard-only or partially untracked — now live under `workers/` with their `wrangler.jsonc` configs and a `workers/README.md`. Deploys remain manual (`wrangler deploy`); nothing is wired into CI.

**`URNETWORK_HUB_TRUSTED_PROXIES`** (#302): New hub env var. `X-Forwarded-For`/`X-Real-IP` are now only honored from configured trusted proxy IPs/CIDRs — previously trusted unconditionally from any client, letting an attacker spoof their apparent IP and evade PAKE join rate-limiting entirely. Without this env var set, a hub behind a reverse proxy now sees the proxy's own IP for every request (collapsing rate-limiting into one shared bucket) instead of trusting an unverified header — set it to the proxy's address to restore correct per-client behavior.

**Upstream a2b144c port** (#298): `WindowType`/`OverrideAllowDirect`/PQE/peer-identity support ported from upstream `urnetwork/connect`.

**Tiered setup guides** (#297): Beginner/intermediate/advanced installation documentation.

### Fixed

**`proxy.state` ghost-entry accumulation** (#305): `ProxyReloader.reload()` in `proxy_reload.go` only pruned `proxy.state` for addresses that were both currently running and no longer desired. A dead/offline proxy's goroutine has usually already exited by the time it's removed (e.g. via `proxy remove-dead`), so it was never in the "running" set and its state entry was never deleted — accumulating forever and getting re-reported as removable on every subsequent `remove-dead` run. Confirmed on a production node: 722 proxies correctly removed from config/live fleet, but `proxy.state` retained 857 entries, 711 of which existed nowhere else. `reload()` now reconciles `proxy.state` against the full desired set (config/file + URL cache) instead. Guards against a related edge case: if `proxy_url.json` fails to read mid-cycle, the prune pass is skipped rather than deleting state for still-desired URL proxies over a transient error.

**Pooled-buffer leaks on backpressure/error** (#303): `tcpSend` could double-return a pooled packet on certain nil-sequence paths in `ip.go`. UDP backpressure drops and RST-buffer sharing are now leak-free under load; GCM seal count is capped per key.

**Node-bound hub credentials** (#302): v2 node credentials are now bound to their owning node — a valid credential for one node can no longer act on another node's data via `/api/report`, `/api/heartbeat`, or `/api/nodes/remove`. `onboard.sh`'s Host header is validated before being interpolated into the generated install script.

**Docker in-place update process handling** (#299): The update path now kills the correct process and respawns it properly.

**Cloudflare Worker hardening** (#304): `dl-fullbars`'s GitHub proxy now allowlists outbound headers instead of forwarding everything from the client; the `curl | sh` install dispatcher fails the install if the script download fails instead of silently running an empty script; `geo` worker's RTT fields use explicit null checks and the response is marked `Cache-Control: no-store`.

**Ramlog redirect scoped to `provide`/`auth-provide`** (#306): `URNETWORK_RAMLOGS=1` redirected stdout/stderr into `/dev/shm/urnetwork.log` for every invocation of the binary, not just the long-running `provide` process — one-shot CLI subcommands run via `docker exec` (`proxy remove-dead --preview`, `proxy summary`, etc.) produced no visible output at all. Found while validating the `proxy.state` fix on a live test container. Now scoped to `provide`/`auth-provide` only.

**Hourly reload reconciler** (#309): `reload()` in `provider/proxy_reload.go` only ran on an explicit trigger (add-source, remove-dead, proxy refresh, URL fetch merge, reaper change). A mass-failure event could leave still-desired proxies stuck out of the running set with no future trigger to bring them back. Confirmed on a production node via `proxy_health.log`: a mass degrade event mostly self-recovered within an hour, but a persistent subset (~3300 proxies) sat idle for ~22 hours until an unrelated `add-source` call forced a reload. New `runReloadReconciler` fires a reload trigger every hour unconditionally as a safety net — cheap no-op when nothing is actually wrong, not gated behind `URNETWORK_SELF_HEAL`.

## [v3.23.0-fix.26.4] — 2026-07-18

### Added

**Degraded-proxy reaper** (#293): Background reaper runs every 3 minutes during sustained backend outages, ranks degraded proxies by lifetime contribution (traffic + contracts won), and cancels the worst-contributing half every cycle — while always keeping at least half alive so the fleet can detect recovery immediately. `direct`/native mode is permanently exempt. Re-verifies a proxy is still actually degraded immediately before cancelling it, since scoring/sorting thousands of candidates takes real time and the target could have reconnected (or been replaced by hot-reload) in that window.

**GOMEMLIMIT for turbo profiles** (#293): `turbo-v4`/`turbo-v8` now set a memory ceiling (80% of available RAM) when the operator hasn't set `--max-memory`/`GOMEMLIMIT` explicitly — previously `GOGC=200` with no ceiling at all, so nothing capped growth during an outage. Matches the safety net `eco` mode already had.

**`connect.IsDegraded(address)`**: New exported health check used by the reaper's stale-decision recheck; also usable standalone.

### Fixed

**TOCTOU tmpfile vulnerability** (#292): Provider update downloads now use `mktemp`-generated unpredictable paths instead of a hardcoded `/tmp/urnetwork-update.tar.gz`, closing a symlink-race (CWE-377) that could let a local user redirect the extraction to overwrite an arbitrary file. Provider binary installation is now staged and atomically replaced only on full success, with cleanup on any failure path.

**Download reliability** (#291): Provider updates route through `dl.fullbars.xyz` first with automatic GitHub fallback, plus two follow-up fixes in the same window — `curl` now fails on HTTP error responses (a missing `-f` flag meant the GitHub fallback never actually triggered on a bad primary response), and the Windows primary/mirror URL selection logic was corrected. Added `-y`/`-f` flags to skip the interactive confirmation on restart.

**Dashboard contract feed** (#294): Fixed a copy-paste bug where the "Recent Contracts" dashboard feed matched `"[contract] acquired"` twice instead of also matching `"[contract] denied"` — every contract denial was silently invisible in the dashboard. Removed a dead, never-displayed `activeProxies` capture left over from an unfinished feature.

**BusyBox httpd docroot**: Restricted to `/app/www` via symlink across all Docker startup scripts, closing unauthenticated access to the full `/app/` directory on port 8080.

**CI flake** (#290): Fixed a test still using a hardcoded 45s deadline that PR #286 had bumped everywhere else.

**JWT NetworkId claim key** (#295): `ParseByJwtUnverified` in `jwt.go` previously read `claims["network_name"]` for both `NetworkName` and `NetworkId` (copy-paste bug). `NetworkId` now correctly reads `claims["network_id"]`. 3 new tests cover valid, missing, and malformed JWT claims.

**authBytes message-pool leak** (#295): `runH3` in `transport.go` was missing the `defer MessagePoolReturn(authBytes)` that `runH1` has, leaking one pool buffer per H3 auth handshake.

**logThrottle consolidation** (#296): Replaced 6 hand-rolled atomic rate-limiters in `transfer.go` with 3 `logThrottle` instances, removing ~50 lines of duplicated `CompareAndSwap`/`Swap` boilerplate. All three call sites (`[c]ping`, `[c]ping err`, `[r]drop`) behave identically.

**Division-by-zero guard** (#296): `contractByteCount()` in `transfer_contract_manager.go` now guards against `ContractTransferByteSeqScale=0` (bad profile override), returning `max(StandardContractTransferByteCount, minByteCount)` instead of panicking.

**Explicit GOGC=100 for tier3** (#296): `applyTier3` in `tuning.go` now calls `debug.SetGCPercent(100)` to match the other three tiers, which already set it explicitly. No behavioral change (100 is Go's default).

**SequencePeerAudit error logging** (#296): `SequencePeerAudit.Complete()` no longer silently swallows `SendControl` errors — the empty `func(...){}` callback was replaced with an `Errorf` that logs the error. Test confirms the log message is emitted without panicking.

**.gitignore hardening** (#296): Added `hub/hub_bin`, `hub.db`, and `prs.json` to prevent accidental commits of build artifacts and local state.

### Known gaps not yet in this release

No open gaps currently tracked for the next release.

---

## [v3.23.0-fix.26.3] — 2026-07-16

### Added

**Hub CA cert auto-bootstrap** (#281): On startup, `hub init` now checks `URNETWORK_HUB_TOKEN`, `URNETWORK_HUB_TOKEN_FILE`, and `URNETWORK_HUB_TOKEN_STDIN` for a hub token. If present, it fetches the CA cert from `$HUB/ca-cert?token=...` using the token before doing anything else.

**PAKE-based hub join** (`hub -hub-join <url>`): New command that runs the OPAQUE handshake against a hub's join endpoints, reads password from stdin, and saves a per-node credential to `~/.urnetwork/hub.credential`. The credential is accepted by `requireAuth` alongside `URNETWORK_HUB_TOKEN`. Credentials are stored hashed (SHA-256), revoked on `/api/nodes/remove`, and re-registration follows `hub.password` rotation. Pending handshakes expire after 2 minutes to bound server memory. The CLI runs the same tested OPAQUE helpers as the unit test suite rather than a separate implementation.

**Auto Tier 4 Extreme** (#280): On hosts with >= 8 GiB RAM, the provider now auto-selects the Tier 4 (extreme) performance profile matching turbo-v8 settings. Manual `tier set 4` overrides remain.

**Docker-backed hub install/update** (#278): `urnet-tools hub install` and `hub update` on macOS and Windows now deploy the hub via Docker (`docker pull`/`run` against `ghcr.io/full-bars/urnetwork-3.23-fix-hub`). Linux supports `--docker` opt-in. All platforms share the same `urnetwork-hub` container name and `urnetwork-hubdata` named volume.

**HTTP Basic Auth for hub dashboard** (#282): The hub dashboard and read-only API endpoints now accept HTTP Basic Auth via `URNETWORK_HUB_DASHBOARD_PASS`. Separate from `URNETWORK_HUB_TOKEN` (used for write endpoints). Unset = unauthenticated.

**Persisted custom network selection** (#288): New `provider choose_network <api_url> <connect_url>` / `provider choose_network --reset` commands let operators running their own API/connect backend save it to `~/.urnetwork/network.json` instead of repeating `--api_url`/`--connect_url` on every invocation. Resolution order: flag > saved config > hardcoded default. Docker: `UR_API_URL`/`UR_CONNECT_URL` env vars (must be set together), also reachable via `urnet-tools choose_network` (Linux/Docker exec and Windows). Ported from `urfoundation/sn` PR #1.

### Fixed

**CA cert live reload** (#279): The hub now watches `hub_ca.pem` via file poll and reloads the CA certificate on change without restarting. Allows CA cert rotation on live hubs.

**Hot-restart warning fix** (#277): `urnet-tools restart` no longer always shows "cold restart required" — it now reflects actual hot-restart status. Deduped `hotRestartEnabled()` check into a cross-platform helper. Worker download fallback ported from Linux to macOS (`Provider_Install_Mac.sh`) and Windows (`urnet-tools.ps1`) so all three platforms have GitHub rate-limit resilience for binary downloads.

**`--tag` not honored on hub update** (#277): When a persisted config had a tag and `--tag` was passed, the persisted tag took precedence. Fixed so `--tag` always wins.

**Docker hub update pointed at wrong image** (#277): `hub update` was pulling the provider image instead of the hub image. Fixed to resolve the correct `-hub` image.

**Go vet fix** (#277): Escaped `%` in printf-style comment.

### Known remaining

- **Fingerprint pinning (`hub.pin`)**: Deprecated. To be removed in the next release.

---

## [v3.23.0-fix.26.2] — 2026-07-14

Release notes: `releases/v3.23.0-fix.26.2.md`

### Added

**Self-Healing Proxy Resource Management** (#259): Two-layer system — always-on fixes (default `proxy_url_max=500`, cleanup scope `"url"`, faster dead give-up, stale re-probe) plus opt-in closed-loop pressure system (`URNETWORK_SELF_HEAL=1` / `urnet-tools self-heal on`). AIMD pool controller grows under calm, sheds worst-first under pressure. Off by default.

**Hub Off/Set live reload** (#276): All four hub commands (`link`/`unlink`/`set`/`off`) now write the same override file the provider polls every report tick — `hub set`/`off` no longer require a restart.

**Subnet Integration Prep (Phases 1–2)** (#272): Pins `urfoundation/sn` crypto/chain packages; backports upstream `Sn*Sync` API methods. Inert until CLI wiring lands.

### Fixed

**ProbeOK Lost on Cache Merge** (#274): Fixed `mergeProxyURLEntries` discarding API-reachability results before caching, letting the reaper blacklist proven-live proxies.

**go-ethereum Dependency Bump** (#275): `github.com/ethereum/go-ethereum` v1.16.7 → v1.17.4, clearing 5 Dependabot alerts.

**Installer Links** (#271): Replaced `raw.githubusercontent.com` installer links with `dl.fullbars.xyz` shortcuts.

---

## [v3.23.0-fix.26.1] — 2026-07-13

Release notes: `releases/v3.23.0-fix.26.1.md`

### Added

**Docker: In-Place Updates** (#255): `urnet-tools update` inside the Docker container allows in-place binary replacements without pulling a new image.

**Official `dl.fullbars.xyz` URLs** (#258): All installation scripts and docs updated to use the new shortened domain.

**Go 1.26 Toolchain & Dependencies** (#267): Compiler bumped from 1.25.x to 1.26.4; core deps bumped (`pion/webrtc`, `quic-go`, `golang.org/x/*`).

**Standardized Repository Templates** (#268, #269): Structured PR and Release templates for consistent technical documentation.

### Fixed

**Upstream Infrastructure Port** (#261): Ported upstream commits `ee7a476` + `83dc999` — Egress interfaces, Memory Budgets, Contract Stats, Peer Management, `ip_assoc.go`.

**Peer API Refactor & Pause Fix** (#262): Ported upstream Peer API changes — `ReceiveFunction` type change and pause behavior fix.

**Upstream 532ee20c Fixes** (#265): Mode election fix, hot-spin CPU fix, connection eviction fix, `MonitorValue` constructs.

**Core Stability & Leak Cleanup** (#266): Fixed memory leaks in transfer pool and route manager (unbound map growth), resolved WebRTC stream ID panic, prevented infinite CPU spin loop during warmup, handled auth context cancellations.

**Hot-Reload Lock Race & Shutdown Diagnostics** (#260): Idempotent lock releases; cancel-time stack trace diagnostics for easier debugging of exit hangs.

---

## [v3.23.0-fix.26] — 2026-07-09

### Hot-Restart Enabled by Default

`hotRestartEnabled()` now returns `true` unless `URNETWORK_HOT_RESTART=0` is set. Client JWTs are reused across restarts without any opt-in flag — the write path was already un-gated (v25.15), now the read path follows. Set `=0` to disable.

Platform toggles updated:
- **Linux**: `hot-restart off` sets `URNETWORK_HOT_RESTART=0` in override.conf
- **macOS**: `hot-restart off` sets `=0` in launchd plist  
- **Windows**: `hot-restart off` sets `=0` in user env
- `hot-restart on` removes the flag (falls back to Go default = true)

### Added

**Session save/load** (#250): New `urnet-tools session save <file>` / `session load <file>` commands. Encrypted via `openssl aes-256-cbc -pbkdf2`, bundles all 7 identity and proxy-list files from `~/.urnetwork/`, with password-prompted passphrase. Network ID check on load prevents cross-account transfer.

**`provider print-network-id <file>`** (#250): New hidden CLI subcommand that extracts the `network_id` JWT claim using the existing `gojwt` parser, used by the session load safety gate.

**Atomic file writes** (#250): 6 file paths (`jwt`, `jwt_last_refresh`, `.provider.key`, `.provider.cert`, `proxy`) converted from `os.WriteFile` to `os.CreateTemp` + `os.Rename`. Enables `session save` against a live, traffic-serving provider without torn-file risk.

**`applyStagedSession()`** (#250): New Go function called early in `provide()`. Checks for `~/.urnetwork/.session-pending` marker and atomically swaps files from `.session-staging/` → live directory. This is the mechanism that lets `session load` run safely without stopping the provider.

**macOS native installer** (#252): New `Provider_Install_Mac.sh` — supports `install`, `start/stop/restart/status` (via launchctl), `hot-restart on|off`, `session save|load`, `proxy`, `hub`, `auth`, `logs`. Installs binary to `~/.local/share/urnetwork-provider/`, creates launchd plist with KeepAlive, strips quarantine xattr.

**macOS CI builds** (#252): `release.yml` expanded to build and publish `darwin/amd64` and `darwin/arm64` binaries alongside linux. Release tarball includes `darwin/` directory.

**Windows hot-restart toggle** (#251): `urnet-tools.ps1 hot-restart on|off`. Sets/removes `URNETWORK_HOT_RESTART` as user-level env var, with process-level `$env:URNETWORK_HOT_RESTART` propagation so immediate `Start-Process` restart inherits it. Help text reorganized matching Linux PR #245.

**Docker session save/load** (#253): `session save|load` commands added to `docker/scripts/urnet-tools.sh`. Interactive TTY guard prompts if `-it` is omitted. Restart via `pkill` triggers start script crash loop.

**Help text reorganization** (#245): `show_help()` in `Provider_Install_Linux.sh` rewritten with full descriptions, hub commands listed for the first time, `urnet-tools set help` sub-menu, header attribution updated.

**IPv6 STUN auto-detect** (#246): Provider probes IPv6 STUN reachability on startup via `sync.Once`-guarded 100ms UDP dial. If unreachable, restricts ICE candidates to `NetworkTypeUDP4`/`NetworkTypeTCP4` — eliminates "network is unreachable" STUN noise on IPv6-unreachable hosts.

**Transport self-wake loop fix** (#248): Restructured `run()` loop in `transport.go` — `activeMode()` notify channel captured AFTER `setActiveMode()` call, guarded with `lastMode` dedup to skip redundant calls. Eliminates the structural vulnerability that caused a 100% CPU self-wake loop.

**No-arg status toggles** (#247): `eco`/`ramlogs`/`lowmode`/`hot-restart` with no arguments now report current status instead of erroring. Space-separated aliases (`hot restart`) work correctly.

### Fixed

**Passphrase cmdline leak** (#254): All `openssl enc -pass "pass:$var"` invocations changed to `-pass "file:$_pf"` with temp file and immediate cleanup. Passphrase no longer visible in `ps` output.

**Mac installer `$0` fix** (#254): `cp "$0"` replaced with GitHub raw URL download — `cp "$0"` fails silently when invoked via `curl | sh`.

**Atomic writes safety** (#254): `atomicWriteFile` changed from fixed `path + ".tmp"` to `os.CreateTemp(dir, name+".*.tmp")` to avoid temp file collision under concurrent `.provider.key`/`.cert` writers.

**`--force` parsing** (#254): Session load now scans `$3+` for `--force/-f` — previously silently dropped when placed after the file path.

**Bundle JWT validation** (#254): Hard-fail if `print-network-id` returns empty (corrupt bundle JWT) — previously silently bypassed the network_id gate.

### Security

- Session bundles: `openssl aes-256-cbc -pbkdf2`, password-required
- Network ID safety gate on load prevents cross-account identity transfer
- Temp files `0600`, cleaned up on both success and error paths

### Diagnostics

**Critical event log** (#242): New `~/.urnetwork/events.log` on disk (not RAM) — 1MB capped, auto-rotating file that survives restarts. Captures STARTUP, SIGNAL, PROVIDER EXIT, PANIC, and FATAL events. Provides a permanent forensic trail even when `/dev/shm` logs are wiped by a restart.

**RAM logs survive restarts** (#242): `shmLogPath` and `shmImportantLogPath` now open with `O_APPEND` instead of `O_TRUNC`. Previous run logs are preserved with a `--- provider restarted at ...` separator.

**Panic hook in `connect` package** (#242): `connect.CritLogger` / `connect.LogCritical()` writes recovered panics from any networking goroutine to the disk-based events.log.

**Release notes backlog** (#243): Release notes for v3.23.0-fix.25.6 through 25.13 are now written and committed.

---

## [v3.23.0-fix.25.13]

### Fixed

**Best Proxies fresher last-seen**: UNION scan of `proxy_node_hourly` alongside `proxy_fleet_daily` for today-accurate timestamps.

### Changed

**x/crypto v0.51.0 → v0.52.0**: Resolves 7 critical CVEs.

---

## [v3.23.0-fix.25.12]

### Added

**Sortable dashboard columns**: Best Proxies and Proxies tables support click-to-sort on all columns.

---

## [v3.23.0-fix.25.11]

### Added

**`proxy remove-dead --auth-failures=N`**: Per-address auth failure threshold with 250/day rate limit. Self-healing skip of currently-up proxies.

---

## [v3.23.0-fix.25.10]

### Added

**Hub dashboard charts**: Added Mbps throughput, Billable %, and Contract Win Rate charts. Fixed chart overflow.

**AI.md operations guide**: Comprehensive guide for provider + hub operations.

---

## [v3.23.0-fix.25.9]

### Fixed

**Dash shell compatibility**: Removed `set -e` and added `|| true` guards on `curl` assignments in `onboard.sh`.

---

## [v3.23.0-fix.25.8]

### Added

**Hash-based URL routing**: Dashboard sections now bookmarkable (`#overview`, `#servers`, `#proxies`, `#contracts`, `#best`).

### Fixed

**Onboard script**: HTTP fallback double-port bug, added direct `/api/cert` fallback.

---

## [v3.23.0-fix.25.7]

### Fixed

**SQLite index hint**: Forced `INDEXED BY idx_pnh_hour_proxy` on live-tail scan to prevent query planner from picking the wrong index.

---

## [v3.23.0-fix.25.6]

### Fixed

**Hub dashboard**: SSE debounce to 5s, sort state survives table rebuilds, composite index on `proxy_node_hourly(hour, proxy_id)`, rate limiter removed (Caddy handles it).

### Changed

**CI**: Renamed `hub-v*` Docker tags to `hub-docker-v*` to clarify they are Docker-only.

---

## [v3.23.0-fix.25.2] — 2026-07-05

### Summary
Two more fixes found while responding to a live fleet incident: a self-healing repair for a rogue systemd drop-in that left the provider with no crash-restart protection, and a logging regression that's been misattributing every plain-level log line to `log.go` since mid-June.

### Fixed

**Self-heal invalid `Restart=` systemd drop-in**: a `restart-override.conf` drop-in with `Restart=yes` (not a valid systemd value — the directive only accepts `no`/`always`/`on-failure`/etc.) was found on a fleet node, silently rejected by systemd on every reload and falling back to the base unit's `Restart=no`. This left the node with zero auto-restart protection since at least July 1. Not something urnet-tools ever wrote — a full history search turned up no commit that ever generated this file or value — so origin is unknown (likely a manual edit). `install_systemd_units` now scans `urnetwork.service.d/*.conf` on every install/update/reinstall and repairs `Restart=yes|true|1` to `Restart=on-failure`.

**Restore correct file:line in log output**: the glog→Logger interface migration (PR #69, 2026-06-15) added a wrapper frame between call sites and the actual `glog` calls. Only the `V(n)` verbose path accounted for the extra frame; the plain `Info`/`Infof`/`Warningf`/`Errorf` methods called glog's non-depth-aware functions directly, so every plain-level log line in the codebase has reported `log.go`'s own line instead of the real caller since that PR merged. Switched to glog's depth-aware variants (`InfoDepth`/`InfoDepthf`/`WarningDepthf`/`ErrorDepthf`) to match the verbose path's existing convention.

---

## [v3.23.0-fix.25.1] — 2026-07-05

### Summary
Two correctness fixes found during a deep code audit, both introduced when the fork branched from stock v3.23 and never ported from upstream.

### Fixed

**P2P transport setup blocked forever, silently dropping one direction of every bidirectional relay stream**: `NewP2pTransport()` started its connection-negotiation loop synchronously (`HandleError(p2pTransport.run)` with no `go`). Since that loop only returns when the stream's context is cancelled, the first call never returned — so `StreamSequence.Run()`'s second `NewP2pTransport()` call (needed for the opposite direction) was unreachable. Every bidirectional P2P stream ended up with only one direction's WebRTC transport ever negotiated, forcing silent fallback to lower-priority transports. Fix: restore `go HandleError(p2pTransport.run, cancel)` to match upstream. Added INFO-level logging (`[p2p]` transport start/stop, `[sm]` both-transports-created) so this class of bug is visible in logs going forward instead of failing silently.

**Message pool buffer leak in DNS fragment reassembly**: `combineQueue.RemoveOlder` dropped timed-out fragment sets without returning their pooled buffers via `MessagePoolReturn`; `combineQueue.Combine` overwrote a fragment slot on a duplicate/retransmitted index without returning the buffer it replaced; and `packetTranslation.decodeDns`'s goroutine had no shutdown drain for its `dnsCombineQueue` or `readPipeline`, leaking any buffers still in flight at teardown. All three now return buffers to the pool.

---

## [v3.23.0-fix.25] — 2026-07-05

### Summary
Minor version bump covering ~50 PRs across core networking stability, performance optimization, proxy lifecycle management, a fully self-hosted hub dashboard with live SSE push, audited error propagation, and tightened security. Includes all sub-patch releases from v3.23.0-fix.24.1 through v3.23.0-fix.24.34 plus new fixes and tuning.

---

### Core Networking

**SendSequence no longer panics at resend cap** (PR #201): When a packet hit the 16-resend limit, it was removed from the resend queue but left orphaned in `sendItems`. The next cumulative ack would hit `panic("Missing item")`, tearing down the entire send sequence and flushing pending contracts. Fix: park the item at `AckTimeout` horizon instead of dropping it.

**Contract rejection statuses now visible to callbacks** (PR #202): `HandleControlFrame` constructed `ContractStatus` on Trust/Invalid errors but returned before dispatching. Locally-rejected and malformed contracts were invisible to `registerContractCallback` (provider metrics) and penalty logic. Fix: dispatch before the early return.

**Pool buffer leak on write timeout — v2** (PRs #203, #206): `WriteDetailed` timeout/ctx-done/done branches had `MessagePoolReturn` commented out, stranding one shared pool ref per timed-out write. PR #206 removes the double-return regression from the first fix and applies `gofmt -w`.

**SOCKS5 proxy DNS death spiral** (PR #189): Resolve target hostnames locally before passing to SOCKS5 dialer, converting FQDN→IPv4. Prevents proxy infrastructure DNS from being blacklisted by upstream resolvers.

**Proxy warmup pileup on 2000+ proxy pools** (PR #190): Three compounding fixes — DNS lookup cache (60s TTL), 30s SOCKS5 dial timeout, and `markProxyDown` now clears `h.connecting` state to unblock warmup progress tracking.

**Self-wake 100% CPU feedback loop** (PR #191): `modeMonitor.NotifyAll()` gated on actual mode changes. Affected v24.27–v24.32.

**Error propagation for reload/state writes** (PRs #163, #165): Silently discarded errors in reload trigger and proxy probe paths now log warnings. Split error check from sequence comparison to prevent transient FS failures from spuriously triggering reloads.

**Port bounds check** (PR #168): Fix CodeQL alert #11 — `strconv.Atoi` could produce values outside 0–65535 port range before `uint16` cast.

**Dead code cleanup** (PR #200): `rttHeap.MinRtt()` returned arbitrary heap leaf instead of actual min. `MultiRouteSelector.setActive()` ignored its parameter. Both fixed.

---

### Performance

**Message pool N-way mutex sharding** (PR #207): Each size-class freelist (2048–65536) split into 16 internal shards with independent mutexes, eliminating cross-proxy lock contention on the hottest allocation path. Rollback lever: `URNETWORK_MESSAGE_POOL_SHARD_COUNT=1`. ~60–80% contention reduction expected at fleet packet rates.

**Default resend queue 2→4 MiB** (PR #204): Raised `ResendQueueMaxByteCount` to match the 4 MiB send window. ~2× per-client throughput ceiling on default-profile nodes.

**Contract ramp-up scale 2→3** (PR #209): Adds intermediate ramp step (2 MiB → ~44 MiB → ~86 MiB → 128 MiB vs 2 MiB → ~65 MiB → 128 MiB). Reduces unused contract allocation on short-lived connections by ~30%.

**RTT fill-fraction floor 0.5→0.7** (PR #205): At ≥1s RTT, 90 MiB consumed per 128 MiB contract before renegotiation (was 64 MiB). Halves contract churn on high-latency paths.

**Hot-path allocation optimizations** (PRs #137, #138, #148–#150): Zero-alloc marshal via `frame_protobuf.go`, `ulid.Make()` replaced with allocation-free `NewId()`, closure hoisting in `ip_remote_multi_client.go`, `ip.go` IpPath caching + timer reuse, `transfer.go` safeAck by-value + timer reuse.

**Message pool optimized for write pipeline** (PRs #148–#150): Pooled buffers drained from write pipeline on cancellation. `SendBuffer.Ack` tries all candidate sequences instead of only the first.

---

### Hub Dashboard & Self-Hosting

**Self-hosted hub dashboard** — a full-featured fleet management UI:
- SQLite-backed historical storage with 5m report interval (PR #123)
- Multiple sortable data views: Overview, Servers, Proxies, Contracts (PRs #184, #185)
- uPlot charts: healthy proxies, traffic, billable bytes, clients (PR #158)
- Summary cards, lazy proxy loading, filter/search, slide-out drawer (PRs #155–#157)
- Per-proxy earning column (`earning=yes/no`) (PR #124)
- Per-proxy contract metrics with 15m/1h/24h rolling windows (PR #182)
- Fleet-wide per-proxy analytics: hourly 90d, daily 13mo, fleet_daily forever (PR #184)

**Live updates via SSE** (PR #188): Server-sent events push `data: refresh` to dashboard tabs the moment a heartbeat or report arrives. No polling.

**TLS hub reports with cert pinning** (PR #186): Auto-generated ECDSA P-256 cert, TOFU-style pinning, `hub init`/`hub link`/`hub unlink` commands, transactional `hub update` with rollback.

**Live heartbeat endpoint** (PR #187): `/api/heartbeat` at 15s cadence with connection reuse and exponential failure backoff (capped at 5m).

**Performance** (PR #186): Gzip compression, per-IP rate limiting (60 req/min), stale node eviction (15 min), nodeSummary API.

**Operational commands**: `urnet-tools report <url>` for runtime hub URL config (PR #154), `urnet-tools set report-interval 60s` for runtime report cadence (PR #159).

**Hub Docker & CI** (PRs #193–#195, #197): First-class Docker image with buildx caching, CI pipeline building on `hub/**` changes, reduced build context.

---

### Proxy URL Sources & Lifecycle

**Dual-stage SOCKS5 + API reachability probe** (PR #152): Tests SOCKS5 compliance AND API reachability through the proxy on a single TCP connection. Background reaper with 5-min retry, 3-failure eviction to 24h persistent blacklist.

**Escalating give-up backoff** (PRs #129, #133): 15m → 30m → 1h → 2h → 4h → 8h → 16h → 24h, permanent eviction after 10 cycles via persisted `proxy_url.json` blacklist.

**File-before-URL launch priority** (PRs #139, #140): File-based proxies launch before URL-sourced ones (sorted by source). URL fetcher waits for warmup completion.

**Pattern-based proxy management** (PR #183): `proxy remove --match=<substring>` with host-substring matching, persisted exclusion patterns, `proxy exclude` subcommand.

**Multi-tier degraded proxy cleanup** (PRs #145, #185): Runtime-configurable auto-cleanup with source filtering. Dead proxy reclassification after 7 days down.

**Operator-curated proxy resilience** (PRs #119, #120): Auth retry with slow capped backoff (5m→10m→15m). URL requeue decoupled from reload engine via `time.AfterFunc`.

---

### Observability

**Per-proxy contract metrics** (PRs #182, #184): Lock-free atomic counters for acquired/denied contracts. Contract Win Rate card, contracts/hr chart, sortable Contracts column in node table.

**Per-minute earning windows** (PR #121): `[earn] billable_1m/5m/15m/60m` every 60 seconds, decoupled from health heartbeat.

**`[profit]` heartbeat + contract utilization** (PR #126): 15s ticker showing `earning=yes/no clients=N rate=X`. Contract close logging with `acked=X allotted=Y util=Z%`.

**Important log buffer** (PR #135): 1 MiB `/dev/shm/urnetwork-important.log` — high-value lines only (`[profit]`, `[health]`, `[outage]`). Survives main ramlog flood.

**Log spam suppression** (PRs #131, #135): Unified `logThrottle` replaces 4 identical rate-limiters. `[c]ping err` suppressed to 1 line per 5 minutes with `(N suppressed)` count.

**Version awareness** (PR #132): `urnet-tools -v` shows running vs on-disk version separately. Provider version logged at startup. Goroutine count in health heartbeat.

---

### Security

**DoH certificate pinning** (PR #164): Uses `DefaultTlsConfig()` with ISRG Root X1/X2 pinning instead of insecure nil TLS config for all four DoH providers.

**System cert pool for DoH** (PR #167): Restored Go's system cert pool after LE-only pool broke Cloudflare, Google, Quad9, and OpenDNS.

**Hub bearer token authentication** (PR #170): `URNETWORK_HUB_TOKEN` required for `/api/report` and `/api/nodes/remove` write endpoints.

**Cap unbounded reads** (PRs #180, #181): `io.LimitReader` (8 MiB HTTP / 64 KiB DoH) on all response body reads. JWT write failure now triggers `log.Fatal`.

**IP Security DPI refactor** (PR #160): Replaced monolithic `ip_security.go` with layered DPI pipeline. Packed binary-search blocklist (64,131 IPv4 + 214 IPv6 ranges). BitTorrent signature detection (BEP 3/5/15/29).

---

### CI/CD & Operations

- **`urnet-tools update -f`** now stops, updates, and restarts non-interactively (PR #125)
- **`urnet-tools update`** fetches latest script from GitHub; bundled in tarball (PR #136)
- **Idempotent `override.conf` helpers**: `override_set_env`/`override_rm_env` eliminate duplicate systemd entries (PR #153)
- **Runtime tunables**: `urnet-tools set node-name`, `report-interval`, `proxy-url-max`, `proxy-url-refresh`, `fast-auth` (PR #159)
- **Provider version resolution** scoped to its own tag scheme (PR #199)
- **Remove dead config fields**: `LegacyCreateContract` and `TrackUsedContracts` (PR #166)
- **`urnet-tools` no-args** shows help instead of triggering install (PR #161)
- **Dash/bash compatibility**: `echo -e` replaced with `printf` across scripts; lint extended to deps/uninstall (PR #117)
- **Build release monitor**: Discord notifications on `urnetwork/build` release tags (PR #162)
- **CI**: Docker build depends on test success, module cache, skip registry logins on PR builds (PRs #112, #198)
- **Deps**: Bump `golang.org/x/net` (PR #196)

---

## [v3.23.0-fix.24.34] — 2026-07-03

### Added
- **Provider version startup log**: The binary now logs `[startup] provider version=...` once at process startup (inside `provide()` before proxy setup), matching the version line Docker already printed via startup scripts. Existing `client_id`/`instance_id` output is unchanged.
- **Goroutine count in health heartbeat**: The `[health]` log line now includes `goroutines=N` for spotting leaks and runaway goroutine growth.

### Changed
- **Removed legacy `WARP_VERSION` env var**: `RequireVersion()` now returns the linked-in `Version` directly. The Dockerfile no longer sets `WARP_VERSION`, so in-container `urnet-tools update` no longer pins the reported version to the original image version.

---

## [v3.23.0-fix.24.33] — 2026-07-03

### Fixed
- **100% CPU self-wake feedback loop** (PR #191): Commit `1f64686` (v24.27) added `modeMonitor.NotifyAll()` to `PlatformTransport.setActiveMode()` so mode-waiting goroutines would wake on changes. However `run()` calls `setActiveMode()` unconditionally — even when the selected mode is already active — causing `NotifyAll()` to close the notification channel `run()` literally just captured, forming a self-wake loop that spins ~8,000 Hz per CPU core. Fix: gate `NotifyAll()` on actual mode change. Same guard applied to `setModeAvailable()`. Regression tests added.

### Added
- **Self-wake diagnostic log**: `setActiveMode` now logs a rate-limited warning when called with the mode already active — surfaces the feedback loop pattern in logs before it silently consumes 100% CPU.
- **Regression tests**: `TestSetModeAvailableNoSpuriousWake` and `TestSetActiveModeNoSpuriousWake` verify that neither setter fires `NotifyAll` when the value hasn't changed, but both still fire on real transitions.

---

## [v3.23.0-fix.24.32] — 2026-07-03

### Fixed
- **Proxy warmup goroutine pileup** (PR #190): Three fixes for warmup on large proxy pools (2000+): DNS lookup cache (60s TTL) so 2000+ concurrent goroutines don't hammer the system resolver; 30s SOCKS5 dial timeout for the warmup path (no-op for paths with existing context deadlines); `markProxyDown` now clears `h.connecting` so proxies whose initial connection fails aren't stuck in "connecting" state forever.

---

## [v3.23.0-fix.24.31] — 2026-07-02

### Fixed
- **SOCKS5 proxy DNS death spiral** (PR #189): Broken DNS resolvers on paid SOCKS5 proxies caused `golang.org/x/net/proxy` to fail TLS handshakes. Fix resolves target hostnames locally before passing them to the SOCKS5 dialer, converting FQDN → IPv4. Downgrade-safe.

---

## [v3.23.0-fix.24.30] — 2026-07-02

### Added
- **Hub TLS with cert pinning (TOFU)** (PR #186): Hub binary accepts `-tls-addr` and auto-generates a self-signed ECDSA P-256 cert on first boot. `/api/cert` exposes the SHA-256 fingerprint for trust-on-first-use pinning; providers verify it via `~/.urnetwork/hub.pin` before reporting. New `urnet-tools hub` subcommands:

  | Command | What it does |
  |---|---|
  | `hub init` | Enables TLS via `URNETWORK_HUB_TLS_ADDR=:8443`, restarts, prints fingerprint + firewall hint |
  | `hub link https://host:8443` | Fetches and confirms the fingerprint, pins it, sets `report_url` |
  | `hub unlink` | Removes the pin, reverts to plain HTTP |
  | `hub test [url]` | Verifies the pinned fingerprint still matches (openssl, curl fallback) |
  | `hub open-port <port>` | Detects firewalld/ufw/iptables/nftables, prints the exact command to open it |
  | `hub update [-f] [-t tag]` | Transactional binary update with automatic rollback on failure |

- **Transactional hub update** (PR #186): `hub update` is atomic — stops the service, backs up `hub.db`, downloads and verifies the new binary, swaps it in, restarts, and verifies it came up. Any failure restores the old binary + DB and restarts the previous version. Idempotent (no-ops at the target version unless `--force`). 40 test cases cover tag resolution, rollback states, and systemd templating.
- **Live hub heartbeat** (PR #187, #188): New `/api/heartbeat` endpoint gives the dashboard a 15s-cadence liveness signal, separate from the full `/api/report` (5-15m) — Mbps rate, last-seen, uptime, and now per-proxy status/contract counts, all updated in-memory only (no DB writes). The provider only sends proxies whose status or contract counters actually changed since the last tick, so payload size scales with fleet activity, not fleet size. One `http.Client` is reused per reporter instance instead of a fresh TCP+TLS handshake every tick, and consecutive failures back off exponentially (capped at 5m) so a flaky link to the hub doesn't turn into a retry storm.
- **Live dashboard updates via SSE** (PR #188): New `GET /api/events` endpoint pushes a "something changed" signal to connected browser tabs the instant a heartbeat or report lands, instead of waiting on the dashboard's 30s poll. The poll stays as a backstop for links where SSE gets buffered or stripped.
- **Dashboard visual polish** (PR #186): Inline color-coded IP tags per node row (same-NAT boxes cluster visually), a green TLS padlock icon on nodes reporting over HTTPS, and sortable Servers-page columns (replacing the old grouped-header layout).

### Fixed
- **Dead proxy reclassification** (PR #185): Proxies down for ≥7 days are now classified `dead` instead of `degraded` in `ProxyHealthSnapshot()`, matching the existing `inactive` tier.
- **Fleet chart initial-spike glitch** (PR #185): `loadFleetChart()` now seeds cumulative deltas from the first hour's data instead of 0, preventing a flattened chart after the first spike.
- **Window pill ordering** (PR #185): Proxies/Contracts page time-window pills now read ascending (1h → 24h → 7d → 30d → 1y).
- **NULL contract columns crash** (PR #185): `COALESCE(contracts_acquired,0)` / `COALESCE(contracts_denied,0)` guards added to three queries that could hit a NULL scan error on older rows.
- **`/api/nodes` missing traffic fields** (PR #186): Response now includes `rx`/`tx`/`bill_rx`/`bill_tx`/`clients` aggregated from proxy data — these were missing and caused `undefined` errors in the dashboard JS.

---

## [v3.23.0-fix.24.28] — 2026-07-01

### Added
- **Per-proxy contract metrics** — Each proxy goroutine now tracks contract acquisition and denial counts with lock-free atomic counters. Rolling time windows (15m, 1h, 24h) let operators spot short-term performance changes. Two new visibility layers:

  **Provider CLI**: `urnet-tools proxy summary` now shows:
  
    --- Contract Stats ---
      Acquired: 262
      Denied:   1012
      Win rate: 20.5%
      15m:  42 acquired / 181 denied
      1h:   262 acquired / 1012 denied  
      24h:  262 acquired / 1012 denied

  **Hub dashboard**:
  - **Contract Win Rate card** — Fleet-wide view of raw acquired vs denied totals and computed win percentage
  - **Contracts/hr chart** — uPlot chart showing acquired (green) and denied (red) contracts per hour, letting you see patterns across the day
  - **Contracts column** in the fleet node table — Sortable column showing which nodes win contracts
  - **Won/Lost in proxy drawer** — Per-proxy breakdown of successful vs denied contracts, sortable by either column

  **SQLite storage**: `node_hourly.contracts_acquired` and `node_hourly.contracts_denied` store contract history for 1-year retention, queryable via `/api/history?hours=168` for weekly rollups.

---

## [v3.23.0-fix.24.27] — 2026-07-01

### Fixed
- **Hub bearer token authentication**: `/api/report` and `/api/nodes/remove` now require `URNETWORK_HUB_TOKEN` (PR #170). Constant-time comparison, backward-compatible (unset = unauthenticated). Report body capped at 1MB.
- **RouteManager concurrent map crash**: Added mutex lock in `DowngradeReceiverConnection` to prevent "concurrent map iteration and write" crash under transport churn (PR #171).
- **NACK accounting leak**: `removeEventBucket` now subtracts `sendNackCount`/`sendNackByteCount` on bucket eviction, preventing permanent bandwidth accounting drift (PR #172).
- **SendBuffer.Ack wrong sequence handling**: Moved `break` inside success branch so all candidate sequences are tried before giving up (PR #173).
- **Mode monitor waiters never wake**: Added `NotifyAll()` calls after `setModeAvailable`/`setActiveMode`, allowing H1/H3 mode-wait loops to wake on state change instead of timing out (PR #174).
- **Write-pipeline buffer leak on cancel**: UDP and TCP write goroutines now drain `writePayloads` on exit; additional drain in `Run()` catches items re-queued after the goroutine drain (PR #175).
- **MultiRouteSelector.Read ignored caller context**: Changed to use passed-in `ctx` instead of `self.ctx` (PR #176).
- **Checkpoint contracts closed incorrectly**: `CloseContractWithCheckpoint` now guards cleanup behind `!checkpoint` (PR #177).
- **Client replace cleanup bypassed removeClient**: `expand()` now calls `clientRemoveCallback` instead of bare `Cancel`, properly cleaning up `clientUpdates` entries (PR #178).
- **PeerConn data channel not closed on teardown**: Added `conn.Close()` to deferred cleanup in `peerConn.Run()` (PR #179).
- **Unbounded HTTP/DoH reads**: Added `io.LimitReader` caps (8 MiB / 64 KiB) on all response body reads (PR #180).
- **JWT write error silently ignored**: Added error check + fatal log for `os.WriteFile` in JWT persist (PR #181).

---

## [v3.23.0-fix.24.21] — 2026-06-27

### Added
- **`urnet-tools fast-auth [on|off]`**: Toggle the auth rate limiter bypass without restarting the provider. `fast-auth on` takes effect immediately (same as `URNETWORK_AUTH_UNLIMITED=true`). `fast-auth` with no args shows the current state.
- **`urnet-tools set [<key> [<value>|off]]`**: Unified interface for all runtime tuning overrides — no restart needed, changes take effect on the next provider tick. `urnet-tools set` with no args shows all active overrides. `urnet-tools set <key> off` clears the override and reverts to the startup default.

  | Key | Example | What it changes |
  |-----|---------|-----------------|
  | `node-name` | `urnet-tools set node-name ny1-box3` | Identity label shown in hub dashboard |
  | `report-interval` | `urnet-tools set report-interval 60s` | How often bandwidth stats are posted to the hub (min 10s) |
  | `proxy-url-max` | `urnet-tools set proxy-url-max 500` | Caps URL-sourced proxies loaded per fetch cycle |
  | `proxy-url-refresh` | `urnet-tools set proxy-url-refresh 15m` | How often the URL proxy list is re-fetched (min 10s) |
  | `cleanup-scope` | `urnet-tools set cleanup-scope degraded` | Which proxies the cleanup job targets (`dead`, `degraded`, `all`) |
  | `cleanup-interval` | `urnet-tools set cleanup-interval 6h` | How often the dead-proxy cleanup job runs (min 1m) |
  | `fast-auth` | `urnet-tools fast-auth on` | Auth rate limiter bypass (also settable via `set`) |

  Backed by `~/.urnetwork/<name>` files introduced in PR #159; `urnet-tools set` is the supported interface for all of them.

### Fixed
- **Hub fleet charts rewritten** (PR #158): The sparkline was plotting cumulative totals (monotonically increasing, unreadable). Now shows 4 charts in a 2×2 flex grid: healthy proxies + active clients over time; hourly traffic deltas (RX/TX per hour window); billable traffic per hour; peak clients + reporting nodes.
- **History chart aggregates correctly in multi-node view** (PR #158): Was interleaving every node's data as separate line segments at the same X positions. Now aggregates by hour and sums RX/TX across all nodes. Negative deltas from reporting gaps clamped to zero.
- **Earning metric seeds correctly on restart** (PR #158): `prevBillable` was initialized to zero on restart, so the first report cycle always showed 0 earnings. Now seeded from per-proxy IDs stored in the DB — earning is accurate from the first report after a restart.
- **Proxy drawer routing fixed** (PR #158): `/api/nodes/<id>/proxies` was unreachable due to a routing conflict — the drawer silently failed to load per-node proxy lists. Drawer now defaults to sort by active clients descending (then billable RX descending), with sortable columns and 90vw width.
- **`/api/nodes` response includes earning field** (PR #158): Summary cards now reflect live earning state without a separate request.

---

## [v3.23.0-fix.24.22] — 2026-06-28

### Added
- **IP Security DPI Refactor** (PR #160): Replaced the monolithic `ip_security.go` (~66K lines) with a layered deep-packet-inspection pipeline. Payload-level BitTorrent signature detection (BEP 3/5/15/29, entropy-based encrypted-flow heuristic) instead of port-only heuristics. 214 IPv6 prefix ranges now blocked (previously unchecked). 66K-line `map[[4]byte]bool` blocklist replaced by ~8K-line packed binary-search for zero-allocation lookups. Known-safe protocols (NTP, IKE, DNS/UDP) skip DPI entirely via three-way verdict (drop/allow/pass-to-DPI).

---

## [v3.23.0-fix.24.23] — 2026-06-28

### Fixed
- **`urnet-tools` no-args shows help instead of triggering install** (PR #161): Running the script with no arguments was triggering a full install instead of showing the help menu. Fixed via `$0` path check instead of the broken `URNETWORK_TOOLS_MODE` env var injection approach.

### Added
- **Build release monitor** (PR #162): New GitHub Actions job monitors `urnetwork/build` repository for release tags, posts commit summaries with file changes to Discord. Expands critical files list and shows actual filenames in notifications.

---

## [v3.23.0-fix.24.24] — 2026-06-29

### Fixed
- **Error propagation for reload/state writes** (PR #163): `writeReloadTrigger()` and `writeProxyState()` now log warnings on failure instead of silently discarding errors. Prevents hot-reloads from silently breaking and stale state files when disk writes fail.
- **DoH certificate pinning** (PR #164): DNS-over-HTTPS resolver now uses `DefaultTlsConfig()` with ISRG Root X1/X2 pinning instead of insecure `// FIXME` nil TLS config. Prevents potential MITM of DoH responses.
- **Reload watcher and proxy probe error handling** (PR #165): Split error check from sequence comparison in `readReloadSeq` to prevent transient FS read failures from spuriously triggering proxy reloads. Added proper timeout handling for `SetDeadline` errors in probe stages.
- **Removed dead config fields** (PR #166): Eliminated `LegacyCreateContract` and `TrackUsedContracts` fields from `ContractManagerSettings` that were always `false` and had no active code paths.

---

## [v3.23.0-fix.24.29] — 2026-07-02

### Added
- **Pattern-based proxy removal** (PR #183): `proxy remove --match=<substring>` removes all proxies whose host matches a case-insensitive substring — no provider restart needed. Matching operates on host only (never port/user/pass). Persists exclusion patterns to `proxy_url.json` so URL source refreshes don't re-add matching proxies. `proxy exclude <pat>` / `proxy exclude --remove <pat>` manages the pattern list; `proxy summary` shows active patterns.
- **Fleet-wide per-proxy analytics** (PR #184): Three-tier proxy history in the hub database with delta-based ingestion, automatic rollups, and time-based retention:
  - **Tier 1 — proxy_node_hourly (90d)**: Sparse per-node per-proxy hourly deltas from cumulative provider counters. A delta tracker suppresses the first report after provider restart (counter going backwards = new baseline, no spike). Only proxies with actual activity get rows.
  - **Tier 2 — proxy_node_daily (13mo)**: Rolled up from hourly by a background goroutine using a high-water mark to prevent double-counting.
  - **Tier 3 — proxy_fleet_daily (forever)**: Fleet-wide daily aggregates with per-proxy node count.
  - Retention windows configurable via `URNETWORK_HUB_RETAIN_HOURLY_DAYS` (default 90) and `URNETWORK_HUB_RETAIN_DAILY_MONTHS` (default 13).
- **New hub read APIs** (PR #184): Three GET endpoints consumed by the new UI:
  - `/api/proxies/top?window=&sort=&node=&limit=` — proxy leaderboard with traffic/contracts/denied sorting
  - `/api/proxies/history?addr=&window=&split=node` — per-proxy time series with optional per-node comparison
  - `/api/nodes/contracts?node=&window=` — per-server won/denied contract series from node_hourly
- **Hub UI overhaul** (PR #184): Sidebar navigation with four pages:
  - **Overview**: summary cards + 5 fleet mini-charts (traffic, billable, clients, nodes, contracts/hr)
  - **Servers**: sortable/filterable node table with per-node proxy drawer
  - **Proxies**: leaderboard from `/api/proxies/top` with window pills, sort dropdown, node filter, color-coded win%, and collapsible idle section
  - **Contracts**: fleet won-vs-denied uPlot chart + per-server table sorted by win rate with green/red split bars; click a server opens its proxy drawer

### Fixed
- **Hub test CI timeout**: `TestRollupAndPrune` was processing 17000+ empty rollup hours on every run, timing out at 600s in CI. Mocked `nowFunc` to limit the rollup window to only the 3 test hours (0.06s → 0.06s, was 15s without race).

---

## [v3.23.0-fix.24.26] — 2026-06-30

### Fixed
- **`isHttpRequest` actually shipped** (upstream b6ee955): The v3.23.0-fix.24.25 entry documented this port, but the code was never added to `ip_security_dmca.go`. This change delivers it for real — plaintext HTTP/1.x request lines are detected in the DPI flow and return `dmcaAllow` before the encrypted-traffic entropy heuristic fires, preventing false-positive drops of radio/media streaming over non-standard ports.
- **Privileged-port DPI skip** (upstream 2144e33): `dmcaDetector.classify()` now allows destination ports `<1024` without payload inspection or flow tracking. A privileged port can't host a peer-to-peer/BitTorrent hole (peers, DHT, uTP, plaintext trackers all run on ephemeral/high ports), so skipping it lets legitimate non-web-standard encrypted services on privileged ports (e.g. Telegram MTProto on 443) through. Peer traffic on high ports is still inspected.
- **DoH rewrite actually shipped** (upstream b6ee955): The v3.23.0-fix.24.25 entry documented this port too, but it was also lost in the same history rewrite. Restored the full DoH refactor: dnsmessage wire-format support for Quad9/OpenDNS, parallel queries to 4 providers (Cloudflare, Google, Quad9, OpenDNS), `MinCacheTtl`/`MaxConcurrentResolutions` settings, single-flight query coalescing, local DoH support, and `TlsConfig` field for cert pinning. Merge conflict resolved by applying LE pinning to remote DoH (tunneled) while preserving system pool for local DoH (host-dialed).
- **Miss flag lost in DoH merge timeout paths** (PR #169): `dohQueryWithClientResult`'s three early-return paths (deadline, ctx cancel, timeout) were creating a new result struct with only `AddrTtls`, silently dropping a merged `Miss=true` from an already-received NXDOMAIN response. This caused the cache layer to skip caching, doubling DoH requests on resolution timeout.

### Added
- **DPI test coverage**: Ported upstream `ip_security_dmca_test.go` wholesale (13 tests). The fork's earlier DPI refactor (`f79e3c5`) brought `ip_security_dmca.go` without its test file, leaving the detector untested; this restores full upstream parity so future audits diff cleanly.

---

## [v3.23.0-fix.24.25] — 2026-06-29

### Fixed
- **DoH certificate pinning** (PR #164): DNS-over-HTTPS resolver now uses `DefaultTlsConfig()` with ISRG Root X1/X2 pinning instead of insecure `// FIXME` nil TLS config. Prevents potential MITM of DoH responses. (This was already live; PR #167's DoH rewrite was lost.)
- **`isHttpRequest` detection** (PR #167): Ported from upstream b6ee955. Detects plaintext HTTP/1.x request lines in DPI flow and returns `dmcaAllow` before the encrypted-traffic entropy heuristic fires, preventing false positives on radio/media streaming over non-standard ports.
- **Port bounds check** (PR #168): Fixed CodeQL alert #11 where `strconv.Atoi` return values on 64-bit systems could hold values outside the 0–65535 port range. Added bounds guard so invalid ports fall back to `defaultAPIPort` instead of silently wrapping.

---

## [v3.23.0-fix.24.19] — 2026-06-26

### Performance
- **Proxy summary command** (PR #151): New `proxy summary` command shows a fleet-wide overview — total proxies, up/connecting/degraded/dead counts, source breakdown (file vs URL vs internal), URL source URLs with cached/blacklisted counts, provider start time, and file paths. Reads from on-disk `proxy_health.state` and `proxy_url.json` — no provider restart required. Usage: `urnet-tools proxy summary`.
- **Hub dashboard performance overhaul** (PR #155, #156, #157): The hub dashboard now serves gzip-compressed responses, lazy-loads proxy details on demand (instead of embedding 45k inline rows), and auto-refreshes via lightweight JSON API calls instead of full HTML page fetches. Fleet-wide traffic sparkline chart and historical time series charts via uPlot.
- **Hub server-side optimizations** (PR #155, #157): Added per-IP rate limiting (60 req/min), stale node auto-eviction (15 min), gzip compression middleware, and N+1 query fix on startup (2 queries instead of 1+N).

### Added
- **Idempotent override.conf helpers** (PR #153): New `override_set_env` and `override_rm_env` shell functions ensure systemd Environment= lines in `override.conf` never duplicate regardless of how many times a toggle command is run. Fixes the bug where `toggle_lowmode off` used `rm -rf` on the entire override directory, silently wiping unrelated settings (RAMLOGS, REPORT_URL, etc.).
- **`urnet-tools report` command** (PR #154): New `urnet-tools report <url>` sets the hub report URL at runtime via `~/.urnetwork/report_url` without restarting the provider. `urnet-tools report` shows the current URL. `urnet-tools report off` disables reporting. Works for both native binary and Docker (PowerShell wrapper).
- **Hub UI overhaul** (PR #156): Completely redesigned hub dashboard with summary cards (Total Proxies, Healthy, Degraded, Earning, Active Clients), tab navigation (Nodes/History), filter bar with text search and status dropdown, fleet-wide aggregate RX/TX sparkline chart, historical time series charts with 24h/3d/7d ranges, and a slide-out drawer for per-node proxy details.
- **Dual-stage SOCKS5 + API reachability probe for URL proxies** (PR #152): The URL proxy fetch pipeline now tests both SOCKS5 protocol compliance AND API reachability through each proxy — on a single TCP connection, with DNS resolved once and cached. Proxies that can't reach `api.bringyour.com` through the SOCKS5 tunnel are caught at fetch time (within seconds) instead of wasting auth-rate-limiter slots and generating log noise.
  - Stage 1 (3s): TCP connect + SOCKS5 greeting
  - Stage 2 (5s): SOCKS5 CONNECT to api.bringyour.com:443 through the proxy
  - 100ms random stagger before each probe dial spreads 50 concurrent probes across ~5s
- **Background URL proxy reaper** (PR #152): A background goroutine re-probes cached URL-sourced proxies that weren't fully verified every 5 minutes. After 3 consecutive API reachability failures, the proxy is moved to a persistent blacklist.
- **Blacklist pruner** (PR #152): Blacklisted addresses automatically expire after 24 hours and are removed, giving them a chance to re-enter on the next URL fetch cycle. Pruner runs every 30 minutes.

### Fixed
- **URL-sourced proxies that pass SOCKS5 but can't reach the API** are now filtered at fetch time or within 15 minutes by the reaper. Previously these proxies would consume auth rate-limiter slots indefinitely and accumulate retry attempts (up to 51+ seen in production) with "network error reaching API" errors.

---

## [v3.23.0-fix.24.16] — 2026-06-25

### Fixed
- **`proxy clear` now wipes URL cache, source URLs, and systemd PROXY_URL** (PR #139, #140): `proxy remove --all` was clearing the internal config and `proxy.state`, but leaving `proxy_url.json` and systemd `Environment=PROXY_URL` untouched. The cached URL proxies and env var would re-populate sources on restart — the clear had no lasting effect. Now `proxy_url.json` is wiped entirely (cache, blacklist, source URLs) and `PROXY_URL` is stripped from any systemd override drop-in in `~/.config/systemd/user/urnetwork.service.d/`, with a systemd daemon-reload.
- **File-sourced proxies launch before URL-sourced ones** (PR #139): The proxy launch order at startup was non-deterministic (Go random map iteration), so file-based and URL-sourced proxies were interleaved — no priority for paid proxies. The proxy list is now sorted so file-sourced proxies get lower indices in the launch sequence, giving them a head start via `backoffPacer` before any URL-sourced proxies begin connecting.
- **URL fetcher waits for file-proxy warmup before first fetch** (PR #140): The URL fetcher was triggering 5-15 minutes after startup, before file proxy warmup completed (~17 min for 1000 proxies at 1s stagger). URL-sourced proxies started authing mid-warmup, competing with file proxies for auth rate-limiter slots. The URL fetcher now waits for warmup to reach `>90% up with <5 connecting`, with a 60-minute timeout fallback so a few slow file proxies don't block URL proxies forever.

## [v3.23.0-fix.24.18] — 2026-06-26

### Added
- **Multi-tier degraded proxy removal** (PR #145): `proxy remove-dead` now supports `--degraded[=<duration>]` to remove degraded proxies offline past a threshold, `--source=<url|file|internal>` to filter by source, `--yes` for non-interactive use, and `--preview` for dry-run. Previously only `dead` (never authed) and `inactive` (7+ days) were removable — the `degraded` category (authed once, now offline) was a blind spot that let zombie proxies clog the pool indefinitely.
- **Proxy activity dashboard** (PR #145): `proxy activity` opens a real-time terminal dashboard showing active proxies carrying client traffic, per-proxy bandwidth rates, client counts, and recent contract acquisition events. Auto-refreshes every second. Press `q` or Ctrl+C to exit.

### Tests added (pending next release)
- **HMAC dual-format verification test** — regression test confirming `ContractManager.Verify()` accepts both legacy (pre-July 1) and standard (post-July 1) HMAC formats, ensuring the platform cutover doesn't break provider contract verification.
- **Startup sort order test** — verifies file/internal proxies sort before URL-sourced ones.
- **backoffPacer edge case tests** — zero stagger returns immediately, context cancellation aborts non-zero stagger waits.
- **Warmup gate lifecycle test** — URL proxies deferred during warmup are launched once warmup completes.

## [v3.23.0-fix.24.14] — 2026-06-25

### Fixed
- **`urnet-tools update -f` now reliably restarts the provider** (bootstrap + FORCE fix): Two bugs fixed: (1) The `-f` flag after a positional arg (`urnet-tools update -f`) was parsed by the subcommand handler which set `force_update=1` (lowercase) for version comparison bypass, but never set `FORCE=1` (uppercase) — so `stop_systemd_units` always took the non-force path and never stopped/restarted the service. (2) The bootstrap chicken-and-egg fix ensures the tarball-bundled `urnet-tools` is picked up even by old scripts via a check in the common script-writing section.

## [v3.23.0-fix.24.13] — 2026-06-25

### Fixed
- **`urnet-tools update` bootstrap self-update fix**: The self-update code previously had a chicken-and-egg problem — the fix for fetching the latest script was in the script determination code, but the old script (which runs the update) never reached that code path because it just did `cat "$0"` (read itself from disk). Now, **even the old script** will pick up the bundled `urnet-tools` from the freshly-extracted tarball immediately before writing, because the check lives in the common script-writing section after `cd "$workdir"`. This means: (1) the script self-update works on the very first update from any previous version, (2) `-f` restart-logic propagates correctly because the new script gets installed, and (3) future updates from v24.13+ work without any bootstrap issues.
- **`urnet-tools update -f` now reliably restarts the provider**: The `stop_systemd_units` function correctly checks `$FORCE` (set by `-f`) and stops the service, and `install_systemd_units` starts it back. This was already correct in the script logic but was blocked by the same chicken-and-egg — the old script's behavior was running, not the fixed one.

## [v3.23.0-fix.24.12] — 2026-06-25

### Fixed
- **`urnet-tools update` now fetches latest script from GitHub** (PR #136): Removed the `[ -n "$URNET_INSTALL_URL" ]` guard that blocked the GitHub fetch during normal `urnet-tools update` — that env var was only set for dev/testing overrides, so updates silently reinstalled the old script from disk. Added tarball-bundled script as highest-priority source. The script is now bundled in the provider tarball (`release.yml`), enabling offline-capable update.

**Note**: v3.23.0-fix.24.12 has a chicken-and-egg bootstrap issue — the fix can't propagate to existing installs because the old script running the update never reaches the new code paths. Use v3.23.0-fix.24.13+ which fixes the bootstrap by checking `$workdir/urnet-tools` in the common script-writing section.

## [v3.23.0-fix.24.11] — 2026-06-25

### Added
- **Important log buffer** (PR #135): New 1 MB `/dev/shm/urnetwork-important.log` secondary RAM buffer holding only high-value lines (`[profit]`, `[earn]`, `[health]`, `[outage]`, `client_id`, `instance_id`, `Permanently removed`, `[proxy][authrate]`) so the earnings/health status survives for hours even when the main 5 MB ramlog floods in ~84s. High-volume lines (per-proxy enumeration, per-attempt auth, `give-up`, `[net][s]select`) are deliberately excluded. `urnet-tools logs -i` / `--important` streams it. `isImportantLogLine` is a tested pure function.
- **Consolidated `[profit]` line** (PR #134): Single greppable line printed on each health heartbeat: `[profit] earning=yes|no reason=-|warmup|no_proxies|idle|no_traffic clients=N rate=X MB/s proxies_up=N serving=M idle=K`. Reason tells operators *why* when not earning without cross-referencing other lines. `[earn]` and `[traffic]` line formats left unchanged.

### Changed
- **Unified `logThrottle`** (PR #135): Four byte-identical `shouldLogX` rate-limiters (auth/select/write in `transport.go`, oob in `transfer_contract_manager.go`) collapsed into one reusable `logThrottle` type (one-line-per-interval + suppressed counter). `shouldLogX` stay as thin wrappers; call sites are unchanged.
- **Dropped per-proxy enumeration on reload** (PR #134): `reload()` no longer prints one line per added proxy address. The `+N added, -M removed` summary and the cold-start `Using N proxy servers:` roster are kept.

### Fixed
- **URL-sourced proxy give-up backoff is now enforced at launch** (PR #133): The escalating backoff (PR #129) computed a 15m→24h retry delay and scheduled a one-shot `time.AfterFunc` reload, but nothing gated relaunch — `reload()` re-added every desired-but-not-running proxy immediately (checking only `isDraining`), so dead proxies were relaunched every few minutes regardless of their schedule (proxies reached give-up 9 within 44 minutes of uptime; 70% of log volume was churn). `proxyFailureHistory` now records a per-address next-eligible time on each give-up, `reload()` skips addresses whose window has not elapsed and reports `N deferred (backoff)`, and `Reset`/`Prune` clear the window alongside existing counters. Frees auth-rate-limiter slots for live proxies in addition to cutting churn.
- **`urnet-tools -v` reports running vs on-disk version separately** (PR #132): `show_version` ran the on-disk binary's `--version`, so right after a plain (non-forced) `update` it reported the freshly-installed binary while the old image kept serving traffic, with no hint a restart was pending. It now resolves the running version through `/proc/<pid>/exe` (accurate even after the file is renamed to `.old` or deleted), prints separate **Running version** and **Installed on disk** lines, and warns with the restart command when they drift. Also catches pre-`--version` binaries via `(deleted)`/`.old` exe link detection.
- **`[c]ping err` log spam suppressed** (PR #131): Repeated identical `[c]ping err = Send sequence closed` messages during network outages now aggregate into one line per 5 minutes with `(N suppressed)` count. During a transit outage on a production host this was producing 1,992+ identical lines over 2 days.

---

## [v3.23.0-fix.24.10] — 2026-06-24

### Added
- **Per-minute earning windows** (PR #121): New `runEarningWindows` goroutine emits `[earn] billable_1m=X billable_5m=Y billable_15m=Z billable_60m=W active=yes|no` every 60 seconds, decoupled from the ~5-minute health heartbeat. Operators see earning changes within 1 minute instead of waiting for the next heartbeat tick. Rolling 60-minute ring buffer with counter-reset guard for proxy restarts. Partial windows displayed during warmup.
- **URL-sourced proxy give-up backoff and eviction** (PR #129): Replaces the flat 15-minute give-up-to-retry delay with an escalating per-address backoff (15m→30m→1h→2h→4h→8h→16h→24h, +20% jitter). Permanently evicts addresses after 10 give-up cycles via a persisted blacklist in `proxy_url.json`, so a hopeless proxy can never re-enter the auth-rate-limiter lottery across restarts. Fixes a concurrent bug where `Prune` silently wiped give-up/failure counters during the wait window by using the full desired address set (file/internal + URL cache) instead of the live health registry.

### Fixed
- **`paceMonitor` goroutine now exits after warmup completes** (PR #122): The `✓ warmup … done` message was being re-emitted every 30 seconds indefinitely because the ticker loop had no terminal state. Added `return` after the done log line — the goroutine now exits as soon as `pct > 90 && connectingN < 5`, printing the completion line exactly once.
- **File-based proxies now start before URL-sourced proxies on boot** (PR #127): `runProxyURLFetcher` and `runProxyURLCleanup` goroutines were launched at line 1583, before the proxy-file reloader was ready — URL proxies would race ahead of operator-curated file proxies. Moved both goroutine launches to line 2056, after `reloader.StartWatcher(ctx)` ensures file proxies are loaded first.

---

## [v3.23.0-fix.24.7] — 2026-06-23

### Fixed
- **Operator-curated proxies never give up on auth** (PR #119): File, internal, and direct proxies that exhaust `maxAuthFailures` now switch to a slow capped retry (5m → 10m → 15m with jitter) instead of going permanently offline. URL-sourced proxies retain the short leash — they give up and the `time.AfterFunc` requeue brings them back after 15 minutes.
- **URL requeue decoupled from reload engine** (PR #120): Replaced the per-proxy `scheduleGiveUpRequeue` goroutine (15m sleep + cooldown map + trigger write + 30s recheck) with a single `time.AfterFunc` per proxy. Deleted the entire `proxyGiveUpCooldown` map/mutex/functions (~110 lines). `reload()` now acquires `proxy.lock` before proceeding, serializing hot-reloads with cross-process operations like `proxy remove-dead` and URL source fetches.

---

## [v3.23.0-fix.24.5] — 2026-06-22

### Fixed
- **SOCKS5 probe no longer runs on file/internal proxy lists**: The pre-auth SOCKS5 probe was running on every proxy, including operator-curated paid lists from proxy files. File-based and internal proxies now skip the probe and go straight to auth. URL-sourced proxies added via hot-reload are still probed.

---

### Performance
- **Raised default throughput ceilings** (`transport.go`, `ip.go`, `tuning.go`, `transfer_contract_manager.go`):
  - TransportBufferSize 1 → 16 (removes in-flight message bottleneck between framer and WebSocket writer)
  - TCP/UDP MaxWindowSize 1 MiB → 4 MiB (removes ~160 Mbps per-connection throughput ceiling at 50ms RTT)
  - applyTier3 now sets actual performance values for `URNETWORK_PROFILE=auto` on 4GiB+ nodes (4 MiB TCP window, 256-depth IP buffers, 4 MiB transfer queues)
  - Tier 4 Extreme auto profile added for >= 8 GiB nodes (8 MiB windows, 16 MiB queues, 512 seq buf, GOGC 200, contract ramp scale 3)
  - ContractTransferByteSeqScale 4 → 2 (reaches 128 MiB standard contract in 2 sequences instead of 4)
- **Relaxed client-side auth rate limiter** (`provider/auth_rate_limiter.go`):
  - Default min 1 → 20 req/s, max 10 → 200 req/s, burst 3 → 50
  - Added `URNETWORK_AUTH_UNLIMITED=true` env var to bypass the limiter entirely
  - Server-side ConnectionRateLimit already caps auth connections; the client limiter was serializing fleet warmup unnecessarily
- **CPU-scaled MultiRaceClientCount** (`ip_remote_multi_client.go`):
  - Races more providers per connection based on available CPU cores (4-12 instead of fixed 2)
  - 1-2 cores → 4, 3-4 cores → 6, 5-8 cores → 8, 9+ cores → 12
- **Dynamic ContractFillFraction based on RTT** (`transfer.go`, `transfer_rtt.go`):
  - Fill fraction adapts to observed RTT: 0.85 at low RTT (≤100ms) → 0.50 at high RTT (≥1000ms)
  - Prevents pipeline stalls on high-latency links while filling closer to capacity on fast links
- **Sharded packet dispatch** (`ip.go`):
  - Single-goroutine dispatch loop replaced with N shard goroutines (one per CPU, capped at 16)
  - Packets routed via deterministic FNV-1a flow hash of IP 4-tuple for per-flow affinity
  - Independent buffer instances per shard eliminate dispatch CPU bottleneck on multi-core nodes

### Added
- 11 new unit tests covering MeanRtt, computeFillFraction, flowHash, pickShard, auth unlimited mode, and CPU-scaled race count

### Changed
- Updated FORK_CHANGES.md with sections 43-47
- Updated progress.md with comprehensive codebase analysis findings

---

## [v3.23.0-fix.24.1] — 2026-06-21

### Fixed
- **MultiRaceClientCount set to 16 unconditionally**: Replaces the CPU-based tier system with a simple constant — 16 racers on all platforms. The race is double-bounded at runtime by actual healthy provider count and per-flow packet budgets, so the value acts only as a ceiling. Higher values on single-core nodes were previously held back by a conservative CPU heuristic that had no basis in the actual resource cost (goroutines are I/O-bound, not CPU-bound).

### CI
- **Docker build depends on test success**: `build-and-push` now `needs: test-and-lint`, saving ~3 min of Docker build compute on every failing PR.
- **Go module cache restored**: Re-added `~/go/pkg/mod` cache alongside existing build cache. Saves ~30s per run.
- **Test order optimized**: Go tests (with `-race`) now run before shell installer tests for faster failure feedback.

---

## [v3.23.0-fix.23] — 2026-06-20

### Added
- **SOCKS5 handshake probe**: The per-proxy TCP connect probe now performs a full SOCKS5 handshake (greeting + response) instead of a bare TCP connect, eliminating false positives from hosts that accept TCP but aren't functioning SOCKS5 proxies.
- **Bounded auth concurrency**: In-flight auth attempts are now limited to 5 via a concurrency semaphore, preventing resource exhaustion on large proxy lists.
- **Rate limiter heartbeat**: When the adaptive auth rate limiter is pinned at its floor (1 req/s), a `[proxy][authrate]` heartbeat line is logged every 60 seconds so operators can see the limiter is actively engaged.
- **Contract logs no longer rate-limited**: Contract lifecycle events (`[contract] acquired`, `[contract] denied`, `[contract] oob`) are now logged unconditionally for complete auditability.
- **`[traffic]` total with earning signal**: The `[traffic] total` line now includes `earning=yes|no` and `billable_today=X` fields for immediate visibility into whether a proxy is generating earnings.
- **Failure count resets on successful auth**: Per-proxy failure counters are reset to zero when a proxy successfully authenticates, preventing historical failures from skewing health tracking.
- **Non-429 retry delay scales with attempt**: Transient errors (non-429) now also scale their retry delay with attempt number (capped at 60s), instead of using a flat jitter.
- **Unproven overload streak decays gracefully**: The overload streak counter for unproven proxies now decays over time rather than clearing fully, preventing rapid re-triggering of backoff.
- **Give-up requeue on reload**: Proxies that gave up due to exhaustion of auth retries are re-queued for retry if a hot-reload cycle doesn't pick up their address (via file or URL source change).
- **RAMLOG ring buffer**: The in-memory log buffer now uses a ring-buffer design that keeps the newest ~3.3 MB and discards the oldest ~1.7 MB when full, rather than a simple truncation.
- **ControlPingTimeout enabled (30s keepalive)**: Active keepalive pings on control-plane connections detect silent drops within 30 seconds.
- **Stale proxy.lock detection**: On startup, the provider detects and cleans up stale `proxy.lock` files left behind after a crash.
- **Overlapping fetch cycles prevented**: Concurrent `PROXY_URL` fetch cycles for the same URL are now skipped with a log warning.
- **CLI commands now lock properly**: All CLI management commands (`proxy refresh`, `proxy remove-dead`, etc.) acquire the proxy lock to prevent concurrent operations from corrupting state.
- **Memory leak fix (failure history + proven set pruning)**: Internal failure history and proven-set data structures are periodically pruned of stale entries, preventing unbounded heap growth.
- **Custom HTTP client for URL fetches**: URL fetch subsystem uses a dedicated HTTP client with 30s connect / 60s response timeouts, isolated from the provider's control-plane transport.
- **Admission gate slot leak fixed**: All error return paths in the admission gate now properly release acquired slots, preventing gradual exhaustion of the admission budget.
- **Proxy URL Sources**: Point the provider at a live proxy list URL (`--proxy_url` / `PROXY_URL`, comma-separated for multiple sources) instead of, or alongside, a static `proxy.txt`. Fetches on an interval (default 15m), merges new entries into the existing hot-reload pipeline without disturbing already-warmed-up proxies, and supports scoped automatic dead-proxy cleanup (`--proxy_dead_cleanup_scope=url|all|none`) so a noisy public list can self-prune without touching hand-curated entries. See [Proxy URL Sources](docs/Proxy-URL-Sources.md).
- **Hot-reload added-proxy visibility**: When a hot-reload adds proxies, the provider now prints the same `Using N proxy servers:` + per-proxy listing used at startup, instead of only logging removals. Makes it trivial to confirm a `--proxy_file` or `--proxy_url` reload actually picked up new entries.
- **Global adaptive auth rate limiter**: All proxy auth attempts (first tries and retries alike) now funnel through a single shared, self-tuning rate limiter instead of relying on uncoordinated per-proxy backoff. The limiter starts at the believed safe ceiling, halves on a 429 from the auth API, and creeps back up after a sustained run of clean attempts — bounding aggregate load on a fragile upstream API without serializing startup of large proxy fleets.

### Resilience
- **Proactive JWT refresh**: JWT tokens now refresh automatically every 7 days (regardless of expiry), ensuring tokens never expire under normal operation. Includes 48-hour expiry fallback as safety net if periodic refresh fails. Startup jitter (0-9 minutes) desynchronizes fleet refresh attempts. Works across all auth modes (`BUILD=jwt`, `BUILD=stable`, `BUILD=nightly`) via JWT-to-JWT renewal. Last refresh timestamp persisted to disk to survive provider restarts.

### Security
- **QUIC Memory Exhaustion vulnerability**: Bumped `quic-go` to `v0.59.1` to resolve a vulnerability where an unauthenticated remote attacker could cause excessive memory allocation during the handshake.

### Telemetry
- **Increased RAMLOGS size**: Capacity expanded from 1MB to 5MB for larger diagnostic windows on high-volume nodes.
- **Enhanced `logs` command**: `urnet-tools logs` now supports `all`/`full` (stream entire buffer) and `dump` (save current buffer to `~/urlogs.txt`).
- **Docker CLI parity**: `urnet-tools` is now natively available inside the container, allowing operators to use the same management commands across all deployment types.

### Fixed
- **Proxy refresh status check failure**: Fixed a bug where `urnet-tools proxy refresh` failed with `FATAL [exit 51]: provider does not appear to be running` on first startup with 0 proxies. The provider now unconditionally writes the `proxy.state` file at startup and heals zero timestamps during heartbeat execution.
- **HTML error pages logged verbatim**: Auth failures that returned an HTML error body (e.g. a 429 from a rate-limiting proxy in front of the API) used to dump the entire page into the log. Now collapsed to `<html error page, N bytes>`.
- **429 auth retries used the same flat backoff as ordinary errors**: A rate-limited auth attempt now waits proportionally longer on each subsequent retry (capped at 60s) instead of the same flat 0.5–10.5s jitter used for transient network errors — so a batch of proxies hitting 429s together backs off instead of immediately re-hammering the API.
- **Sub-hour retry durations logged as `0h Nm`**: Duration formatting now omits the redundant hours segment when there are none, e.g. `15m` instead of `0h 15m`.
- **URL-sourced proxies stuck after exhausting auth retries**: A proxy whose addresses came from `--proxy_url` now automatically retries 15 minutes after giving up, instead of waiting for an hourly pulse that only file/manually-added proxies receive.
- **Installer/update JSON parsing broke under `dash`**: `Provider_Install_Linux.sh` passed raw GitHub API responses to `jq`/`python3` via `echo`, which interprets backslashes natively under `dash` (Debian/Ubuntu default `/bin/sh`) and silently corrupted JSON containing escape sequences. Switched to `printf "%s"`, added a silent-failure fallback to the script's web-scraping path, and removed bashisms (`[[ ... ]]`) from the test suite so it runs cleanly under strict POSIX `sh`.

### Documentation
- **Production-ready Docker guide**: Added recommended deployment patterns to README for persistent telemetry and auto-tuning.

---

## [v3.23.0-fix.21.2] — 2026-06-16

### Fixed
- **Message pool Share/Return race**: When a buffer was returned to the pool while another goroutine was concurrently sharing it, there was a narrow window where the buffer could be handed out to a third goroutine before the share completed — silently corrupting in-flight packet data. Metadata reset is now performed under the lock.
- **Orphaned buffer leak in proto serialization**: `ProtoMarshalWithTag` grabbed a pool buffer based on an estimated size. If protobuf's actual output exceeded the estimate, the library allocated a fresh backing slice and abandoned the pool buffer without returning it. The call site now detects the reallocation and explicitly returns the orphaned buffer.
- **Hub report failures were silent**: Non-2xx responses from the hub now log `[report] hub rejected report: <status>` instead of silently succeeding.
- **`TestMessagePoolShare` was failing**: The assertion was checking against the old maximum bucket size, predating the pool's larger bucket additions (16 KiB, 32 KiB, 64 KiB). Fixed to reflect current pool structure.

### Added
- **CI full test suite**: Replaced hardcoded `-run` allowlist with `go test -short -race ./...`. New tests are discovered automatically and Go's race detector runs on every build.
- **Sibling-fork drift monitor**: Daily CI job checks `full-bars/connect` for new commits to critical files and posts a Discord alert.
- **Bandwidth reporter startup jitter**: Reporter now waits a random duration (up to one full interval) before first post, preventing thundering-herd on fleet restart.

---

## [v3.23.0-fix.21.1] — 2026-06-16

### Performance
- **O(1) proxy health lookup**: Rewrote `proxy_health.go` tracker to use an address-based pointer index map, eliminating global mutex contention and `O(N)` array scans on every bandwidth update.
- **Dial latency metrics**: Injected `dur=Xms` field into all `[net][s]select` logs for real-time per-strategy latency visibility.
- **`[earn]` utilization log**: Added `[earn] proxies_up=N serving=M idle=K clients=C` summary to the periodic heartbeat.

### Fixed
- **TLS session deadlock**: Resolved a lock-ordering inversion in `EncryptionSessionManager` where idle-reaping and concurrent TLS handshakes could deadlock the provider permanently. Refactored to a push-model architecture.
- **`[traffic]` unit suffix**: Fixed formatting bug where `[traffic] total` printed `MB/s/s` instead of `MB/s`.
- **Docker tag consistency**: CI now preserves the full git release tag string; `docker pull` with exact semver no longer triggers `manifest unknown`.
- **Atomic binary replacement**: `urnet-tools update` now uses an atomic `mv` to bypass "Text file busy" on live binary replacement.
- **[contract] acquired/denied log**: Added log signal for contract lifecycle visibility.

---

## [v3.23.0-fix.21] — 2026-06-16

### Added
- **`urnet-tools hub` commands**: `hub set <url>`, `hub off`, `hub install` — configure bandwidth hub reporting without manual systemd edits.
- **Hub dashboard polish**: Fixed UI state tracking on auto-refresh, added natural sort for all column types, persistent sort directions, billable traffic highlighting, delta-time division guard.
- **Per-proxy failure diagnostics**: Dead/degraded proxies in `[health][proxies]` now include inline failure breakdown (`auth:N`, `timeout:N`, `drops:N`, `last_err`).

### Fixed
- **Auth error message clarity**: Proxy timeouts now log `"network error reaching API"` instead of suggesting JWT expiry.

### Internal
- **Logger interface migration**: All 357 `glog.*` call sites across 21 core files migrated to the `Logger` interface, eliminating merge conflicts on upstream rebases.

---

## [v3.23.0-fix.20.1] — 2026-06-14

### Fixed
- **`urnet-tools update` resilience**: Gracefully falls back to version string comparison when API response parsing fails; no longer aborts with a misleading error.
- **Parser optimization** (upstream PR#185): Fast-path protocol buffer parser and streamlined 120-second contract expiry cleanup adopted from upstream.

---

## [v3.23.0-fix.20] — 2026-06-12

### Fixed
- **HMAC Contract Verification Format Migration**: Implemented dual-format HMAC verification to support the upstream platform's contract signing format migration on July 1, 2026. Providers now verify both legacy (pre-July 1) and standard (post-July 1) HMAC formats seamlessly, ensuring continuous operation through the platform cutover with zero performance impact.
- **Write Error Log Suppression (QUIC)**: Fixed write error log flooding in the QUIC (runH3) transport path. Both WebSocket (runH1) and QUIC (runH3) write errors are now rate-limited to one log message per minute globally, with suppression counts reported to reduce noise during backend outages.

---

## [v3.23.0-fix.18.4] — unreleased

### Added
- **Proactive JWT Renewal**: The provider now checks the JWT expiry once per hour. When the token is within 48 hours of its `exp` claim, it proactively calls the auth API for a replacement and writes it to disk — no restart, no exit-78 blip. The check runs immediately at startup and every hour after. If the API is temporarily unreachable, it retries on the next cycle.
- **shmLogFatal**: All fatal error paths now write a `FATAL [exit <code>]: ...` line directly to the ramlog file before terminating (bypasses the pipe goroutine, so the message is never lost to a race on exit). Also writes to stderr for Docker logs. Works regardless of whether ramlogs are enabled.
- **Unique Exit Codes**: Every failure path now has a documented exit code so operators can triage from the exit code alone. See `FORK_CHANGES.md#exit-code-reference` for the full table.

### Fixed
- **Ramlog Race on Fatal Exit**: When the provider exited with code 78 (expired JWT), the error message was written to the stdout/stderr pipe but the process often died before the ramlog goroutine could flush it to `/dev/shm/urnetwork.log`. `shmLogFatal` writes directly to the file, sidestepping the race entirely.

---

## [v3.23.0-fix.18] — 2026-06-07

### Added
- **Unified Proxy Telemetry**: Completely overhauled the proxy tracking system. "Total Tx/Rx" now reflects the exact raw bytes on the wire for ALL traffic types (H1, H3, and NAT), providing 100% accurate billing vs wire-usage transparency.
- **Dialer Session Tracking**: The `CLIENTS` counter and `clients=N` log field now track active connections at the dialer level. This ensures that internal provider heartbeats and platform transports are correctly reflected in the load metrics, resolving the "clients=0" confusion on idle/health-check nodes.
- **Proxy Session Timers**: Added tracking for connection longevity. A new "MAX AGE" column in the traffic report and an `age=...` field in logs help identify zombie or stuck connections across the fleet.
- **Docker Built-in Aliases**: Added `proxy-traffic` and `logs` commands directly to the container. Operators can now use `docker exec -it <name> logs` to instantly tail RAMLOGS (resolving the empty `docker logs` issue) and `proxy-traffic` for quick load checks.
- **JWT Smart Refresh**: Implemented local `exp` claim validation and self-healing shell logic. Providers now detect expired tokens before network calls, exiting with code 78 to trigger automatic re-authentication in entrypoint scripts.

### Fixed
- **NAT Bandwidth Visibility**: Fixed a bug where NAT session bandwidth was not being included in the "TOTAL (TX/RX)" columns of the traffic report.
- **Counter Double-Counting**: Removed redundant atomic increments across `ip.go` and `transport.go`, consolidating all session and wire-traffic tracking into a single atomic source of truth in the dialer layer.
- **Auth Panic Guard**: Replaced multiple `panic` calls in `provideAuth` with structured error returns. Added nil-guards for `authClientResult` to prevent crashes on malformed API responses.

---

## [v3.23.0-fix.17] — 2026-06-05

### Added
- **Proxy Hot-Reload**: Live add/remove proxies via `urnet-tools proxy refresh` and `urnet-tools proxy remove-dead` without restart. Proxy slots are now stable across reloads.
- **Provider Logs Command**: Added `urnet-tools logs` to stream current RAMLOGS buffer and tail live logs automatically.
- **Per-Proxy Bandwidth Tracking**: Tracks cumulative billable and total bandwidth per proxy, visible via `urnet-tools proxy traffic`. Survives RAMLOGS rotation.
- **Active NAT Session Tracking**: The `[net][s]select` logs and traffic report now include a `clients=N` field to track active NAT sessions multiplexed through each proxy.
- **E2E Post-Quantum Encryption**: Ported upstream PR #183 adding ML-KEM/Kyber hybrid encryption and hardened `CloseContract` delivery (disabled by default in this release).
- **Global Tool Versioning**: `urnet-tools` subcommands now accept a `-t <tag>` flag for pinning to specific versions.

### Fixed
- **[net][s]select Error Spam**: Implemented rate-limiting for `[net][s]select:` error logs during backend outages. Errors are now suppressed to one log line per minute with a suppression count.
- **Clients Counter Bug**: Fixed a regression from the rc.1 pre-release where the clients counter was not being copied into bandwidth snapshots, causing it to display as 0.

---

## [v3.23.0-fix.16] — 2026-06-02

### Added
- **Dead-Proxy Health Report**: The `[health]` heartbeat now emits `[health][proxies]` lines listing `dead` (never authenticated) and `degraded` (worked before, down now) proxies, plus `recovered`/`lost` and `lifetime_recovered`/`lifetime_lost` counters that make the hourly retry pulse's effectiveness visible. A `[pulse]` marker logs each retry sweep. Full dead/degraded lists and a transition history are mirrored to `proxy_health.state` and `proxy_health.log` on the config volume (survives RAMLOGS), readable via `urnet-tools proxy health` (host) or `proxy-health` (Docker).
- **Per-Proxy Health Tracking**: The `[net][s]select` log now includes the proxy index and IP address when running a proxy list (e.g., `proxy[42] (1.2.3.4:1081) [fragment] success=100 error=2`). This allows operators to easily identify and remove failing or "black hole" proxies from their deployment.
- **Active Connection Counter**: Added `connections=N` to the `[health]` heartbeat log. This provides real-time visibility into the number of active TCP and UDP proxy sessions directly from the standard output.
- **Active Proxy Counter**: Added `proxies=N` to the `[health]` heartbeat log, counting authenticated proxy transports currently live on the platform. Unlike `connections` (end-user NAT sessions), this reflects how many proxies from your list are actually working, so a node with no users still reports a non-zero value (e.g. `connections=0 proxies=1188`).

---

## [v3.23.0-fix.15.4] — 2026-05-29

### Added
- **Force Update Flag**: `urnet-tools update -f` (or `--force`) now bypasses the version check and re-downloads/reinstalls even if the installed version matches the available version. Useful when a release tag is re-tagged with updated binaries or for manual recovery.

---

## [v3.23.0-fix.15.3] — 2026-05-29

### Fixed
- **Log Spam**: Removed redundant "Reporting to dashboard" log that was emitted on every auth retry, causing noise during startup or API errors. The `client_id` and `instance_id` logs already signal successful provider startup.
- **[r]drop Rate-Limiting**: Implemented rate-limiting for `[r]drop` errors, now suppressed to 1 per minute globally with suppression count. Prevents log flood during backend timeouts (similar to existing `[t]auth` and `[contract]oob` suppression).

### Documentation
- **README Restructure**: Major overhaul of the README for better clarity and organization. Moved detailed technical guides (Installation, Docker, Scaling, Tuning, Configuration) into a dedicated `/docs` directory to keep the main page focused on essential information.

---

## [v3.23.0-fix.15.2] — 2026-05-28

### Documentation
- **README Standardization**: Overhauled all `docker run` and `docker compose` examples to include optimized sysctls and automatic hostname detection by default.
- **Improved Clarity**: Standardized container names to `urfix` and volumes to `${NAME:-urfix}` for safer copy-pasting. Corrected the environment variables table to reflect refined identity logic.

### Fixed
- **Dashboard Reporting**: Optimized identity logic to avoid redundant `IP @ IP` strings. If no name is provided, only the redacted public IP is reported.

---

## [v3.23.0-fix.15] — 2026-05-28

### Added
- **Installer Root Guard**: The Linux installer now detects if it is being run as root and offers an interactive menu to create a dedicated service user (`urnet`) with the correct permissions. This prevents "Failed to connect to bus" errors caused by root's lack of a user session bus.
- **Assisted User Setup**: Automatically handles user creation, admin group detection (`wheel` or `sudo`), and systemd lingering enablement across diverse Linux distributions.
- **Hardened User Hand-off**: Implemented a robust `runuser` mechanism that handles SELinux-enforcing environments (like openSUSE and AlmaLinux) by ensuring correct environment propagation (`XDG_RUNTIME_DIR`, `DBUS_SESSION_BUS_ADDRESS`) and directory transitions.
- **Automatic Server Hostname Reporting**: Containers can now automatically report the host's actual server name via the `HOST_HOSTNAME` environment variable (e.g. `-e HOST_HOSTNAME=$(hostname)`).

### Fixed
- **Dashboard Identity Format**: Refined the identity reporting format to strictly follow `Name @ IP [Version]`. Version strings are now consistently enclosed in brackets, and random 12-char hex container IDs are automatically hidden and replaced with "provider" to keep the dashboard clean.
- **Timezone Consistency**: Standardized the default timezone to `America/Tijuana` across all entrypoint scripts (`start_jwt.sh`, `start_stable.sh`, `start_nightly.sh`) for consistent log timestamps and update watcher timings.
- **Proxy Command Syntax**: Fixed a bug in `urnet-tools proxy add` where an extra argument shift caused the file path to be misidentified as a command.
- **Auto-Tune Log Spam**: `[tune] auto-profile` was logged once per proxy server on startup instead of once per process. With large proxy lists this produced thousands of identical lines. The log is now emitted exactly once; per-proxy settings application is unchanged.
- **Eco Monitor Duplication**: The eco memory monitor goroutine was started inside the per-proxy loop, spawning one monitor per proxy. Under memory pressure, all copies would log the same `[eco]` line and call `runtime.GC()` simultaneously. The monitor now starts exactly once per process regardless of proxy count.

### Documentation
- **User-Level Service Guide**: Updated README with instructions on the new recommended non-privileged deployment path.
- **Generic Server Naming**: Standardized documentation to use generic node references for privacy.

---

## [v3.23.0-fix.14.4] — 2026-05-28

### Documentation
- **Streamlined Multi-Container Scaling**: Documented the "Shared JWT" method for running three nodes in a single `docker-compose.yml` with one auth code and shared storage.
- **Improved RAM Logging Guide**: Added a comprehensive `docker run` sample command with all common flags.
- **Expanded Outage Alerting Guide**: Added a detailed `docker run` example for setting up Discord/Slack/ntfy webhooks.

### Added
- **Environment Variable Authentication**: Added support for `URNETWORK_AUTH_CODE`. This allows providing auth tokens (especially those starting with dashes) without command-line parsing issues in Docker.
- **Dashboard Identity Reporting**: All provider builds (JWT, Stable, Nightly, and Pelican) now automatically detect their public IP (via `ip.me`, with a 5s timeout) and report `NodeName @ redacted-IP [Version]` to the backend for easier identification. The IP is redacted to `first.x.x.last`. This is always on and requires no configuration; it is distinct from the opt-in `ENABLE_IP_CHECKER` diagnostic, which logs the full IP locally.

### Fixed
- **Shared-volume crash safety (jwt build)**: The provider restart loop no longer deletes the JWT after repeated crashes. In the shared-config multi-node model that would have deauthenticated the entire stack with no automatic recovery (the auth code is single-use). After repeated crashes the container now exits cleanly for Docker's restart policy to cycle it, leaving the session intact.
- **Restart loop reliability (jwt build)**: Fixed a `provide || true` pattern that made the crash counter always read success, so the in-script restart/backoff never engaged on a real crash.
- **Multi-node startup race**: The 3-in-1 scaling guide now uses a healthcheck on the first node plus `depends_on` so secondary nodes wait for the shared JWT instead of crash-looping on first boot.
- **Graceful ZRAM handling**: Systems with kernels that don't include zram support (e.g., Oracle Linux UEK) now complete `optimize` successfully. ZRAM is skipped with a simple warning; other OS optimizations (sysctl, ulimits) continue normally. Users on Ubuntu can optionally install Zabbly kernel to gain zram support.

## [v3.23.0-fix.14.2] — 2026-05-28

### Fixed
- **Update command reliability**: Fixed silent update failures on systems missing `jq` or `python3`. Update now fails loudly with clear instructions to install missing JSON parsing tools instead of reporting "up-to-date" when it couldn't verify version dates.

## [v3.23.0-fix.14.1] — 2026-05-28

### Fixed
- **Ubuntu 20.04→24.04 upgrade compatibility**: Hardened `setup_zram_manual()` fallback for systems where the zramswap service fails after distro upgrades. Now tries dynamic module allocation first, implements module reload recovery on disksize config failure, and adds lz4 compression fallback if zstd is unavailable. Adds sysfs permission checks and timing delays to prevent race conditions.

## [v3.23.0-fix.14] — 2026-05-27

### Added
- **Auto-Tune Performance Profile**: New `URNETWORK_PROFILE=auto` dynamically selects buffer sizes and contract floors based on available RAM (Low/Balanced/Performance tiers). Automatically enables Eco Mode on RAM-constrained systems and enables RAM Logging if slow disk I/O is detected. Managed via `urnet-tools auto on/off`.
- **System Optimizer**: New `urnet-tools optimize` command (requires root) to apply "Golden Fleet" network tuning to the host:
  - **Auto-Installation**: Automatically installs `conntrack-tools` and `zram` on supported distros.
  - **Interactive Protection**: Detects pre-optimized states and asks for confirmation before overriding (skip with `-f`).
  - **Boot Persistence**: Configures `/etc/modules-load.d` to ensure `nf_conntrack` loads early.
  - Ulimit bumped to 1,048,576.
  - Conntrack max raised to 2,097,152.
  - TCP established timeout reduced to 1 hour (from 5 days).
  - Enabled **BBR** congestion control and **Fair Queuing (fq)** for improved network throughput.
  - Expanded local port range and enabled TCP port reuse.
- **System Auditor**: Provider now checks OS limits (ulimit, conntrack) and performs a dynamic Disk I/O test on startup. Logs high-signal warnings for suboptimal host limits or low disk space.
- **Message pool auto-sizing**: `InitialMessagePoolByteCount` now scales to RAM/32 at startup (floor 8 MiB, cap 256 MiB) instead of the hardcoded 1 MiB default. The 1 MiB default is far too small for large proxy list deployments — almost every packet above the pool cap fell back to a fresh GC allocation, adding unnecessary GC pressure. Skipped for `lowmem` profile and when `--max-memory` is set explicitly. Logs `[pool] message pool NMiB (RAM=NMiB)` once at startup.
- **Health heartbeat**: logs `[health] uptime=X profile=Y heap=ZMiB sys=WMiB` every 5 minutes. Passive liveness confirmation and heap trend visibility without external tooling. Interval configurable via `URNETWORK_HEALTH_INTERVAL`.

### Changed
- **Outage detection and alerting**: a background watcher polls `IsBackendDegraded()` every 30 seconds and logs `[outage] backend degraded` / `[outage] backend recovered` on state transitions. Runs always, no configuration required.
  - Requires 10 consecutive failures (5 minutes) before firing `outage_start` to eliminate false positives from brief network blips.
  - Requires two consecutive clean polls before firing `outage_clear` to avoid premature all-clears during brief mid-outage lulls.
  - Per-event 5-minute cooldown prevents webhook spam when the backend flickers at the recovery boundary.
- **RAM Log Tail Depth**: `urnet-tools logs` now displays the last 250 lines of history (up from 10) when in RAM logging mode.

### Fixed
- Fixed a potential panic in the health monitor when reading metrics on certain Go versions.
- `[turbo]` startup log now fires once at provider startup instead of once per proxy goroutine.
- `provide()` was missing a `ResizeMessagePools` call when `--max-memory` was set.
- **Watchtower Persistence**: `start_jwt.sh` now correctly reuses existing sessions, preventing "Invalid auth code" panics after image updates.
- **Installer date parsing**: Fixed Python 3.10 fromisoformat() error when parsing GitHub release dates with ISO 8601 `Z` timezone suffix.
- **Root installation handling**: Installer no longer exits on systemd enable failure when running as root in Docker containers (no user session bus). Warns gracefully instead.
- **Systemd lingering**: `urnet-tools optimize` now auto-enables lingering (`loginctl enable-linger`) for the detected user, ensuring systemd --user services persist after logout. The installer defers this to optimize (which already prompts for sudo if needed) to keep the install step zero-privilege.
- **Installer Robustness**: Fixed "No download URL" errors by implementing a robust `latest` tag resolution fallback (using GitHub redirects) and direct URL construction. This bypasses issues where the GitHub API returns malformed JSON.
- **Proxy Management**: Added `urnet-tools proxy add <file>` and `urnet-tools proxy clear` commands to simplify bulk proxy operations.
- **Robust ZRAM Deployment**: Implemented a "Universal Manual Fallback" for ZRAM that uses direct kernel commands (`zramctl`, `swapon`) if the distro-specific systemd service fails. Ensures ZRAM works reliably across all environments.

---

## [v3.23.0-fix.13] — 2026-05-27

### Fixed
- JWT is no longer deleted on every container start in `start_stable.sh`. The startup script now checks for an existing JWT at `/root/.urnetwork/jwt` and skips authentication entirely if one is found. This makes container restarts and Watchtower image updates seamless — the provider starts immediately without re-hitting the auth API. A persistent volume at `/root/.urnetwork` is required for this to survive container recreation.
- Auth failures in the provider binary no longer `panic` (which produced unreadable stack traces in Docker logs). They now print a clean error message to stderr and exit with code 1, allowing the shell restart loop to handle retries. Auth code failures include a hint about volume persistence.
- Provider binary now exits cleanly after 10 consecutive auth API rejections (expired or revoked JWT) so the shell restart loop can delete the JWT and re-authenticate. Previously the binary looped internally forever, making recovery impossible without manual intervention.
- Crash loop in `start_stable.sh` now calls `func_do_login` (not `func_check_credentials`) after clearing a bad JWT, so re-authentication actually runs.
- `urnet-tools logs` now correctly routes to `/dev/shm` when eco mode is active. Previously it checked for `lowmem` only, so eco users were tailed against journald (empty) instead of the RAM log.
- Auth error paths in `provider/main.go` (`os.UserHomeDir`, `os.MkdirAll`) converted from `panic` to clean `os.Exit(1)` with descriptive stderr messages.
- Auto-update timer no longer silently dead after install or reinstall. The install script was using `systemctl --user enable` instead of `enable --now`, so the timer was registered but never started. On long-running servers that hadn't rebooted, it never fired.

### Added
- Turbo mode (`URNETWORK_PROFILE=turbo-v4` / `turbo-v8`): raises the TCP Accordion window ceiling from 1 MiB to 4 MiB (V4) or 8 MiB (V8), removing the mathematical per-connection limit that existed because throughput is bounded by window/RTT.
  - Significantly higher theoretical ceilings for low-latency paths.
  - Transfer-layer resend and receive queues scale with the window (8 MiB for V4, 16 MiB for V8) so they don't become the new bottleneck.
  - IP and transfer goroutine buffer depths doubled (512 and 64 respectively).
  - WebRTC DataChannel buffer set to 2× window size per peer.
  - Contract ramp accelerated: `ContractTransferByteSeqScale` 4 → 2 (full speed in 2 contracts instead of 4).
  - GOGC raised to 200 with no GOMEMLIMIT — lets the heap breathe on RAM-rich boxes.
- `urnet-tools turbo <v4|v8|off>`: toggles turbo mode on the systemd provider service. Bare `urnet-tools turbo` prints current state.
- Docker `TURBO=v4` / `TURBO=v8` environment variable: single env var support for containers. The entrypoint translates it to `URNETWORK_PROFILE` before exec; GOGC is handled internally by the binary.

---

## [v3.23.0-fix.12] — 2026-05-26

### Fixed
- Raised `lowmem` mode initial contract size from 16 KiB to 256 KiB. The 16 KiB floor forced constant contract renegotiation that hurt throughput and earnings without meaningfully reducing RAM usage.

### Added
- Eco mode (`URNETWORK_PROFILE=eco`): GC-tuned memory profile for providers on RAM-constrained systems. Sets GOMEMLIMIT to 75% of detected RAM (cgroup-aware; reads cgroup v2/v1 limits so Docker `--memory` containers get the correct ceiling), enables `GOGC=50`, and leaves all buffers and contract sizes untouched so throughput and earnings are unaffected.
- `runEcoMemoryMonitor` goroutine: watches available memory every 30 seconds and dynamically tightens GC pressure when RAM is low — `GOGC=25` under pressure (<300 MiB available), `GOGC=10` at critical (<150 MiB) — then relaxes when it recovers. Hysteresis prevents oscillation. Inside Docker containers, uses cgroup headroom rather than host `MemAvailable` so pressure detection fires correctly.
- `urnet-tools eco <on|off>`: toggles eco mode on the systemd provider service. Merges eco-specific env vars into the existing override.conf rather than overwriting it, preserving other settings such as ramlogs.

---

## [v3.23.0-fix.11] — 2026-05-22

Productionizes the experimental work from the `v3.23.0-beta.1` pre-release (automated proxy recovery pulse and smart exponential backoff), folding it into main.

### Added
- Autonomous proxy recovery via an hourly global pulse (`pulse.go`). A pulse fired every 60 minutes wakes all goroutines blocked on `Pulse()`, so proxies stuck in exponential backoff recover without a provider restart.
- Exponential backoff (5s up to 1h cap) for parallel route selection; on pulse, failure counts and dialer health reset so blacklisted routes get a fair retry.
- Pulse integration and matching backoff for the P2P reconnect loop, which fix.10 did not cover.

---

## [v3.23.0-fix.10] — 2026-05-22

### Fixed
- Prevented bandwidth leak during backend API outages by gating retries when the backend is degraded:
  - Contract retry storm: `CreateContract` no longer launches API goroutines every 5s when degraded.
  - Transport reconnect storm: H1/H3 auth-error loops use exponential backoff (5s to 60s cap) instead of a near-instant retry timer.
  - Added `lastBackendFailNano` for accurate degraded-state detection without log-rate-limit flicker.
  - Degraded state clears immediately on successful reconnect rather than after a 60s timeout.

---

## [v3.23.0-fix.9] — 2026-05-21

### Fixed
- Limited resend amplification during backend outages (`MaxResendCount=16`, `MultiRaceClientCount=2`) so the resend queue can't grow unbounded when the API is unreachable.

### Added
- `urnet-tools update` now self-updates from GitHub instead of reinstalling the current version.
- Auto-update default interval changed from daily to weekly (Sunday midnight UTC).
- `urnet-tools update` no longer stops a running provider; the binary is updated on disk and you're prompted to restart when convenient.
- Documented `URNETWORK_RAMLOGS` and `URNETWORK_PROFILE=lowmem` in the Docker README, plus log rotation defaults and a RAM Logging section.

---

## [v3.23.0-fix.8] — 2026-05-20

### Fixed
- Rate-limited `[t]auth error` and `[contract]oob err` log spam during backend outages to one line per minute globally across all proxy instances
- A suppressed-count suffix (e.g. `(3,952 suppressed)`) is appended when the outage clears so no errors are silently dropped

---

## [v3.23.0-fix.7] — 2026-05-08

### Added
- Lowmode and RAM logging documentation added to README

---

## [v3.23.0-fix.6] — 2026-05-08

### Added
- `URNETWORK_RAMLOGS=1` environment variable — redirects provider logs to `/dev/shm/urnetwork.log` (RAM disk, 1MB cap) to eliminate disk I/O overhead
- `URNETWORK_PROFILE=lowmem` environment variable — enables RAM logging plus reduced buffer sizes and dynamic `GOMEMLIMIT` (85% of system RAM) for memory-constrained nodes
- `urnet-tools ramlogs on/off` command — toggles RAM logging independently of lowmode
- `urnet-tools lowmode on/off` command — toggles the full lowmem profile
- Dynamic `GOMEMLIMIT` calculation in lowmode (was previously a fixed value)

### Fixed
- ARM64 build failure caused by missing architecture-specific `dup2` implementation
- Release workflow and Dockerfile updated to build the full provider package correctly

---

## [v3.23.0-fix.5] — 2026-05-07

### Added
- One-liner install/uninstall commands in README
- Installation summary now shows technical improvements on first install
- Guidance for enabling systemd lingering so provider survives logout
- Auto-update timer cleanup on uninstall

### Fixed
- Auth error logging improved — errors are now visible without requiring verbose flags
- Panic on `proxy add` command prevented
- Various installer output and formatting improvements

---

## [v3.23.0-fix.4] — 2026-05-07

### Fixed
- Context cancellation return type corrected in provider
- Installer lingering instructions cleaned up

---

## [v3.23.0-fix.3] — 2026-05-04

### Added
- `CreateContractTimeout` increased from 30s to 60s to prevent stream drops during signaling spikes
- `ContractFillFraction` tuned from 0.8 to 0.7 for more headroom before contract exhaustion
- Custom installation script (`Provider_Install_Linux.sh`) with `urnet-tools` management suite
- Release workflow to build and publish provider binaries as GitHub release assets

### Fixed
- Docker image version now correctly reflects the build tag (was hardcoded to fix.1 in all images)
- Git tags are now fetched during CI builds so version extraction works correctly

---

## [v3.23.0-fix.2] — 2026-05-04

### Added
- Dynamic TCP window scaling (Accordion logic) — windows start at 4KB on idle connections and double up to 1MB under active throughput, then shrink back after 30s of inactivity

---

## [v3.23.0-fix.1] — 2026-04-30

### Added
- `InitialContractTransferByteCount` increased from 16 KiB to 256 KiB, eliminating the 13,107-byte effective capacity ceiling that caused excessive contract renegotiation and reduced earnings
- Expanded internal message pools (16KB, 32KB, 64KB) to reduce garbage collector pressure during high-throughput transfers
- IP buffer depth increased from 64 to 256 to absorb burst traffic without packet drops
- `[net][s]select` serial-select log promoted from Debug level 2 to INFO — one line per successful connection, visible without `-v`
- Multi-architecture Docker image (AMD64 + ARM64) with vnStat traffic monitoring integration
- CI/CD pipeline via GitHub Actions pushing to GHCR

---

## [v3.23-stock] — 2026-04-30

Baseline snapshot of the upstream URnetwork v3.23 provider before any modifications.