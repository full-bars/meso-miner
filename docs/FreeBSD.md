# 😈 FreeBSD

This page is the complete guide to running the URnetwork provider on FreeBSD (amd64 and arm64): install, the `rc.d` service, updates, the required sysctl tuning, and the platform differences you will run into. For the other platforms and the general installer, see the [Installation Guide](https://github.com/full-bars/meso-miner/wiki/Installation).

The provider runs as an `rc.d` service named `urnetwork` under an unprivileged user. There is no hosted one-liner for this fork: `https://install.fullbars.xyz` serves the 3.23 fork's FreeBSD script, which resolves that repository's releases, so on meso you fetch this repository's script and run it, and it downloads the FreeBSD release archive for your architecture.

The provider lives in a **root-owned** tree at `/usr/local/libexec/urnetwork-provider`, while the state directory stays in the service user's home. The service user runs the provider but cannot rewrite the binary that root executes.

> [!IMPORTANT]
> **Upgrading from an install made before this layout change?** Older meso-miner installers put the provider in `~/.local/share/urnetwork-provider` inside the service user's home, which left that user owning a binary root executes. Stop the service first (`sudo service urnetwork onestop`): the installer rewrites the `rc.d` script, and a provider still running from the old tree does not match the new script's pid, argv and pidfile checks, so the install can leave a second provider running. Then re-run the installer (`sudo sh urnet-install.sh install`) to move the provider to `/usr/local/libexec/urnetwork-provider` and rewrite the `rc.d` script, then remove the old tree by hand (`rm -rf ~/.local/share/urnetwork-provider`). The state directory `~/.urnetwork` is untouched by the move, so the login token and proxy state survive.

## Before you start

FreeBSD's base system has no `jq` and no `python3`, and the installer does not need either. It reads the release metadata with `jq` or `python3` when one is on the host and falls back to `awk`, which the base system has, so the release tag, the provider digest and the `urnet-tools` digest can all be read on a bare host. If the metadata cannot be read, does not list the provider archive, or publishes no digest for it or for `urnet-tools`, the install stops before it replaces anything. This is read from the installer script; it has not been run on a bare FreeBSD host.

Nothing is installed for you on FreeBSD: the installer never touches `pkg`. `sudo` is needed for the `rc.d` and `sysrc` steps unless you are root.

```sh
pkg install -y sudo
```

On standard FreeBSD 13/14, `fetch(1)` is in the base system, so you do not need to install curl first. curl and wget are optional: the installer prefers curl when it is there, falls back to fetch, then wget.

Run the installer as the account the provider should run as, with `sudo`, or as root with an explicit account (see [Service user](#service-user)).

## Install

```sh
fetch -qo urnet-install.sh https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_FreeBSD.sh
sudo sh urnet-install.sh install
```

To install a specific release instead of the latest:

```sh
sudo sh urnet-install.sh install v2026.10.6-1064547980-meso
```

The installer takes `latest` by default, resolves the tag through the GitHub API, and falls back to the `/releases/latest` redirect when the API is rate limited. That fallback reads the redirect target, which only `curl` reports, so on a host without curl the API result is the only source of the tag. It supports `amd64` and `arm64`; any other architecture stops the install.

### Service user

The provider must not run as root, and the installer refuses to set that up. It picks the account in this order:

1. `SERVICE_USER_OVERRIDE`, if set.
2. `URNETWORK_USER`, if set.
3. An existing `urnetwork` account, if the host already has one.
4. `SUDO_USER`, the account that ran `sudo`.
5. `logname`, the owner of the login session, unless it is `root`.
6. `id -un`, the current user.

If the result is `root` (a genuine root login with none of the above), the install stops with exit status 1 before downloading anything:

```text
refusing to install a service that runs as root
```

From a root shell, name a non-root account that already exists:

```sh
env SERVICE_USER_OVERRIDE=urnet sh urnet-install.sh install
```

The installer does not create the account. Create it first, once, with `pw useradd urnet -m -s /bin/sh`, or name any other existing non-root account. Nothing validates the name: the state directory comes from that user's home, read from the passwd database (`getent passwd`, then `pw usershow`), and when the account is missing that lookup falls back to `$HOME`, which under a root shell is root's. The install tree does not: it is at a fixed root-owned path.

### What the installer does

| What | Where |
|---|---|
| Provider binary | `/usr/local/libexec/urnetwork-provider/bin/urnetwork` (root-owned) |
| Provider command alias | `/usr/local/libexec/urnetwork-provider/bin/provider` (relative symlink to `urnetwork`, unless a real `provider` file already exists) |
| Installed version tag | `/usr/local/libexec/urnetwork-provider/version` |
| `urnet-tools` | `/usr/local/libexec/urnetwork-provider/bin/urnet-tools` |
| State, including the login token | `~/.urnetwork` (service user's home, owned by that user) |
| `rc.d` script | `/usr/local/etc/rc.d/urnetwork` |
| Service output | `/var/log/urnetwork/stdout.log` |
| PID file | `/var/run/urnetwork.pid` |

The steps, in order:

1. Downloads `urnetwork-provider-<tag>-freebsd-<arch>.tar.gz` from the GitHub release and extracts `provider` from the archive's top level. The archive for the other architecture is never fetched, and the universal `urnetwork-provider-<tag>.tar.gz` (which nests the binary under `freebsd/<arch>/`) is not used by the installer. Before the download, the installer reads the release metadata and stops if it cannot be read or does not list this archive, or if it publishes no SHA-256 digest for it. After the download it compares the archive with that digest and stops on a mismatch, before extracting anything.
2. Installs the binary by staging it beside the target and renaming it, so an update over a running provider never fails with "Text file busy".
3. Installs `urnet-tools`, only when it can be verified. It downloads the `urnet-tools-freebsd-<arch>` release asset and installs it only if its SHA-256 matches the digest GitHub publishes for the asset, read with `jq`, `python3` or, when neither is installed, `awk`. `sha256(1)` from the base system does the check, with `openssl` as a fallback. There is no fallback to a shell `urnet-tools` any more: if the release publishes no digest for it, the download fails, or the sum does not match, the installer stops with an error. The provider binary has been staged but is not renamed into place until the check passes, so a running install is left as it was.
4. Writes the `rc.d` script and, with `sysrc`, sets `urnetwork_enable=YES` and `urnetwork_user=<service user>` only if they are not already set, so an operator's choice survives every update.
5. Starts the service. On a fresh install it always starts; on `update` it restarts only a service that was already running, so a provider you stopped on purpose is not resurrected by an unattended update.
6. Adds the install `bin` directory to the service user's shell profile once (`.profile`, `.zshrc`, `.bash_profile` or `.cshrc`, by the user's login shell).

Before either binary is renamed into place, the installer checks the install tree. It makes the tree root-owned and takes group and other write access away, and it stops with an error naming the path if a repair cannot be made or does not hold. **Any symlink inside the tree other than the expected `bin/provider -> urnetwork` link is not removed or repaired: the install stops with `symlink in install tree; refusing to repair` and lists the links**, leaving the live binaries untouched. Remove the link by hand and run the install again. The same applies to the install directory itself, which must not be a symlink.

`urnet-tools` discovery on FreeBSD only accepts a provider file the invoking user can execute (an `access(2)` `X_OK` check, which honours owner, group and other bits), so a file with a stray execute bit that belongs to someone else is skipped, and the `libexec` binary must also carry the other-execute bit, because the service user is not its owner. This is read from the code and the test is skipped when run as root; it has not been run on a FreeBSD host.

When the installer is run as an ordinary user, the `rc.d` and `sysrc` steps go through `sudo`; without `sudo` it prints the commands to finish by hand.

The install tree stays root-owned: the installer `chown`s it to `root:wheel`, removes group and other write permission, and makes only `bin` and the binaries executable for the service user. The account the provider runs as therefore cannot rewrite the binary that root executes on every start and restart. The state directory is the one thing handed to the service user, because that is where its config and login token live; it is created `0700` and owned by that user.

## Authenticate

The login token has to land in the service user's `~/.urnetwork`. Get an auth code from <https://ur.io> and run the authentication as the service user:

```sh
su -l urnet -c '/usr/local/libexec/urnetwork-provider/bin/urnetwork auth <code>'
```

If you installed as your own account with `sudo`, that account is the service user and you can run `urnet-tools auth <code>` directly. Restart the service so the provider picks up the token:

```sh
sudo service urnetwork restart
```

Auth codes are single-use, so fetch a new one if a code was already submitted.

## Service commands

`urnet-tools start|stop|restart|status` run the `rc.d` service for you, through `sudo` when you are not root. You can also drive it yourself:

```sh
service urnetwork start
service urnetwork stop
service urnetwork restart
service urnetwork status
```

The script does not use `rc.subr`'s own process tracking, which keys off `procname` and `command` and would report "not running" for this service. It manages a pidfile directly:

- **start** launches the provider through `daemon(8)` and returns. It first looks for a running provider: a readable pidfile whose pid is alive **and** is this provider running as the service user, then a `ps` scan of the process table for `<binary> provide`, then — for the moment between `daemon(8)` writing the pid and the child exec'ing the provider — an alive pidfile pid whose argv is still `daemon(8)`'s command line for this service. Only then does it print `urnetwork is already running as pid <pid>; not starting a second copy.` A stale pidfile whose pid was reused by an unrelated process matches none of these, so a real start still happens.
- **stop** sends `SIGTERM` to the pid and polls `kill -0` once a second for up to 30 seconds. If the provider is still alive after that it sends `SIGKILL`, then removes the pidfile. The 30 seconds covers the provider's connection drain.
- **status** (`status_cmd`) prints `urnetwork is running as pid <pid>.` and exits 0, or `urnetwork is not running.` and exits 1.

The running check uses `ps`, not `kill -0`, because `kill -0` returns `EPERM` — indistinguishable from "no such process" — for a process owned by another user. `service urnetwork status` therefore works for any user, while `start` and `stop` still need root, which is why `urnet-tools` runs those through `sudo`.

Boot start is controlled by `rc.conf`:

```sh
sysrc urnetwork_enable=YES    # start at boot
sysrc urnetwork_enable=NO     # do not start at boot
sysrc urnetwork_user          # show the service user
sysrc urnetwork_flags="..."   # extra flags passed to `provider provide`
```

`urnet-tools auto-start on|off` sets `urnetwork_enable` for you, and refuses if the `rc.d` script is not installed.

### Logs

```sh
tail -f /var/log/urnetwork/stdout.log
```

`daemon(8)` is started with `-f -t urnetwork -p /var/run/urnetwork.pid -o /var/log/urnetwork/stdout.log -u <user>`:

- **`-o` with no `-m`** sends both stdout and stderr to the file. `-m 0` would discard the provider's output, which is why the script omits it.
- **`-p`** writes the pid of the provider (the child), not of the `daemon` process, so `stop` and `status` act on the provider itself.
- **`-u`** runs the child as the service user and sets its `HOME`, `USER` and `SHELL`, which is why the state directory lands in that user's home.

The log directory is created root-owned and `0755` on every start, and `stdout.log` is pre-created as a regular file owned by the service user. A symlink at that path stops the start with `Refusing to start: ... is a symlink (privilege escalation risk).`, because `daemon(8)` runs as root and would otherwise write through a link the service user planted.

## Updates and auto-update

```sh
urnet-tools update
```

Update re-runs the install for the latest release (or `urnet-tools update <tag>`), keeps your `rc.conf` choices and shell profile, and restarts the service only if it was running. The installer's update is a plain service restart; HotSwap is a systemd feature.

Turn on a schedule:

```sh
urnet-tools auto-update weekly
```

The interval is `daily`, `weekly` or `monthly`, and `off` removes it. On FreeBSD it is a line in the **invoking user's crontab**, not a systemd timer, and the times are fixed:

| Interval | Cron spec |
|---|---|
| `daily` | `17 3 * * *` (every day, 03:17) |
| `weekly` | `17 3 * * 0` (Sundays, 03:17) |
| `monthly` | `17 3 1 * *` (the 1st, 03:17) |

The line runs `urnet-tools update -f` and appends its output to `~/.urnetwork/auto-update.log` in that user's home. It ends in the marker comment `# urnet-tools auto-update urnetwork`, which is how a later change replaces or removes only its own line and leaves the rest of the crontab alone. Changing the interval never leaves two schedules.

Two things differ from a systemd timer:

- **No catch-up.** `cron` does not run a missed job. A box that was off at 03:17 waits for the next scheduled time.
- **Restarting needs privilege.** The update restarts the service through `sudo service` unless the crontab belongs to root. For unattended updates, schedule it from root's crontab (`sudo urnet-tools auto-update weekly`), or allow the user passwordless `sudo` for `service`, since cron has no terminal to ask for a password.

## Sysctl tuning (required for high connection counts)

Run the tuner as root:

```sh
sudo urnet-tools optimize
```

It sets these keys, in this order:

| Key | Target | Why |
|---|---|---|
| `kern.ipc.maxsockbuf` | `16777216` | Socket buffer ceiling. Must be raised first. |
| `net.inet.tcp.recvspace` | `4194304` | Default TCP receive buffer. |
| `net.inet.tcp.sendspace` | `4194304` | Default TCP send buffer. |
| `kern.maxfiles` | `200000` | System-wide descriptors; one socket per proxied connection. |
| `kern.maxfilesperproc` | `100000` | Per-process descriptors. |

> [!IMPORTANT]
> **Raise `kern.ipc.maxsockbuf` first.** Creating a TCP socket reserves the default send and receive space, and the kernel refuses a reservation above about 0.889 of `kern.ipc.maxsockbuf` (the cluster-to-mbuf ratio, 2048 / (256 + 2048)). Set the TCP buffers to 4 MiB while `maxsockbuf` is still at its default of about 2 MiB, and every new TCP socket fails with `ENOBUFS`. Size `maxsockbuf` to at least about 1.15 times the largest TCP buffer you set; 16 MiB covers the 4 MiB defaults with room to spare. Persisted, this failure survives a reboot.

If you tune by hand, apply them in the same order:

```sh
sysctl kern.ipc.maxsockbuf=16777216
sysctl net.inet.tcp.recvspace=4194304
sysctl net.inet.tcp.sendspace=4194304
sysctl kern.maxfiles=200000
sysctl kern.maxfilesperproc=100000
```

Behavior of `urnet-tools optimize`:

- **Never lowers a value.** Each key is applied as the larger of the current value and the target, so a site that already runs `kern.maxfiles=500000` keeps it.
- **All or nothing.** It reads every key first and aborts before changing anything if one cannot be read. If a live write or the file write fails, it rolls the live values and `/etc/sysctl.conf` back to what they were.
- **Persists in `/etc/sysctl.conf`.** Existing assignments to these keys are replaced in place; new ones go in a block between `# --- urnet-tools optimize (managed block) ---` and `# --- end urnet-tools optimize ---`. The file is rewritten through a temporary file and a rename.

To persist by hand, put `key=value` lines in `/etc/sysctl.conf`:

```sh
cat >> /etc/sysctl.conf <<'EOF'
kern.ipc.maxsockbuf=16777216
net.inet.tcp.recvspace=4194304
net.inet.tcp.sendspace=4194304
kern.maxfiles=200000
kern.maxfilesperproc=100000
EOF
```

> [!WARNING]
> **Never persist a sysctl with `sysrc`.** `sysrc` edits `/etc/rc.conf`, whose entries are shell variable assignments, and a dotted MIB such as `net.inet.tcp.recvspace` is not a valid shell variable name. The line is written, nothing consumes it, and the setting silently reverts at the next boot. `/etc/sysctl.conf` is the file `/etc/rc.d/sysctl` applies at boot.

`optimize` does not set a conntrack-style limit: FreeBSD has no `nf_conntrack`, and `pf` table sizes are set per ruleset, not with a global sysctl.

## Platform notes

- **No `jq` or `python3` in the base system.** The installer falls back to `awk` for the release metadata, so this does not stop it. `pkg install jq` is optional.
- **User database fields differ.** The installer reads home and shell with `getent passwd` and falls back to `pw usershow`, whose fields are numbered differently (home is field 9 and shell field 10, against 6 and 7 for `getent`). Use whichever your tooling expects.
- **Swap comes from `swapinfo -k`.** The provider's memory-pressure checks read swap usage by running `swapinfo -k`, because FreeBSD does not expose a swap-used sysctl.
- **ZFS ARC understates available memory.** The host's available memory is estimated from the free, inactive, cache and laundry page counters (`vm.stats.vm.v_*_count`). Memory held by the ZFS ARC is wired and is not counted, so on a ZFS host `top` can show plenty of reclaimable memory while the provider sees less. Cap the ARC with `vfs.zfs.arc_max` in `/boot/loader.conf` if memory headroom matters on a small box.
- **Jails.** Provider discovery uses `procstat(1)` and makes no jail distinction; a provider in a jail is not specially recognized.
- **`daemon(8)` and the pidfile.** The pidfile holds the provider's pid, so `kill -0 $(cat /var/run/urnetwork.pid)` is a valid liveness check from a root shell.

## Release assets

Each release publishes, for both `amd64` and `arm64`:

| Asset | Contents |
|---|---|
| `urnetwork-provider-<tag>-freebsd-<arch>.tar.gz` | The flat per-platform tarball the installer fetches: exactly `provider` and `urnet-tools` at the top level. |
| `urnet-tools-freebsd-<arch>` | The Go `urnet-tools` binary as a loose asset, verified by SHA-256 at install. |
| `urnetwork-provider-<tag>.tar.gz` | The universal tarball, carrying every platform. The FreeBSD provider is at `freebsd/<arch>/provider` inside it. The installer does not use this one. |

If the installer reports `FreeBSD/<arch> binary not found in release tarball`, the release it fetched has no FreeBSD build; install a newer tag.

## Uninstall

There is no hosted uninstall script for FreeBSD. As the service user and root:

```sh
sudo service urnetwork stop
sudo sysrc -x urnetwork_enable urnetwork_user
sudo rm -f /usr/local/etc/rc.d/urnetwork
urnet-tools auto-update off
sudo rm -rf /usr/local/libexec/urnetwork-provider
sudo rm -rf /var/log/urnetwork
```

`~/.urnetwork` holds the login token and proxy state; delete it too only if you do not intend to reinstall.
