# 📜 URnetwork Provider — Log Message Reference

A plain-language guide to every log line you'll regularly see running urnetwork providers, whether binary or Docker. Examples are drawn from real production deployments.

---

## SMTP security

`[security][smtp] block reason=smtp connection limit` means an authenticated remote client reached 60 submission connections in a rolling hour on this provider, or the provider's 1,024-client table has no free slot for a new client. Refused connections do not count. The fixed table has no memory-ledger charge in this line. The log is sampled.

## Extender discovery

The `[extender] discovery started` line says the feed and gossip mesh are active. `discovery started in feed-only mode` says the feed is active and gossip is refused. `discovery stopped` says both services are refused again. `discovery could not start` gives the reason and the next retry delay; both services remain refused while it retries. Lines tagged `[gossip]` report peer dial attempts, dial failures, mesh connection drops and health transitions. Dial failures and rejected peer messages are rate limited.

`[gossip] peer=%s network=%s role=%s listen_addrs=%d operator_addrs=%d started` logs once when the gossip node comes up, recording the peer ID, network host, role and the counts of listen and operator addresses so logs can be matched to a node without querying the control socket.

`[gossip]connect <peer> class=<class> err = <error>` reports the first dial failure for a peer and class at normal log level. Repeated failures of the same class are logged at verbosity 1. A successful connection resets the class. Classes include `timeout`, `refused`, `canceled`, `backoff`, `no_addrs`, `gated` and `other`.

## 📊 System Auditor & Smart Auto

```
[audit] Running system checks...
[audit] Conntrack Max: 65536 (Suboptimal! Target: 2097152)
[audit] Hint: System is not optimized for high volume. Run 'urnet-tools optimize' to fix.
[audit] Disk write speed: 22.4 MB/s (1024MB sync test)
[audit] Auto-enabling RAM logs due to slow disk I/O.
[tune] auto-profile: detected 1969 MiB RAM; applying 'Balanced' settings
```

Fires **once per process** at startup when `URNETWORK_PROFILE=auto` is set, regardless of how many proxy servers are loaded. (Prior to fix.15, this line fired once per proxy server, producing thousands of identical lines on large proxy lists.)

| Message | Meaning |
|---|---|
| `[audit] Suboptimal...` | The host OS has low limits (default ulimit or conntrack). This will throttle connections under heavy load. |
| `[audit] Disk write speed...` | Result of the 1GB cache-busting stress test. |
| `[audit] Auto-enabling RAM logs...` | The provider decided your disk is too slow and moved logs to `/dev/shm` to protect network performance. |
| `[tune] auto-profile...` | Confirms which performance tier (Low/Balanced/Perf/Extreme) was selected based on detected RAM. |

---

## 🚀 Provider Startup

```
❤️ [startup] provider version=v3.23.0-fix.24.34
```

Emitted exactly **once per provider process**, early in the startup sequence before any proxy work begins. This line confirms the exact binary version that is running.

| Field | Meaning |
|---|---|
| `version` | The provider binary version (from `-ldflags -X main.Version=...`). In Docker this matches the image tag; after `urnet-tools update` it reflects the updated binary. |

> [!NOTE]
> Docker deployments also log `[INFO] Running UrNetwork build v...` from the startup script; the `[startup]` line makes the same information available in bare-metal/binary installs and is written to RAMLOGS when enabled.

The existing `client_id` and `instance_id` lines are printed separately, once per proxy, and are unchanged by this log line.

### Launch ranking

```
💰 [startup] earnings ranking: 588 of 812 proxies have earnings history, 34 URL-sourced promoted to launch with the file list, top earner 203.0.113.9:1080 at 4.1 GB
💰 [startup] earnings ranking: no history yet, launching by warmth and source only
```

Emitted once per process, after the proxy list is resolved. The provider now
keeps a per-proxy record of billable traffic that survives restarts, and this
line reports what that record currently holds.

| Field | Meaning |
|---|---|
| `N of M proxies have earnings history` | How many of this launch set the node has ever observed earning. |
| `top earner` | The highest-scoring proxy and its score. |

The score is billable bytes with a one-week half-life, persisted to
`~/.urnetwork/proxy_earnings.json` and written at most every 15 minutes. A
proxy that stops earning decays out of the record on its own, so it reflects
what earns now rather than what earned once. The file is capped at 20,000
entries, with the lowest scorers evicted first.

Launches are ordered by three rules, in this order:

1. **Warmth.** A proxy holding a valid client JWT dials before one that must
   mint a fresh identity. Warmth comes first deliberately: minting is
   rate-limited, so a rich but cold proxy jumping the queue would spend a
   scarce mint slot and stall warm identities that could have dialled
   straight through. A warm URL-sourced proxy therefore launches before a
   cold file proxy.
2. **Trusted provenance.** Within a warmth tier, file-sourced and internal
   proxies launch first. A URL-sourced proxy joins them once its earnings
   score passes 64 MiB, at which point it is a known earner rather than an
   unproven address off a public list. That is the `promoted` count.
3. **Earnings.** Within one tier and group, the bigger earner dials first.

Among cold proxies, one unproven URL-sourced proxy is interleaved after
every five trusted cold proxies, so unproven addresses still get tried and
can build a history instead of waiting behind the whole cold list.

> [!NOTE]
> A node needs roughly a week of uptime before the record means much. A
> fresh node orders launches by warmth and source only and reports
> `no history yet`. That is expected on a first run and until the provider
> has observed billable traffic. It is not an error.

### Control socket bind and retry

The provider binds `~/.urnetwork/provider.sock` at start. When another process still holds the socket, the provider keeps trying. It also checks its bound socket every 30 seconds and binds again when the socket stops answering. These lines show each step:

```
⚠️ [control] control socket <home>/.urnetwork/provider.sock already has a live listener (live listener); is another provider instance running?; urnet-tools cannot reach this provider yet, trying again every 1s
⚠️ [control] failed to bind the control socket, trying again every 1s: control socket chmod: <error>
⚠️ [control] socket <home>/.urnetwork/provider.sock does not answer, binding it again
[control] control socket bound after 3 failed attempts
```

`<home>` is the home directory of the user that runs the provider.

| Line | When it appears | Meaning and what to do |
|---|---|---|
| `control socket <path> already has a live listener (live listener); ...` | At the first failed bind while another process holds the socket, then about once a minute while it still does. | The old provider is usually still shutting down after a restart. The new provider keeps running and binds the socket when the old one exits. If the line stays after the old process should be gone, run `sudo urnet-tools providers --all` to look for a second provider of the same user. |
| `failed to bind the control socket, trying again every 1s: <error>` | After start, at the first failed bind for a reason other than a live listener, then about once a minute. The error names the step that failed: `control socket listen`, `control socket chmod`, `control socket ACL`, or the error from removing a stale file. | Check the owner and permissions of `~/.urnetwork`. The provider keeps trying until the step succeeds. |
| `socket <path> does not answer, binding it again` | Each time the 30 second check finds the bound socket silent or its file gone. The bind attempt follows. A failed bind logs one of the lines above. | The provider recovers without a restart. If the line repeats often, something keeps removing or replacing `provider.sock`. |
| `control socket bound after <n> failed attempts` | When a bind succeeds after one or more failed attempts. `<n>` counts the failed attempts since the last success. | The socket is up. No action is needed. |

After a bind that happens later, the provider merges the queued changes again, as it does at start. A line such as `applied <n> queued override(s) from <claimed file>: <list>` can follow. The `control socket listening <duration> after the queue merge` line does not appear after a later bind, because it times the startup bind only.

---

## ⚙️ Settings Changes (v31+)

Every change that reaches the provider is logged at the provider, so an
operator can confirm from the node's own log that a setting registered with
the daemon rather than trusting the CLI's exit code.

```
⚙️ [control] set profile=v8 (was unset)
⚙️ [control] cleared profile (was v4)
[metrics] started Prometheus /metrics on 100.64.0.10:9100
[metrics] stopped Prometheus /metrics
```

The failure paths log too, because a refused change is exactly when an
operator most needs the log to explain why their setting did not take:

```
❌ [control] set profile=nope rejected: unknown profile
❌ [control] set gogc=50 failed to persist, rolled back: no space left on device
❌ [control] set colour=blue rejected: unknown control key
❌ [control] set gogc=50 refused: the control queue <file> in state directory <dir> cannot be read safely: ...
❌ [control] clear gogc refused: ...
❌ [control] audit on refused: ...
⚠️ [control] set gomemlimit=2GiB (was 1GiB) persisted but live apply failed, takes effect on restart: ...
🔒 [control] rejected connection: peer uid does not own this provider
```

| Line | Meaning |
|---|---|
| `set <key>=<value> (was <old>)` | Applied and persisted. `unset` as the old value means the key had no prior setting. |
| `cleared <key> (was <old>)` | Key removed, default restored. |
| `rejected` | Validation refused the value, or the key is unknown. Nothing changed. For an unknown key, check the spelling and that the tool and the provider are the same version. |
| `set` / `clear` / `audit` `refused: <reason>` | The provider could not apply the queued changes ahead of this command, so it did not apply the command either. Check the permissions of the state directory and the process's open files, then send the command again. |
| `failed to persist, rolled back` | The write failed and the in-memory value was reverted, so the log and the daemon agree. |
| `persisted but live apply failed` | Stored, but the running process could not adopt it. It takes effect on the next restart. |

The provider applies a queued change once. At start it renames `pending_overrides.json` to `pending_overrides.claimed.<seq>.<id>`, applies that batch, saves the values together with a receipt for the batch, then deletes the claimed file. The new claim takes a sequence one past the highest of the saved high-water mark, every receipt, the on-disk names and every superseded key record, so a record left by an old claim cannot declare a newer queued value dead. A claimed file with a receipt is never applied again, so a crash, a restart, a hot swap or a socket write in between cannot replay a value. A socket `set`, `clear` or `proxy audit` command first applies the queue, then writes its own value, so a queued value for the same key does not replay over it. The provider never stops because of the queue. The provider keeps at most 8 unapplied claimed files in the state directory and claims no new batch past that.

Queued changes, made while no provider was listening, log at the next start:

```
⚙️ [control] applied 2 queued override(s) from pending_overrides.claimed.00000000000000000001.4f1c0a9e7d2b4c6f8a0e2d4b6c8a0e2d: profile=v8, cleared gogc
[control] rejected queued override (key="gogc" op="set"): gogc: must be a non-negative percentage. Kept in pending_overrides.rejected.json
[control] control socket listening 8ms after the queue merge
⚠️ [control] queued set gomemlimit: live apply failed, takes effect on restart: ...
⚠️ [control] carrier live apply failed: ...
```

| Line | Meaning |
|---|---|
| `applied <n> queued override(s) from <claimed file>: <list>` | The start took these settings from the queue; the file is the claimed queue file (`pending_overrides.claimed.<seq>.<id>`) the batch was read from. Each key is named. |
| `rejected queued override (key=<k> op=<set\|clear>)` | The provider refused that entry. The line prints before the archive write. The provider then appends the value, the reason (cut at 200 bytes on a character boundary) and the time to `pending_overrides.rejected.json`, which keeps the newest 50 entries, and `urnet-tools status` shows a warning row while the archive holds entries. If the write fails, the claimed file stays for a later retry and `status` cannot report that refusal. |
| `value too large (max 4096 bytes)` | The reason for a queued `set` value over 4 KiB. The provider checks a queued value the way the socket checks it, so a size the socket refuses cannot arrive through the queue either. The op is never applied, and it is archived in `pending_overrides.rejected.json` with this reason (see the line above for a failed archive write). |
| `failed to acquire pending_overrides.json lock, skipping merge` | The provider could not take the client's lock, normally a permission problem on the state dir. The queue is left for the next start. |
| `failed to create <dir> dir, skipping merge: <error>` | The state directory does not exist and could not be created, so the queue was not read. Fix the permissions of the home directory. |
| `control socket listening <duration> after the queue merge` | The clock starts just before the startup queue merge and stops after the bound socket's second queue read and its live effects. The provider must take the queue lock and accept the command. The provider applies an accepted live setting as soon as it reads it from the startup queue. It stores an accepted restart-only setting for the next start. If it cannot take the lock, it logs `failed to acquire pending_overrides.json lock, skipping merge` and leaves the queue for the next start. If it refuses a command, it logs `rejected queued override (key=<k> op=<set\|clear>)` and archives it in `pending_overrides.rejected.json`. The listening line also appears in both cases. The tool queues a change when discovery reports that the provider is stopped and the socket is unavailable. If discovery sees a running provider and the socket fails to answer, the tool returns an error. The provider can process the queued change during startup if the write reaches the queue before the second read. If the write lands later, the change waits for another start. The tool makes no second socket attempt after it queues the change. |
| `queued <set\|clear> <key>: live apply failed, takes effect on restart` | The re-read at listen time stored the setting, but the running process could not adopt its live part. The value is persisted, so the next restart applies it. |
| `carrier live apply failed` | The extender role could not be replaced after the setting changed. The stored value still applies on the next start. |
| `claimed pending_overrides.json as <claimed file>` | The start renamed the queue to `pending_overrides.claimed.<seq>.<id>` before it applied the batch. A command written afterwards goes to a fresh `pending_overrides.json`. |
| `claimed <queue file> as <claimed file> but could not sync <dir>: <error>` | The queue was renamed to its claimed name and the running process still applies the batch. The directory sync failed, so after a power loss or system crash the claimed name is not guaranteed to survive. Check both `pending_overrides.json` and the claimed files before you decide whether the batch will be applied. |
| `failed to claim pending_overrides.json, leaving it in place to retry next start: <error>` | The provider could not rename the queue. One cause is the bound of 8 unapplied claimed files in the state directory. The queue stays as it is and the next start tries again. A socket command still lands and replaces any queued value for its key. |
| `could not archive the refused overrides from <claimed file> (<error>); committing the batch and keeping the claimed file until the refusals are archived` | The provider could not append the refused entries to `pending_overrides.rejected.json`. The accepted values still apply and are saved with their receipt. The claimed file stays until a later queue pass archives the refusals. |
| `applied queued overrides but kept the claimed queue file <path>: its refusals are not archived yet, and its receipt stops a replay` | The batch is applied and saved. The file is only a record of the refusals and applies nothing again. |
| `keeping the claimed override files whose refusals are not archived yet: <error>` | The drain probed `pending_overrides.rejected.json` once and cannot use it. Every refused batch is still committed and kept, and this one line explains it for all of them. Printed once per process, not once per kept file. A later drain probes the archive again. |
| `keeping the claimed queue file <path>: its refusals are not archived yet: <error>` | The drain found the archive usable, then could not append this file's refusals. Printed once per start. Fix the reason in the error, and a later pass archives the refusals and removes the file. |
| `keeping the claimed queue file <file>: it is already applied but cannot be read to archive its refusals: <error>` | The batch is applied. The file stays because its refused entries cannot be read yet. Fix the file's permissions, and a later drain removes it. |
| `failed to write pending_overrides.rejected.json: <error>` / `failed to replace ...` / `failed to encode ...` | The refusal archive could not be saved. Check the disk space and permissions of the state directory. |
| `removed the claimed queue file <path>, already applied` | A pass removed a claimed file whose receipt was already saved. Nothing was applied again. |
| `removed the claimed queue file <file> but could not sync <state dir>: <error>` | The running process deleted the file, but the directory sync failed, so a power loss or system crash can bring the file back. If the provider then stops applying queued changes at that file and names it in the log, remove the file. |
| `could not remove the claimed queue file <path> whose receipt is already persisted: <error>` | The file could not be deleted. The receipt stops a replay and a later pass tries the delete again. |
| `not appending to pending_overrides.rejected.json: it is not readable as a list of rejected overrides` | That file was left untouched for inspection. The refused entries are not archived, so the claimed file stays and the accepted values still apply. |
| `not appending to pending_overrides.rejected.json: the archive cannot be read` | The archive could not be read, so it was left untouched. The refused entries are not archived, so the claimed file stays and the accepted values still apply. |
| `<key> supersedes <n> unapplied queued override(s) for the same key` | A socket write changed a key that a queued batch still held unapplied, so the queued value will not replay. The count includes records that name a claimed file the provider could not read. |
| `dropped the queued override(s) for the key(s) this change writes from pending_overrides.json: the socket value is newer` | The queue file held an op for the key a socket command writes. The provider removed that op, because the socket command was accepted after it. |
| `skipped queued override (key=<k> op=<set\|clear>) from <claimed file>: a later socket write changed the same key` | The same decision when the claimed batch is applied later: the queued op loses to the newer socket write. |
| `could not restore the queued overrides in <queue file> after a failed change: <error>` | A socket command removed a queued op and then failed to save. The provider tried to put the queue file back and could not. The queued value for the changed key may be gone. Read `pending_overrides.json` in the state directory and queue again any change that is missing. |
| `could not clear <queue file> after a failed change: <error>` | Same case, for a queue file the command had removed whole. The provider could not delete it again. |
| `ignoring <name> in <dir>: its name is not a claimed queue file, and it holds no batch this provider can apply` | A file in the state directory starts with `pending_overrides.claimed.` but its name does not parse. It is skipped and never stops the queue. Printed once per start. |
| `<error>, leaving <file> in place for inspection` | The provider could not read the file or could not prove whether it was applied. Examples are a claimed file it cannot read, a claimed file with no matching receipt below the saved high-water mark, and an unreadable or malformed `pending_overrides.json`. Batches before it still apply. Nothing newer applies over it. A socket command still lands. Printed once per start. |
| `<error>, leaving <file> in place; it is not a batch this provider can apply` | The claimed file is provably malformed, so it can never apply and the queue behind it still applies in order. It stays on disk for inspection and is printed once per start. |
| `applied <n> queued override(s) in memory but failed to persist, rolled the values back and left the claimed queue file <path> in place to retry next start: <error>` | The state file could not be written. The values were rolled back, so nothing is half applied, and the next pass applies the claimed file. |
| `applied queued overrides but could not remove the claimed queue file <path>; its receipt stops a replay and the next merge removes it: <error>` | The batch was applied and saved, but the claimed file could not be deleted. The receipt stops a replay and the next pass removes the file. Check the state directory if the line repeats. |
| `❌ [control] set <key>=<value> refused: <error>` | A socket `set` was refused before it changed anything. The same line exists for `clear <key>` and `audit <action>`. It appears only in three cases: the provider cannot take the queue lock, cannot list the directory that holds the claimed override files, or cannot rewrite `pending_overrides.json` to drop the queued ops for that key. The error names the queue file and the state directory. |
| `the control queue <queue file> in state directory <dir> cannot settle this change: the claimed override files cannot be listed, so nothing older can be proven gone: <error>` | The provider could not list the state directory, so it cannot prove that no older unapplied claim survives the write. That one mutation is refused and nothing is saved for it. Check the state directory's permissions and the process's open file limit, then retry. |
| `🔒 rejected connection` | A peer that does not own this provider tried to use the control socket. |

> [!NOTE]
> Reads are deliberately silent. `urnet-tools status` polls `get` on every
> invocation, so logging reads would bury the writes that matter.

### UDP coverage in status

The UDP row counts online proxies in the up or degraded state. `ok` has a working relay with matching TCP exit. `no_relay` has no working relay. `mismatch` has a different UDP exit. `unknown` has a working relay and no known TCP exit. `unchecked` has no current result. The counts sum to online proxies.

Checked is ok + no_relay + mismatch + unknown. `ok/checked` and `ok/online` show the share of ok proxies in each total. A zero denominator shows `n/a`. When the field is omitted, the UDP row is omitted.

---

## 🧠 Adaptive GC Governor (pressure monitor)

```text
[proxy][pressure] gcGovernor armed (baseline GOGC=100)
[proxy][pressure] gcGovernor tighten_gogc50_heap0.72 (heap=0.72 go=50)
[proxy][pressure] gcGovernor hard_gogc25_heap0.82 (heap=0.82 go=25)
[proxy][pressure] gcGovernor critical_gogc10_heap0.94 (heap=0.94 go=10)
```

The consolidated adaptive GC governor lives in the pressure monitor and is the single writer to the Go GC percentage knob for the whole process. It is fed by both the process heap fraction and host available RAM, and it takes the tighter of the two. It applies to every profile and is on by default. Operators can disable it with `URNETWORK_ADAPTIVE_GC=0`.

| Message | Meaning |
|---|---|
| `gcGovernor armed` | Startup message that shows the captured baseline GOGC. |
| `gcGovernor tighten` | Governor lowered GOGC to `min(baseline, 50)` (heap >= 0.70). |
| `gcGovernor hard` | Governor lowered GOGC to `min(baseline, 25)` (heap >= 0.80 or host RAM <= 300 MiB). |
| `gcGovernor critical` | Governor lowered GOGC to `min(baseline, 10)` and called `FreeOSMemory` (heap >= 0.92 or host RAM <= 150 MiB). |

The former `[eco]` memory monitor lines are retired. Their host available RAM signal now flows through this governor, so small memory-fragile boxes keep the same protection.

---

## 🎚️ Capacity Control: Trim, OOM Cap, Memory Headroom

```text
[proxy][trim] received: cap=2000 (was none); 4127 running, 4127 desired, applying
[proxy][trim] applied: cap=2000: shed 2127 worst-graded running, held 0 additions (pool ~2000)
[proxy][trim] startup: cap=2000, launching 2000 of 4127 desired, holding 2127 worst-graded until the cap is raised
[oomcap] shadow: OOM kill since the last start (peak running 4127): would reduce the automatic start cap 0 -> 3301 (not enforced; set URNETWORK_OOM_CAP=on to enforce)
[oomcap] applied: OOM kill since the last start (peak running 4127): reduce the automatic start cap 0 -> 3301
[proxy][memshed] shed (shadow, nothing parked): cap 1900 (parking 100 of 2000 running), heap at the limit with the host short of memory
[proxy][memshed] regrow (shadow, nothing parked): cap 1950, heap and host are calm
[proxy][resources] effective RAM ceiling 1024 MiB (cgroup v2 memory.max at /system.slice/urnetwork.service)
[proxy][resources] warning: GOMEMLIMIT=400 MiB is below the ~945 MiB of heap this pool of 1300 proxies is expected to need, ...
[proxy][resources] warning: this pool of 2001 proxies is expected to need about 1894 MiB of memory but this box gives the provider about 1930 MiB (1630 MiB left after holding back 300 MiB for the OS and other tenants), so expect swapping and stalls. ...
[proxy][resources] low memory headroom: 132 MiB available, below 193 MiB (2001 proxies, 77780 goroutines); ...
[proxy][resources] memory headroom recovered: 420 MiB available (2001 proxies, 41000 goroutines)
```

| Message | Meaning |
|---|---|
| `[proxy][trim] received` | An operator trim cap (or the automatic OOM cap) was seen for the first time or changed. Logged once per change with what it replaces and the running and desired counts. `received: cap cleared` is logged when the cap is removed. |
| `[proxy][trim] applied` | The result of applying the cap: how many worst-graded running proxies were shed and how many additions were held back. Logged even when nothing needed shedding. Shed proxies keep their state (ID, health, grade) so they relaunch as themselves when the cap is raised. |
| `[proxy][trim] startup` | The cap is applied before launching, so a restart never opens every desired proxy and then sheds down. Held proxies stay desired and are admitted by the next reload once the cap allows it. |
| `[proxy][trim] warn` | The operator's `proxy_trim` could not be used: either it holds something that is not a proxy count, or the file itself could not be read (permissions, a directory where the file belongs, a broken disk). The operator cap is then ignored, the automatic OOM cap still applies, and the reason is logged once rather than on every reload. |
| `[thrash] detected but NOT restarting: <reason>` | The swap-thrash watchdog sees the box thrashing and declined to restart the provider, and says why. It logs once per reason code until the reason changes. `self-heal is off` means no automatic restart runs and the operator must act. `a hot-swap is draining` waits for the hot-swap. `no-supervisor` means nothing is known to restart a self-exit (no systemd, and not a container), so it did not exit. `state directory holding thrash_cap.json is not writable` or `timed out probing the state directory` (`persist-failed`) means the anti-loop record could not be proven durable within the timeout, so it did not exit. See [Swap-thrash watchdog](docs/Configuration.md#swap-thrash-watchdog). |
| `[oomcap] shadow` / `applied` | The OOM-aware start cap. When a process in this provider's own cgroup subtree was OOM-killed since the previous start (same boot, higher `oom_kill` counter in the parent cgroup's `memory.events`, which is hierarchical and, unlike the service's own cgroup, survives a restart; a reboot is never blamed, and another workload's kill elsewhere on the host is not counted). The counter covers the PARENT cgroup's subtree, which for a system unit is `/system.slice` and therefore includes other services and, with the systemd Docker driver, other containers on the same box; a kill in a sibling container can be counted here. Where no cgroup v2 `memory.events` can be read (cgroup v1, no cgroup), the host-wide `/proc/vmstat` counter is used instead, as before, so any workload's kill can count there, the next start runs 80% of the peak running proxies, never below max(50, desired/4), at most 3 reductions per 24h. The cap relaxes 10% for each clean 24h window since the last change, evaluated at START, so a long-running process keeps its cap until the next restart; a marker not seen running in the last 72h is never blamed (a heartbeat refreshes hourly while the process is up, so a long-running provider stays blamable; the counter may belong to other workloads once the process has actually been gone that long). `shadow` (default) only logs what it would do. **A Docker restart resets the counter**: with a private cgroup namespace the container gets a new subtree, so the first start after a container recreation sees a lower counter and never claims a kill. |
| `[oomcap] cleared the automatic start cap` | The kill switch went off, a start found it off, or a start applied a queued `oom-cap off`, so the standing automatic cap is forgotten, not merely left unenforced. Without this, a cap set days earlier was still on disk and bound again the moment the switch went back on. The reduction history is kept. |
| `[oomcap] warn: could not clear the automatic cap N (<error>)` | The kill switch is off, but the saved cap could not be erased. It is not enforced while the mode is off. Fix the permissions of the state directory, or the cap applies again when the mode goes back on. |
| `[oomcap] mode on: automatic cap N (source) would shed about M of R running proxies on the next reload if this mode is still in force` | A live `urnet-tools set oom-cap on` says what it would cost: the cap and how many running proxies the next reload would drop, if no later change replaces the mode. A mode switch that silently sheds a third of the pool reads as a mystery a day later. |
| `[proxy][memshed] shed` | Memory shed lowered the running-proxy cap by about 5 percent (rounded up) after the live heap plus stacks stayed at its limit and the host stayed short of memory for 10 minutes. In `shadow` mode (default), `(shadow, nothing parked)` is inserted right after the kind (`shed`, `regrow`, or `<kind>`) and the line logs only. In `on` mode, `shed` triggers a proxy reload to park the excess proxies. |
| `[proxy][memshed] regrow` | Heap and host memory pressure cleared, so memory shed raised the running-proxy cap toward 90 percent of the starting pool. In `shadow` mode (default), `(shadow, nothing parked)` is inserted right after `regrow`. |
| `[proxy][memshed] <kind>` | Another memory shed state transition (`expire`, `blocked`, `floor`, `budget`), with the reason. In `shadow` mode (default), `(shadow, nothing parked)` is inserted right after `<kind>`. |
| `[proxy][resources] effective RAM ceiling` | Once at startup: the RAM ceiling the provider tunes itself against (tier selection, soft memory limit, GC governor, headroom threshold, hot-swap gate) and which limit set it: the tightest cgroup `memory.max` or `memory.high` on the unit or an ancestor slice, a cgroup v1 limit, or the host's total RAM when nothing limits it. `memory.high` is a soft throttle below `memory.max`, so a unit that sets both reads the lower number. If a box tunes smaller than expected after an upgrade, this line says why. |
| `[proxy][resources] warning` | At startup the limits this process runs under are short for the pool. Two separate checks, because the two numbers answer different questions. **Heap:** the finite `GOMEMLIMIT` is compared against the Go heap the pool needs (100 MiB plus about 0.65 MiB per proxy, sampled from running nodes after days of uptime; the average client share is already in that figure). This is logged after the tier and profile limits are applied, so it reports the limit actually in force, not one the tier code was about to replace. **Box:** the whole-process footprint (100 MiB plus about 0.9 MiB per proxy, RSS plus swap) is compared against the RAM the box gives the provider, minus a reserve of the larger of 300 MiB and 10% for the OS and other tenants. The two checks are separate on purpose: a pool can sit comfortably under its heap limit while already thrashing physical RAM. The footprint estimate includes swap while a cgroup `memory.max` does not, so a cgroup-capped box is the least validated case. The provider never changes these limits; it says what to change. |
| `low memory headroom` | Host or cgroup available memory stayed below max(150 MiB, 10% of RAM), at most 400 MiB, for two consecutive 30s samples. Connected clients drive memory (about 0.8 MiB each), so this can happen with no change in the proxy count. `recovered` is logged after four consecutive samples 25% above the line. Observation only. |

Every automatic or operator capacity decision is also appended to `~/.urnetwork/autopilot.jsonl` (one JSON object per line: time, actor, action, from, to, mode, reason; capped at 256 KiB, newest lines kept). The control socket serves it as the `ledger` command.

> [!NOTE]
> The kill switch is `urnet-tools set oom-cap on|off|shadow`. Any source saying `off` wins, including an `off` set here against `URNETWORK_OOM_CAP=on` in the unit.

---

## 🗜️ RAM Log Trim (`[ramlogs]`)

| Line | Meaning |
|---|---|
| `[ramlogs] warning: cannot trim <file>, leaving it oversized rather than losing history: <error>` | The provider could not shorten a log file in RAM, so the file keeps growing. It prints at most once every 5 minutes. Check the free space and permissions of the log directory, or turn RAM logs off with `urnet-tools ramlogs off`. |

---

## 🏊 Buffer Pool Health

```
pool[2048] tag=0 [] r=1616413/t=1617695/c=20087 = 99.92% return / 98.76% reuse
```

Fires every 60 seconds. This is the provider's internal memory health check.

| Field | Meaning |
|---|---|
| `pool[2048]` | Buffer size in bytes. The provider pools fixed-size byte slices to avoid constant GC pressure. |
| `tag=0 []` | Internal tag used to categorize allocations. Usually `0` with an empty caller name in production. |
| `r=` | **Returned** — total buffers handed back to the pool (cumulative lifetime count). |
| `t=` | **Taken** — total buffers checked out from the pool (cumulative lifetime count). |
| `c=` | **Created** — how many times `Get()` found the pool empty and had to allocate a fresh buffer instead of reusing one. |
| `return %` | `r / t` — what fraction of taken buffers came back. Should be ~100%. A leak shows here. |
| `reuse %` | `(t - c) / t` — what fraction of checkouts found an existing buffer ready in the pool. High is good. |

**What to watch for:**
- `return %` dropping below 99% — buffers are being leaked somewhere
- `reuse %` below 95% — the pool is undersized for the load; GC pressure is higher than ideal
- `c=` growing rapidly between checks — pool is being depleted under load

**Examples from the fleet:**
- Test server (1000 proxies, early): `c=320`, `99.99% reuse` — pool nearly perfectly sized
- Production server (long-running): `c=20087`, `98.76% reuse` — higher allocation pressure, still healthy
- Another production server: `c=7195`, `99.28% reuse` — moderate, normal for busy deployments

---

## 🚫 Transport Auth Error

```
[t]auth error 019e2d83-3118-5186-995f-aabe3b2dcf0b = Timeout. (34 suppressed)
```

The provider failed to authenticate a transport connection to the URnetwork platform. Each transport ID (the UUID) represents one proxy or connection attempt.

- The error is usually `Timeout.` — the platform didn't respond in time
- `(N suppressed)` tells you how many additional transports also failed since the last log line was emitted. The rate limiter allows at most one log per minute globally across all transports.
- Without the suppressed count, the first failure of a new session logs cleanly: `[t]auth error <id> = Timeout.`
- This is normal during platform outages or high load. The provider retries automatically.
- Seeing this occasionally is expected. Seeing it continuously for many minutes indicates a platform-side issue.


---

## 🛰️ Proxy UDP Relay Check (`[proxy][udp]`)

The provider checks whether a proxy relays UDP and whether its UDP and TCP exits match. Each proxy slot runs the check when it starts, spread over a few seconds. The direct slot has no proxy, so it has no such check. The check result prints **once per change of answer for an identity**, so a fleet of proxies produces one line each.

```
[proxy][udp] proxy[12] (198.51.100.7:1080) udp relay ok, exit 198.51.100.7 matches tcp; h3 and client udp allowed
[proxy][udp] proxy[12] (198.51.100.7:1080) udp exits from 203.0.113.9 but tcp from 198.51.100.7; h3 and client udp not used for this proxy
[proxy][udp] proxy[12] (198.51.100.7:1080) no udp relay (socks5: udp not supported); h3 and client udp not used for this proxy, tcp only
[proxy][udp] proxy[12] (198.51.100.7:1080) client udp refused: no-relay (40 since the last line for this proxy)
[proxy][udp] proxy[12] (198.51.100.7:1080) udp relay works (exit 198.51.100.7) but the tcp exit could not be learned (timeout); client udp allowed, H3 waits for ok
```

| Line | Meaning |
|---|---|
| `udp relay ok, exit X matches tcp; h3 and client udp allowed` | The proxy relays UDP and both protocols leave by the same address. Client UDP and any H3 fallbacks selected for this proxy can use the relay. |
| `udp exits from X but tcp from Y; h3 and client udp not used for this proxy` | UDP relays, but to a different exit than TCP. H3 and client UDP are withheld: the two protocols would present different addresses, so the identity would appear to change address. |
| `no udp relay (<reason>); h3 and client udp not used for this proxy, tcp only` | UDP does not relay at all, usually a SOCKS or upstream that does not support it. The proxy still serves TCP, on the TCP transports only. Its clients' UDP is refused. |
| `udp relay works (exit X) but the tcp exit could not be learned (<error>); client udp allowed, H3 waits for ok` | The check could not verify the TCP exit. Client UDP can use the relay provisionally. Proxy H3 waits for a matching exit. |
| `udp check not finished (<reason>); client udp allowed, H3 waits for ok` | The check ended before it learned a UDP exit, so it says nothing about the relay. It is checked again later. |
| `client udp refused: <reason> (N since the last line for this proxy)` | A client UDP flow on this identity was refused: `no-relay` or `exit-mismatch` from the check above, `association failed` when a UDP association of the slot could not be set up or dropped, or `ipv6 destination`. Printed at most once every 10 minutes per proxy and reason. N counts the refusals since the previous line. A refused flow is never sent from the host's own address instead. |

A proxy with a confirmed missing relay or mismatched exit is not offered for H3 or client UDP, but still serves TCP. A refused UDP flow never falls back to the host address. Client UDP to an IPv6 destination is relayed only through a proxy that was measured to carry IPv6 over TCP and UDP with matching exits, and only while `proxy_udp_ipv6` is on (the default). Proxied identities close a UDP flow after 120 seconds without sends or without replies, since each flow holds a connection on the proxy. A proxy that flips between lines has an intermittent UDP path.

### What a proxy slot carries

```
[proxy][udp] proxy[12] (198.51.100.7:1080) udp goes through the proxy (SOCKS5 UDP ASSOCIATE)
[proxy][udp] proxy[12] (198.51.100.7:1080) tcp only, no udp: <cause> (the proxy is checked again in 10s)
```

| Line | Meaning | Action |
|---|---|---|
| `udp goes through the proxy (SOCKS5 UDP ASSOCIATE)` | A check passed, so the slot carries UDP through the proxy. | None. |
| `tcp only, no udp: <cause> (the proxy is checked again in <wait>)` | A check failed, or a UDP association failed or dropped. The slot closed its associations and carries TCP only until a later check passes. `<cause>` is a SOCKS5 reply or a short failure class. It never holds the proxy password. | None for a short outage. If one proxy repeats this line for hours, ask the proxy seller whether it supports SOCKS5 UDP ASSOCIATE. |

Before the first check answers, a slot carries UDP on trust, with at most 4 unproven flows and 3 seconds to set each one up. Further flows are refused at once. The wait after a failure starts at 10 seconds and doubles to 30 minutes. A proxy that refuses the UDP command or its address type starts at 30 minutes and doubles to 3 hours. Each wait varies by up to 10 percent. A slot that carries UDP checks its proxy again about every 30 minutes. The wait goes back to the short end only after the slot has carried UDP for 10 minutes.

---

## 🌐 Users' IPv6 Dials (`[ipv6][client]`)

The provider counts users' IPv6 connections through proxies. It prints this line in the important log when a count changes. The counts survive restarts.

```
[ipv6][client] dials through proxies: ok=12 failed=1 rescued=3
```

`ok` is connections that worked. `failed` is connections that failed through a proxy that is known to reach IPv6. A refused connection, an expired TTL and a failed dial to the proxy itself are not counted, because they do not show that IPv6 failed. `rescued` is connections that worked and that an earlier release would have refused.

---

## 🌐 Proxy IPv6 Transport (`[ipv6] proxy identity`)

A proxy that was measured to carry IPv6 gets one extra platform connection, pinned to IPv6 and dialed through the same proxy. The provider prints one line when that connection starts and one when it stops. The line names the reason. No line appears while nothing changes.

```
[ipv6] proxy identity: IPv6 transport started (the proxy was measured to carry IPv6)
[ipv6] proxy identity: IPv6 transport stopped (the proxy no longer qualifies)
[ipv6] proxy identity: IPv6 transport stopped (the IPv6 result expired)
```

| Line | Meaning |
|---|---|
| `IPv6 transport started (the proxy was measured to carry IPv6)` | Two new measurements in a row qualified. The extra connection is up. The legacy connection is untouched. |
| `IPv6 transport stopped (the proxy no longer qualifies)` | Two checks in a row failed. |
| `IPv6 transport stopped (the IPv6 result expired)` | The IPv6 measurement is older than twice its interval. A proxy that is no longer measured is no longer trusted. |
| `IPv6 transport stopped (the UDP evidence expired)` | The UDP check behind the measurement expired. |
| `IPv6 transport stopped (the record has no IPv6 measurement)` or `(the proxy has no measurement)` | The saved result is gone, for example after the proxy left the list. |
| `IPv6 transport stopped (proxy_dualstack is off)` | The `proxy_dualstack` switch was turned off with `urnet-tools set proxy-dualstack off`. |

Each line is about the identity of one proxy. The `[proxy][udp]` lines above name the proxy by slot and address. The counts of extra connections and of their starts and stops are in `urnet_proxy_ipv6_transports` and `urnet_proxy_ipv6_transport_changes_total`.

---

## 🧾 Proxy Config Entry Rejected (`[proxy] config entry rejected`)

The internal proxy config accepts `host:port`, `host:port:user:pass`, `user:pass@host:port` and `scheme://user:pass@host:port`. An entry that holds a credential in any other shape is refused, and the provider prints one line without the entry, because the entry holds the credential.

```
[proxy] config entry rejected: invalid_address (expected host:port, host:port:user:pass or user:pass@host:port)
```

Fix the entry in the config. The rest of the list loads as usual.

---

## 🔌 H3 (QUIC) Beside H1 (beta, `URNETWORK_H3` or the `h3` key)

Only a box that runs H3 logs these, and only for the direct identity. H3 is off by default. It starts when `URNETWORK_H3` is set at startup, or when the `h3` control key is switched on live with `urnet-tools set h3 on`.

```
[t]h3 eligible for the direct identity, currently on (urnet-tools set h3 on|off or URNETWORK_H3): H3 runs beside H1 and falls back to H1 quietly
[c]h3 connect to 203.0.113.10:443 (api.example.net)
[t]h3 unavailable, staying on h1 (retrying quietly): <error>
⚙️ [control] applied h3=on (was off)
```

- `[t]h3 eligible for the direct identity, currently <on|off>` is logged once for a direct identity that is allowed to run H3. It says whether H3 is currently on, and names the two ways to change it.
- `[c]h3 connect to <address> (<server>)` is one H3 connection attempt to the platform. It is expected at start and on each retry.
- `[t]h3 unavailable, staying on h1 (retrying quietly)` appears once per transport when H3 cannot connect, for example because UDP is filtered. It is not an error: H1 carries the node, the failure is not counted as a backend or proxy auth failure, and H3 retries with a backoff that doubles up to 10 minutes. The same failure is logged again only at verbose level 2 as `[t]h3 unavailable: <error>`.
- `[c]h3 connect err = <error>` is the transport-level detail behind a failed attempt.
- `⚙️ [control] applied h3=<on|off>` is the control-socket confirmation when the `h3` key changes. The datagram keys log `applied h3_datagram=...` and `applied h3_datagram_send=...`. A change of any of the three is not counted as an H3 drop.
- What to watch while testing it: the `[t]auth error` rate and the backend-degraded state must not rise, and billable per hour must not fall against a box without it. Any of those is a reason to turn it off (`urnet-tools set h3 off` or unset `URNETWORK_H3` and restart).

### Widening or narrowing the `h3` key relaunches proxies

The `h3` setting names a transport set, not only on or off: `off`, `direct`, `on`, `auto`, a proxy count, or `max` (`all` is the old spelling). Widening or narrowing it changes which proxies may carry H3, so the affected proxies are relaunched.

```
[h3] 10: 10 proxy slots selected, 3 ready for H3 with a verified UDP relay
[h3] proxy[4] refused: not_ok
[h3] 10: relaunching 3 proxies whose transport set changed
[h3] 10: 2 proxies have clients, retrying in 1m0s
[h3] auto: 16 -> 20 proxies get the fallback transports (memory pressure 0.12, capacity 64)
```

- The mode application line gives the selected and ready proxy counts. Refusal reasons are rate limited to one line per slot per minute and exported as `urnet_h3_proxy_refusals_total{reason}`.
- `[h3] <setting>: relaunching N proxies whose transport set changed` is logged when the setting changes and N running proxies need a restart to pick it up. The setting is named as written, so `on`, `all`, `auto` and a count are distinguishable.
- `[h3] <setting>: N proxies have clients, retrying in 1m0s` means N of them were carrying client traffic at that moment and were left alone rather than cut off. The relaunch is retried a minute later, so a busy proxy is moved only once it is quiet. Both lines are expected during a setting change and neither is an error. Revoked proxy H3 endpoints close immediately, even when a busy identity keeps its H1 session.
- `[h3] auto: N -> M proxies get the fallback transports (memory pressure X, capacity C)` is the auto controller moving its target. The first number is the previous target, the second the new one; `capacity` is what the effective memory limit allows (0 to 64). It logs at most once per 30 s pressure sample and only when the ranked set actually changes, so a pool smaller than the target does not produce a line per step. A rising target while `memory pressure` is low is normal; a drop to 16 or 0 means the memory tiers fired. The tiers are on [H3 Auto](docs/H3-Auto.md).

### What H3 adds to the `[health]` line

Once H3 has been attempted, the health heartbeat line gains these fields. A box that never enables H3 sees none of them.

```
[health] ... h3_up=1 h3_tx_share=42% h3_drops=0 h3_conn_fail=1
```

- `h3_up` is 1 while an H3 connection is up, 0 otherwise.
- `h3_tx_share` is the share of the direct identity's outbound payload frames that H3 carried. `n/a` means no frames were sent yet.
- `h3_drops` counts H3 connections that ended while the transport was still wanted. Switching `h3` is not one.
- `h3_conn_fail` counts H3 connect attempts that failed.

With `h3_datagram` on and a server that accepted the offer, the line also carries `h3_dg=accepted/offered dg_rx=<n> dg_rx_drop=<n>`. With `h3_datagram_send` on, it adds `dg_tx`, `dg_tx_stream`, `dg_tx_err` and `dg_blackhole`.

---

## 🧬 TLS ClientHello (`tls_hello` key, `URNETWORK_TLS_HELLO`)

Which ClientHello the normal and resilient dialers present is a control key. It is Chrome's hello by default; `urnet-tools set tls-hello go` switches new connections to Go's own hello, and `chrome` switches them back. The switch logs one line per change. A hello is not a connection event, so it has no start or drop line of its own. The only other line is the retry below.

```
⚙️ [control] applied tls_hello=on (was off) — new connections present the Chrome hello; open ones keep theirs
[tls]the certificate check failed after the trust anchors extension, dialing again without it (the first dial returned: <error>)
```

- `⚙️ [control] applied tls_hello=<on|off> (was <old>)` is the control-socket confirmation when the `tls_hello` key is applied live. `was off` on a first `on` is expected: an unset gate presents Go's hello, so it reads as off.
- `[tls]the certificate check failed after the trust anchors extension, dialing again without it (...)` means a server answered the Chrome hello with a chain that ends at an issuer the root pool does not hold. The dial runs once more on a new connection without that extension. A server that fails the check on the second dial returns the certificate error as usual.
- It applies to new connections only. A connection already open keeps the handshake it made, so changing the key neither drops a session nor re-handshakes one; the next dial of each path follows the new value. Nothing is counted as a drop.
- A dial whose tls configuration the Chrome hello cannot carry exactly keeps Go's hello even with `tls_hello on`, and logs nothing: a client certificate, an ECH configuration, a restricted cipher, group or version set, or an `h2` offer on a net/http before Go 1.27.
- The provider also accepts `clear` on the socket for this key, which hands the decision back to `URNETWORK_TLS_HELLO`. The CLI's `set tls-hello go` (or `off`) is a real value, not a clear, so a box that was switched to Go's hello keeps it across a restart, even when its unit sets `URNETWORK_TLS_HELLO=chrome`. Only a socket `clear` returns it to the environment setting.

## Platform server check (`platform_auth` key, `URNETWORK_PLATFORM_AUTH`)

```text
⚙️ [control] applied platform_auth=on (connections that did not pass the check are closed and dialed again, and refused while they fail it; claim daemons read the setting at start, so restart claim daemons)
⚙️ [control] applied platform_auth=default (new connections; open ones keep going until they reconnect)
[t]platform auth: closing an unchecked connection for re-dial
⚠️ [platform-auth] check failed: host=api.bringyour.com reason=unavailable, connection kept (urnet-tools set platform-auth on closes unchecked connections and refuses each one that fails when it dials again; restart claim daemons so they follow)
⚠️ [platform-auth] check failed: host=connect.bringyour.com reason=proof_signature, connection refused; 12 more since the last warning
⚠️ [platform-auth] on does not cover the custom api url: its roots are not pinned
⚠️ [platform-auth] the pinned roots did not parse, nothing is checked: <error>
⚠️ [platform-auth] provider_state.json could not be read, so a stored platform_auth is not used and the check runs as <value>: <error>
⚠️ [platform-auth] URNETWORK_PLATFORM_AUTH="<env>" is not default, on or off; the check runs as <value>
```

- A failed check is warned about at most once per 10 minutes. The next warning says how many failures were not logged.
- `connection kept` is the `default` setting. `connection refused` is `on`, and the dial also returns `the server did not prove itself post-quantum`.
- `reason` is one of `unavailable` (no proof came), `malformed`, `unknown_certificate`, `unpinned_root`, `certificate_signature`, `expired`, `not_yet_valid`, `purpose`, `proof_signature` and `exporter_unavailable`.
- `host=an api connection` is an HTTP/2 connection that got no proof in time, so no host name is at hand.
- A successful check logs nothing. `urnet-tools status` and `/metrics` show the counts.

## Connection region and recovery (`connection_region` and `connection_recovery` keys)

```text
⚙️ [control] applied connection_region: set. Platform names now use DNS over HTTPS only, with no plain DNS. This does not hide the provider.
⚙️ [control] applied connection_region: off
⚠️ [control] dns_servers: with a connection region set, 1 plain DNS address(es) and 0 DoH url(s) with a host name are ignored for platform names. Use a DoH url with an IP address, such as https://<ip>/dns-query
⚙️ [control] applied connection_recovery: on. When the direct connection fails, sign-in and API requests may go through a relay. The relay sees this machine's public address and that it contacts the platform.
⚙️ [control] applied connection_recovery: off. API requests use the direct connection only.
⚠️ [control] connection_recovery: no relay is known yet, so it cannot help now. The provider learns relays while it is online, or from a list you trust: urnet-tools set extender-seed-mirrors <url>. The list service sees your public address and the request.
⚠️ [control] connection_recovery: a queued change could not be read (<cause>), so it is off now.
⚠️ [control] connection_recovery stays off until a restart, because it could not be turned off without the control socket.
⚠️ [control] connection_region cannot be read, so platform names use encrypted DNS only. Set it again: urnet-tools set connection-region <code>|off. If this message returns, check provider_state.json and pending_overrides.json.
📴 [net] The direct connection is offline. Sign-in to the platform failed. The platform may be down, or your network may block it.
📴 [net] Try 1: Wait a few minutes first. Then check your internet connection, firewall and system clock.
📴 [net]        What it reveals: Nothing new.
✅ [net] the direct connection to the platform is back.
```

- The log does not name the country. `urnet-tools diag` shows the setting as `(set)`.
- The `📴` lines show once for an outage: after 3 direct sign-ins in a row that fail, or after 5 minutes with no direct platform connection. They do not repeat on a retry. A step that is already in force is left out. `urnet-tools status` and `top` show the notice until the connection is back.
- A client limit hold is an answer from the platform, so it does not count as an outage.

## Secure DNS (`dns_servers` and `dns_backup` keys)

```text
[doh]secure DNS keeps failing: 5 names in a row were resolved by plain DNS, which the network can read and change. See dns-servers in 'urnet-tools set help'.
[doh]this host has no certificate store, secure DNS uses the built-in public roots
⚙️ [control] applied dns_servers: 1 DoH url(s), 1 plain DNS address(es)
⚙️ [control] applied dns_backup=off
```

- The first line is a warning, logged at most once in 10 minutes. `urnet_doh_plain_dns_fallback_total` counts every name it covers.
- The second line is logged once per process.
- The `dns_servers` line gives counts only. The `[control] set dns_servers=` line and the command audit show the host of each DoH url and hide its path, because the path can carry an account id.

---

## 📡 STUN Success Aggregate

The provider reports the result of its STUN probe as one low-noise line. The probe follows the active ICE settings and adds a probe-only Cloudflare endpoint, so a filtered or broken STUN path shows up without turning on verbose logging.

```
📡 [stun] ok=12 fail=0 | google: v4=ok v6=ok · meteredca: v4=ok v6=fail
```

- `ok` and `fail` count the probe results in the current window. The line is written on a low-volume interval and moves to a shorter interval when activity is high, so a busy host reports more often and a quiet one stays quiet.
- The part after `|` lists each STUN provider and the result for the IPv4 and IPv6 families. `ok` means the binding request was answered, `fail` means it was not, and a family the host cannot reach is reported as such.
- The first line of a run measures from the first pulse, not from process start, so a long idle period is not read as a burst of failures.

---

## 🧭 Smart Dialer and Give-up Lines

```text
[smart-dialer][proxy] measured connect cost of 4 transports
[proxy][auth] proxy[12] (203.0.113.7:1080) attempts=4 admit_wait=1.2s attempt=15.0s cut_short=true err=context deadline exceeded
[proxy][auth] direct attempts=4 admit_wait=0.0s attempt=1.8s cut_short=false err=tls: handshake failure
```

| Message | Meaning |
|---|---|
| `[smart-dialer][proxy]` / `[smart-dialer][direct]` `measured connect cost of N transports` | A background probe round measured N transports for a proxy's client strategy (`proxy`) or the provider's own connection (`direct`). The first round runs 20 to 80 seconds after start, then a check runs every 5 minutes. A round that attempted nothing logs nothing, so silence is normal: everything is already measured, the smart dialer is off (the default), or custom extenders are configured. Probes are connect-only, never carry a request, and a failed probe never demotes a transport that has real successes. |
| `[proxy][auth] ... attempts=` | One line per auth give-up. `attempts` counts the ladder's attempts, genuine failures and slow ones together. `admit_wait` is the time spent waiting for an admission slot and `attempt` is how long the last attempt ran, so latency can be told apart from a refusal. `err` is the raw error. `direct` is the provider's own non-proxy connection. |
| `cut_short=true` | The last attempt was cut off by the connect deadline: the proxy is slow, not refused. A slow give-up does not count toward URL eviction or the 14-day drop and does not move the shared auth rate limiter, so latency cannot spiral into a failure cascade. `cut_short=false` is a genuine failure. |

> [!NOTE]
> Turn the smart dialer on or off with `urnet-tools smart-dialer [status|on|off]`. It is persisted, off by default, and takes effect on provider restart. With it off, transport scoring and ordering are exactly what they were before it existed.

---

## ⏳ OOB Contract Backoff

```
[contract]oob err = Timeout.; backing off create contract OOB requests for 1m0s
```

The provider tried to request a contract via the out-of-band (OOB) control channel and got a timeout. It will stop sending OOB contract requests for 60 seconds before retrying.

- Fires at most once per minute (rate-limited)
- Sustained appearances over many minutes = platform OOB service degraded
- Does not affect already-established sessions, only new contract negotiations
- The provider continues running and retrying throughout

---

## 🚪 Session Exit — Could Not Create Contract

```
[s]019e0f4d-b48e-45e3-33e6-d7228666f41e->[]...019e2f50-4c42-571c-6adb-5c9a990d99e9 s(00000000-0000-0000-0000-000000000000) exit could not create contract.
```

A session between two clients failed because no contract could be allocated. The format is:

```
[s]<source-client-id>->[]...<destination-client-id> s(<contract-id>) exit <reason>
```

- `s(00000000-...)` — the nil contract ID means no contract was ever assigned
- This fires when traffic is being attempted but the platform can't issue contracts (OOB down, rate limited, etc.)
- Seeing these during an OOB backoff period is expected — they're proof that clients are trying to use this provider
- The session will retry

---

## ⚠️ Debit Contract Near Capacity

```
[s]debit contract 019e2c16-80c4-ef1d-edc7-47d788752706 failed +1420->13750 (12330/13107 total 94.1% full)
```

A contract was allocated and is filling up. The provider tried to debit bytes from it but it's near its limit.

- `+1420->13750` — tried to debit 1420 bytes, bringing the total to 13750
- `12330/13107 total 94.1% full` — the contract has used 94.1% of its byte allowance
- When a contract fills up a new one is negotiated automatically
- This line being present means data is actually flowing through the provider — it's a sign of real traffic

---

## 🚨 Outage Watcher

```
[outage] watcher active node=my-server (docker) webhook=configured
[outage] backend degraded
[outage] backend recovered
```

Monitors backend connectivity. It is designed to be conservative to avoid false alarms.

| Message | Meaning |
|---|---|
| `watcher active` | Confirms the background monitor is running and identifies the node. |
| `backend degraded` | The provider has failed several consecutive connection attempts to the platform. New connections are likely to fail. |
| `backend recovered` | Connectivity has been restored. The provider will resume normal operations. |

> [!NOTE]
> An outage is only declared after **5 minutes** of continuous failure. Alerts via webhook (if configured) fire on these transitions.

---

## 🛡️ Backend Outage Protection (`[govern]`, `[t]flap`, `[proxy][outage]`)

Enforces by default (`URNETWORK_GOVERN` unset or `enforce`); set `shadow` to observe only, `off` to disable (see [Configuration](docs/Configuration.md#backend-outage-protection)). Every line starting with `[govern]` is also in the important log.

```
[govern] ok window=60s attempts=732 (12.2/s) connected=673 died_young=9 good=97% baseline=91% threshold=20% socks=9 tls=0 upgrade=0 timeout_platform=9 timeout_silent=3 other=0 refused=0 dials/attempt=3.3 KB/attempt=4.8 failed_KB=71 would_hold=0 mode=enforce rate=200.0/s waiting=0
[govern] DEGRADED (enforcing: connects run under a shared attempt budget) window=60s attempts=312 ...
[govern] recovered window=60s attempts=41 ...
[govern] budget cut from 200.0/s to 50.0/s reason=verdict good=3% threshold=20% hard_failures=41 platform_attempts=44 failed_KB/s=18
[govern] budget reopened to 200.0/s after being throttled for 4m10s
[govern] memory pressure: holding reconnects to at most 50.0/s until memory frees up (this is the host, not the backend)
[govern] memory pressure over: reconnects back to full speed
[govern] restart marker found (the last run ended 2m0s into an outage): starting at 2.0/s and ramping on evidence
[govern] crash loop: 3 starts in the last 10m0s, skipping the startup grace and starting at 2.0/s, ramping on evidence
[govern] attempt cap on: more than 80% of attempts failed in each of the last 2 minutes (last minute attempts=3912 failed=97%, any class), holding connects to 6.7/s for 4000 proxies until 20% succeed
[govern] attempt cap off: attempts are succeeding again (recent attempts=66 connected=19)
[t]flap 01a02cf8-... session lived 3.2s, holding reconnect 8.1s (14 suppressed)
[proxy][outage] url reaper (212 probe results ignored) held off: the backend is degraded, so proxy failures are not evidence; no proxy will be removed or blacklisted until it heals
❤️ [health][govern] mode=enforce verdict=ok rate=200.0/s waiting=0 attempts=40 connected=17 died_young=8 would_hold=0 flap_backoffs=168 speedtests=2368 echoed=1.16 GiB
```

**The `[govern]` window line** is printed every minute while the verdict is degraded and every 5 minutes as a heartbeat when healthy.

| Field | Meaning |
|---|---|
| `attempts` / `(x/s)` | Platform connect attempts in the last 60 s, across every transport. |
| `connected` | Attempts that connected and authenticated. |
| `died_young` | Of those, sessions that ended within 60 s. A connect that dies young is a failure in all but name. |
| `good` | Share of platform-class attempts that went well (connected and lived). Only attempts that reached the platform count: a timeout after it answered, a rejected upgrade, a connect that died young. Proxy failures (`socks`, `tls`, `timeout_silent`, `other`) and `refused` carry no weight. |
| `baseline` | What `good` usually is on this host, learned from healthy windows (0% until learned). A poor proxy list on a healthy backend sits low all day; an outage is a collapse from it. |
| `threshold` | The `good` ratio below which this host's window reads as degraded: 20%, or 40% of `baseline` if lower (never under 8%). |
| `socks` / `tls` / `upgrade` / `timeout_platform` / `timeout_silent` / `other` | Why the failed attempts failed. `upgrade` is the platform answering the websocket upgrade with a failure; `timeout_platform` is giving up after the platform answered; `timeout_silent` is giving up without hearing it. |
| `refused` | The platform enforcing a rule (an explicit 401/403, a client-limit close). Not the backend failing. |
| `dials/attempt`, `KB/attempt`, `failed_KB` | What an attempt costs: proxy dials and bytes, and bytes spent on attempts that failed. |
| `would_hold` | In `shadow` mode, how many connects the budget would have delayed. |
| `rate`, `waiting` | The attempt budget (200/s is open) and how many proxies are waiting their turn. |
| `cap` | Printed only while the per-host attempt cap is on: the attempts per second connects are held to (see below). |
| `startup_grace=yes` | Printed during the first 90 s of the process, when the verdict is not trusted and the budget does not cut, because a start is a stampede whose failures are the host's own congestion. |

**Budget lines.** `budget cut` says what pulled the rate down: `reason=verdict` (the window was degraded) or `reason=bytes` (failed attempts burned more than 256 KiB/s with most attempts failing). `budget reopened` says how long it was throttled. `memory pressure` lines are about this host running short of memory, not the backend: reconnects are held to a safe rate and the backend verdict is untouched. For 5 minutes after a `budget cut`, a throttled budget that sees no attempts reach the platform creeps up by 2/s every 30 s instead of doubling, so an outage made of silent timeouts or TLS failures cannot reopen it in seconds.

**`attempt cap`** lines are the backstop for failures the verdict gives no weight (`socks`, `timeout_silent`, `tls`, `other`, `refused`): on a node with 60 or more proxies, when more than 80% of attempts fail in each of 2 consecutive minutes, connects are held to one per second per 600 proxies (never under 2/s) until 20% of a 10 s window connects or a minute is no longer a failure storm. It is a host hold like memory pressure: it does not mark an outage, so the reapers keep running. A node whose proxy list is mostly dead can trip it on a healthy backend.

**`crash loop`** means this is the third start within 10 minutes (from `~/.urnetwork/govern_starts`; hot-swap successors are not counted), so the start skips the 90 s grace and begins at the floor, like a found restart marker.

**`[t]flap`** means a session ended within 60 s, so the proxy waits (5 s doubling to 60 s) before it reconnects. `(N suppressed)` counts lines skipped by the rate limit.

**`[proxy][outage]`** means an automatic eviction pass (URL reaper, URL cleanup, or give-up eviction) held off because the backend is degraded. Nothing is removed or blacklisted until it heals.

**`[health][govern]`** adds `speedtests` (platform speed tests started, about two per connect) and `echoed` (what the provider echoed back, formatted in B/KiB/MiB/GiB like the other byte totals). The speed test is always echoed in full: a test that does not come back is retried by the server.

---

## 🗑️ Packet Drop Rate-Limiting

```
[r]drop: write error: connection reset by peer (1,420 suppressed)
```

The `[r]drop` message indicates the provider dropped a packet because it couldn't be delivered to the final destination (e.g., target website or proxy).

- These are **rate-limited to 1 per minute** globally to prevent log flooding during network instability.
- The `(N suppressed)` suffix shows how many other drops occurred since the last log line.
- High drop counts are normal during global outages or if a specific proxy server goes down.

---

## Top 200 auto-signing (`provider <n> ...`)

`<n>` is the slot (0 is direct). A line prints when it differs from the slot's last one.

| Line | Meaning |
|------|---------|
| `provider <n> saw this network's payout consent and pinned its payout wallet (verify with: urnet-tools fleet wallet check; set a check with: urnet-tools fleet wallet set)` | First sight of the consent. The wallet is stored only as a salted hash. |
| `provider <n> signed its Top 200 fleet binding, generation <g>` | It checked a binding and signed it. |
| `provider <n> sent its saved Top 200 fleet binding again, generation <g>` | A retry. No new signature. |
| `provider <n> signs no Top 200 fleet binding (<code>): <why>` | Refused. For `coldkey_changed`, `hotkey_changed`, `device_left` and `state_unreadable` the line ends with `The reset is: provider fleet reset`. |
| `...; the server didn't take it, so it will try again` | Suffix when the send failed. |
| `provider <n> Top 200 auto-signing is off: <error>` | The state folder or recoverable client credentials could not be verified. |
| `provider <n> Top 200 auto-signing stopped: <error>` | An internal fault. Providing goes on. |

## 🌉 Extender (`[extender]`, `[health][extender]`)

The extender helps people in censored countries reach URnetwork through this host. It is on by default; `urnet-tools extender status` shows whether it is working, and `urnet-tools extender disable|enable` turns it off and on (see [Extender](docs/Extender.md)). Every extender line opens with the bridge, then an outcome mark where one applies, so one grep finds all of them:

| Mark | Meaning |
| :--- | :--- |
| `🌉` | State or progress, nothing to act on |
| `🌉✅` | It worked (started, bound, activated) |
| `🌉⛔` | The platform refused this host |
| `🌉❌` | It failed or is blocked, and you may need to act |
| `🌉⚠️` | A warning: it keeps running, but something is degraded |

```
grep 🌉 /dev/shm/urnetwork.log          # every extender line
grep '🌉❌' /dev/shm/urnetwork.log      # every failure
urnet-tools logs                         # recent provider logs, then follow
```

Lines tagged `[extender]` are mirrored into the important buffer. Outcomes (started, stopped, failed, refused, activated) are also written to the disk events log, so they survive a reboot; the five-minute reminder below is written to the ordinary log only, so it reaches the RAM log and the important log (which is bounded and rotated) but not the events log, and a long failure cannot fill it.

### Timing reports and probes

Each slot times how fast it reaches public extenders and sends the timings to the platform. These lines are about that measurement only. They do not stop your traffic.

```
🌉 [extender]proxy[12] <addr>: ping report not sent, retrying (nothing to do) err = Timeout.
🌉 [extender]attestation probe: an extender is busy (rate limit) and is tried again later (nothing to do)
🌉 [extender]attestation probe failed, tried again later (nothing to do) (<error type>)
```

### A refused login (401)

The platform can refuse a slot's login. It can do this when the client was removed, or when the platform has a fault.

```
🌉⚠️ [extender]proxy[12] <addr>: the platform refused this slot's login (401). Nothing is posted with it until it changes, and it is tried again once a day. The provider asks the platform to renew it when a post is refused this way. With hot restart on (the default), a restart does not replace it until the saved login expires (about 24 h).
🌉✅ [extender]proxy[12] <addr>: this slot's login is accepted again. Posting has resumed.
```

- The first line is logged once for each refused login. The slot stops its timing reports. The direct slot also stops its activation posts.
- Only a 401 does this. A 403, a rate limit, a server error or a timeout is retried as usual.
- Each slot is separate. One refused slot does not stop another slot.
- A renewed login is used at once by the activation, and by the next timing report.
- With hot restart on (the default), a restart reuses the saved login until it expires, about 24 hours. So a restart does not give a new identity before then. If you restart after it expires and the platform refuses to renew it, the provider makes a new identity.
- While the login is refused, `IPv4` or `IPv6` in the extender lines and in `urnet-tools status` can read `the operator refused this extender's sign-in (401): it needs a new one`.

### Start, stop and the setting

```
🌉✅ [extender] started (startup; setting from default). It listens for censored clients on tcp 443 (required), then udp 443 and dns 4053, then asks the platform to list this host.
🌉 [extender] off: turned off by control socket (urnet-tools extender off). Turn it back on with: urnet-tools extender on
🌉 [extender] off: direct providing is disabled, and the extender only runs on the direct slot. Turn direct back on with: provider direct on
🌉 [extender] stopping: turned off by control socket (urnet-tools extender off). Turn it back on with: urnet-tools extender on
🌉 [extender] stopped. It no longer listens, and the platform will stop sending clients to this host once its record expires.
🌉❌ [extender] FAILED to start: <error>. The extender is not running. It will be retried in 15s.
🌉⚠️ [extender] ignoring URNETWORK_EXTENDER="maybe": it is not on or off, so the default (on) applies. Use `urnet-tools extender off` to turn the extender off.
⚙️ [control] set extender=off (was unset)
```

- `started (<why>; setting from <source>)` is logged once when the role starts. `<source>` says which setting decided it: `default`, the `URNETWORK_EXTENDER` environment variable, or the control socket.
- `off: ...` says why the role is not running and how to change that. It is logged once at start, and again only if the reason changes; the 15 second check does not repeat it.
- `FAILED to start` is logged once per distinct error, however long it keeps failing (a corrupt identity file, say). The provider keeps working, and the start is retried every 15 seconds, so fixing the cause brings the extender up by itself.
- `⚙️ [control] set extender=...` is the usual control-socket confirmation. `urnet-tools extender disable` sends `off` and `enable` sends `on`, and the change applies at once with no restart.

### A carrier that stops while serving

A port that fails after it was bound is bound again by the provider, after about 1 second, doubling to 5 minutes. The other ports keep serving.

```
🌉❌ [extender] the <carrier> carrier on port <port> ended and will be rebuilt: <reason>
🌉❌ [extender] the <carrier> carrier is not listening: <reason>. It is bound again on its own, so no action is needed unless this repeats.
🌉❌ [extender] the <carrier> carrier on port <port> did not bind again: <reason>
🌉✅ [extender] the <carrier> carrier on port <port> is serving again
🌉⚠️ [extender] accept on tcp port <port> failed, <N> more since the last line, retrying: <reason>
🌉❌ [extender] a request's handler panicked at <file:line>
```

- `accept ... failed` is a shortage on the host, such as open files. The same listener is retried. Logged at most once a minute.
- A refusal line names the carrier, the stage and the kind of failure. It holds no client address and no host name the client asked for.

### Ports

```
🌉 [extender] listen tcp 443
🌉 [extender] listen udp 443 (quic)
🌉 [extender] listen udp 4053 (dns)
🌉✅ [extender] ready — serving on tcp, quic and dns; forwards allowed for 2 hosts
🌉✅ [extender] serving on tcp, quic and dns
🌉❌ [extender] tcp_unavailable — listening
🌉❌ [extender] CANNOT USE tcp 443: listen tcp :443: bind: address already in use. Port 443 is held by caddy (pid 894). The platform proves an extender by dialing back to it on tcp 443, so while that port is taken this host will NOT be listed and no clients will be sent to it, so every other extender port stays closed until tcp 443 can be bound. Free the port (stop or move whatever holds it). The bind is retried every 3m0s; next attempt at 17:42.
🌉❌ [extender] STILL BLOCKED: tcp 443 is unavailable (held by caddy (pid 894)) after 6 retries (listen tcp :443: bind: address already in use). This host is not listed and gets no clients until it is freed. Next attempt at 18:12.
🌉✅ [extender] tcp 443 is bound again: asking the platform to list this host now.
🌉⚠️ [extender] dns 53 unavailable: <error>; keeping 4053
🌉❌ [extender] <carrier> carrier unavailable: <error>
🌉 [extender] created identity key /home/user/.urnetwork/.provider.extender.key (0600)
```

- TCP 443 is the one port the platform requires. With it down the role opens no other port (as upstream does: nothing else could be used, since the host is **not listed** and gets no clients), and the activation waits (it does not fail). `CANNOT USE tcp 443` says so in full the first time, names what holds the port when the host will tell it (`ss`; a process owned by another user may show no name), and gives the next retry time. `STILL BLOCKED` repeats at most every 30 minutes with the retry count. When the port comes free, `tcp 443 is bound again` follows, and the platform is asked within a few minutes. After tcp 443 has been blocked for more than 15 minutes, the main `❤️ [health] Verdict:` line ends with one clause, for example `Extender not listed: tcp 443 held by caddy (pid 894) for 1h20m.`, and the `Extender` row of `urnet-tools status` reads `unavailable: not listed, tcp 443 held by caddy (pid 894) for 1h20m`. The clause names the holder when the host tells it, and says `blocked` when it does not. It is absent while the extender is off. A node with no proxies has no verdict line, so the clause prints on a `❤️ [health]` line of its own.
- A permission error on 443 names the fixes: the sysctl route (`urnet-tools extender setup --route=sysctl`), the binary's `cap_net_bind_service` (`sudo setcap cap_net_bind_service=+ep <binary>`), or running as root. The sysctl route lets any local user bind ports 443 and above. When it is not active, `urnet-tools update` restores a previously verified capability and warns if it cannot.
- Updater verification can print `verify: the updater cannot read the provider's image (normal for a provider with the port-443 permission); asking the provider for its own version`. This is a fallback notice, not proof of failure. The tool checks the control socket response before it accepts the version.
- `forwards allowed for N hosts` counts the allow list: the platform's own hosts (always) plus any in `URNETWORK_EXTENDER_ALLOWED_HOSTS`. The platform's proof forwards a request to its own API through the extender, so an empty list could never be listed. `🌉⚠️ no forward hosts configured` only appears if the provider's API address could not be read.
- State lines after the first are logged only when something changes, as `<state> — <note>`. `tcp_unavailable`, `unavailable` and `error` carry `🌉❌`.
- The extender server also writes `🌉 [extender] listen error (<carrier>): <error>`, `accept error`, `udp carrier <mode> exited: <reason>`, `refused a request at <stage> on <carrier>: <error>` (rate limited to `refused N requests at <stage> on <carrier> in the last minute; latest: <error>`), and `last minute: tcp-443 served <S> refused <R> | udp-443 served <S> refused <R> | udp-4053 served <S> refused <R> | udp-53 served <S> refused <R>` when traffic arrived during the minute. Refusals are normal on a public port: scanners and ordinary browsers are answered like a plain website, and malformed or unauthorized requests are refused.

### Setup

`urnet-tools extender setup` inspects TCP 443 occupancy, the selected low-port route (sysctl, or the binary's bind capability) and the host firewall. It prints exact commands and asks before changing anything. Only explicit `--yes` or `--force` approves a non-interactive run. It preserves existing file capabilities when adding `cap_net_bind_service`. For firewalld, it plans runtime and permanent rules separately and does not reload. UDP 53 is optional and user-managed; setup does not open it.

On FreeBSD, setup is print-only and untested this release. It makes no changes and prints the sysctl commands with undo instructions. Regular providing on FreeBSD is unaffected.

The Docker log follower can replay retained lines. A hot-swap candidate can race to bind a socket that the current provider still holds. These limitations are not fixed in this release.

### Router port mapping

```
🌉 [extender] port mapping asks the router for [tcp 443 udp 443 udp 4053].
🌉 [extender] port mapping by upnp: tcp 443 -> 40443, udp 443 -> 40444, udp 4053 -> 44053.
🌉 [extender] port mapping failed = <reason>
🌉 [extender] the router forwards tcp 40443, udp 40444 and udp 44053, posting them.
🌉 [extender] port mapping is not needed: this host has a public IPv4 address.
🌉 [extender] the router did not answer the port mapping within 15s, activating without it.
```

- The mapping is asked once the first carrier server serves. It asks only for the carriers that bound, and never for udp 53.
- `by <method>` names PCP, NAT-PMP or UPnP, and each `a -> b` pair is the internal port and the external port the router gave.
- `failed` is a warning only. The extender keeps serving on the bound ports, and the mapper tries again on a backoff of 5 minutes to 1 hour.
- `posting them` means a mapping landed or moved after a post, so the activation is posted again at once.
- `urnet-tools extender status` shows the same state in a `Port mapping` row, and the `[health][extender]` line ends the ports part with `port mapping: ...`. Set `URNETWORK_PORT_MAPPING=0` or pass `--no-port-mapping` to turn the mapping off.

### Activation: asking the platform to list this host

The platform lists an extender only after it proves it from the outside: it dials back to this host on tcp 443, requires a signed answer, then forwards a real request through it to its own API. IPv4 and IPv6 are tried separately.

```
🌉✅ [extender] activation started: this host now asks the platform to list it for IPv4 and IPv6. Each family is tried separately; results are logged as they happen.
🌉✅ [extender] IPv4 activation try 1 worked in 2.3s
🌉✅ [extender] IPv4 is now activated on try 1. The platform can reach this host over IPv4.
🌉❌ [extender] IPv6 activation try 1 failed after 1.1s: <reason>
🌉⛔ [extender] IPv4 activation try 2 failed after 0.4s: <the platform's reason>
🌉❌ [extender] IPv6 failed for the first time. Check that inbound TCP 443 reaches this host and that it has a public IPv6 address.
🌉 [extender] IPv4 ⛔  IPv4 not activated: 2 tries, 0 worked, 2 failed; next try in 20m at 18:40 UTC; last failure 3m ago: <reason>
🌉⛔ [extender] IPv4: the platform says this extender key belongs to ANOTHER network, so this host cannot be listed. This happens when the identity file .provider.extender.key was copied from another box or account. Fix: stop the provider, delete that file so a new key is made for this network, and start it again.
🌉 [extender] activation paused: this provider lost its connection to the platform, so it stops asking to be listed for now. It starts asking again by itself as soon as the connection is back.
🌉✅ [extender] platform root keys loaded (1): renewals now follow each signed record's lifetime.
🌉⚠️ [extender] could not read the platform's root keys (<error>): renewals use a fixed 12h0m0s interval until they load. Trying again in 1m0s.
🌉⚠️ [extender] the platform's records will not survive a restart: no state directory: <error>
🌉⚠️ [extender] activation pacing will not survive a restart: no state directory: <error>
```

- `activation started` is logged when the direct slot has signed in and the activation attaches. Until then the status reads "waiting for the direct slot to sign in". It stops with the direct slot (`provider direct off`) and starts again with `provider direct on`.
- `activation try N worked` / `is now activated` / `failed` are the outcome lines. `⛔` means the platform answered and said no (its reason is quoted); `❌` is any other failure (the request failed, no public address on that family, tcp 443 not answering). The first failure of a family adds the hint to check inbound TCP 443 and that the host has a public address of that family.
- The `IPv4 ⛔  IPv4 not activated: ...` line is the reminder, at most every five minutes while a family is not activated. It names the tries so far, the reason, and when the next try is. It reaches the RAM log and the important log, but not the events log. A family with no per-family api host is shown as `IPv0` (one shared post covers both). The marks after the bridge are `✅` activated, `⛔` the platform said no, `❌` the last try failed, `⏳` nothing tried yet.
- The platform limits how often it will probe a host. A refusal can carry a wait (`retry_after`); the activation honours it and backs off, doubling up to six hours (or waits 12 hours when an unactivated family's TCP 443 is unreachable). A host that keeps failing posts about three times per family in its first hour, so do not restart the provider hoping to speed it up.
- A family that never passes is normal for a host with no public address of that family (IPv6 on a box with only IPv4), or behind NAT without a port forward. That is the platform's answer, not a bug.
- `key belongs to ANOTHER network` means the identity file was copied. Delete `~/.urnetwork/.provider.extender.key` (with the provider stopped) and start again.
- The activation keeps its schedule in `~/.urnetwork/extender_pacing.json`, so a restart or reboot resumes the cadence instead of asking both families at once. If it cannot be read or written, these lines appear:

```
🌉 [extender]activate pacing load err = <error>
🌉 [extender]activate pacing load timed out after 2s, starting fresh
🌉 [extender]activate pacing v4 cleared: <why>
🌉 [extender]activate pacing save err = <error>
```

Lower-level activation lines, useful when a refusal needs explaining:

```
🌉 [extender]activate run = 8c4e941f787b5996 start = 2026-11-07T01:34:56Z previous exit = ""
🌉 [extender]activate hello err = <error>
🌉 [extender]activate address 203.0.113.5 -> 203.0.113.9
🌉 [extender]activate resumed after 2h0m0s asleep
🌉 [extender] activate v4 refused carriers=dns,quic,tcp api=... last_remote=... elapsed=1s attempts=1 retry_after=1m35s error=<reason>
🌉 [extender]activate v4 probe stopped at forward on port 443: timeout after 500ms with 500ms of the budget left when it started
🌉⚠️ [extender] IPv4 is active, but the platform left out udp 443 (quic) after its probes. Check the host firewall and any cloud security group; the next renewal will retry. Probe details: quic:443 after 6.4s (6.4s left): no answer
🌉✅ [extender] IPv4: the platform now accepts udp 443 (quic) after renewal.
```

- `address A -> B` means the address the platform sees for this host changed; the activation is posted again.
- `probe stopped at <step>` and the warning's probe details come from the platform. A carrier left out does not stop the host being listed; it is not offered to clients. Check the host firewall and any cloud security group. The health line repeats the carrier state, and a ✅ line reports when a renewal accepts it.

### Health line and the tally

```
🌉❤️ [health][extender] serving | tcp 443 bound, udp 443 bound, dns 4053 bound | IPv4 ACTIVE 203.0.113.5; tcp 443 bound, accepted; udp 443 bound, probe failed; dns 4053 bound, probe failed | IPv6 not active (failed): no public IPv6 address, next try 17:23; tcp 443 bound, not confirmed; udp 443 bound, not confirmed; dns 4053 bound, not confirmed | clients now 2, requests served 24h 120, 7d 800, lifetime 5000
🌉❤️ [health][extender] tcp unavailable | tcp 443 DOWN (address already in use), udp 443 DOWN, dns 4053 DOWN | tcp 443 is down, so this host is NOT listed and gets no clients | IPv4 not active (held until tcp 443 is bound) | IPv6 not active (held until tcp 443 is bound) | clients now 0, requests served 24h 0, 7d 0, lifetime 0
🌉❤️ [health][extender] OFF: turned off by control socket (urnet-tools extender off). Turn it back on with: urnet-tools extender on | served 24h 120, 7d 800, lifetime 5000 requests
🌉⚠️ [extender] the saved request tally /home/user/.urnetwork/extender_tally.json could not be read (<error>); counting from zero. The file will be replaced.
🌉⚠️ [extender] could not save the request tally to /home/user/.urnetwork/extender_tally.json: <error>
🌉⚠️ [extender] the saved byte tally /home/user/.urnetwork/extender_bytes_tally.json could not be read (<error>); counting from zero. The file will be replaced.
```

- The `[health][extender]` line is written with the other `[health]` lines, about every five minutes. It reads left to right: role state, the three ports, each address family, then the clients. `bound` means a local socket exists; each family's carrier state says whether the platform accepted it, left it out or has not supplied a known verdict.
- `ACTIVE` means the platform listed this host on that family and the listing has not expired. A listing that expires without being renewed reads `not active (failed): the platform's listing of this host expired at ...`.
- `held until tcp 443 is bound` means the activation is waiting for the port, not failing.
- `clients now` is connections open over every carrier at this moment.
- `requests served` counts requests the extender handled over the last 24 hours, 7 days, and its lifetime, kept across restarts in `~/.urnetwork/extender_tally.json`. It counts relayed forwards and directory feed requests, minus any that were refused. It includes the platform's own activation check (one real forward per activation per family), so an idle host reads a few above zero. It does **not** count ordinary web requests to port 443 (scanners and browsers are answered like a plain website) or latency probes.

---

## 💓 Health Heartbeat

```
[health][build] v3.23.0-fix.31.8 profile=auto host=node-a
[health] uptime=15m0s profile=auto heap=80MiB sys=255MiB goroutines=2156 connections=998
❤️ [health] Proxies connected now: 1150, plus direct
```

With the extender on, a `🌉❤️ [health][extender]` line follows each tick (ports, each address family, clients and requests served). See [Extender](#-extender-extender-healthextender).

The `[health][build]` line leads every heartbeat tick. It exists so a log tail
or a pasted excerpt identifies the build that produced it: the startup banner
scrolls out of a RAM log window, and every other line in the block is only
interpretable once you know the version. `host` is the node name
(`URNETWORK_NODE_NAME`, the `~/.urnetwork/node_name` override, `HOST_HOSTNAME`,
then the kernel hostname).

Fires every 5 minutes (default). Provides passive liveness confirmation and resource utilization trends.

| Field | Meaning |
|---|---|
| `uptime` | How long the provider process has been running. |
| `profile` | The active performance profile (e.g., `auto`, `turbo-v4`, `lowmem`). |
| `heap` | RAM currently used by live Go objects. |
| `sys` | Total RAM reserved from the OS (includes stack, heap, and unused reservations). |
| `goroutines` | Number of live goroutines. Useful for spotting leaks or runaway growth (e.g., the self-wake loop fixed in v3.23.0-fix.24.33). |
| `connections` | Total number of **active end-user NAT sessions** (TCP/UDP) currently routing through the provider. |
| `Proxies connected now` | Next line: live proxy identities with a platform transport, direct excluded. It ends `, plus direct` when the direct connection is up and `, no direct` when it is not. Direct is never counted as a proxy. |

**What to watch for:**
- `connections` staying at 0 — the provider is running but no traffic is being routed (normal if `Proxies connected now` is also 0, otherwise indicates lack of users).
- `Proxies connected now` much lower than your `proxy.txt` count — indicates many proxies are failing auth or networking (check `[net][s]select` logs).
- `heap` growing continuously over hours/days — potential memory leak.
- `heap` vs `connections` — if heap grows while connections stay flat, memory is being consumed by something other than traffic (e.g. large proxy list storage).
- `goroutines` climbing steadily while load is flat — likely a goroutine leak (watch for repeated logs that should fire once per process, such as `[tune] auto-profile`).

### 🧠 Message-Pool Health

One line per heartbeat tick, written to be actionable without knowing what a
message pool is. It leads with a verdict so nothing has to be compared by eye:

```
[health][pool] ok — 117 buffers in use, none stuck, 2048 allocated since start (99.65% returned)
[health][pool] warming — 117 buffers in use, 2048 allocated since start (99.65% returned). Stuck-buffer check needs 1h of uptime (41m to go).
[health][pool] watch — 96 buffers were taken and never given back, up from 38 an hour ago. If this keeps climbing, memory use grows until the provider restarts. 1204 in use now, 4096 allocated since start (99.71% returned).
[health][pool] leak — 512 buffers taken and never given back, climbing for 35+ minutes. Memory will keep growing until restart. This is a bug worth reporting with this line. 4291 in use now, 8192 allocated since start (99.71% returned).
```

| Verdict | Meaning |
|---|---|
| `warming` | Less than an hour of uptime, so there is no trustworthy baseline yet. No judgement is made. |
| `ok` | The pool drains to the same baseline every hour. Buffers are being recycled. |
| `watch` | The baseline has climbed for 15 minutes without interruption, or the pool is still allocating new buffers an hour after startup. |
| `leak` | The baseline has climbed for 30 minutes without interruption. Memory grows until restart. Report it with the line. |

**Why the percentage is context and not the signal.** `returned` is
self-normalizing: a leak proportional to throughput keeps it pinned near 100%
forever, because the denominator grows exactly as fast as the leak. Losing one
buffer per 10,000 taken reads 99.99% while shedding roughly 1,440 buffers a
day. The number the verdict actually watches is the *stuck* count, the lowest
in-use count over the trailing hour. Buffers legitimately in flight come and
go, so a healthy pool touches a low number at least once an hour; a buffer
taken and never given back raises that minimum permanently.

The cost is latency. Pre-leak samples must age out of the hour-long window
before the minimum can move, so a leak present from boot is called about 90
minutes in. That is deliberate, because a faster signal fires on ordinary load
steps.

> [!NOTE]
> This line is independent of `debugTags` in `message_pool.go`, which is a
> compile-time `false` and gates per-allocation tagging. The heartbeat reads
> `MessagePoolSummary()`, which works in production builds and does no
> hot-path work.

### 💀 Dead-Proxy Health Report

In addition to the main `[health]` line, when running with a proxy list the provider emits proxy health lines:

```
❤️ [health][proxies] up=%d dead=%d degraded=%d held=%d connecting=%d parked=%d login_failing=%d (since-start %s)
❤️ [health] Last 5 minutes: 2 proxy connections, 1 disconnection
❤️ [health] Since restart: 42 proxy connections, 7 disconnections
[health][proxies] unreachable (dead): proxy[112] (203.0.113.11:1081), proxy[266] (203.0.113.14:1081), ... (+2 more)
[health][proxies] failing (degraded): proxy[49] (203.0.113.16:1081), proxy[1037] (203.0.113.17:1081), proxy[660] (98.76.54.32:1081)
```

Held identities wait for the platform limit on concurrent clients and appear separately from dropped proxies in the health report. Every `[health][proxies]` count, the event lines, and the `Verdict:` line that follows cover real proxies only; the native `[direct]` transport is not a proxy and is reported by the `[profit]` line (`mode=direct`).

| Field | Meaning |
|---|---|
| `up` | Current number of up proxies. |
| `dead` | Proxies that have never successfully authenticated (trustworthy after ~1h). |
| `degraded` | Proxies that worked before but are currently down. |
| `held` | Slots that wait on the platform's concurrent client limit. They are neither up nor down, and they are not a proxy fault. The field comes after the older ones, so a parser of the leading fields keeps working. |
| `connecting` | Proxies still in their connect window. They are neither up nor down. |
| `parked` | Proxies that wait their turn to reconnect. They are neither up nor down. |
| `login_failing` | Proxies in their connect window whose latest login or connection attempt failed. They are not in `connecting`. After 65 minutes without success they are `dead`. |
| `Last …` | Events since the previous heartbeat, over the real heartbeat interval (default 5 minutes). A proxy connection is a proxy that became up; a first connection counts, including those made during startup before the first heartbeat. A disconnection is a proxy that was up and dropped, also when it came back before the next heartbeat. A never-connected proxy that turns dead is not a disconnection. |
| `Since restart` | The same connection and disconnection events counted since the process started. |
| `since-start` | Local time the process started, which those lifetime counts are measured from. |

The one-line `❤️ [health] Verdict:` that follows counts held, connecting, failing-to-log-in and parked slots in its total and names them. It says "all" only when every proxy is up:

```
❤️ [health] Verdict: healthy — 1000 of 2000 proxies up, 12 serving a client now, 1000 of 2000 on a platform client limit hold (not a proxy fault, the first lifts at 14:05).
❤️ [health] Verdict: held — all 7 proxies are on a platform client limit hold (not a proxy fault), the first lifts at 14:05; nothing can earn until it lifts.
❤️ [health] Verdict: reconnecting — only 100 of 500 proxies up, 400 waiting to reconnect.
❤️ [health] Verdict: down — none of the 5 proxies is up; nothing can earn. 3 of 5 on a platform client limit hold (not a proxy fault).
```

With no held slots the wording is the same as before. When nothing is up and slots are held, the `[profit]` line gives `reason=held` and not `reason=no_proxies`.

While clients are held, the health report also says why, at most once in 5 minutes:

```
❤️ [health] Held by the client limit: 14 clients, why: 13 network checks, 1 reliability ('urnet-tools proxy doctor' lists them)
```

The provider asks the platform why, one request at a time. It asks about a held client again when its next check is due or after an hour, whichever comes first, and never within 5 minutes. `unknown` means no recent answer, no cause given, or no client limit hold on the platform's side. A platform that does not report checks adds no line.

- The detail lines are capped at 50 entries in stdout (shows `... (+N more)` when truncated).
- A complete, uncapped history is mirrored to `proxy_health.state` and `proxy_health.log` (default `~/.urnetwork`).
- A real-time bandwidth and concurrent session load tracker is mirrored to `proxy_traffic.state` (default `~/.urnetwork`).

### `proxy_health.log` row format

`proxy_health.log` receives one append-line per proxy state transition (complete, uncapped; rotated to `proxy_health.log.1` at 20 MB, one generation kept):

```
| 2026-08-04T00:12:03Z | RECOVERED | proxy[47]  | 1.2.3.4:8080     | after=3m12s |
| 2026-08-04T00:12:03Z | DROPPED   | proxy[49]  | 5.6.7.8:1081     |             |
| 2026-08-04T00:12:03Z | NEVER UP  | proxy[112] | 203.0.113.11:1081 |             |
```

| Field | Meaning |
|---|---|
| Timestamp | RFC3339 UTC. |
| `CONNECTED` | A proxy connected for the first time. |
| `RECOVERED` | A proxy that was down came back up. `after=` shows how long it was down. |
| `DROPPED` | A proxy that was up went down (worked before, now not). |
| `NEVER UP` | A proxy that never connected within a full pulse cycle. Emitted **once per proxy** (the `deadLogged` latch) prevents repeat rows for the same proxy. |

### `proxy_retention.log` row format

Retention telemetry is appended to `proxy_retention.log` beside `proxy_health.log` (rotated to `proxy_retention.log.1` at 20 MB, one generation kept). The separate file stops a burst of retention rows from filling `proxy_health.log` or rotating its transition history away.

```
| 2026-08-04T00:12:03Z | RETAIN    | -                |                       | retain_ack held=3s msg=1a2b bytes=1200 sendCount=2 |
```

Rows carry `RETAIN` and the event text. `retain_ack` reports an item acknowledged after its ack timeout and the time held past that timeout, `retain_drop` a backstop drop, `retain_seq_exit` a retained item dropped on sequence teardown, `retain_cap_denied` a retention cap refusal, and `retain_silence` a sequence that ended while its destination acknowledged nothing.

> [!IMPORTANT]
> `NEVER UP` rows were unreachable before the connecting-state bound shipped (the `!connecting` gate could never pass for a never-up proxy, so the path was latently dead). A fleet that has never seen `NEVER UP` rows will start seeing them for proxies that genuinely never connected within 65 minutes. This is a fixed latent bug; the rows are diagnostics only and nothing alerts on them.

### ⏱️ Hourly Pulse Marker

```
[pulse] waking stalled transports: down=12 dead=3 degraded=9 connecting=4
```

An hourly retry sweep is performed to wake stalled transports. This marker logs the pre-pulse state, so you can track how many of the `down` proxies are `recovered` in the next heartbeat.

| Field | Meaning |
|---|---|
| `down` | Sum of `dead` + `degraded` proxies. |
| `dead` | Proxies that have never successfully authenticated (trustworthy after ~1h). |
| `degraded` | Proxies that worked before but are currently down. |
| `connecting` | Proxies registered and still establishing their first WebSocket. A never-connected proxy counts as `connecting` only until its `connectingStaleAfter` window expires (65 minutes, one hourly pulse interval plus margin); past that it falls to `dead`. |

---

## 🔇 Quiet log level and `[health][backend]`

The default log level is `normal`. `urnet-tools set log-level quiet` hides the lines that fill most of a large log. The change is live. `urnet-tools set log-level normal` brings them back. `URNETWORK_LOG_LEVEL=quiet` sets it at start. A saved setting wins over the variable.

We do not recommend `quiet` while you are troubleshooting. It hides lines that can help find the problem. Run `urnet-tools set log-level normal` first.

Errors, warnings and state changes are never hidden. A failed `[net][s]select` line stays (it is rate limited as before). `[contract] denied` and `[contract]oob err` stay. Proxy up, down, degraded, recovered, held and identity refused lines stay.

| Hidden line | Where you find the same facts in quiet mode |
| :--- | :--- |
| `[net][s]select: ... success=N` (a request that worked) | `[health][backend]` summary every 5 minutes: proxies that talk to the backend, requests `ok` and `errors`. A `[health][backend]` warning when a proxy has no good request. |
| `[contract] acquired` | Summary `contracts opened=N (bytes)`. `urnet-tools proxy activity` still lists the last events. `urnet_*` contract metrics. |
| `[contract] closed` and `checkpointed` | Summary `closed=N acked=bytes`. The `[health]` contract figures stay. |
| transfer `contract set <id>` | Summary `contracts opened=N`. |
| `pool[...] tag=N ...` and the healthy pool verdict after it | The `[health][pool]` line every 5 minutes. A pool warning stays. |
| `[traffic] proxy[N] ...` (one line for each active proxy) | `[traffic] total` every 5 minutes and the summary `traffic rx= tx=`. `urnet-tools proxy traffic` lists each proxy. |

### The summary

The summary is written at the `quiet` level only. The failing and recovery lines in the next section show at both levels.

```
❤️ [health][backend] last 5m: 1990 of 2007 proxies talk to the backend normally, 3 failing, 12 idle (no requests, not a failure), 2 transport down, 0 starting, 0 held, 0 with few errors; requests ok=5120 errors=14; contracts opened=1200 (1.20 GiB) closed=1180 acked=310.0 MiB denied=4; traffic rx=2.10 GiB tx=1.90 GiB; failing: proxy[5] (203.0.113.10:1080) for 12m: HTTP 401 Unauthorized
```

| Field | Meaning |
|---|---|
| talk to the backend normally | At least one API request worked in this period. |
| failing | At least 3 failed requests with no success between them, over 5 minutes or more. |
| idle | The transport is up and the proxy made no request. This is not a failure. A proxy makes requests only when a client needs a contract or a token needs renewal. |
| transport down | No platform connection. See the `[health][proxies]` lines. |
| starting | Still connects for the first time, or waits for its turn to reconnect. |
| held | The platform client limit holds it. |
| with few errors | Errors only, too few or too new to call it failing. |

A request with no answer, an HTTP 401, 403, 429 or 5xx counts as an error. Only API requests count. A platform connection that is only idle makes no request.

### State change lines

```
⚠️ [health][backend] 40 proxies have no good backend request (causes: 40x Timeout): proxy[1] (...) for 5m: ...; and 35 more
✅ [health][backend] 40 reach the backend again: proxy[1] (...); and 35 more
```

Each line names 5 proxies and counts the rest. A proxy is reported once for each failure period. `[health][backend]` lines also go to the important log.

These two lines show at both log levels. At `quiet` a line is written as soon as a check sees the change, so there is at most one line of each kind every 30 seconds. At `normal` the lines are coalesced: at most one warning and one recovery line every 5 minutes. The warning then names the proxies that are still failing, with the full age of the failure. A proxy that fails and recovers between two lines at `normal` is not named.

---

## 🔀 Outbound Connection Health (meso-miner)

```
[net][s]select: proxy[42] (1.2.3.4:1081) [fragment] success=6086 error=192 clients=0
[net][s]select: proxy[13] (5.6.7.8:1081) [direct] success=2221 error=223
[net][s]select: direct success=171 error=3
```

Logged at INFO level in this fork (promoted from debug level 2). Each line fires when the **provider itself** makes an outbound API call or WebSocket dial to the URnetwork platform (e.g. `api.bringyour.com/connect/control`) and records which route was used. This is the provider's own control-plane traffic, **not** end-user relay traffic.

> [!IMPORTANT]
> `success` and `clients` measure completely different things and do not correlate. A proxy with `success=5000 clients=0` is healthy and talking to the platform — it just has no users assigned to it right now. The platform decides which providers serve which clients.

| Field | Meaning |
|---|---|
| `proxy[N] (ip:port)` | The SOCKS5 proxy used to reach the platform. Absent when using the direct path. |
| `[fragment]` / `[reorder]` / `[fragment+reorder]` / `[fragment+segment]` / `[direct]` | DPI bypass strategy used for this outbound call (see below). `fragment+segment` is registered only for direct connections (not behind a SOCKS proxy), and the segment cut is best effort. |
| `success=N` | Cumulative provider API/WebSocket calls that succeeded through this route since last reset. |
| `error=N` | Cumulative failures. A healthy error rate is under ~10% of successes. |
| `clients=N` | **Independent metric.** Number of end-user relay sessions currently routing through this proxy via LocalUserNat. Zero is normal when no users are assigned. |
| `age=Xs` | How long the oldest current user session has been continuously present on this proxy. Only shown when `clients > 0`. |

Proxy lines name the proxy by its slot and address, for example `proxy[3] (203.0.113.10:1080)`, and a dial error keeps the address Go printed, so a line says which proxy failed and where. Only credentials are removed: the user name and password in front of an address, a user name in an identity label, and URL query tokens.

### Connection strategies

The provider tries multiple strategies for its outbound connections to avoid DPI and firewall interference. These are techniques applied to the TLS handshake, not to user traffic:

| Mode | Meaning |
|---|---|
| `direct` | Standard TLS with no modifications — the default path when no proxy is configured. |
| `fragment` | Splits the TLS ClientHello across multiple TCP segments so stateful DPI cannot read the SNI hostname. Highest priority; no throughput cost. |
| `reorder` | Sends TLS fragments out of order to confuse stateless DPI inspectors. |
| `fragment+reorder` | Both techniques combined. |
| `fragment+segment` | Record fragmentation plus a second cut of every fragmented record across two TCP segments at an interior byte. Registered only for direct connections (not behind a SOCKS proxy). The segment cut is best effort. The pair defeats middleboxes that reassemble either layer alone, and needs no raw sockets, so it also works where the ttl technique cannot (non-root Android, iOS network extension, non-Linux). |

The selector tracks per-strategy success rates and prefers whichever is most reliable. When errors accumulate on one strategy, it rotates to the next.

**What to watch for:**
- `error` growing faster than `success` on a specific proxy — that proxy's outbound path to the platform is degraded. Consider removing it from `proxy.txt`.
- Repeated strategy rotations on the same proxy (log shows `[fragment]` → `[fragment+reorder]` → `[direct]` in quick succession) — the proxy has inconsistent connectivity to the platform.
- `clients=N` staying at 0 across all proxies for extended periods is normal when the platform hasn't assigned users to this provider. It is not related to `success` counts.

---

## 📡 Relay Traffic Rates

With `log-level quiet` the per-proxy `[traffic]` lines are hidden. The `total` line stays.

```
[traffic] total rx=2.3 MB/s tx=0.8 MB/s clients=1 billable_today=1.50 GiB earning=yes
📈 [traffic] Proxies serving a client now: 2, plus direct
[traffic] proxy[124] (203.0.113.19:1081) rx=2.3 MB/s tx=0.8 MB/s clients=1 age=5m12s billable_today=1.20 GiB
[traffic] proxy[230] (203.0.113.13:1081) rx=0.4 MB/s tx=0.1 MB/s clients=0 billable_today=340.0 MiB
```

Fires on every health heartbeat tick (same cadence as `[health]`). Measures **actual end-user relay traffic** — bytes flowing through the provider's IP relay stack (LocalUserNat) on behalf of connected clients. This is what earns you platform credit.

| Field | Meaning |
|---|---|
| `rx` / `tx` | Bytes per second relayed since the previous heartbeat tick. |
| `clients` | Number of end-user relay sessions active on this proxy right now. |
| `age` | How long the current client session has been continuously present (shown when `clients > 0`). |
| `billable_today` | Cumulative billable bytes relayed through this proxy since midnight (local time). Resets at midnight. On the `total` line it is the fleet-wide sum. |
| `Proxies serving a client now` | Next line: how many proxies have at least one client right now, direct excluded. `, plus direct` is appended only while the direct connection also has a client; an idle direct is not mentioned. |
| `earning` | `yes` if any billable bytes moved this tick with a client connected, else `no` (summary line only) — a quick grep for "is this node earning at all". |

The per-proxy lines only appear for proxies that moved bytes since the last tick — proxies with zero traffic are omitted. The `total` summary line always appears so you have one line to grep even when nothing is flowing (`rx=0 B/s tx=0 B/s clients=0`).

> [!NOTE]
> `[traffic]` and `[net][s]select` measure different things. `[net][s]select success=N` is the provider's own API calls to the platform. `[traffic] rx=X` is actual bytes your provider relayed for end-users. Both can be high or low independently.

---

## 🔐 Post-Quantum Session Visibility (`[pqe]`)

```
🔐 [pqe] direct-e2e tunnels terminated: live pqe=10 classical=0 | opens since-start: pqe=10 clas=0 | 1h: pqe=10 clas=0 | 24h: pqe=50 clas=0 | 7d: pqe=50 clas=0
🔐 [pqe] all-time opens (persists across restarts): pqe=50 classical=0
```

Fires on the earning-windows tick when any PQE/classical session activity exists. Counts **per-peer end-to-end TLS tunnels this node personally terminates**, classified by negotiated key exchange (ML-KEM hybrids = `pqe`, anything else = `classical`). Modern peers almost always negotiate PQE, so `clas=` lines staying 0 is normal.

**Scope warning:** these are NOT client or earnings counters. Client traffic merely *forwarded* through this node (transit hops) never opens an e2e session here — transit visibility lives on `🛰️ [relay] as-hop:` and byte totals on `📈 [traffic]`.

| Field | Meaning |
|---|---|
| `live` | Tunnels currently in flight. |
| `since-start` | Opens since process start (the old "lifetime" — resets every restart). |
| `1h` / `24h` / `7d` | Sliding windows of open events. |
| `all-time` | Cumulative opens from `~/.urnetwork/lifetime_metrics.json` — survives restarts. |

---

## 🔁 Counter Persistence (`[metrics]`)

The cumulative `urnet_*_total` counters are stored in `~/.urnetwork/metrics_counters.json` so a restart continues the series instead of dropping to zero. The file is written every 45 seconds and on a clean shutdown. Writes are serialised between the provider processes that share the file during a handoff, and each write adds only the writer's own increments to the latest stored totals. See [Monitoring](docs/Monitoring.md) for what is stored.

```
[metrics] cumulative counters persist across restarts in /home/user/.urnetwork/metrics_counters.json
[metrics] counter persistence disabled: no provider state directory
[metrics] counter restore skipped: <error>
[metrics] counters not restored from <path>: <error> (starting from zero)
[metrics] counter flush failed: <error>
[metrics] final counter flush failed: <error>
[metrics] final counter flush at hotswap exit failed: <error>
[metrics] counter flush at hotswap failure exit failed: <error>
[metrics] counter catch-up after takeover failed: <error>
[metrics] delayed counter catch-up after takeover failed: <error>
```

| Message | Meaning |
|---|---|
| `cumulative counters persist across restarts in <path>` | Normal. Printed at start; the store is `<path>`. |
| `counter persistence disabled: no provider state directory` | The provider found no state directory, so nothing is stored and the counters start at zero on every run. |
| `counter restore skipped: <error>` / `counters not restored from <path>: <error> (starting from zero)` | The store could not be read or used, so this run starts its counters from zero. A file that cannot be parsed is rebuilt by the next write; a file that cannot be read (permissions, I/O) is left in place and the write reports the error. |
| `counter flush failed: <error>` | A periodic write failed. The previous file is intact (writes go through a temporary file and a rename), so a crash now loses the counts since the last good write. A `store is locked` error means the other provider process held the store: this tick was skipped and the next one retries. |
| `final counter flush failed: <error>` | The write at a clean shutdown failed. Same consequence: the counts since the last good write are lost. A final save waits up to 250 ms for the other process to release the store before it gives up. |
| `final counter flush at hotswap exit failed: <error>` | The old process could not write its final totals at the end of a HotSwap drain. |
| `counter flush at hotswap failure exit failed: <error>` | The HotSwap candidate died during the drain and the old process, exiting for the supervisor, could not write its totals. This line is also in the critical log. |
| `counter catch-up after takeover failed` / `delayed counter catch-up after takeover failed` | The new process could not read the totals the old one wrote after the new one started, so counts the old process accrued in that window may be missing. |

A crash or hard kill can lose counts since the last successful save.

### Last save of the lifetime totals

A provider that stops or hands over in a hot swap saves the lifetime totals first. Each step has a time limit.

```
[metrics] lifetime collector did not stop within 5s before exit
[metrics] proxy workers did not stop within 2s before final bandwidth sample
[metrics] skipped final bandwidth sample: store is busy
[metrics] lifetime store did not flush within 5s before exit
```

Each line means the last write did not finish. The saved totals are short by what the store gained since its last successful save, which is a few seconds when earlier writes worked. If this line prints at every stop, or write errors came before it, check the disk and compare the saved totals with what you expect.

---

## 🧾 Client Records (`[clients]`)

```
[clients] removed client_identities.json: this build keeps no record of single clients on disk
[clients] could not remove the client_identities.json store an earlier build kept: <error>
```

| Line | Meaning | Action |
|---|---|---|
| `removed client_identities.json` | The provider deleted the client record that an earlier build kept. | None. |
| `could not remove ...` | The delete failed. The line prints once per process and the provider keeps trying. | Delete `~/.urnetwork/client_identities.json` by hand, or fix its permissions. |

---

## ♾️ All-Time Lifetime Metrics (`[lifetime]`)

```
♾️ [lifetime] all-time (since 2026-12-01 09:14 PST): post-quantum=50 classical=0 tls-only=12 contracts_acquired=312 denied=41 proxies_recovered=51 lost=39 billable_total=842.10 GiB (since 2026-12-01 09:14 PST)
```

Printed at most once a minute, and only when a total changed or the traffic totals were reset. Backed by `~/.urnetwork/lifetime_metrics.json` (atomic writes, 30-second flush throttle, final flush at shutdown). Counters are fed reset-guarded deltas from the live counters: a source counter that restarts contributes zero for that sample. A power loss loses at most one throttle window of deltas.

| Field | Meaning |
|---|---|
| `post-quantum` / `classical` | All-time end-to-end tunnel opens by key-exchange family. |
| `contracts_acquired` / `denied` | All-time bandwidth contracts won and lost. |
| `proxies_recovered` / `lost` | All-time count of proxy connections that dropped (`lost`) and came back (`proxies_recovered`). A first connection and a platform client limit hold are not counted, and the direct connection is not a proxy. Totals saved by older versions include those cases. |
| `billable_total` | Billable bytes relayed. The `since` after it dates the traffic total, which a traffic reset can make newer than the first one. |
| `start approximate, totals include earlier history` | The store was written by an older build, so the real start date is not known. |

---

## 🛰️ Transit Hop Visibility (`[relay]`)

```
🛰️ [relay] as-hop: 27 clients via 12 proxies — 32.5 KB/s in, 8.1 KB/s out
```

Printed at most once a minute, only while clients are routed through this node. The rates cover the time since the last line. It counts bytes the node forwards as an intermediate hop. Tunnels that end here are counted by `🔐 [pqe]`. The proxy count excludes the native `[direct]` transport, whose client sessions still count in the client total.

---

## 💰 Profit Heartbeat

```
[profit] earning=yes reason=- clients=4 rate=2.1 MB/s proxies_up=12 serving=3 idle=9
[profit] earning=no reason=idle clients=0 rate=0 B/s proxies_up=12 serving=0 idle=12
```

A fast, focused answer to **"are we earning right now, and if not, why?"**, emitted by `runProfitHeartbeat` every **15 seconds** — independent of the 5-minute `[health]`/`[traffic]` heartbeat. It uses `ProxyHealthSnapshot`, so it never disturbs the health heartbeat's dead/recovered baseline. It folds the headline earning signal into one greppable line so it survives even a tiny in-RAM log window.

| Field | Meaning |
|---|---|
| `earning` | `yes` if billable bytes moved in the last interval, else `no`. |
| `reason` | Why not earning (`-` while earning): `warmup` (still ramping up), `held` (nothing is up and slots wait on a platform client limit hold, which is not a proxy fault), `no_proxies` (none up), `idle` (proxies up but no clients matched), `no_traffic` (clients present but no billable bytes moved). |
| `clients` | End-user relay sessions active across all proxies right now. |
| `rate` | Aggregate billable throughput since the previous tick. |
| `proxies_up` | Proxies whose platform transport is currently live. |
| `serving` | Of those, how many are carrying at least one client. |
| `idle` | Up proxies carrying no clients (`proxies_up - serving`). |

To keep quiet periods from flooding the log, `earning=no` lines throttle to **once every 5 minutes** — except an `earning=no` line always fires **immediately on the `yes -> no` transition**, so the exact moment traffic stopped is visible. `earning=yes` lines print every tick.

---

## 📈 Earning Windows & Utilization

```
[earn] billable_1m=4.2 MiB billable_5m=31.0 MiB billable_15m=88.0 MiB billable_60m=402.0 MiB active=yes
[earn] proxies_up=12 serving=3 idle=9 clients=4
```

Two distinct `[earn]` lines surface **how much** and **how well** the node is earning:

**Rolling windows** (`billable_1m`/`5m`/`15m`/`60m`) — emitted per minute by `runEarningWindows`. Cumulative billable bytes over the trailing 1/5/15/60-minute windows, so you can see the trend at a glance. `active=yes` when any billable bytes moved in the last minute.

**Proxy utilization** (`proxies_up`/`serving`/`idle`/`clients`) — emitted on the 5-minute health tick. Shows how many up proxies are actually carrying users (`serving`) versus sitting `idle`. Sustained high `idle` with `proxies_up > 0` means the platform is **not assigning users** to this node — an earning signal distinct from `[traffic]` (bytes) and `[contract]` (assignments). `proxies_up`, `serving` and `idle` count real proxies only, matching `[profit]`; `clients` includes the native `[direct]` transport's sessions.

---

## 💾 Billable Rate Writer

```
[billable_rate] writer started (interval=10s)
[billable_rate] warn: write failed: open /root/.urnetwork/billable_rate: permission denied
[billable_rate] writer stopped
```

Persists the current billable transfer rate to `~/.urnetwork/billable_rate` on an interval so one-shot tools can read it without polling the live counters. This file is what `urnet-tools idle-update`'s threshold check reads. If you are debugging why `idle-update` never fires, this is the file (and these lines) to look at.

| Message | Meaning |
|---|---|
| `writer started (interval=...)` | The writer loop began; interval is the persistence cadence. |
| `warn: write failed: ...` | The rate file could not be written (permissions, disk). The rate itself is unaffected; the file is a mirror. |
| `writer stopped` | The writer loop exited (provider shutdown or context cancel). |

---

## 📑 Contract Lifecycle

```
[contract] acquired | proxy[3] (203.0.113.22:1081) size=256 KiB destination=0142...c3a9
[contract] denied | proxy[3] (203.0.113.22:1081) = insufficient allowance destination=0142...c3a9
[contract] closed | proxy[3] (203.0.113.22:1081) acked=198 KiB allotted=256 KiB util=77% destination=0142...c3a9
```

The provider names the proxy a contract belongs to after a vertical bar, set off from the verb: `acquired`, `denied`, `closed` and `checkpointed` (the line a close report prints when it is sent as a checkpoint instead of a final close) all read `[contract] <verb> | proxy[<index>] (<address>)`, and a direct slot reads `proxy[0] (direct)`. The bar is the only change from earlier releases, which joined the proxy to the verb with a space. A contract manager with no proxy description prints no bar and no proxy.

`[contract]close reports the platform has not acknowledged hold <n> bytes, at least <limit>: no new contract requests until they retire` means the provider paused new contract requests. `[contract]close reports hold <n> bytes, under <limit>: contract requests resume` ends the pause.

`[tls]<tag> retired idle session for peer <id> as <role> c=<true|false> for capacity` means the encryption session table was full, so the provider closed an idle session to admit a new peer. It prints at log level 1 or higher.

A contract is the platform's bandwidth grant for relaying a client's traffic. These lines bracket a contract's life:

| Field | Meaning |
|---|---|
| `size` (acquired) | Bytes granted by this contract. |
| `denied` | The platform rejected a contract request; the message after `=` is the reason (e.g. `insufficient allowance`). A denied contract carries no `size`/`acked`. Frequent denials alongside low `util` means contracts are being refused, not just unused. |
| `acked` (closed) | Bytes actually acknowledged/relayed before the contract closed. |
| `allotted` (closed) | Bytes the contract granted (same basis as `size`). |
| `util` (closed) | `acked / allotted` as a percentage — actual revenue-generating usage, not just the grant. |
| `destination` | The client/destination the contract served. |

Low `util` across many `[contract] closed` lines means contracts are being acquired but barely used (clients connecting then leaving, or short transfers) — distinct from not acquiring contracts at all.

---

## ⏱️ TCP Write Timeout (transport stream)

```
[ts]019e28a3-76dd-1fd5-08a3-342775fdfa7b-> error = write tcp 172.17.0.2:58902->203.0.113.20:1081: i/o timeout
```

A TCP write to a proxy server timed out at the transport stream layer. This appears when network conditions are degraded (high latency, packet loss).

- `172.17.0.2` — the container's internal IP
- `203.0.113.20:1081` — the proxy server that stopped responding
- Followed shortly by a `[t]auth error` for the same transport ID
- Common during netem stress testing or real network degradation

---

## 😱 Startup — Proxy Auth Panic (handled)

```
W0516 trace.go:47] Unexpected error: {"error":"*errors.errorString=Timeout.","stack":[...,"main.provideAuth",...]}
```

During startup with a large proxy pool, many proxies attempt to authenticate simultaneously. Some time out and `provideAuth` panics with the timeout error. The `HandleError` wrapper catches the panic and logs it as JSON instead of crashing.

- This is benign — the proxy goroutine restarts and retries
- Expected on startup with 200+ proxies
- Goes away once the initial auth rush settles (usually within 2-3 minutes)
- Only the provider binary startup path triggers this, not the ongoing connection phase

---

## ℹ️ Startup — Provider Info

```
Provider e442be5 started
client_id: 019e2d67-5a52-b4f0-a00f-0bb97281dfe0
instance_id: 019e2d67-5a73-4bb3-6661-df9b5c595003
```

- `Provider <version>` — the git commit hash or version tag the binary was built from
- `client_id` — the provider's permanent identity on the URnetwork platform
- `instance_id` — unique ID for this specific run, changes on restart

---

## 🔄 Startup — Proxy Loading

```
[INFO] Checking proxy configuration
[INFO] proxy.txt found; adding proxy
[INFO] Proxy configuration replaced from proxy.txt
added server 203.0.113.22:1081 (91***rn/cf***9m)
Using 1000 proxy servers:
  proxy[0] 203.0.113.18:1081 (91***rn/cf***9m)
  proxy[1] 203.0.113.12:1081 (91***rn/cf***9m)
  ...
```

- Without a mounted `/app/proxy.txt` a container logs `[INFO] No proxy.txt found; kept existing proxy configuration` (the saved configuration on the state volume is untouched) or `[INFO] No proxy.txt found; none configured`.
- A proxy import that could not complete logs a `[WARN]` line. Examples include `Proxy staging failed; kept existing configuration` and `Proxy staging failed; none configured`. For example, a failed provider import logs `[WARN] Proxy replacement failed: provider import command failed; kept existing configuration` or `[WARN] Proxy replacement failed: provider import command failed; none configured`. With a usable saved configuration the start then logs `[WARN] Proxy import failed; kept the existing configuration` and carries on. With none, it logs `[ERROR] Proxy import failed and no configuration is saved; refusing to start without the mounted proxy` and the container stops.
- A source that cannot be fetched also gets `[proxy][url] fetch failed for <host/path>: <cause> (skipping this cycle)`, where the cause is the error itself (a timeout, a DNS failure, an unexpected status) with the request URL removed. The cycle headline only counts `N failed`, so this line is the only record of why; it is kept in the important buffer, so it survives the main log rolling over.
- Each `added server` line confirms a proxy was registered successfully
- Credentials are partially redacted in logs (`***`)
- `Using N proxy servers:` summarizes the loaded pool with index assignments
- Without `/app/proxy.txt`, the startup script keeps the saved `~/.urnetwork/proxy` configuration. It only removes stale `.proxy-import.*` staging directories older than ten minutes.

### Public IP checker and password-login debug output

`ENABLE_IP_CHECKER=true` logs these messages around the external checker:

```
[INFO] Checking current public IP...
[INFO] IP checker script ran successfully
[WARN] IP checker script failed
[WARN] IP checker fetch failed
[WARN] IP checker fetch failed: could not create temporary file
[INFO] IP checker disabled
```

The checker script is downloaded to a temporary file first, so `fetch failed` means the download itself failed and the script never ran, while `script failed` means it downloaded but exited non-zero.

When `DEBUG=true`, the password-login path prints `DEBUG: USER_AUTH set=` and `DEBUG: PASSWORD set=`, each with its length, then `DEBUG: AUTH_EXIT_CODE=` and `DEBUG: AUTH_OUTPUT=`. The credential values are not printed. `DEBUG: AUTH_OUTPUT=[redacted]` replaces the output when it echoes a credential. The lengths still reveal something about the credentials, so do not share these logs unedited.

### `proxy.state` reconciliation

```
[proxy] pruned 711 stale proxy.state entries (no longer desired)
[proxy] skipping state prune this cycle: proxy_url.json unavailable
```

Emitted by the reload reconciler when it reconciles `~/.urnetwork/proxy.state` against the desired proxy set (config/file + URL cache). Entries for proxies that are no longer desired are pruned so `remove-dead` doesn't re-report ghosts forever.

| Message | Meaning |
|---|---|
| `pruned N stale proxy.state entries (no longer desired)` | `N` state entries were deleted because their proxies are gone from every source. On the first run after upgrading, this can be a large number: the accumulated ghost backlog being cleaned, not an outage. |
| `skipping state prune this cycle: proxy_url.json unavailable` | The URL cache could not be read, so the prune pass was skipped rather than risking deletion of state for still-desired URL proxies over a transient error. Nothing was removed this cycle; the next reload retries. |

---

## 📈 Reading Pool Stats Across Time

The pool stat fires every minute, so you can derive buffer throughput by subtracting consecutive `r=` values:

```
r=5601295  (05:25)
r=5607261  (05:26)
```
→ 5,966 buffers returned in 1 minute = active traffic flowing

A flat `r=` counter that doesn't grow means no sessions are active. A rapidly growing counter means heavy throughput.

---

## 🔑 JWT Auto-Refresh

```
[jwt] refreshing token — 7-day periodic refresh due (last refresh 168h0m ago)
🔑 [jwt] refresh → step 1/3: requesting auth code...
🔑 [jwt] refresh → step 1/3 ok: auth code received (684 chars)
🔑 [jwt] refresh → step 2/3: exchanging auth code for network JWT...
🔑 [jwt] refresh → step 2/3 ok: network JWT received (512 chars)
🔑 [jwt] refresh → step 3/3: verifying new token against https://api.bringyour.com/transfer/stats...
🔑 [jwt] refresh → step 3/3 ok: verification passed (HTTP 200, unpaid: 500.0 MB, paid: 1.0 GB)
🔑 [jwt] refresh OK — network JWT written to /root/.urnetwork/jwt (512 bytes, next refresh in 168h0m)
```

Two triggers (OR logic — either fires a refresh):
1. **Periodic (7-day)**: Has it been ≥7 days since the last successful refresh? Primary mechanism. Guarantees the token is rotated on a fixed cadence.
2. **Expiry fallback (48h)**: Is the token within 48 hours of expiring? Safety net if the periodic refresh failed repeatedly.

The refresher tries `POST /auth/network-refresh` first, which renews the presented network token in one call, and falls back to `/auth/code-create → /auth/code-login` (same flow as initial login) when the route is missing (404, 405, 501) or the server refuses the request. **A 401 is terminal**: it is not a missing route, and the legacy flow would present the same dead token, fail the same way, and mask the real error, so a 401 ends the refresh instead of falling back. A 403 and the other 4xx refusals (except 408, 425 and 429) keep the existing fallback. A 408, 425, 429, a 5xx or a transport error stays an error. Before overwriting the on-disk JWT, both success paths verify the new token against `GET /transfer/stats`. A regression guard rejects any response containing a `client_id` claim (catches future regressions).

| Message | Meaning |
|---|---|
| `network-refresh` | Renewing the network JWT at `POST /auth/network-refresh` in one call. |
| `network-refresh unavailable (...); falling back` | The one-call route was missing or refused, so the three-step flow runs. A 401 never reaches this line. |
| `step 1/3` | Requesting an auth code from the API. |
| `step 2/3` | Exchanging the auth code for a fresh network JWT. |
| `step 3/3` | Verifying the new token works via a read-only stats endpoint. |
| `refresh OK` | New network JWT written to disk successfully. |
| `refresh FAILED: ... — keeping existing JWT` | Refresh failed at any step. The existing JWT is preserved. Will retry in 1h. A 401 from `network-refresh` lands here, with no `step 1/3` lines after it. |

## 🔑 JWT Startup Health

```
🔑 [jwt] expires in 12 days
🔑 [jwt] EXPIRED 3 days ago — refresh needed
```

Emitted once at startup. Shows the current JWT's health status.

---

## 🌐 WebRTC Peer Lifecycle

```
🔗 [signal] peer connected client_id=abc... type=webrtc
🔗 [signal] peer disconnected client_id=abc... type=webrtc reason=timeout
```

Fires once per P2P session creation/destruction. Low frequency — one event per peer connection, not per packet.

| Message | Meaning |
|---|---|
| `peer connected` | A new WebRTC peer connection was established. |
| `peer disconnected` | A peer connection was closed or timed out. |

### SCTP progress watchdog

```
[peerconn]SCTP no progress for 10s with 524288 bytes buffered; reconnecting
```

Logged by the lazy SCTP progress watchdog (added in the WebRTC tuning pass). It starts only after the first successful write, and fires when the data plane has made no progress for the watchdog window (10s) while bytes are still buffered, i.e. ICE consent looks healthy but the association is blackholed. The connection is torn down and re-established.

> [!NOTE]
> This line looks alarming but is **correct, expected behaviour**: it is the teardown path for an association that stopped moving data, not a transport failure report. Seeing it occasionally on lossy links is normal; seeing it constantly for the same destination warrants investigation.

---

## 📈 Traffic Velocity & Peaks

```
📈 [traffic] velocity: 3.2x → rx=12.3 MB/s tx=8.7 MB/s (was rx=3.8 MB/s tx=2.1 MB/s)
📈 [traffic] velocity: 0.3x → rx=1.2 MB/s tx=0.8 MB/s — traffic dropping
📈 [traffic] total rx=6.3 MB/s tx=3.9 MB/s peak_rx=18.4 MB/s peak_tx=7.8 MB/s clients=16
```

Velocity detection fires when total rate changes 3x+ between 5-minute health heartbeat ticks. Peak tracking records the maximum observed rates since startup.

| Message | Meaning |
|---|---|
| `velocity: N.Mx →` | Aggregate rate changed by N.Mx since last tick. Greater than 1 = increase. |
| `traffic dropping` | Rate decreased below 0.5x of previous — notable decline. |
| `peak_rx` / `peak_tx` | Highest observed receive/transmit rates in this session. |

---

## ✈️ Client Flight Markers

```
✈️ [traffic] clients 0→4 (first connect in 5h)
🛬 [traffic] clients 4→0 (last disconnect in 3m)
```

Emitted when aggregate client count transitions between zero and non-zero (and vice versa).

---

## 🚨 DNS Health

```
[doh] ⚠ 5 failures in last 5m
🚨 [doh] 120 failures in last 5m — possible DNS outage
```

Rate-limited to 1 per 5 minutes globally. Escalates to 🚨 when failures exceed 100 in a window. Failures also tracked as `dns_failures=N` in the `[health]` heartbeat.

| Message | Meaning |
|---|---|
| `⚠ N failures in last 5m` | Moderate DoH resolution failures — investigate if persistent. |
| `🚨 N failures` | Over 100 failures in 5 minutes — likely DNS outage. |

---

## 🌐 Dual-Stack Platform Transports (`[ipv6]`, `[h1plus]`, `[h3] auto`)

These lines describe the native direct identity's transport group and the H1+/H3 policy. They are informational; no operator action is implied.

```
[ipv6] direct identity platform transports: dualstack group
[ipv6] family transports v4=up v6=sleeping standby=down active=false
[ipv6] dual-stack group at launch; the v6 pin holds until a global v6 address appears (probe: no global v6 address)
[ipv6] ip-version dual -> ipv4 (ipv4 transport true, ipv6 transport false, family-agnostic transport: held)
[ipv6] v4 h1 connected carrier=websocket remote=...
[ipv6] v6 h1 session ended lived=...
[h3] auto: 4 -> 8 proxies get the fallback transports (memory pressure 0.22, capacity 8)
[h1plus] last 10m: attempts=330 accepted=328 websocket=2 fallbacks(rejected=2 invalid=0 io=0 proxy=0) handshake_failures=0 handshake_classes(none) auth_failures=0 avg_handshake=186ms messages=48210 bytes=61MiB flushes=9012 errors(read=3 write=1) largest_message=15999B enabled=true
```

| Message | Meaning |
|---|---|
| `direct identity platform transports: dualstack group` | The native direct identity launched with the v4 pin, the v6 pin and the family-agnostic standby. The alternative is `legacy single (reason=...)`. |
| `family transports v4=... v6=... standby=... active=...` | The state tuple changed. `active=true` means the standby is dialing because no pinned transport is connected. |
| `dual-stack group at launch; the v6 pin holds ...` | The host has no usable global IPv6. The v6 pin sleeps and wakes on a network change instead of spinning through failed dials. |
| `ip-version <old> -> <new>` | The operator changed `ip_version`; the group is re-pinning break-before-make. |
| `[ipv6] v4\|v6 h1 connected ...` / `session ended ...` | Per-family platform session lifecycle, with the carrier, remote address and close cause. |
| `[h3] auto: ...` | The auto controller changed how many proxies get the fallback transports, with the memory pressure and capacity that decided it. |
| `[h1plus] last 10m: ...` | Ten-minute summary of H1 dials: upgrades accepted, websocket fallbacks, handshake and auth failures, messages, bytes, flushes and read/write errors. `handshake_classes(none)` means no handshake failures in the interval; otherwise the classes are `timeout`, `tls`, `proxy_connect`, `auth`, `upgrade_rejected`, `io` and `other`. These partition `handshake_failures`. |

## 🐌 Proxy Startup Pace Monitor

```
[pace] ⚠ warmup: 47/200 up (23%), 150 connecting, 3 down or held
[pace] warmup: 142/200 up (71%), 55 connecting, 3 down or held
[pace] ✓ warmup over: 196/200 up (98%), 4 connecting, 0 down or held
```

Fires every **30 seconds** while the proxy fleet starts. The counts are proxies only, so the direct connection is in none of them. The percent is rounded down. The pace monitor is a passive observer and does not change the stagger rate.

The `warmup over` line is the last `[pace]` line. It means the provider stopped waiting. The line says how many proxies are not up at that moment.

| Message | Meaning |
|---|---|
| `⚠ warmup: X/Y up (Z%), N connecting, M down or held` | Fewer than 50% of proxies are up and more than 10 are still connecting. |
| `warmup: X/Y up (Z%), N connecting, M down or held` | Normal warmup progress. |
| `✓ warmup over: ...` | More than 90% of proxies are up and fewer than 5 are still connecting. |
| `⚠ warmup over at the 60m time limit: ...` | The pool did not reach that level in an hour, usually because some file proxies never log in. The URL-sourced hold is separate and opens at five minutes (`urlWarmupLaunchGrace`). |
| `✓ warmup over: a pool under 5 proxies is not waited for, X of Y up` | The pool is too small for a ratio. |

---

## 🩺 Liveness (`[liveness]`)

Under systemd this runs on a unit that sets `WatchdogSec=`; in a container there is no watchdog to withhold, so the same detection acts by exiting the provider instead (see [Configuration](docs/Configuration.md#systemd-watchdog-stalled-provider)). These lines go to `~/.urnetwork/events.log`, not the ramlog, because the ramlog reader may be the thing that is starved.

```text
🚨 [liveness] no progress for 10m0s: withholding the systemd watchdog ping, so systemd will restart the provider
[liveness] the next start is capped at 300 proxies (60% of what was running)
[liveness] progress resumed; the systemd watchdog is being fed again
[liveness] the lean start cap was removed again: progress resumed before systemd acted
[liveness] no progress for 10m0s, but self-heal is off, so the systemd watchdog is still being fed (it would otherwise be withheld and systemd would restart the provider)
⚠️ [liveness] WATCHDOG_USEC is set but NOTIFY_SOCKET is not: the unit needs NotifyAccess=main or all, or systemd will restart the provider every 20m0s
🚨 [liveness] no progress for 10m0s: exiting 75 so the supervisor restarts the provider
[liveness] no progress for 10m0s, but self-heal is off, so the provider keeps running (it would otherwise exit 75 and be restarted)
[liveness] no progress for 10m0s, but the state directory holding thrash_cap.json is not writable (read-only), so a self-exit would restart without its throttle record; not exiting
[liveness] progress resumed; the restart was not taken
```

| Message | Meaning |
|---|---|
| `no progress for 10m0s: withholding the systemd watchdog ping` | The pressure monitor has not ticked for 10 minutes, so the process is alive but not making progress. The ping stops and systemd restarts the unit once `WatchdogSec` runs out. Once per episode. |
| `the next start is capped at N proxies` | Written at the same moment, so the restart begins with about 60% of what was running instead of the same load. It counts in the thrash restart ring (3 per 24 hours). |
| `progress resumed` | The monitor ticked again before systemd acted (a very long pause, not a stall). Pings resume and the lean start cap written at the stall is removed again (`the lean start cap was removed again`). |
| `but self-heal is off, so the systemd watchdog is still being fed` | The same stall with self-heal off: nothing is withheld or recorded, so systemd does not restart the provider. Turn self-heal on to let the watchdog act. |
| `but the restart budget is spent (...), so the systemd watchdog is still being fed` | The same stall inside the thrash restart ring's limits (3 per 24 hours, with a 30 minute and a 2 hour re-arm wait): nothing is withheld, so systemd does not restart the provider again yet. |
| `WATCHDOG_USEC is set but NOTIFY_SOCKET is not` | The unit sets `WatchdogSec=` without a notify socket (`NotifyAccess=none`), so no ping can reach systemd and it will restart the provider every interval whatever it does. Fix the unit. |

The thrash watchdog also has a heap rule: a heap at least 1.4 times its soft limit on a box with little free RAM counts as severe after 90 seconds even while PSI reads calm. It shows up as the usual `[thrash]` and `[memory]` lines.

---

## 📸 Incident Capture (`[incident]`)

Goroutine and heap profiles taken on the way into a stall (see [Configuration](docs/Configuration.md#incident-capture-evidence-before-a-stall)). The line goes to `~/.urnetwork/events.log`.

```text
[incident] goroutine-growth: 38700 goroutines, heap at 58% of its limit; profiles in /home/user/.urnetwork/incidents/20261009T174600Z-goroutine-growth
[incident] heap-near-limit: 61100 goroutines, heap at 94% of its limit; profiles in /home/user/.urnetwork/incidents/20261009T175200Z-heap-near-limit
[incident] capture for heap-over-limit failed: <error>
```

| Message | Meaning |
|---|---|
| `<trigger>: N goroutines, heap at P% of its limit; profiles in <dir>` | The build-up showed, and the profiles were written to `<dir>`. Open `summary.txt` first: the stack with the most goroutines is what piled up. A `heap-over-limit` capture is the exception: it skips `goroutines.txt` and `summary.txt`, because the goroutine profile allocates a record per goroutine and stops the world, and a box already past its heap limit cannot afford that. It writes `heap.pb.gz` and `meta.txt` only, and `meta.txt` carries `goroutine_profile=skipped` to say so. |
| `capture for <trigger> failed` | The profiles could not be written (disk full, read-only state directory). The provider carries on. |

---

## Release update and metrics warnings

| Message | Meaning |
|---|---|
| `WARNING: extender capability missing or unverified` | The provider binary swap could not confirm `cap_net_bind_service`. Follow the command in the warning if the extender needs privileged ports. |
| `[metrics] disabled by URNETWORK_METRICS` | The environment disables the Prometheus listener. |
| `[metrics] enabling Prometheus /metrics on` | Startup is attempting to bind the environment-selected address or automatic setting. A following `[metrics] listener failed:` reports a bind failure. |

### Release warning and state folder warnings

These warnings are framed blocks. Each block has a `WARNING:` line, a summary and a `Fix:` line. The provider never stops because of them.

| Title (after `WARNING:`) | Meaning |
|---|---|
| `provider <tag> is out, and this provider runs <version>` | A newer release is out and nothing has installed it. The provider checks two minutes after start and every six hours, with up to one hour of jitter. Set `URNETWORK_NO_RELEASE_CHECK=1` to stop the check. On a host that is not a container, no warning shows during the first 8 days after a release. |
| `This device's identity is lost at every reboot` | The state directory is on a memory filesystem. Set `URNETWORK_STATE_DIR` to a directory on a disk. |
| `This device's identity is lost when its container stops` | The state directory is in memory inside a container. Mount a volume at the state directory. |
| `This device's identity is lost with its container` | The state directory is an anonymous volume. Name the volume, so the next container keeps the identity. |

### Account token expired (`[auth] account token expired`)

```
[auth] account token expired: new and renewing slots are parked, slots with a valid client token keep running until it expires. ACTION: sign in again as the user that runs the provider ...
```

The provider does not stop. New and renewing slots wait for a new token. Slots with a valid client token keep running until that token expires. Run `urnetwork auth -f` to sign in again. Do not restart. Docker with `USER_AUTH` and `PASSWORD` signs in again by itself. The provider still exits with code 78 at start when nothing can run.

## 🔑 Stored Identities (`[identity]`, `[jwt-renew]`, `[proxy][identity]`)

A provider keeps one client login per proxy in `~/.urnetwork/.client_jwts.json` so a restart reuses the same client id instead of minting a new one and losing that identity's history. These lines say what happened to those logins.

| Message | Meaning |
|---|---|
| `[identity] loaded N stored identities` | Once at start. `carrying forward` is how many will be reused. Entries for proxies that have not reconnected in 30 days are pruned and counted. |
| `[jwt-renew] ... the platform refused the renewal` | The platform answered and said no, so the identity can be removed. The provider keeps the identity and tries again. With hot restart on, a restart reuses the saved login until it expires. A restart after that tries to renew it, and makes a new identity only if the platform refuses. |
| `[identity] no stored client identities found` | An empty store: every proxy mints a fresh identity on its first sign-in. Expected on a first start, a warning after a restart. |
| `[identity] <key>: stored client JWT expired, renewed identity <id>` | The saved login had aged out and was renewed under the same client id. The identity and its history survive. |
| `[identity] <key>: network_id mismatch ... minting fresh` | The saved login belongs to a different network (for example after switching accounts), so it is not reused. |
| `[identity] <write-or-skip> site=<site> op=<op> entries=<n> added=<n> updated=<n> removed=<n> unchanged=<n> bytes=<n> suppressed=<n>` | A store write or skipped unchanged rewrite, with the caller and change counts. Repeated causes are rate-limited; `suppressed` counts held-back lines. Tokens are not printed. |
| `[identity] corrupt ..., starting fresh` | The store file could not be read. A snapshot of the unreadable bytes is taken first (the `snapshot saved` line), then every proxy mints fresh. |
| `[identity] snapshot saved` / `snapshot ... failed` / `failed to prune old backup` | Pre-restart copies of the store. Failures are warnings only and do not stop the provider. At most 10 snapshots are kept. |
| `[identity] ... same-ID renewal reports missing client` | The platform cannot find this slot's client on the same network. The provider checks again after a delay. |
| `[identity] progress: ...` | How many slots have been confirmed missing, how many received a stored replacement, and how many are waiting in line now. |
| `[identity] ... replacement deferred` | The slot keeps its saved login and waits in line or for a refusal hold. The reason can be a hold, a shared create turn, a changed owner, the attempt budget or a storage error. The provider retries automatically. |
| `[identity] ... stored replacement` | The new client login is on disk. Only this session restarts. |
| `[jwt-renew] ... renewal failed` | The provider keeps the login and retries. An HTTP error alone cannot remove it. |
| `[jwt-renew] ... cannot read account JWT` | Check that the provider can read its account file. |
| `[proxy][identity] ... split into N identities on adoption` | Older state was stored under a bare address, and several proxy accounts now share that address. Exactly one identity (the smallest key) inherits the history; the others start fresh. Earnings and slow-retry state use the same rule, with `earnings for ...` or `slow-retry state for ...` in the line. |

---

## 🔁 Hot Swap Handoff (`[hotswap]`, `[hotswap-heal]`)

The happy path of a hot swap is shown in [HotSwap](docs/HotSwap.md#what-you-will-see). These are the other lines. The rule behind all the abort lines: **the live provider is kept**. A failed handoff leaves the old process serving.

```text
⚡ [hotswap] Initiating zero-downtime handoff (live parent PID 4121, binary /home/user/.local/share/urnetwork-provider/bin/urnetwork)...
⚡ [hotswap] Running image was unlinked on disk; launching the install path <path> instead.
⚡ [hotswap] Candidate PID 4377 confirmed active takeover (ACK received)!
⚡ [hotswap] Parent PID 4121 entering graceful stream drain (max 30s)...
⚡ [hotswap] Graceful drain complete -> parent PID 4121 exiting cleanly.
⚡ [hotswap] Canary verification confirmed by parent (PID 4121) -> exiting cleanly for PID 1 takeover
⚡ [hotswap] Docker container detected: candidate pre-flight verified -> preparing in-place execve
⚡ [hotswap] Executing in-place syscall.Exec (container stays up)...
⚡ [hotswap] Windows detected: candidate pre-flight verified -> baton handoff
⚡ [hotswap] systemd updated: MAINPID=4377
❌ [hotswap] Candidate failed pre-flight or disconnected: <error>. Aborting handoff; live provider retained.
❌ [hotswap] Candidate pre-flight failed (<stage>: <message>). Aborting handoff; live provider retained.
❌ [hotswap] Candidate timed out during pre-flight (>20s). Aborting handoff; live provider retained.
❌ [hotswap] Failed to send TAKEOVER: <error>. Aborting handoff; live provider retained.
❌ [hotswap] Candidate failed active takeover (<error>). Aborting handoff; live provider retained.
❌ [hotswap] Candidate takeover ACK timed out (>1m0s). Aborting handoff; live provider retained.
⚠️ [hotswap] Candidate process exited unexpectedly during parent drain!
⚠️ [hotswap] Hot-swap already in progress; ignoring duplicate trigger
⚠️ [hotswap] Process is already draining; ignoring trigger
⚠️ [hotswap] proxy reload still in flight after 5s; draining without the quiesce
[hotswap] provider workers did not stop within 5s, final lifetime sample may miss traffic
⚠️ [hotswap] Canary did not exit within 5s; terminating canary
⚠️ [hotswap] Running under systemd without Type=notify (NOTIFY_SOCKET unset). MainPID update skipped.
⚠️ [hotswap-heal] Candidate binary <path> missing execute permission; auto-healing chmod 0755...
⚠️ [hotswap-heal] Repairing permissions on <path> (0600)
⚡ [hotswap-heal] IPv4 fallback dial to <addr> succeeded on attempt 2
⚠️ [hotswap-heal] syscall.Exec hit ETXTBSY (attempt 1/3); retrying after 150ms...
```

| Message | Meaning |
|---|---|
| `Running image was unlinked on disk; launching the install path` | An update replaced the binary file while the provider ran. The new process starts from the install path, not from the deleted image. |
| `... Aborting handoff; live provider retained` (six variants) | The candidate failed or disconnected at a stage (pre-flight, takeover send, takeover acknowledgement) or ran out of time (pre-flight 20 seconds, acknowledgement 60 seconds). The old provider keeps serving. Nothing is lost; run the update again once the cause is fixed. The parentheses carry the stage and the cause. |
| `Candidate process exited unexpectedly during parent drain!` | The candidate process ended while the parent was still draining its streams (the drain lasts up to 30 seconds). Check that the unit is still running the provider. |
| `Hot-swap already in progress` / `Process is already draining` | A second trigger arrived during a swap. It is ignored. |
| `proxy reload still in flight after 5s` | The old process was in the middle of a proxy reload when it handed over. It waited 5 seconds and went on. No action is needed. |
| `[hotswap] provider workers did not stop within 5s` | The old process saved the lifetime totals while some work was still running, so the last bytes may not be counted. No action is needed. |
| `Docker container detected ... in-place execve` | In a container the process is replaced in place (`syscall.Exec`), so the container stays up. |
| `Windows detected ... baton handoff` | The Windows variant of the same handoff. |
| `Canary did not exit within 5s; terminating canary` | The pre-flight canary stuck around and was killed. Informational unless pre-flight also failed. |
| `Running under systemd without Type=notify` | The unit does not accept a MainPID update, so systemd keeps the old PID. Use the shipped unit (`Type=notify`). |
| `[hotswap-heal] ...` | The updater repaired a fixable problem on its own: a missing execute bit, a file with wrong permissions, a pre-flight check of the API host that failed over IPv6 and succeeded over IPv4 (it tries up to 3 times), or a transient `ETXTBSY` while the new binary was still being written (up to 3 attempts, 150 ms longer each time). |

---

## Provider-local security rule

The widths of this rule are a temporary choice while the long term design is undecided.

| Reason | Meaning |
|---|---|
| `provider-local` | A remote client's traffic in the provider role (outside `Network` mode) targeted the provider host's own public IPv4 interface address (and the whole interface subnet when it is `/28` or narrower), the `/56` around a public IPv6 interface address (a wider IPv6 interface prefix as reported, down to `/48`), an observed public address or a service anycast address. The packet is dropped and the consumer is not reported for abuse. |
| `provider-local-unknown` | Retained for compatibility and no longer produced. Before the first interface-address read only the observed and anycast addresses are refused. |

The rule logs two lines when the platform refuses the interface-address read, and again when it recovers. Neither names an address, and the warning appears once per unread period:

```text
[security]provider local addresses unreadable, public destinations are allowed until a read succeeds: <error>
[security]provider local addresses readable again, the provider local rule is enforced
```

`[security]provider local addresses unreadable, keeping the last read: <error>` means a later read failed. The rule keeps using the addresses it read before. No action is needed unless the line keeps coming.

---

## 🔍 Proxy Audit (`[proxy][audit]`)

It is switched on by `urnet-tools proxy audit on` (a live override), by the `~/.urnetwork/proxy_audit` file, or by `URNETWORK_PROXY_AUDIT=1` at start, in that order of precedence. Parking also needs hot restart (on by default): with hot restart off the audit only observes, even when it is switched on, because every relaunch would mint a fresh client identity. When it only observes it logs `would-park` and parks nothing. It parks proxies that grade as proven junk for a while and releases them later. Parked proxies are resting, not failing. See [Proxy Management](#-proxy-audit-proxyaudit).

```text
[proxy][audit] would-park 203.0.113.9:1080 score=0.31
[proxy][audit] parked 203.0.113.9:1080 score=0.31 until=2026-10-10T04:00:00Z
[proxy][audit] restored 203.0.113.9:1080
[proxy][audit] released 203.0.113.9:1080 (no longer in the paid proxy list)
[proxy][audit] paused: the paid proxy list is unreadable or empty, so proxy audit cannot tell which proxies it may park; parking nothing until it can
[proxy][audit] resumed after 4m0s
[proxy][audit] correlated failure: a large share of fresh grades came back bad at once; treating this pass as a box-level problem and parking nothing
[proxy][audit] too few proxies could be evaluated from this box; parking nothing
✓ [proxy][audit] released parked proxy 203.0.113.9:1080 via control socket
✓ [proxy][audit] released all 14 parked proxies via control socket
✓ [proxy][audit] cleared backoff for proxy 203.0.113.9:1080 via control socket (was not parked)
```

| Message | Meaning |
|---|---|
| `would-park` | Observe-only mode: this proxy would have been parked. Logged once per proxy until it changes. |
| `parked ... until=` | The proxy was stopped and given a backoff until that time. It keeps its state. |
| `restored` | A parked proxy's backoff ended and it is still on your list, so it runs again. |
| `released ... (no longer in the paid proxy list)` | A parked proxy was removed from your list, so its park was dropped. |
| `paused` / `resumed after` | The paid list could not be read, which is how the audit knows what it may park. It parks nothing until the list is back. |
| `correlated failure` / `too few proxies could be evaluated` | The pass looked like a problem with the box (many bad grades at once, or too few probes) rather than with the proxies, so it parked nothing. This is the safety working, not a fault. |
| `... via control socket` | An operator `urnet-tools proxy audit release` took effect. |
| `warn: could not mark parked proxies` / `warn: state write failed` | The audit could not save its state. It continues, but parks may not survive a restart. |

---

## 🔂 Sign-in Retry and Rate Lines (`[proxy][slow-retry]`, `[proxy][init]`, `[proxy][authrate]`)

These explain a proxy that is not signing in. Per-attempt `[t]auth error` lines are described above; these are the summaries.

```text
[proxy][slow-retry] proxy[41] (203.0.113.9:1080) auth slow after 4 attempts (Timeout.); retrying in 10m0s (not counted as a drop)
[proxy][init] proxy[41] (203.0.113.9:1080) auth still failing after 6 cycles (<cause>); retrying in 1h0m0s
[proxy][authrate] The API pushed back (<reason>), so this provider is slowing its own sign-in attempts from 200.00 to 100.00 per second.
[proxy][authrate] Sign-in attempts are held at the minimum of 20.00 per second; the API is still pushing back (latest trigger: <reason>).
[proxy][authrate] Sign-in attempts are at the maximum of 200.00 per second and the API is happy (latest trigger: <reason>).
```

| Message | Meaning |
|---|---|
| `[proxy][slow-retry] ... auth slow ... (not counted as a drop)` | Sign-in kept timing out or being refused in a way that looks like a slow path, not a bad proxy. It waits longer and tries again, and the proxy is not counted as dropped. `proxy[0] (direct)` is the box's own address. |
| `[proxy][init] ... auth still failing after N cycles` | Genuine failures across several cycles. It keeps retrying with a growing delay; the line is the progress marker, not a give-up. |
| `[proxy][authrate] The API pushed back` | The platform's responses told the provider to slow down, so it lowered its own sign-in rate: the rate halves on each pushback, grows by 1 per second after 20 consecutive good results, and stays between 20 and 200 per second. This protects the whole fleet from piling on during an API incident. |
| `held at the minimum` / `at the maximum` | A heartbeat, at most once a minute, saying the rate is pinned at its floor (API still struggling) or ceiling (API fine). |
| `[proxy][slow-retry] ERROR: corrupt state file` / `could not persist state` | The slow-retry clock could not be read or saved. It starts fresh; the proxies simply retry from their first delay. |

---

## 🧰 Maintenance and Process Lines

```text
[proxy][cleanup] automatically removed 6 dead/inactive/degraded proxies (scope=url, degraded_threshold=6h0m0s)
[proxy][cleanup] warning: could not read proxy.state: <error>
[proxy-quality] dropped 12 under-performing proxies (kept best 1800 of 2012)
[hourly-maintenance] reconnecting stalled transports: down=14 dead=9 degraded=5 connecting=3
[pulse] skipped hourly reset (backend degraded)
[proxy][supervisor] loop reload_watchdog ended unexpectedly, restarting in 5s
❤️ [health][pool][leak] tag=0 caller=ip.go:812 leaked=1840 returned=97.10% (95.30% reused)
[turbo] profile=turbo-v8 window=8MiB resendQueue=16MiB
[no-direct] providing on direct/local IP is disabled; using proxy list only
[mem] memory limit: cannot detect effective RAM; leaving unset
[session] applying staged session from /home/user/.urnetwork/.session-staging
[session] staged session applied
[profile] enabling diagnostics on 127.0.0.1:6060 (loopback only): /debug/pprof/*, /metrics/pool, /metrics/errors, /metrics
[profile] 127.0.0.1:6060 is held by the hotswap parent; retrying until it exits
[profile] diagnostics enabled on 127.0.0.1:6060 (hotswap parent released it)
[profile] gave up enabling diagnostics on 127.0.0.1:6060 after 1m30s: <error>
⚠️ [persist] quarantined corrupt <path> → <path>.corrupt.1760000000
[provider] shutting down: main context cancelled
[provider] exiting
```

| Message | Meaning |
|---|---|
| `[proxy][cleanup] warning: could not persist down_since changes to proxy.state` | The reaper could not save updated degraded down clocks. Check the state directory and disk. |
| `[proxy][cleanup] warning: unparseable or negative degraded_cleanup_threshold` | The configured window is invalid, so degraded eviction stays off. |
| `[proxy][cleanup] warning: trim cap` | The desired proxy set could not be read while a trim cap applies. The pass skips degraded eviction rather than guessing which members are held. |
| `[proxy][cleanup] automatically removed N ...` | The URL-source reaper removed proxies that stayed dead, inactive or degraded past the threshold from `proxy_url.json`. `scope` is `url` (only URL-sourced) or `all`. |
| `[proxy-quality] dropped N under-performing proxies` | The degraded-proxy reaper ranks degraded proxies by lifetime contribution (traffic and contracts acquired) and released the worst ones, keeping the best. |
| `[hourly-maintenance] reconnecting stalled transports` | Once an hour the provider nudges transports that are down, dead, degraded or still connecting to reconnect without a restart. The counts are the health snapshot at that moment. |
| `[pulse] skipped hourly reset (backend degraded)` | The hourly nudge was skipped because the backend is degraded, or the connect budget was throttled within the last 10 minutes. Resetting every failing proxy's backoff then would only send them all back into the outage at once. The next hour tries again. |
| `[proxy][supervisor] loop X ended unexpectedly, restarting` | A supervised background loop (`reload_watchdog`, `pressure_monitor`, `pool_controller`, `thrash_watchdog`, `degraded_proxy_reaper`) exited and the supervisor restarted it after a backoff. One line is fine; a stream of them names a loop that keeps failing. |
| `[health][pool][leak] tag=... caller=...` | With a pool verdict of `watch` or `leak`, the three call sites holding the most buffers. A hint for where to look, printed next to the `[health][pool]` line. |
| `[turbo] profile=...` | The turbo profile in effect and the transfer window and resend queue it set. |
| `[no-direct] ...` | Providing on the box's own address is switched off, so only the proxy list serves traffic. |
| `[mem] memory limit: cannot detect effective RAM` | The soft memory limit could not be set because neither cgroup nor host RAM could be read. The provider runs without one. |
| `[session] applying staged session ... applied` | A session bundle restored with `urnet-tools session load` waits in `~/.urnetwork/.session-staging` and is moved into place at the next start. `could not read staging dir`, `skip staged ...: not a regular file` and `rename ... failed` mean part of it was not applied. |
| `[profile] ...` | The loopback diagnostics server. It is on by default at `127.0.0.1:6060` and follows the `pprof` setting. `[profile] diagnostics on <addr> (loopback only)` names the bound address. `[profile] <addr> was in use, so diagnostics use <addr2> until it is free` means the port was taken, usually by a hotswap parent that is still draining. The new process moves onto its port when that parent exits. `[profile] diagnostics stopped` follows `urnet-tools set pprof off`. With `URNETWORK_PPROF` set, that variable decides the address. During a hot swap the old process holds the port, so the new one retries for up to 90 seconds. |
| `[persist] quarantined corrupt` | A state file failed to parse. It was renamed to `<name>.corrupt.<unix-time>` and the provider continues with fresh state. Keep the file if you want to inspect it. |
| `[provider] shutting down` / `exiting` | Orderly stop after a signal. The shutdown cause is also written to `~/.urnetwork/events.log`. |
| `connection closed by the platform: client limit exceeded; dials hold until <time>` | The platform closed this connection (close code 4001) because the network has more clients than it allows. Every transport of this client stops dialing until the time shown, 15 to 20 minutes from the close, instead of reconnecting into the same refusal. It is a normal, bounded wait and not a fault; the proxy is not counted as failed. |
| `... for a provide intent the client no longer declares; redialing with the current one` | The close answered a connection dialed under an older declaration, so no hold starts and the transport dials again with the current one. |
| `client limit hold: closing connection` | A hold is in force, so a connection that was still open (a sibling transport of the same client) is closed rather than kept. |
| `could not persist the hold` / `before exit` | The hold could not be written to `~/.urnetwork/client_limit_hold.json`. The hold still applies in this process, but a restart would not remember it and may be kicked once more. |
| `client_limit_hold.json is not valid JSON, replacing it` | The saved holds were unreadable and are replaced. At worst one more kick per client. |

The important log also counts these closes, once a minute when there are any: `[client-limit] platform closes: last_minute=<n> process_total=<n>`.

An older platform never sends the close, so these lines never appear against it. `URNETWORK_PROVIDE_INTENT=0` stops the provider declaring an intent; a kick is still held.

---

## Fleet storage

`provider fleet storage` (`request`, `plan`, `apply`) prints one JSON object to stdout on success and writes human-readable next-step hints and errors to stderr. The format strings below come from `provider/fleet_storage_unix.go` and `provider/fleet_storage_other.go`. See [Fleet Storage Preparation](docs/Fleet-Storage.md) for the workflow and recovery steps.

### Success output (stdout JSON)

`request` and `plan` emit a `durablevolume.Reference` JSON object:

```json
{"path":"<absolute path>","sha256":"sha256:<64 hex digits>"}
```

`apply` emits a `fleetStorageResult` JSON object:

```json
{"schema":"urnetwork-fleet-storage-result-v1","plan":{"path":"<absolute path>","sha256":"sha256:<64 hex digits>"},"declaration":{"path":"<absolute path>","sha256":"sha256:<64 hex digits>"},"roots":["<stateDir>/fleet-mainnet-recovery","<stateDir>/fleet-native"]}
```

### Success hints (stderr)

```text
Wrote a request for %s and %s. Read it, then:
  provider fleet storage plan --request=%s --request-sha256=%s
Planned without changing the journal directories. Read %s, then:
  provider fleet storage apply --plan=%s --plan-sha256=%s
Prepared. On every fleet register, publish, bind and revoke, pass:
  --durable-volumes=%s --durable-volumes-sha256=%s
and keep URNETWORK_STATE_DIR=%s. Keep everything in %s, and never restore these directories from a backup.
```

### Command, platform and request refusals

```text
unknown fleet storage command
fleet storage preparation requires the qualified Linux or macOS physical-custody profile
fleet storage report was not fully delivered: %w
fleet storage request needs both --former-writers-stopped and --no-previous-owner-state: only you can state them
--evidence must say what you checked, in at most %d bytes
--mount_path %q must be the absolute mount point
the state directory %s is not below --mount_path %s. Run this with URNETWORK_STATE_DIR set to its physical path below that mount, and use the same value on every fleet write. On macOS the data volume is /System/Volumes/Data, so that is /System/Volumes/Data%s
the state directory %s must already exist as a real directory: mkdir -m 700 it, or set URNETWORK_STATE_DIR
%s must be a private directory: chmod 700, or use another URNETWORK_STATE_DIR
%s already holds files, so it can't be prepared as new. A mainnet journal must continue where it is, and testnet records can stay: for those, use another URNETWORK_STATE_DIR
a request already exists. To use it: provider fleet storage plan --request=%s --request-sha256=%s. To start over, before any apply has run, remove %s
%w. To start over, before any apply has run, remove %s
```

### Pinned input, cover and plan refusals

```text
%q: give the absolute path
%s is not a regular file
%s is larger than %d bytes
%s: bytes differ from the accepted sha256: digest
%s is not a %s file
%s has trailing input
%s already exists with other contents
this prepares %s, but fleet writes here open %s: use the URNETWORK_STATE_DIR the request was made with
%s holds only a %s journal, as its one owner
the request for %s names %s, where the request command writes %s: use the request it wrote
%s reserves %d bytes and %d inodes, below the fleet floors of %d bytes and %d inodes
fleet storage plan for %s: %w
the plan for %s is %d bytes with its trailing newline, and its request admits %d
%w. Apply the plan the request produced or, before any apply has run, remove %s and start over
%w. Apply the plan already there or, before any apply has run, remove %s and start over
%s names no request
%s is not a fresh preparation plan
%s was planned from another request
%s does not carry the accepted request
%s does not carry a complete plan identity
%s plans %d owners, and the request names %d
%s plans an owner scope the request does not name
%s source paths are duplicated: %s is named twice
```

### Preflight fence, directory, target and destination refusals

```text
former-writer fence for %s: %w
former-writer fence for %s: %s is %d bytes and the member apply reads at most %d of them, so that apply would refuse this fence after the other root is enrolled. The request command writes that fence
former-writer fence for %s: %s must name this root and purpose, record that the former writers stopped, record no previous owner state and carry what was checked. The request command writes that fence
%s does not record %s as its root
%s was planned and can't be observed now: %w
%s can't be opened as a directory: %w
%s changed since it was planned, so this plan can't be applied to it
%s changed since it was planned, so this plan can't be applied to it. If only its mode changed, chmod 700 it. Before any apply has run, you can also remove %s and start over
the control journal for %s: %w
%s is not empty and %s records no progress from this plan, so this plan can't prepare it as new: a fresh journal directory holds only what a member apply of this plan writes into it
%s does not record %s, where %s is written
%s already exists and %s records no progress from this plan, so this plan can't prepare %s as new: a member apply writes that file only after it enrolls
fleet storage for %s: %w
```

### Apply and combined declaration refusals

```text
fleet storage apply for %s: %w
%s already exists, and %s holds no declaration from this plan's apply: a combined declaration is only written after both roots are prepared, and no apply has run yet. Remove %s and run the same command again
%s already exists, and %s holds no declaration from this plan's apply: a combined declaration is only written after both roots are prepared. An apply has already run, so don't start over. If you didn't remove a file from %s, remove only %s and run the same command again
%s must name exactly its one prepared root
%s names another filesystem than %s
the declaration does not admit %s: %w
```

### Fleet epoch 8 reporting and runtime authority refusals

`provider fleet bind` and `provider fleet status` (`provider/fleet_late_binding_status.go`) print the effective epoch line below. Mainnet runtime authority refusals (`provider/fleet_mainnet_runtime.go`) name the specific input to fix, followed by the published documents link (`See https://github.com/urfoundation/sn/blob/main/mainnet/fleet-runtime-authority/README.md`) and the indented cause. A document that doesn't cover the chain's runtime names the document's runtime and the chain's, and asks for the document for the chain's runtime without claiming one is published. When the document matches the chain but the build cannot consume the runtime's metadata shape, the refusal asks for a newer build and says a different document will not help.

```text
fleet binding landed in block %d, inside the epoch %d late-binding window (blocks %d to %d): only if the client has no other binding in force for epoch %d, it counts from epoch %d at that block and then for its signed epochs [%d,%d]
fleet binding counts from epoch %d, its signed first epoch (it landed in block %d)
counts_from_epoch: none, the client has no binding
counts_from_epoch: %d
counts_from_epoch: %d, or %d if it landed in blocks %d to %d (the epoch %d late-binding window) and only if the client has no other binding in force for epoch %d; its FleetBound event was not read: %v
counts_from_epoch: %d, it did not land in the epoch %d late-binding window (blocks %d to %d)
counts_from_epoch: %d, only if the client has no other binding in force for epoch %d (it landed in block %d, inside the epoch %d late-binding window, blocks %d to %d)
the endpoint is finalized at block %d, before the window's last block %d
a testnet fleet manifest (chain 945) takes no --mainnet-runtime-authority or --mainnet-runtime-authority-sha256
the fleet manifest's chain %d is neither mainnet (964) nor testnet (945)
a mainnet fleet manifest (chain 964) takes a reviewed fleet runtime authority document, not the testnet --provisional-runtime-compatibility or --runtime-observation-dir
the fleet runtime authority document is required: pass the reviewed document for the chain's current runtime with --mainnet-runtime-authority=<absolute path> --mainnet-runtime-authority-sha256=<its SHA-256>
--mainnet-runtime-authority-sha256 must be the published SHA-256 of the fleet runtime authority document: 64 lowercase hex digits
the fleet runtime authority document can't be read
the fleet runtime authority document differs from --mainnet-runtime-authority-sha256 or is over 16 KiB: pass the published document with its published SHA-256
the fleet runtime authority document is malformed
the fleet runtime authority document is not a reviewed document for this fleet manifest
the authority document is for runtime %s %d, but the chain runs runtime %s %d: you need the document for runtime %s %d, passed with --mainnet-runtime-authority=<absolute path> --mainnet-runtime-authority-sha256=<its SHA-256>
the authority document matches the chain's runtime, %s %d, but this build does not support that runtime for %s: you need a newer provider build, and a different authority document will not help
```


## 🛡️ Provider Address Guard (`[guard]`)

```
🛡️ [guard] observed public IPv6 2001:db8::1
```

The provider learned its public IPv6 address and added it to the rule that keeps other networks off the provider's own addresses. The line prints once per address. No action is needed.

---

## 🔤 DoH Handshake Without a Server Name (`[doh]tls`)

```
[doh]tls 1.1.1.1: the handshake under cloudflare-dns.com ended before the server's hello (<error>); answered without a name
[doh]tls 1.1.1.1: the handshake under cloudflare-dns.com ended before the server's hello (<error>), and the retry without a name failed (<error>)
```

The provider dials a known DNS-over-HTTPS resolver under its operator's name. If the connection ends before the server answers, it tries once without a name. The first line means the retry worked, which often means the network blocks that name. The second means both failed. No action is needed while other resolvers answer.

---

## 🌉 Extender Directory: Platform Location

```
🌉 [extender] platform location (operator)
🌉⚠️ [extender] directory platform load err = <error>
```

The first line means the provider received the platform's location, which it uses to prefer extenders that lie on the path to the platform. The second means the saved copy of that location could not be read. The rest of the extender directory loads as usual. No action is needed.

---

## 🌉 Extender Directory: Leftover Temporary Files

```
🌉 [extender] removed <n> temporary directory files that an interrupted save left behind
```

The provider logs this at start. It removes a temporary file only when it is at least one hour old and no process is writing it. No action is needed.

---

## 📦 DNS Carrier Drops (`[pt]`)

```
[pt]dropped a datagram, 12 more since the last line: <error>
[pt]dropped a fragment, 40 more since the last line: <error>
[pt]read err, retrying, 3 more since the last line: <error>
[pt]read err = <error>
[pt]write err = <error>
```

| Line | Meaning | Action |
|---|---|---|
| `dropped a datagram` | An extender's DNS carrier could not send to one client. The datagram is lost and the carrier stays up. At most one line a minute. | Check firewall rules if it repeats all the time. |
| `dropped a fragment` | A fragment was too large or did not fit with the others. Anyone who can reach the DNS port can cause this. At most one line a minute. | None. |
| `read err, retrying` | A temporary socket read error. The carrier waits and reads again. | None unless it never stops. |
| `read err` / `write err` | The carrier stopped on this error. | Check the network and the port. |

---

## 🔐 Provider Command Errors

| Line | Meaning | Action |
|---|---|---|
| `[proxy] Error: <error>` | The proxy config could not be saved. | Check the disk space and permissions of the state directory. |

---

## 📱 Lines Only a Client Application Prints

The provider does not turn these paths on. They come from the shared library when an application opens a client with required post-quantum encryption or a multi-client window.

| Line | Meaning |
|---|---|
| `[tls]<tag> required post-quantum server TLS config unavailable` | Required mode found no post-quantum TLS configuration and blocked the session. |
| `[key] cannot build registration: <error>` | The client identity key could not be published. |
| `[multi]expand create client error = <error>` | A new window candidate could not be created. |
| `[multi]expand discard stale client` | A candidate built before required mode turned on was dropped. |

---

## 🧭 Subnet 25 Command Output

These lines are printed by one-off commands, not by the running provider.

### `provider head-status`

```
head tier status
Client:      0x0123456789abcdef0123456789abcdef
Head tier:   yes. This node earns in the head tier now.
Fleet seat:  registered, UID 17.
Commitment:  published at block 6500000, and it matches this manifest generation.
Binding:     in effect now, epoch 12 to 20. 5 epochs left before renewal.
Next:        Nothing to do. Re-sign before epoch 20.
```

Without `--manifest` the command prints `Head tier:   no. This node has no fleet manifest.` and exits 0. The `Next:` line gives the next action. A binding for an earlier or newer manifest generation or for a seat other than the registered one shows `Head tier:   no.` even if its first epoch is still ahead. If the chain holds a newer binding for this member of a registered fleet, `Next:` names the newer manifest generation and tells you to get the current manifest file and run the command again.

| `Next:` line | Action |
|---|---|
| `This node is not a member of the fleet manifest.` | None for this node. |
| `The fleet seat is not registered.` | Run `provider fleet register`. |
| `The chain holds a binding for a newer manifest generation than this manifest file.` | Get the current manifest file and run the command again. |
| `The commitment on chain is not this manifest generation.` | Run `provider fleet publish`. |
| `The binding was signed for an earlier manifest generation.` / `Not bound yet.` | Run `provider fleet bind`. |
| `The binding names another fleet seat than the registered one.` | Publish a higher manifest generation with `provider fleet publish`, then run `provider fleet bind`. |
| `Nothing to do until epoch N.` | Wait. The binding starts at epoch N. |
| `The binding has ended.` | Run `provider fleet bind` to rejoin. |
| `Re-sign soon.` | Run `provider fleet bind` with a later `--valid_to_epoch`. It shows when 2 epochs or fewer are left. |

| Error | Action |
|---|---|
| `head-status: the manifest could not be read: <error>` | Check the `--manifest` path. |
| `head-status: <reason>. Run `provider auth` first, or pass --client_id=<hex>.` | Sign in or pass the client ID. |
| `head-status: <VAR> holds no usable endpoint.` | Set the variable to a comma-separated endpoint list or unset it to use the public list. |
| `head-status could not read the chain: <error>` | Check the endpoints and the runtime authority flags, then run it again. |

If you omit an endpoint flag, `provider head-status` reports `<VAR> holds no usable endpoint` when the corresponding variable contains only spaces. It uses the public list when that variable is unset or empty.

### `provider claim` before the epoch is final

```
claim for epoch 12 is not open yet.
The epoch finalizes at block 6500000, about 2 days after it ends.
That is about 2026-12-15 08:00 UTC. About 5 days and 3 hours from now.
claim: the platform refused: <message>
```

Wait until the date and run `provider claim` again. The block number is exact and the date is an estimate at 12 seconds a block. The date line is left out when the current block cannot be read. When no epoch has finished, the command prints `No epoch has finished yet, so there is nothing to claim.`

`sn-status` prints `Claimable From:  about <date> UTC` under `Subnet Epoch` when it can read the current block and the estimated date is still ahead. `provider sn-status` keeps the coldkey from the last claim when the wallet consent window does not cover the epoch.

---

## Proxy capability scan

`[proxy][scan] started: N proxies, M workers` marks the start of a manual capability refresh. The completion line reports its reason, checked count and duration. Reasons include complete, deadline, deferred, partial, cancelled and panic. A deferred scan means resource pressure kept it paused through its wait window. A recovered-from-panic line identifies a check, pause or scan panic that the worker contained.

## Platform API routes (`[health][api]`)

```
[health][api] normal direct: ok=412 err=3 avg=210ms rx=1048576 tx=20480 | alt_h3 direct: ok=2 err=0 avg=180ms rx=900 tx=0
```

The line is written with the other `[health]` lines after the first api request. There is one part for each route that was tried, split into `direct` and `proxy`. The counts are totals since the process started. `ok` is an answered attempt and `err` a failed one. `avg` is the mean time to a full answer. `rx` is the response body bytes read and `tx` the declared request body length, for answered requests. Attempts the provider stopped itself, such as the loser of a race, are only in the `canceled` outcome of `urnet_api_route_requests_total`. `alt_h3` and `alt_whodis` are the routes through the `alt.` host (see `URNETWORK_ALT`).

## Fatal exits

Every non-zero exit writes `FATAL [exit <code>]: <message>` to stderr and to the RAM log. `docs/Troubleshooting.md` lists every code and its per-command meaning.

Two codes are a contract with whatever supervises the provider, and only the provider runtime may produce them:

- `75` is a planned restart (the swap-thrash watchdog or the liveness self-exit) or a rejected network sign-in set aside for a fresh one. systemd, OpenRC, the container start scripts and `provide --all-operators` read it.
- `78` is an expired or invalid token. The container start scripts delete the stale token and sign in again.

A one-shot proxy subcommand never exits `75`. A `proxy remove-source` that cannot take the proxy lock exits `83`, because an operator script that classifies exits by number must not read a lock failure as a restart request.

## Extender camouflage and seed lines

- `[extender] camouflage: ...` says whether camouflage is on and prints its status.
- `[extender] seed: ...` says whether a signed seed list could be checked, and when it made extenders usable again.


The metric `urnet_identity_recovery_total` counts events by `event` (`confirmed`, `deferred`, `attempted`, `replaced` and `rejected`). These are process counters. A slot can contribute more than once.
