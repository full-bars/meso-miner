# Troubleshooting Guide

## The provider stops when you log out

A provider that runs as a systemd user unit stops when the account logs out unless lingering is on for that user. Check it with `loginctl show-user USER -p Linger --value`, replacing `USER` with the service owner, including a dedicated user created by the installer.

`no` means the provider stops at logout. Enable it with `loginctl enable-linger USER`, which needs no password for your own account on many systems, and `sudo loginctl enable-linger USER` where it does.

`urnet-tools status` prints a warning for this, and `urnet-tools top` shows a banner while lingering is off. Click the banner or press `L` and answer Yes in the dialog. Top shows the command it will run, tries it as your user first, asks for the sudo password on the terminal when it has to, and rechecks before it reports success.

## Provider stopped after SIGPIPE

If `systemctl --user status urnetwork.service` shows `code=killed, signal=PIPE` and the provider stays inactive, systemd may have treated the signal as a clean exit. Start the provider with `urnet-tools start`. Run `urnet-tools update` to reconcile the restart setting for an existing systemd unit. Check warnings for `RestartPreventExitStatus` or later overrides that reset `RestartForceExitStatus`: these can prevent recovery even after the managed drop-in is written. The reconciliation does not restart the provider.

## 🚨 Incident Quick Diagnosis Matrix

> [!NOTE]
> On Docker deployments, run these commands inside the container via `docker exec -it <container> urnet-tools <command>` or directly from the host using `urnet-docker <command> --unit <name>`.

| Symptom / Error | Probable Cause | Action |
| :--- | :--- | :--- |
| `[t]auth error` / `[contract]oob err (N suppressed)` | Backend outage or signaling failure | Run `urnet-tools status`; monitor self-healing status with `urnet-tools self-heal status`. |
| Container exits with code `78` | JWT expired, invalid, or unpersisted | Ensure `/root/.urnetwork` volume is mounted; check `USER_AUTH`/`PASSWORD` in env or re-authenticate via `urnetwork auth` (auth codes are single-use). |
| Older update reports `read /proc/<pid>/exe: permission denied` | The provider's file capability can make its running image unreadable to an unprivileged updater. | Run `urnet-tools self-update` first if the tool is older, and prefer the sysctl route. See [section 8](#8-updater-image-verification-and-process-dumpability). |
| Memory ballooning / OOM kills | High proxy count without memory profile | Set `URNETWORK_PROFILE=auto` or `eco`; enable `URNETWORK_SELF_HEAL=1`. |
| Exit code `52` on `proxy refresh` | 8-hour warmup threshold not met | Run `urnet-tools proxy refresh --force` to bypass warmup gate. |
| Disk space exhaustion | Unrotated logs filling `/var/log` or root | Enable `URNETWORK_RAMLOGS=1` or set `--log-opt max-size=10m --log-opt max-file=3`. |
| Proxies marked `NEVER UP` or `DROPPED` | Target proxy failure or connection drop | Run `urnet-tools proxy health` and prune with `urnet-tools proxy remove-dead`. |
| `urnet-tools hotswap` restarts instead of handing off | Unit is `Type=simple`, not `Type=notify` | Expected on any node installed before v3.23.0-fix.31.0. The update still applies via restart. See [HotSwap declines on an existing node](#5-hotswap-declines-on-an-existing-node). |
| A setting from `urnet-tools set` seems not to apply | Change was queued, rejected, or applied only on restart | Check the provider log for `⚙️ [control]` / `❌ [control]`. See [Confirming a settings change](#6-confirming-a-settings-change). |
| `status` shows a running PID but no control socket | Startup failure, or a second provider for the same OS user | The socket is the liveness signal, not the PID. Check the log for a startup error and `urnet-tools providers --all` for a collision. |

> [!NOTE]
> **Discovery dedup fix (v3.23.0-fix.31.2):** Previous versions could list duplicate providers when the same binary was registered under multiple paths or when `urnet-tools providers` scanned overlapping install locations. As of v31.2, provider discovery deduplicates entries by `(binary_path, uid)`, so `urnet-tools providers` and `urnet-tools providers --all` no longer show phantom duplicates. If you still see duplicates after upgrading, re-install the provider with `curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_Linux.sh | sh` to refresh the registration.

---

## 1. Exit Codes

Every time the provider binary exits with a non-zero code, it prints a `FATAL [exit <code>]: ...` line to both stderr (visible in `docker logs`) and the ramlog file (`/dev/shm/urnetwork.log`, visible via `logs`). The message describes the failure and explains what happened.

### auth

| Code | Meaning |
|------|---------|
| 10 | Home directory not found: the binary cannot determine where to store the JWT. |
| 11 | Login request failed: a network error prevented reaching the API. |
| 12 | API rejected the credentials: the username/password combination is wrong. |
| 13 | Verification required: the account has not completed setup via the app or web. |
| 14 | Auth code request failed: a network error prevented reaching the API. |
| 15 | Auth code rejected: the code is expired, already used, or invalid. Auth codes are single-use; mount `/root/.urnetwork` as a persistent volume if restarting. |
| 16 | Could not create `~/.urnetwork` directory for JWT storage. |

### provide (provider runtime)

| Code | Meaning |
|------|---------|
| 20 | The proxy file specified with `--proxy_file` cannot be read. Check the path and file permissions. |
| 21 | The proxy file is empty or contains no valid `ip:port:user:pass` lines. |
| 78 | The JWT is expired or invalid. The startup script intercepts this code, deletes the stale JWT, and re-authenticates automatically. |
| 75 | Planned restart requested by the swap-thrash watchdog. It is not a crash. Under systemd with `Restart=on-failure` the unit restarts the provider. In a container the start script restarts it after 5 seconds. The same code also marks a rejected network sign-in set aside for a fresh sign-in. A planned restart is marked by a one-shot `thrash_exit.<pid>` file the provider writes immediately before it exits, and `provide --all-operators` uses it to choose the operator log line, so it does not report a restart it asked for as a quarantine. Both cases make the same supervisor changes and the same automatic sign-in decision: the marker only selects the wording. See [Swap-thrash watchdog](https://github.com/full-bars/meso-miner/wiki/Configuration#swap-thrash-watchdog). |

### logs

| Code | Meaning |
|------|---------|
| 40 | Ramlog file not found at `/dev/shm/urnetwork.log`. Is `URNETWORK_RAMLOGS=1` set? |

### proxy refresh

| Code | Meaning |
|------|---------|
| 50 | Could not read `proxy.state`: the provider may not have started yet. |
| 51 | Provider is not currently running. |
| 52 | Provider has not reached the 8-hour warmup threshold. Use `--force` to override. |
| 53 | Could not acquire the proxy lock: another operation is in progress. |
| 54 | Could not read the proxy source file. |
| 55 | Could not determine the reload trigger path. |
| 56 | Could not write the reload trigger. |

### proxy remove-dead

| Code | Meaning |
|------|---------|
| 60 | Provider is not currently running. |
| 61 | Provider has not reached the 65-minute dead-confirmation threshold. |
| 62 | Could not update the proxy source file. |

### Proxy subcommand codes

Codes 70 to 76 and 83 come from `proxy add-source`, `proxy remove-source`, `proxy trim` and `direct`. Their meaning differs per command, so read the message on the `FATAL` line. Each number is a per-command contract, and none of these is a supervisor code.

| Code | `proxy add-source` | `proxy remove-source` | `proxy trim` | `direct` |
|------|--------------------|-----------------------|--------------|----------|
| 70 | No URL provided. | Not used. | The provider state could not be read, or the provider is not running. | Not used. |
| 71 | The proxy lock could not be taken. | Not used. | The proxy trim cap could not be cleared. | Not used. |
| 72 | `proxy_url.json` could not be read. | Not used. | The proxy trim cap could not be written. | The direct setting could not be changed. |
| 73 | `proxy_url.json` could not be written. | Not used. | Not used. | Not used. |
| 74 | Not used. | `proxy_url.json` could not be written. | Not used. | Not used. |
| 76 | Not used. | `proxy_url.json` could not be read. | Not used. | Not used. |
| 83 | Not used. | The proxy lock could not be taken. | Not used. | Not used. |

Exit 75 never comes from a one-shot proxy command. It is reserved for the provider runtime; see [Exit 75](#exit-75).

---

## 2. Container Troubleshooting

If your container exits unexpectedly:

1. **Check the exit code**: `docker inspect <name> --format '{{.State.ExitCode}}'`
2. **Look up the code** in the tables above for the likely cause.
3. **Read the log**: run `docker exec <name> logs` if RAM logs are on. If it prints `RAMLOGS are not enabled`, run `docker logs <name>` instead.
4. **Exit 0** means a clean shutdown (SIGTERM or manual stop).
5. **Exit 78** means the JWT expired (the script attempted automatic re-authentication). Verify `USER_AUTH`/`PASSWORD` or `URNETWORK_AUTH_CODE` are set correctly.
6. **Exit 75** has two causes, so read the exit log before diagnosing. A planned restart is not a fault: the swap-thrash watchdog (or the liveness watchdog, when the process has made no progress) asks for it, the start scripts restart the provider after 5 seconds, and the JWT is left alone, because the set-aside token on disk decides the next sign-in. A rejected network sign-in set aside for a fresh sign-in shares the code and is not a restart: check `USER_AUTH`/`PASSWORD` or `URNETWORK_AUTH_CODE` before touching the token. A one-shot `thrash_exit.<pid>` marker beside `thrash_cap.json` marks the planned restart, and `provide --all-operators` names the cause it saw in the operator log.
7. **All other non-zero codes** indicate a configuration or environment problem. The fatal message describes the specific issue.

### Fatal messages always write to both logs and stderr

`shmLogFatal` (the function behind every non-zero exit) writes the `FATAL [exit <code>]` line directly to the ramlog file before calling `os.Exit`. This bypasses the normal log pipe, so the message is never lost to a goroutine scheduling race. It also writes to the original stderr so the message appears in `docker logs` regardless of the ramlog setting. You do not lose the error message no matter how you view logs.

## 3. Common OOB (Out-of-Band) Errors

The signaling layer is responsible for contract creation and connection handshaking.

| Error | Cause | Recommended Action |
| :--- | :--- | :--- |
| `oob err = Timeout` | The signaling response took >60s. | Check for network congestion or CPU starvation. |
| `oob err = Invalid` | Authentication token (JWT) or credentials failed. | Verify your `<AUTH-CODE>` or email/pass. |
| `exit could not create contract` | Repeated timeouts prevented contract initialization. | See [Performance Tuning](https://github.com/full-bars/meso-miner/wiki/High-Volume-Performance-Tuning). |

## Egress interface pin failures

On Windows, when an egress interface is selected, `connect: could not pin the socket's ipv6 traffic to the egress interface` means the IPv6 socket could not be pinned even though the IPv4 option succeeded. The dial fails rather than using an unpinned route. Check that the selected interface still exists and supports IPv6. The related `connect: could not read the socket family` error also fails the dial.

On macOS, a configured egress index can produce `connect: could not pin the socket to the macOS egress interface` when the applicable interface bindings fail. Check the selected interface and its address-family support. This tree has no acceptance-peer caller that selects an egress index on macOS, so this path is inert unless a host forces one. These platform paths were read from code, not tested on a Windows or macOS host for this release.

## 4. Resource Exhaustion

### Disk Space (Log Ballooning)

UrNetwork logs are notoriously "chatty." Without management, they can grow to several gigabytes in hours.

- **Symptoms**: "No space left on device" errors, system instability.
- **Fix**: Use Docker log rotation flags (`--log-opt max-size=10m --log-opt max-file=3`) or enable ramlogs (`URNETWORK_RAMLOGS=1`) to redirect output to `/dev/shm`.

### CPU Starvation

In high-volume environments, a pegged CPU can delay the processing of OOB signaling packets.

- **Symptoms**: Frequent `Timeout` errors despite a stable network.
- **Fix**: If using `--cpus`, ensure the limit is high enough to handle the signaling overhead of your proxy list.

---

## Inspecting a stuck or heavy provider

Loopback diagnostics are on by default at `127.0.0.1:6060`, so a provider that is slow, stuck or running too many threads can be inspected without a restart. A restart destroys the evidence. Run these on the host:

```sh
# goroutines grouped by stack, the cheap first look
curl -s 127.0.0.1:6060/debug/pprof/goroutine?debug=1 | head -40
# where OS threads were created
curl -s 127.0.0.1:6060/debug/pprof/threadcreate?debug=1 | head -40
# the heap
curl -s 127.0.0.1:6060/debug/pprof/heap?debug=1 | head -40
# the OS thread count of the provider
ls /proc/$(systemctl --user show urnetwork -p MainPID --value)/task | wc -l
```

`goroutine?debug=2` prints every goroutine and costs memory and a short pause on a host with tens of thousands of goroutines, so start with `debug=1`. The listener answers on loopback only, so any local user can read it. `urnet-tools set pprof off` turns it off and `urnet-tools set pprof 127.0.0.1:7000` moves it. If the port is taken, for example by a hotswap parent that is still draining, the log says which port is in use until it is free.

## 5. HotSwap Declines on an Existing Node

**Symptom**: `urnet-tools hotswap`, or a `urnet-tools update` on a HotSwap-capable
release, restarts the provider normally instead of handing off with no downtime.
The update prints `hotswap trigger unavailable (...); falling back to service restart`.

**Cause**: the systemd handoff requires a `Type=notify` unit. The retiring
process aborts whenever systemd started it (`INVOCATION_ID` is set) but
`NOTIFY_SOCKET` is empty, which is exactly what a `Type=simple` unit looks like.
`Provider_Install_Linux.sh` deliberately writes a unit with **no `Type=` line**
(systemd's default, `simple`), because `Type=notify` blocks `systemctl start`
until the provider is ready and can wedge every start when the binary and the
unit come from different releases. Instead, `urnet-tools update` migrates the
unit to `Type=notify` when the binary it installs can signal readiness
(v3.23.0-fix.31.0 or newer). That first update is a normal restart; later ones
hotswap.

> [!WARNING]
> Releases up to and including v3.23.0-fix.32.0 skipped that migration for units
> with no `Type=` line, so those nodes stay on restart-only updates
> indefinitely, and the "update migrates it" wording in the decline message was
> not true for them. Fixed in the release after v3.23.0-fix.32.0.

```bash
# Confirm what the unit actually is
systemctl --user show urnetwork.service -p Type,NotifyAccess   # drop --user for a system unit
```

**Fix**: nothing manual. Run `urnet-tools update` on a build that includes the
migration fix: the first update converts the unit to `Type=notify` and restarts
once, and the updates after that hotswap (see [HotSwap](https://github.com/full-bars/meso-miner/wiki/HotSwap#which-update-hotswaps)).
If the update prints `note: ... is Type=simple but its unit file cannot be
migrated automatically`, `Type=` is set by a drop-in you control: change it
there to `Type=notify` and `NotifyAccess=all`, then `systemctl daemon-reload`.
A `hotswap unavailable: the running provider was started before its systemd
unit became Type=notify` message means the unit was converted but the provider
has not restarted since; the update restarts it for you and later ones hotswap.

> [!IMPORTANT]
> The check deliberately fails closed. An earlier revision gated only on the
> version string, so the trigger fired, the internal handoff silently aborted,
> and the "hotswap triggered" path skipped the restart fallback entirely,
> turning every update on a pre-existing node into a permanent no-op. Losing
> zero-downtime is the safe failure; a bricked update is not.

---

## 6. Confirming a Settings Change

**Symptom**: `urnet-tools set <key> <value>` returns success, but the provider
does not appear to be using the new value.

The CLI's exit code only says the request was accepted. The provider logs what
it actually did, and that is the authoritative signal:

```bash
urnet-tools logs | grep -E '\[control\]|\[identity\]'
```

| Log line | Meaning |
| :--- | :--- |
| `⚙️ [control] set <key>=<v> (was <old>)` | Applied live. Nothing further needed. |
| `⚙️ [control] applied N queued override(s) ... : <keys>` | The provider was stopped when you ran the command; the change was queued and has just been merged on start. |
| `⚠️ [control] ... persisted but live apply failed ...` | Stored, and will take effect on the next restart, but the immediate part failed. |
| `❌ [control] set <key>=<v> rejected: ...` | Not applied at all. The message says why. |
| `🏷️ [identity] dashboard label changed: ... -> ...` | A `rename` or `show-ip` change reached the backend on a renewal. |

**No `[control]` line at all** means the provider never received the request.
Check that it is running and that its socket is bound:

```bash
urnet-tools status          # reports control socket liveness
urnet-tools providers --all # as root, to rule out a same-user collision
```

> [!NOTE]
> `profile` and `ramlogs` are set through the socket but need the restart that
> `urnet-tools` performs for you, because buffer sizing is fixed at startup and
> ramlogs is a live stdout redirect. Reads (`get`) are deliberately not logged,
> since `urnet-tools status` polls them on every invocation.

---

## 7. Claim and Wallet Messages

These come from `provider claim`, `provider wallet set` and `provide --wallet`. None of them prints a token.

| Message | Meaning and fix |
|---------|-----------------|
| `claim needs the login of a client that served traffic: pass --store-client=<key> ...` | `provider claim` needs a credential. A node holds hundreds of identities and only one that served traffic has a payout. Pass `--store-client=<key>` (the proxy address the identity was minted for, or `direct`), `--provider-jwt=<file>`, or `--legacy-coldkey=<coldkey_ss58>` for an epoch without a provider artifact. |
| `pass only one of --store-client, --provider-jwt and --legacy-coldkey` | Give exactly one credential flag. |
| `no client "<key>" in <path> (N identities) ...` | The store has no identity under that key. Keys are in `~/.urnetwork/.client_jwts.json`. |
| `N identities in <path> share the address "<addr>" ...` | Several proxy accounts at one gateway each hold an identity, so a bare address is ambiguous. Pass the full key as `--store-client=$'<addr>\x1f<user>'`. |
| ``the network jwt has expired; run `provider auth` again, then retry`` | `--legacy-coldkey` sends the network token, and it is past its expiry. Run `provider auth` and retry. |
| `claim: the platform refused: <message>` | The platform answered the claim with an error, for example `No claimable epoch.`. The command exits 1 with no stack trace. |
| `<source> does not name a client (is it the network token?) ...` | The token is the network token. Claim needs a client token. |
| `<source> has expired; let the provider renew it or pass a fresher --provider-jwt` | Start the provider so it renews the identity, or pass a newer token file. |
| `No claimable epoch.` | The platform's own answer: there is nothing to claim for that epoch with that client. Try another identity that served traffic, or another `--epoch`. |
| `subnet wallet not set: provider wallet set sends the unsigned network wallet request ...` | The unsigned request is refused by default, because the platform is moving to a signed wallet consent. Sign the wallet consent instead with `provider wallet sign <coldkey>` from your own computer, then confirm with `provider wallet status` (see the [Bittensor Quick Start](https://github.com/full-bars/meso-miner/wiki/Bittensor-Quick-Start)). A plain "connect wallet" in the app or website is only a login proof and is not paid. The unsigned `--legacy-network-wallet` request is not paid either. `provide --wallet` prints this and keeps providing. |

---

## 8. Updater Image Verification and Process Dumpability

**Symptom**: `urnet-tools update` reports `read /proc/<pid>/exe: permission denied`, or it cannot confirm the running provider's version.

**Cause**: A provider started with the file capability `cap_net_bind_service` is non-dumpable, so an unprivileged updater cannot read its running image. The updater then asks the provider for its version over the control socket. On Linux it checks the peer's credentials before it accepts the answer. The notice `verify: the updater cannot read the provider's image ...` is a fallback, not a failure. An answer that fails the socket check still needs investigation.

**Fix**: Use the sysctl route instead of the file capability.

1. Run `urnet-tools extender setup --route=sysctl` on an interactive terminal. Setup prints the recovery command before it changes anything.
2. If the binary still has the bind capability, check `getcap -n <path-to-provider-binary>`. If it is the only file capability, remove it with `sudo setcap -r <path-to-provider-binary>`. That command removes all file capabilities, so when others are present, remove only the bind capability by hand.
3. Restart or hand off the provider. Removing a file capability does not change a process that is already running.

For a manual sysctl change, record the live value first with `cat /proc/sys/net/ipv4/ip_unprivileged_port_start`. Then run:

```sh
echo 'net.ipv4.ip_unprivileged_port_start=443' | sudo tee /etc/sysctl.d/99-urnetwork-extender.conf
sudo sysctl --system
```

If that drop-in already exists, save it first with `sudo cp -p` to `/etc/sysctl.d/99-urnetwork-extender.conf.pre-urnetwork`, and do not overwrite an existing backup. To undo, restore the backup with `sudo mv` (or remove the new drop-in if none existed), then set the live value you recorded with `sudo sysctl -w net.ipv4.ip_unprivileged_port_start=<recorded value>`. If you did not record it, check `sysctl net.ipv4.ip_unprivileged_port_start` and set your distribution's value (usually 1024). `sysctl --system` alone does not restore the old live value after the file is removed.

**Updating from an older tool**: run `urnet-tools self-update` before `urnet-tools update` when the installed tool predates this release. This avoids a possible false failure from the older verification logic.

The sysctl route changes a system-wide setting: any local user can bind ports 443 and above. Other process restrictions can still make an image unreadable.
