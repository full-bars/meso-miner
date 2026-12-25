# 📦 Installation Guide

This guide covers the Linux installer, user-level systemd service, post-install commands, and host optimization tools.

## 🚀 Quick Start

The provider is designed to run as a **non-privileged user service** for maximum security and reliability.

The Linux installer adds `RestartForceExitStatus=SIGPIPE` to its systemd unit. This lets systemd restart the provider after a SIGPIPE death even though it normally treats that signal as a clean exit. `urnet-tools update` also reconciles existing systemd units with a managed drop-in when needed. It reloads systemd and checks the effective settings; it warns when an operator override prevents protection. This reconciliation does not restart the provider. Systemd start rate limits still apply.

> [!IMPORTANT]
> Recommended: run this command as your normal non-root user. If run as root, the installer will guide you through creating a dedicated service user named `urnet`. Without a terminal, a root install installs the tools only.

Install:

```bash
curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_Linux.sh | sh
```

Uninstall:

```bash
curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Uninstall_Linux.sh | sh
```

### 🧰 What the installer needs on the host

All five OS installers create a private temporary work directory (honoring `TMPDIR` on Unix and `TEMP` on Windows), check free space against the measured release size (with a 1 GiB advisory threshold), and extract only the host's `provider` binary (plus `urnet-tools` when present) instead of unpacking other platforms from the archive. The temporary work directory is removed on exit.

The macOS and Windows installers compare the provider archive with the release SHA-256 digest before they unpack it. A wrong digest stops the install. A release without a digest gives a warning.

| Platform | Needs | Missing tools |
|---|---|---|
| Linux (systemd or OpenRC) | a downloader (`curl` or `wget`) and a JSON parser (`jq` or `python3`) | installed through the host package manager: `apt`, `dnf`, `yum`, `zypper`, `pacman` or `apk`, with `sudo` when you are not root. Amazon Linux 2 has no `dnf`, so `yum` is used there |
| FreeBSD | `fetch`, and root or `sudo` to run the installer | the installer installs nothing for you. It needs no JSON reader: the base system has neither `jq` nor `python3`, and the installer reads the release digests with `awk` when neither is installed. `sudo` is not in the base system, so either `pkg install -y sudo` or run the installer from a root shell (`su -`) |

To keep the Linux installer from touching packages at all:

```bash
curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_Linux.sh | URNET_NO_AUTOINSTALL=1 sh
```

With that set the installer installs nothing: it reports the missing piece ("not installing a downloader" or "not installing a JSON parser"), stops, and leaves the install to you once the tool is there. FreeBSD never installs packages, so the variable has no effect there.

### 🔑 Post-Install Authentication

After installation, source your terminal profile so the new commands are available in the terminal you installed from (new terminals, `ssh host urnet-tools ...`, cron and root find them without this step: the installer links `urnet-tools`, `urnetwork` and `provider` (unless a real `provider` file already exists) into `~/.local/bin` and `/usr/local/bin` and writes the PATH block to `~/.bashrc`, `~/.profile` and `~/.zshenv`), and authenticate the provider. All five OS installers expose `provider` on PATH alongside `urnetwork` so `provider <subcmd>` works after install without renaming the binary. Then you can load your proxy list:

```bash
source ~/.bashrc
urnetwork auth
urnet-tools proxy add ~/proxies.txt   # optional: skip this if you have no proxies
urnet-tools start
urnet-tools status
```

A new install turns on the systemd service but does not start it, so run `urnet-tools start` once. `proxy add` needs no `proxy refresh` after it: the provider reads the list when it starts, and a running provider loads new proxies within seconds.

> [!TIP]
> **Path Formatting**
> You can use either `~/proxies.txt` or `/home/you/proxies.txt`. Both syntaxes work.

> Full proxy-loading walkthrough (including Windows): [Adding Proxies](https://github.com/full-bars/meso-miner/wiki/Adding-Proxies).

## 🧭 Install on each platform

This fork publishes no hosted `install.sh` dispatcher, so nothing detects the platform for you: each platform has its own script, and the commands below fetch it from `main`. Pick the one that matches the host.

- **Linux with systemd** — `curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_Linux.sh | sh`. Installs a systemd user unit; see the sections above.
- **Linux with OpenRC (Alpine and friends)** — the same Linux installer, run from a root shell. It uses `rc-service` and `supervise-daemon` instead of `systemctl`. See the [Alpine Linux (OpenRC) guide](https://github.com/full-bars/meso-miner/wiki/OpenRC).
- **macOS** — `curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_Mac.sh | sh -s -- install`. `launchd` instead of systemd; see [macOS Installation](#-macos-installation).
- **FreeBSD** — download the script with the base system's `fetch`, then run it from a root shell (`su -`), where no `sudo` is needed: `fetch -qo urnet-install.sh https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_FreeBSD.sh && env SERVICE_USER_OVERRIDE=urnet sh urnet-install.sh install`. The installer refuses to run the service as root and never creates the account, so that name must already exist. As a normal user, install `sudo` first (`pkg install -y sudo`) and prefix the second command with it. On standard FreeBSD 13/14 `fetch(1)` is in the base system, so nothing has to be installed first; curl and wget are optional. See the [FreeBSD guide](https://github.com/full-bars/meso-miner/wiki/FreeBSD).
- **Windows** — `irm https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_Win32.ps1 | iex` in PowerShell, no admin required; see [Windows Installation](#-windows-installation).

## 🍎 macOS Installation

The macOS installer is the equivalent of the Linux installer but uses `launchd` instead of `systemd`:

```bash
curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_Mac.sh | sh -s -- install
```

Uninstall (manual — macOS uninstall script not yet available):

```bash
# Remove binary and service files
rm -rf ~/.local/share/urnetwork-provider
launchctl unload ~/Library/LaunchAgents/com.urnetwork.provider.plist 2>/dev/null
rm -f ~/Library/LaunchAgents/com.urnetwork.provider.plist
# Remove identity and proxy data (⚠️ deletes all JWTs and proxy state)
rm -rf ~/.urnetwork
# Remove PATH additions from ~/.bashrc / ~/.zshrc
```

### What gets installed

| Component | Location |
|-----------|----------|
| Provider binary | `~/.local/share/urnetwork-provider/bin/urnetwork` |
| Provider command alias | `~/.local/share/urnetwork-provider/bin/provider` (relative symlink to `urnetwork`, unless a real `provider` file already exists) |
| launchd plist | `~/Library/LaunchAgents/com.urnetwork.provider.plist` |
| Logs | `~/Library/Logs/com.urnetwork.provider/stdout.log` + `stderr.log` |
| State directory | `~/.urnetwork/` (same as Linux) |

### Post-install commands

Most `urnet-tools` commands work the same as on Linux. See the note below for `eco`, `ramlogs` and `optimize`:

```bash
# Start/stop
urnet-tools start
urnet-tools stop
urnet-tools restart
urnet-tools status

# Hot-restart toggle
urnet-tools set hot-restart on
urnet-tools set hot-restart off

# Session save/load
urnet-tools session save backup.urnsession
urnet-tools session load backup.urnsession

# Auth and proxy (the installer already started the service, so restart it after your first login)
urnetwork auth
urnet-tools proxy add ~/proxies.txt
urnet-tools restart
urnet-tools summary
```

> [!NOTE]
> `optimize` applies the macOS (BSD) kernel settings with `sysctl`. It sets the socket buffers, the file limits, the ephemeral port range and TIME_WAIT recycling. It needs root or `sudo`. The settings apply at once and do not survive a reboot. `eco` and `ramlogs` are not supported on macOS.

## 🔐 User-Level Systemd Service
Unlike traditional services that run as root, this build defaults to a **systemd user unit**.

- **Security:** the provider binary does not need root privileges.
- **Isolation:** configuration and JWT tokens are stored in the user's home directory.
- **Linger:** the installer tries to enable lingering for the systemd user service owner. The final summary checks again and gives the command if lingering is off. Assisted root setup checks the dedicated service user. The installer asks before using sudo. For non-interactive installs, set `URNET_INSTALL_LINGER=sudo` to permit `sudo -n loginctl enable-linger USER` without a password prompt. `urnet-tools auto-start on` refuses to enable a user unit when lingering is off.
- **Root guard:** if installed as root, the script can create a restricted `urnet` user and add it to the appropriate admin group.

### System service on TCP 443 (`--system`)
A user service may not listen on ports below 1024, and the extender needs TCP 443. On a systemd host, add `--system` to the installer to run the provider from a system unit instead:

```sh
curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_Linux.sh | sh -s -- install --system
```

- **Offered at install time:** when this user cannot bind TCP 443 and the installer is on a terminal, its port 443 question offers this system service instead of `sudo setcap`. A low `net.ipv4.ip_unprivileged_port_start` threshold of 443 or lower means the user can already bind TCP 443, so the question is not asked. Saying no keeps the provider as it is. A host where `--system` cannot work (OpenRC, no systemd init, no sudo or a container without systemd) keeps the `sudo setcap` question. A non-interactive or `-y` run never asks or uses sudo and prints the `--system` command instead.
- **Older `urnet-tools`:** the installer checks that the `urnet-tools` it installed can control the system service without sudo. A release that cannot gets no system service: `--system` installs the usual user service and says so, and the port 443 question keeps `sudo setcap`. Run `--system` again after the next release.
- **A unit that is not ours:** if `/etc/systemd/system` already holds a `urnetwork` unit that this installer did not write for you (a hand-written one, or another user's system service), it stays as it is and `--system` stops.
- **If setup fails:** the installer removes what it added and your user service stays in place. It is removed only after the system service is active (the installer waits up to 2 minutes, and prints a line before waiting). The same rollback runs on Ctrl-C: the system service is stopped and disabled, and your user service is enabled and started again if it was running, so the provider also runs after a reboot. If the terminal drops and sudo can no longer ask for the password, the installer writes the uninstall request instead, which the installed root path unit runs without sudo; if system units still remain, the user service is not enabled next to the enabled system service. A failed `--system` setup warns, finishes the rest of the install, and then exits with an error.
- **A failed restart:** the installer reads the service state and main pid together and requires a real pid, so a failed restart is reported as a failure. A restart request clears a failed start state first.
- **User and privilege:** the unit runs the provider as you, not as root. It grants only `CAP_NET_BIND_SERVICE` (`AmbientCapabilities`, `CapabilityBoundingSet` and `NoNewPrivileges`). systemd grants it at every start, so updates that replace the binary keep it.
- **Sudo:** the installer uses `sudo` during the install to write the units in `/etc/systemd/system`. Depending on your sudo settings it asks for the password once or more. Root needs none.
- **One service:** the installer stops and removes your user `urnetwork.service`, so two providers never run for one identity.
- **Drop-in settings do not move:** files in `~/.config/systemd/user/urnetwork.service.d/` and edits in the old user unit do not apply to the system service. The installer lists the drop-ins it finds. To keep one, for example a custom `URNETWORK_STATE_DIR`, copy it to `/etc/systemd/system/urnetwork.service.d/`, then run `sudo systemctl daemon-reload` and `sudo systemctl restart urnetwork.service`.
- **No sudo after the install:** `urnet-tools start`, `stop`, `restart`, `auto-start`, `update` and `uninstall` work as your user. You may not control a system service yourself, so the installer adds one root path unit for each action (`urnetwork-start.path` and so on). Each watches one file in `/var/lib/urnetwork-requests` and runs one fixed command for `urnetwork.service`, at most once a second. The files are yours, in a directory only root can change. Root never reads them. An empty file runs nothing, and `urnet-tools` empties a file once its command is done.
- **What this allows:** any program running as your user can start, stop, restart, enable, disable or remove this one service. It gets no other root action.
- **Updates:** the update timer stays your user timer and runs `urnet-tools update -y` as you. The installer turns on lingering so the timer also runs when you are logged out.
- **Logs:** `urnet-tools logs` reads your own service from the journal. If your host keeps no journal on disk, add your user to the `systemd-journal` group.
- **Older installs:** if `urnet-tools` says the service was installed before a command worked without sudo, run the install command above once more.
- **Uninstall:** `urnet-tools uninstall` also removes the system units. If you run it as root, remove them yourself with `systemctl disable --now urnetwork.service 'urnetwork-*.path'`, `rm -rf /etc/systemd/system/urnetwork* /var/lib/urnetwork-requests` and `systemctl daemon-reload`. Uninstall leaves lingering on, because other services of yours may use it. To turn it off: `sudo loginctl disable-linger $(id -un)`.
- **Going back to the user service:** a plain install over an existing system service keeps the system unit. Uninstall first, then install without `--system`.
- **Needs systemd as init.** OpenRC and hosts without systemd refuse `--system`.

## 🛠️ Post-Install Commands

The installation includes the `urnet-tools` suite for management. Since v3.23.0-fix.27.0 (inherited from the 3.23-fix line) this is the **provider-aware Go binary** — on multi-provider machines, pass a target (`--unit` / `--user` / `--network` / `--network-id` / `--state-dir`) or the tool refuses. See [urnet-tools-go.md](https://github.com/full-bars/meso-miner/wiki/urnet-tools-go).

| Command | Description |
| :--- | :--- |
| `urnet-tools status` | Check service health and uptime. |
| `urnet-tools logs` (or `urlogs` on Linux) | Stream logs, automatically detecting RAM vs disk logging. |
| `urnet-tools auto on` | Enable Smart Auto. Recommended for most hosts. |
| `urnet-tools optimize` | Full host optimization for many-proxy deployments and high-volume traffic. Add `-f` to skip prompts. |
| `urnet-tools turbo v4` | Enable Turbo V4 mode. |
| `urnet-tools turbo v8` | Enable Turbo V8 mode. |
| `urnet-tools eco on/off` | Toggle Eco mode. |
| `urnet-tools ramlogs on/off` | Toggle RAM-disk logging independently. |
| `urnet-tools update` | Upgrade to the latest version (prompts before restarting the provider). |
| `urnet-tools update -f` | Non-interactive upgrade: stop, update, and restart the provider with no prompts. Use in scripts/automation. |

When a newer `urnet-tools` is available, `urnet-tools update` installs it and reruns it before it updates the provider. If that fails, the current tool continues. Updates from a release before this one keep the older order.

On Linux, the installer's restart confirmation reads the terminal even when the script is piped. Without a terminal, the installer does not restart the provider; it says to pass `-y` to approve the restart. OpenRC tree preparation must succeed before the service is installed. If a systemd restart fails, the installer attempts to restore the previous unit and binary.

A binary that a package manager installed (apt, dnf, Homebrew, winget or Chocolatey) is never replaced by `urnet-tools update` or `urnet-tools self-update`. The package marks it with a `managed-by` file in `<prefix>/share/urnetwork-provider/`, whose first line is the update command, and `update` prints that command instead. Winget's portable installs are found by their package folder. An unattended run (the update timer, `-f`) prints the command and exits with success. A run at a terminal exits with an error so you see it.

Two minutes after start and every six hours, the provider reads the release feed and writes a warning to its log when it runs an older release than the latest and nothing has installed it. Outside a container the warning waits until the release is more than eight days old, so the weekly update timer has time to run. It names `urnet-tools update`, or the package manager's command. Set `URNETWORK_NO_RELEASE_CHECK=1` to stop the provider from reading the feed.

## 🪟 Windows Installation

Install via PowerShell (no admin required):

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
- `Trojan:Win32/Bearfoos.A!ml`: a behavioural label for scheduled-task activity. The installer registers Task Scheduler tasks — a weekly update task (on `latest` installs) and, if you accept auto-start, a logon task so the provider starts at login — and a behavioural model cannot tell that apart from persistence malware.

</details>

Uninstall via PowerShell (no admin required):

```powershell
irm https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Uninstall_Win32.ps1 | iex
```

### What gets installed

| Component | Location |
|-----------|----------|
| Provider binary | `%LOCALAPPDATA%\urnetwork\provider\urnetwork.exe` |
| Provider command shim | `%LOCALAPPDATA%\urnetwork\provider\provider.cmd` (runs `urnetwork.exe`, unless a foreign `provider.exe` or `provider.cmd` already exists) |
| Management tool | `urnet-tools` (Go binary, v3.23.0-fix.27.0+) |
| State directory | `%USERPROFILE%\.urnetwork\` |
| Startup (optional) | Task Scheduler logon task `urnetwork-autostart` |
| PATH | User PATH updated to include `%LOCALAPPDATA%\urnetwork\provider\` |

### Post-install commands

```powershell
# Authenticate
urnetwork auth

# Start in foreground
urnetwork provide

# Start in background
urnet-tools start

# Manage proxies
urnet-tools proxy add "$env:USERPROFILE\Downloads\proxies.txt"
urnet-tools summary

# View logs
urnet-tools logs

# Hot-restart toggle
urnet-tools set hot-restart on
urnet-tools set hot-restart off

# Session save/load
urnet-tools session save C:\Users\You\backup.urnsession
urnet-tools session load C:\Users\You\backup.urnsession

# Update
urnet-tools update
```

> See [Adding Proxies](https://github.com/full-bars/meso-miner/wiki/Adding-Proxies) for per-OS proxy-loading instructions and the Windows `.txt.txt` extension trap.

### `urnet-tools` on Windows

`urnet-tools` runs natively on Windows. It needs no `tail`, no `sudo` and no WSL: the log views use a built-in follower that survives log rotation, `urnet-tools start` creates `%USERPROFILE%\.urnetwork` before it launches the provider, and the commands that would need `sudo` on Linux are skipped. Rotating, clearing or updating a log no longer fails with "being used by another process", because the follower opens it with delete sharing.

### 📦 Release archives

The [GitHub release page](https://github.com/full-bars/meso-miner/releases) also offers provider archives and standalone `urnet-tools` binaries for Windows. The PowerShell installer above downloads the release assets; it is not an offline installer.

## 📊 System Auditor & Host Optimization

When the provider starts, it logs a **System Auditor** report that checks kernel limits and disk I/O performance:

```text
[audit] Conntrack Max: 262144 (Suboptimal! Target: 2097152)
[audit] Hint: Container detected suboptimal host limits. Run 'urnet-tools optimize' on the HOST to fix.
```

> [!WARNING]
> The provider cannot modify host-level kernel settings from inside a container. Run `urnet-tools optimize` on the host machine when deploying many proxies, or whenever you see `Suboptimal!` warnings.

For Docker-only users who do not want the systemd provider service, run the installer on the host to install the tools:

```bash
curl -fSsL https://raw.githubusercontent.com/full-bars/meso-miner/refs/heads/main/scripts/Provider_Install_Linux.sh | sh
```

Then optimize the host:

```bash
urnet-tools optimize -f
```

`optimize` re-executes itself under `sudo` with its own resolved binary path when it needs root, so you don't have to type `sudo /path/to/urnet-tools` (and it does NOT work as bare `sudo urnet-tools` — the binary lives on a per-user path, not root's PATH).

The `-f` flag skips interactive prompts. This applies:

- Conntrack max: `262144` -> `2097152`
- Conntrack timeout: `432000s` -> `5400s`
- TCP established timeout: 5 days -> 1 hour
- BBR congestion control and Fair Queuing
- Auto-install of `zram` and `conntrack-tools`
- Boot persistence for kernel modules

After optimization, your Docker container should restart and report:

```text
[audit] Conntrack Max: 2097152 (Optimal!)
```

> [!NOTE]
> If you only run Docker and do not want the systemd provider service, run the installer as root on a systemd host and choose option 3 (continue as root, install tools only). Without a terminal, a root install installs the tools and skips the service by itself. Look for the line `continuing with tools only` in the installer output.
