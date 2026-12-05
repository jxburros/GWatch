<img src="../web/agent-logo.png" alt="" width="72" align="right">

# Hardware health

GWatch watches whether things on your network answer. Hardware health answers
the next question: *is the machine itself in trouble?* A server that still
answers a ping while its disk is three hours from full is up, and it is also
about to ruin your evening.

Three kinds of machine can be read, and they differ in who connects to whom.

| Source | Who connects | What GWatch needs on that machine |
| --- | --- | --- |
| **This computer** | nobody | nothing — it is already reading itself |
| **A registered machine** | the machine → GWatch | `gwatch-agent`, and a token |
| **A metrics endpoint** | GWatch → the machine | `gwatch-agent serve`, a token, and an open port |

The middle row is the one to use unless you have a reason not to, and the rest
of this document explains why.

## This computer

Nothing to install. GWatch can read the machine it runs on by itself.

A machine is not a separate kind of thing in GWatch: it is a node with a
hardware check, and what the check measures is recorded like what any other
check measures — one result per run, in the same place, with the same charts,
retention and backups as a ping or a website. That is why there is no hardware
section in the sidebar or in Settings: the machines of your network are in
**Nodes**, with everything else you watch.

So there is a history of this computer once something is watching it. Add a
check: **Nodes › Add node**, pick the **This computer** template, or add a
**Hardware health** check to any node you already have. The thresholds it
starts with are 90% processor, 90/97% memory, 85/95% disk and 50% swap; change
them to whatever "wrong" means for this machine. (GWatch keeps this computer's
newest reading in memory so that a check always has something fresh to judge,
but nothing is stored until a check records it. Machines whose readings no check
watches have only that newest reading.)

How long the results are kept is **Settings › Retention › Keep hardware check
results for** (90 days by default). A hardware result is a whole snapshot of the
machine, so it has a retention of its own; every other check follows the
setting for individual results.

## Another machine, with the agent

`gwatch-agent` is a single file with no dependencies. It reads the machine it
runs on and posts the reading to GWatch every minute.

1. In GWatch: **Nodes › Add node › A machine with the GWatch agent**. Give it a
   name, and untick any kind of reading you do not want (everything is on to
   begin with, and it can be changed later). GWatch creates the node the machine
   will be watched as, carrying a hardware check that is completed and switched
   on the moment the machine actually pairs, and shows an eight-character
   **pairing code** with the command to run.
2. Get the agent onto the machine you want to watch (see
   [Getting the agent](#getting-the-agent) just below) and pair it. GWatch shows
   a `gwatch-agent pair …` command with its own address and the code filled in;
   to pair *and* install the background service in one go, run the same thing
   with `install` in place of `pair`:

   ```
   gwatch-agent install --server http://gwatch.lan:7230 --code XXXX-XXXX
   ```

   Run it with `sudo` on Linux and macOS, and from an Administrator prompt on
   Windows. The agent swaps the code for its own token, installs itself as a
   background service and starts reporting. The dialog in GWatch tells you when
   the machine has paired and again when its first reading has arrived.
3. Its readings appear on its node within a minute, and the hardware check
   there starts alerting on the thresholds it was created with. Change them to
   whatever "wrong" means for that machine.

Everything about a machine's agent — the token, what it collects, whether it is
up to date — is on its node, in the **GWatch agent** card (administrators only).

**The address.** `--server` is the address the *other machine* reaches GWatch
at, so GWatch must be open to your network (**Settings › Network access › Allow
access from other devices on my network**). GWatch itself serves plain HTTP, so
on an ordinary install the address starts with `http://`, as in every example
on this page. Write `https://` only if you have put GWatch behind a reverse
proxy with TLS ([`REMOTE-ACCESS.md`](REMOTE-ACCESS.md)), which is what you want
for an agent that is not on your own network.

### Getting the agent

The agent has its own releases, separate from GWatch's and with their own
version numbers. On the [releases page](https://github.com/jxburros/GWatch/releases),
find the newest release whose name starts with `agent-v` (the one at the top of
the page may be GWatch's own) and look under **Assets**:

| Machine | Take | Then |
| --- | --- | --- |
| Windows | `gwatch-agent-setup-<version>.exe` | Run it; it asks for the address and the code. [`INSTALL.md`](INSTALL.md#installing-the-agent-on-other-machines) walks through it |
| Linux, macOS | `install-agent.sh` | `sudo sh install-agent.sh --server … --code …`, which downloads, verifies and installs the right binary ([`INSTALL-LINUX.md`](INSTALL-LINUX.md#agent-on-linux-or-macos)) |
| Any, by hand | `gwatch-agent-<os>-<arch>` (`.exe` on Windows) | Make it executable and run the `install` command above |
| Managed by a package manager | the `.deb` or `.rpm`, Homebrew, winget or the container image | [Installing from a package manager](#installing-from-a-package-manager) |

Before installing anything, `gwatch-agent print` shows exactly what would be
sent, and contacts nothing. `gwatch-agent once` sends a single reading and
exits, which is the quickest way to prove the settings work.

`gwatch-agent pair --server … --code …` on its own (without `install`) keeps
the token *and* the server address on the machine, so afterwards
`gwatch-agent run` needs no arguments at all. That is how the packages below
run it. (For a rollout you are scripting, `POST /api/agents` registers a machine
with a token instead of a code — see [`API.md`](API.md#hardware-health).)

### The agent's configuration file

Everything about how a machine talks to GWatch is in one plain-text file,
`agent.json`, that you can open and edit:

| Where | Path |
| --- | --- |
| Windows | `%ProgramData%\GWatch\agent.json` |
| Linux, macOS | `~/.local/share/gwatch/agent.json` (`$XDG_DATA_HOME/gwatch/agent.json`) |
| `.deb`, `.rpm` and the container | `/var/lib/gwatch-agent/agent.json` |

`--config` or `GWATCH_AGENT_CONFIG` points the agent at another file, and
`GWATCH_AGENT_TOKEN_FILE` moves the directory it defaults to.
`gwatch-agent config path` prints it. It is created when the machine is paired
or the service installed, with every setting in it so you can see what there is
to change:

```json
{
  "server": "http://gwatch.lan:7230",
  "token": "gwa_…",
  "name": "Living room NAS",
  "interval": "1m",
  "checkIn": "15m",
  "buffer": "6h",
  "autoUpdate": true,
  "insecure": false,
  "collect": {},
  "collector": false
}
```

| Setting | Meaning |
| --- | --- |
| `server` | The address of your GWatch, with the port: `http://…` unless GWatch is behind an HTTPS reverse proxy. |
| `token` | This machine's credential. It must match the one GWatch shows on the node. |
| `name` | What the machine calls itself in GWatch. Empty uses the computer's own name. |
| `interval` | How often a reading is sent (at least `10s`). |
| `checkIn` | How often the agent asks GWatch for its settings (see below). `1m` to `24h`. |
| `buffer` | How long readings are held while GWatch cannot be reached, then sent oldest first and filed at the time they were taken. They are kept in `agent-queue.jsonl` beside this file so a restart does not lose them, bounded by this, 4,000 readings and about 8 MB (oldest dropped first). `0s` keeps nothing; at most `48h`. See [When GWatch is unreachable](#when-gwatch-is-unreachable). |
| `autoUpdate` | Whether the agent installs new signed releases by itself. |
| `insecure`, `certPin` | Accept a self-signed certificate, or pin the server's public key. These are about the server named above, and are dropped if the agent is pointed at a different one for a run. |
| `collect` | The machine's own limit on what it will report (below). |
| `collector` | Whether this machine may run network checks for GWatch as a [remote collector](COLLECTORS.md) — ping, TCP, HTTP, DNS and SNMP checks of the nodes pointed at it. `false` unless you change it; it takes effect only if GWatch has also turned collecting on for this agent. `GWATCH_AGENT_COLLECTOR` overrides it. |
| `listen`, `repo`, `hostRoot` | Not written unless needed: serve mode's address, the repository updates are taken from, and the container host mount. Rarely needed. |

Change a value, then restart the agent (`gwatch-agent restart`, or restart the
machine) and it applies. Durations are written like `"90s"`, `"15m"`, `"6h"`.

The agent keeps a copy of the file beside it, `agent.json.bak`, and brings it
up to date each time it starts. If the machine loses power while the file is
being written and it comes back empty or cut off, the agent runs from the copy,
says so in its log, and writes the file whole again the next time it saves it.
A mistake made editing the file by hand is still reported, not covered over.

**Precedence**, lowest to highest: built-in defaults, this file, environment
variables (`GWATCH_SERVER`, `GWATCH_AGENT_TOKEN`, `GWATCH_AGENT_INTERVAL`,
`GWATCH_AGENT_LISTEN`, `GWATCH_AGENT_CERT_PIN`, `GWATCH_AGENT_REPO`,
`GWATCH_HOST_ROOT`, `GWATCH_AGENT_AUTO_UPDATE` and `GWATCH_AGENT_COLLECTOR`;
`checkIn` and `buffer` have none), command-line flags. Run
`gwatch-agent config show` to see every setting with the layer that decided it —
the answer to "I edited the file and nothing changed" — and
`gwatch-agent config validate` to check the file: a misspelt key is named, a bad
value is explained, and a JSON mistake is reported with its line. An agent
refuses to run on a file it cannot read rather than guess. The file holds the
token, so it is readable only by the account that paired the machine.

The installed service is registered with *no* settings of its own — just `run` —
so changing a setting is an edit and a restart, never a reinstall, and the token
is not left in a service definition any user of the machine can read. (A service
installed by an older agent still carries its settings on its command line, and
those still win over the file; `config show` says so. Run `gwatch-agent
uninstall` then `install` to move onto the file.)

Keep the token in the file, or in `GWATCH_AGENT_TOKEN`, rather than on a command
line. `run` and `serve` keep going, and any user of the machine can read a
running process's command line, so when either is started with `--token` it
moves the token into its own environment, which only its account can read, and
starts itself again without it (same process, same settings) — saying so as it
does. Windows cannot do that; there the agent warns and carries on.

Agents paired by an older version are migrated: the first time one starts it
writes `agent.json` from the old `agent-token` and `agent-settings.json`, which
are left where they were so a rollback still finds them.

### The token

The token is what ties a machine to its node. It is shown on the node
(**Show token**) so you can compare it with the `token` in the machine's
`agent.json`; GWatch keeps a copy sealed with its own key (`gwatch.key`) the same
way it keeps every other secret. An agent registered before that, or restored
from a backup, only has a digest in GWatch and its token cannot be shown until
it is rotated.

**Rotating** a token is on the same card, in two forms that answer two
different worries:

- **Rotate** — GWatch makes a new token and the old one keeps working until the
  new one is first used. The agent collects the new token the next time it asks
  for its settings, writes it into `agent.json` and switches over; its first
  request with the new token retires the old one. Nothing to copy and no gap in
  readings. It only works for an agent whose token lives in `agent.json`: one
  whose token comes from an environment variable or a flag would be given the old
  token back at its next restart, so it leaves the file alone and logs that you
  need to update it where the token comes from. The new token is written to
  `agent.json` before it is first used, so a restart or power cut in between
  leaves the agent holding the token GWatch is waiting for; and if the answer
  carrying it is lost, the next check-in carries it again. The old token stops
  working at one defined moment — the first request made with the new one — and
  not before, so an agent that is offline during the rotation simply picks the
  new token up when it is back. While the rotation waits, the node shows it, and
  **Cancel rotation** drops the new token.
- **Replace now** — for a token that may have leaked. The old token stops
  working at once and nothing is sent to the machine; you put the new token in
  `agent.json` yourself and restart the agent. (The ordinary rotation hands the
  new token to whoever holds the old one, which is exactly what you do not want
  if the old one is in the wrong hands.)

### What an agent collects

A machine has far more to report than anyone wants to read — every bridge,
tunnel and container interface sits beside the one network card that matters.
What leaves a machine is chosen in two places, and the machine's owner always has
the last word:

- **On the machine**, `collect` in `agent.json` (or the control panel) is a
  *limit*: `{ "metrics": ["cpu", "memory", "disk", "net"], "interfaces": ["eth0"], "disks": [], "mounts": ["/", "/data"] }`,
  plus, optionally, the `services`, `processes`, `containers` and `vms` to watch
  (see [Services and programs](#services-and-programs) and
  [Containers and virtual machines](#containers-and-virtual-machines); unlike
  the other lists, an empty one there means none).
  A list that is empty means "no limit". `metrics` are the kinds of reading
  (`cpu`, `load`, `memory`, `swap`, `disk`, `inodes`, `net`, `diskio`, and on
  Linux `temp`, `psi` and `pool`). A limit written before the Linux kinds
  existed does not name them, so a machine with one keeps not sending them
  until they are added.
- **In GWatch**, the **What it collects** section of the node's agent card
  chooses *within* that limit, from checkboxes for the interfaces, disks and
  filesystems the machine says it has. It can narrow what a machine reports and
  never widen it. The choice reaches the agent the next time it asks for its
  settings, and the same choices can be made while adding a machine.

Where both sides name something, only what both allow is sent; where only one
does, that is used; where neither does it is automatic. Automatic means every
kind of reading, every disk and filesystem, and every interface that is not
obviously virtual — bridges, container veth pairs, tunnels, Windows pseudo
adapters and the like are left out until someone ticks them. A reading that is
not collected is not sent, so it disappears from the checks, charts and alerts
built on it. (Filesystem space and inodes travel together: choosing inodes keeps
the whole filesystem entry.)

### Asking GWatch for settings

The agent only ever dials out, and that has not changed. Every so often
(`checkIn`, 15 minutes by default) it also asks GWatch a small, fixed set of
questions and applies the answers itself: which readings you chose, when to ask
again, the newest agent release (a hint only — releases are still fetched and
verified from the release feed), and a replacement token while you are rotating
this one. It sends back an inventory of what it could collect, which is what the
checkboxes are drawn from. GWatch's answer has no field for a URL, a command, a
file or a version to install, so it cannot make the machine do anything it did
not choose to; the full list is in [`API.md`](API.md#asking-for-settings) and the
reasoning in [`AGENT-DECISIONS.md`](development/AGENT-DECISIONS.md#12-an-agent-asks-gwatch-for-a-small-fixed-set-of-things).
The one addition is for a machine you have made a [remote collector](COLLECTORS.md)
on both sides: its answer also lists the network checks to run.

### When GWatch is unreachable

The agent does not throw away the last few hours because the network was down for
them. A reading that cannot be delivered is held (up to `buffer`, six hours by
default) and sent, oldest first, as soon as GWatch answers; GWatch files each one
at the time it was taken, adds it to the history without judging it as current
(so catching up never raises an alert for something already over), and ignores
one it already has. History therefore has a gap no longer than the outage, and
often none.

Held readings are kept in `agent-queue.jsonl` beside `agent.json`, so a restart,
an update or a power cut in the middle of an outage does not lose them. The file
is small and bounded, because the machine being watched must never be filled up
by its own agent: nothing older than `buffer` is kept, at most 4,000 readings and
about 8 MB, and the oldest reading goes first whichever limit is reached. Nothing
is written while GWatch is answering — a reading that goes straight out never
touches the disk — and the file is removed once everything has been delivered.
It is private like `agent.json` (0600, or SYSTEM and administrators on Windows).
With `buffer` set to `0s` nothing is held and no file is kept. When the agent
starts it sends what an earlier run left, after dropping anything that has since
become older than `buffer`.

A reading delivered late is marked as such (`X-GWatch-Held`, see
[`API.md`](API.md#submitting-a-reading)). GWatch refuses a held reading whose
time it cannot believe — more than five minutes ahead of its own clock, or more
than 48 hours old — rather than filing it as current, and the agent drops a
refused reading instead of retrying it. A live reading from a machine whose clock
is wrong is still accepted and filed at the time it arrived.

### The control panel

`gwatch-agent ui` opens a small page in your browser, in GWatch's own style, for
someone who would rather not edit a file: whether the agent is reporting and when
it last spoke to GWatch, every setting above in a form, the collection limit as
checkboxes for the interfaces and drives this machine actually has, the token
(**Show**, to compare it with the node), a test reading, an update check, and
start / stop / restart for the service. The file itself is there too, as an
editor that refuses a file the agent could not run with. It also has:

- **the last error** the agent hit, what it is collecting, the version, whether
  it updates itself (or which package manager does), and where its settings
  and token file is;
- **the recent log** — the last 50 lines. A running agent copies its log to
  `agent.log` beside its settings (owner-only, at most 1 MiB with one older
  file, `agent.log.1`, kept); a service started by an older agent has only the
  journal, which the panel reads instead on Linux. Anything shaped like a token
  is removed, both as the log is written and as it is shown;
- **Update now**, which installs the newest signed release by the same path
  the automatic updater takes (download, verify, test-run, swap) and restarts
  the service onto it. A packaged agent says which command updates it instead,
  and downloads nothing;
- **Pair this machine again** — a server address and a fresh pairing code,
  exchanged for a new token exactly as `gwatch-agent pair` does, with the
  service restarted onto it and a link to the machine in GWatch;
- **Copy diagnostics** — version, platform, service state, the status file's
  figures and last errors, the settings file with the token taken out, and the
  end of the log, as text to paste wherever you are asking for help.

Where to find it: `gwatch-agent ui`; **GWatch Agent control panel** in the
Start menu after the Windows setup program; **GWatch Agent** in the
application menu of a Linux desktop with the `.deb` or `.rpm` installed; and
**Open control panel** on the [notification-area icon](#the-notification-area-icon-windows).

It is not part of the service. The service runs as root or SYSTEM, and a page it
hosted would let any user on the machine change what a root process does. The
panel is a short-lived process that runs as *you*, only on this machine's
loopback address, and closes itself after half an hour of not being used: it can
edit the configuration only if you could edit it yourself, and control the
service only if the operating system lets you. Where the files belong to root
(the Linux packages, the Windows service), it asks for an administrator's
rights the desktop's own way — UAC on Windows, polkit's password dialog
(`pkexec`) on a Linux desktop, the administrator dialog on macOS — and opens
with them; over SSH, or wherever there is no such prompt, run it as `sudo
gwatch-agent ui` or from an Administrator terminal. A service button refused
for want of rights asks the same way, for that one command. The copy that asks
never hands the elevated one the panel's address on a command line: it makes
a private folder, the elevated copy leaves the page that leads to the panel
there, and the browser is opened as you, never as root.

What protects it: it listens on a loopback address and refuses any other host
name in the request, so a web page cannot reach it by rebinding a DNS name; it is
opened with a random code in the address that works once, for a few minutes, and
is traded for a separate cookie and then dropped from the address bar; the code
is never put on a command line (another user of the machine could read it there,
which matters when the panel runs under `sudo`), so the browser is opened on a
small page in a private temporary folder that leads to the panel and is deleted
as soon as it has been used — if your browser cannot open it, use the address
the panel prints instead; anything that changes something needs a header a
page on another origin cannot set and a matching `Origin`; the token is never in
the page until you press **Show**. The service writes a small status file for it
to read, which holds no token and no readings.

### The notification-area icon (Windows)

`gwatch-agent tray` puts the agent's mark by the clock. Its tooltip says whether
the agent is reporting and when it last sent a reading, and the icon turns to a
warning or an error sign when the service is stopped, has gone quiet or cannot
reach GWatch; it looks again every 30 seconds. Click it, or choose **Open
control panel** from its menu, for the panel; **Agent status** shows the detail;
**Quit** removes it.

It is optional and off by default. The setup program's last page has an
unticked **Show the agent in the notification area** box, which runs
`gwatch-agent tray start-at-login`: a value under your own
`HKCU\Software\Microsoft\Windows\CurrentVersion\Run` key, so it starts when you
sign in (`gwatch-agent tray stop-at-login` removes it, and so does
uninstalling). It runs as you, unelevated, holds no settings and listens on
nothing; it reads the service's state from the service manager and the status
file, which the service gives an access list that lets signed-in users read it
(the configuration and the token beside it stay the administrators'). When you
sign in, its console window may flash for a moment before it hides.

**There is no icon on macOS or Linux.** On those platforms `gwatch-agent tray`
says so and points at `gwatch-agent ui`, which does everything the icon would,
and GWatch itself already notices an agent that stops reporting and alerts on
it. (The reasons are in
[`AGENT-DECISIONS.md`](development/AGENT-DECISIONS.md#6-the-agent-gets-a-local-control-panel-not-a-tray-icon).)

### Installing from a package manager

The agent is also packaged for apt/dnf, Homebrew, winget and Docker. A packaged
agent is the same program with one difference: **the package manager keeps it
up to date, and the agent never replaces itself** — `gwatch-agent update` tells
you the package manager's command instead ([why](development/AGENT-DECISIONS.md#10-a-packaged-agent-belongs-to-its-package-manager-it-does-not-update-itself)).
That suits machines you already manage with packages. For a machine nobody logs
into, the downloads under [Getting the agent](#getting-the-agent), which update
themselves, are still the better fit.

> **Availability: check before you rely on a channel.** Not every channel
> below may be live yet. The `.deb` and `.rpm` files are attached to an agent
> release, so they are there if the newest `agent-v…` release lists them under
> **Assets**; the container image is there if `docker pull` finds it. Homebrew
> and winget each need
> something more that the maintainers set up once — the `jxburros/homebrew-tap`
> repository, and a listing in winget's catalogue — and until that exists
> `brew install` and `winget install` find nothing. If a command below says the
> package cannot be found, that is why: use the setup program, the install
> script or the plain binary from [Getting the agent](#getting-the-agent)
> instead.

### Linux packages

A `.deb` and an `.rpm` for amd64, arm64 and armhf (32-bit Raspberry Pi OS)
are attached to each agent release, next to the binaries. They install
`/usr/bin/gwatch-agent`, a `gwatch-agent` systemd unit, and
`/etc/gwatch-agent/agent.env`; the unit is enabled but not started, because
there is nothing to report with yet. Then pair the machine, once:

```
sudo apt install ./gwatch-agent_<version>-1_amd64.deb      # or: sudo dnf install ./gwatch-agent-<version>-1.x86_64.rpm
sudo gwatch-agent pair --server http://gwatch.lan:7230 --code XXXX-XXXX
```

`pair` keeps the token and the server in `/var/lib/gwatch-agent` (root only)
and starts the service; that is the whole setup. To set a machine up from a
script with a token instead of a code, put `GWATCH_SERVER` and
`GWATCH_AGENT_TOKEN` in `/etc/gwatch-agent/agent.env` and
`sudo systemctl restart gwatch-agent`. Manage it with `systemctl` and
`journalctl -u gwatch-agent`; the agent's own `install`, `start`, `stop` and
`status` point there rather than registering a second service.

The service runs as root, heavily sandboxed: it can read the whole machine but
write only its own `/var/lib/gwatch-agent`, and its only capability is the one
for reaching mount points only root can enter. An unpaired agent exits with
status 78, which the unit does not restart.

These are release files, not an apt or dnf repository, so `apt upgrade` does
not know about new ones: to update, install the next release's package the
same way. `sudo apt purge gwatch-agent` also deletes the stored token; a plain
remove keeps it, so reinstalling does not mean pairing again.

### macOS: Homebrew

If the tap exists yet (see Availability above):

```
brew install jxburros/tap/gwatch-agent
gwatch-agent pair --server http://gwatch.lan:7230 --code XXXX-XXXX
brew services start gwatch-agent
```

Pair and start the service as the same user — the token is kept in that
user's `~/.local/share/gwatch`. `brew upgrade gwatch-agent` updates it. The
formula works on Homebrew for Linux too.

### Windows: winget

If the listing exists yet (see Availability above):

```
winget install GWatch.Agent --override "/VERYSILENT /SUPPRESSMSGBOXES /SERVER=http://gwatch.lan:7230 /CODE=XXXX-XXXX"
```

This is the same setup program as the download, run silently with the server
and code it would otherwise ask for (the switches are listed in
[`INSTALL.md`](INSTALL.md#installing-the-agent-on-other-machines)). A plain
`winget install GWatch.Agent` installs the files without pairing; finish from
an Administrator prompt with
`"%ProgramFiles%\GWatch Agent\gwatch-agent.exe" install --server … --code …`.
`winget upgrade GWatch.Agent` updates it and keeps the pairing.

### In a container

`ghcr.io/jxburros/gwatch-agent` watches the **Docker host** it runs on — not
the container, and not the other containers. It needs the host's root mounted
read-only at `/host` and the host's network:

```yaml
services:
  gwatch-agent:
    image: ghcr.io/jxburros/gwatch-agent:latest
    network_mode: host
    volumes:
      - /:/host:ro,rslave
      - gwatch-agent:/var/lib/gwatch-agent
    environment:
      GWATCH_SERVER: http://gwatch.lan:7230
    restart: unless-stopped
volumes:
  gwatch-agent:
```

Pair once, then start it:

```
docker compose run --rm gwatch-agent pair --code XXXX-XXXX
docker compose up -d
```

(or set `GWATCH_AGENT_TOKEN` in `environment` instead of pairing). With `/host`
mounted, the agent reads the host's mount table, filesystems, name and
distribution through it; the processor, memory and disk counters are the
host's anyway, and `network_mode: host` makes the interfaces the host's too.
Without the mount it refuses to start rather than report the container as
though it were the host. `rslave` lets filesystems mounted after the container
started show up; drop it if Docker refuses it on your host. No `--privileged`
or `--pid=host` is needed.

It runs as an unprivileged user. A filesystem mounted under a directory only
root can enter cannot be measured that way and shows as a warning on the
reading; add `user: "0"` if that one matters. It is updated by pulling a newer
image, never by itself. Why this works, and what it cannot see, is
[`AGENT-DECISIONS.md`](development/AGENT-DECISIONS.md#11-the-container-image-watches-the-docker-host-through-the-hosts-own-root).

### What this does and does not give GWatch

The agent connects outwards and hangs up. Specifically:

- **GWatch never connects to the machine.** It has no address for it beyond
  whatever the reading arrived from, no credential for it, and no way to ask it
  for anything. Nothing needs to be opened on that machine or forwarded to it.
- **The token can do exactly one thing**: submit that one machine's readings.
  It is not an API key — it cannot read your nodes, your settings, or any other
  machine's readings, and every other route in GWatch refuses it.
- **A reading is filed under the machine that sent it**, whatever the payload
  claims. A token cannot write another machine's history.
- **A remote collector is opt-in on the machine.** Unless `agent.json` says
  `"collector": true`, nothing GWatch says makes the agent run a check; with it,
  the agent runs only built-in network checks (never a script), and is handed
  the credentials those checks carry. See [`COLLECTORS.md`](COLLECTORS.md).
- **Losing a token is small.** Someone holding it could send made-up readings
  for that one machine. Revoke it on the machine's node, or **Replace now** to
  give it a new one, and the old one stops working on the next request; past
  readings are kept so the record still says where they came from.

The token lives in `agent.json`, readable only by the account that paired the
machine. It is no longer left on the service's command line, where any user of
the machine could read it from the service manager. A pairing code, which is what
you type, is worth almost nothing once used.

### Over the internet

The agent posts over whatever URL you give it, so put GWatch behind HTTPS if
the agent is not on your own network — a plain `http://` server hands the
reading, and the token, to anything on the path. See
[`REMOTE-ACCESS.md`](REMOTE-ACCESS.md).

If the proxy has a self-signed certificate, add `--insecure` when pairing. The
agent still uses TLS; it trusts the certificate it meets that first time and
remembers its key (`certPin` in `agent.json`), refusing a different one later.
Whoever can intercept that first connection can read the readings and feed
GWatch false ones. Nothing more, since the token grants nothing else.

An agent given a token rather than a pairing code (`--token … --insecure`) does
the same from agent 0.8.10: it holds the server to the key it showed first, and
once GWatch has accepted a reading it writes that key to `agent.json` as
`certPin` and turns `insecure` off there. Earlier agents enrolled this way
accepted any certificate on every connection. If the server's certificate is
replaced on purpose, remove `certPin` from `agent.json`, set `insecure` to
`true` and restart the agent.

## A metrics endpoint, read by GWatch

If you would rather GWatch did the asking — because the machine cannot reach
GWatch, or because you already collect metrics centrally — run the agent in
serve mode:

```
GWATCH_AGENT_TOKEN=<any secret you choose> gwatch-agent serve --listen 0.0.0.0:9713
```

Then add a **Hardware health** check with its source set to **A metrics
endpoint**, the URL `http://that-machine:9713/metrics`, and the same token.

This is the opposite trade: it opens a port on the machine being watched, and
whoever holds the token can read its hardware readings. `GET /metrics` is the
only route there is, and the token is compared in constant time, but a port is
a port. That is why pushing is the default.

The endpoint returns the reading as JSON, so anything that can serve the same
shape works here too — `gwatch-agent print` shows the format.

## What is measured

Linux reports everything in the table. The other two have gaps worth knowing
before you set thresholds:

- **macOS has no processor utilisation.** It reports load average per core
  instead; set a load threshold, not a processor one.
- **Windows and macOS have no temperatures.** Only Linux reports them.
- **Windows has no load average and no inode counts**, and reads disk
  throughput only when the agent runs as the installed service or as an
  administrator.

| | Linux | Windows | macOS |
| --- | --- | --- | --- |
| Processor utilisation | yes | yes | **no** — see below |
| Load average | yes | n/a | yes |
| Memory and swap | yes | yes | yes |
| Filesystem space and inodes | yes | space only | yes |
| Network throughput and errors | yes | yes | yes |
| Disk read/write throughput | yes | yes (needs administrator) | yes (from `ioreg`) |
| Disk busy (utilisation) | yes | yes (needs administrator) | yes (from `ioreg`) |
| Temperatures, per sensor | yes | no | no |
| Pressure stall (PSI) | yes (kernel 4.20+) | n/a | n/a |
| ZFS pool health | yes (needs `zpool`) | n/a | n/a |
| Container limits | yes (cgroup v2) | n/a | n/a |

macOS has no way to read processor utilisation without a native extension, so
the agent reports **load average per core** instead and says so in the
reading's warnings. The hardware check falls back to it, so a macOS machine is
still watched — set a load threshold rather than a processor one.

Disk busy is the share of each second a disk spent servicing requests;
sustained readings near 100% mean the disk, not the processor, is what the
machine is waiting on. On Windows and macOS it is worked out from the time
the disk spent on reads and writes, which counts overlapping requests twice, so
a fast SSD with many requests in flight can read high before it is the limit.

Windows disk throughput needs the process to be able to open
`\\.\PhysicalDriveN`, which the service account can and an ordinary user
usually cannot. Everything else works either way.

### Linux: temperatures, pressure, containers and ZFS

**Temperatures** come from every hardware-monitoring chip the kernel knows
(`/sys/class/hwmon/*/temp*_input`, named by the chip's `name` and the input's
`label`) and from every thermal zone (`/sys/class/thermal/thermal_zone*/temp`)
that hwmon does not already cover. Each sensor is its own reading, keyed
`temp:<chip>/<label>` — `temp:coretemp/Package id 0`, `temp:nvme/Composite`,
`temp:thermal/cpu-thermal` — so a threshold can be set on the family (every
sensor) or on one. Two chips with the same name (two NVMe drives) are told
apart by their device: `temp:nvme-nvme0/Composite`. The limits a chip declares
(`temp*_max`, `temp*_crit`, a zone's critical trip point) are shown beside the
reading but never alert by themselves: what alerts is the check's thresholds,
and a new hardware check has none for temperature, because what is hot depends
on the part and some chips report nonsense. Readings outside −40…150 °C are
treated as a disconnected input and dropped. SATA drive temperatures appear
when the `drivetemp` module is loaded; S.M.A.R.T. itself is not read (it needs
root and `smartctl`, and polling it every reading can wake sleeping disks).

**Pressure stall** (`/proc/pressure/{cpu,memory,io}`) is the share of recent
time in which work was held up waiting for that resource. Each resource gives
two readings, `psi:<resource>.avg10` and `psi:<resource>.avg60` (the "some"
line: at least one task waiting); a threshold on `psi:memory` covers both.
The "full" figures for memory and io are shown on the machine's page.

**Inside a container** (Docker, Podman, LXC, Kubernetes — recognised by
`/.dockerenv`, `/run/.containerenv`, `/run/systemd/container` or pid 1's
cgroup), memory and processor use are measured against the container's own
cgroup v2 limits, `memory.max` and `cpu.max`, rather than the host's totals: a
container capped at 2 GiB is full at 2 GiB. Memory used is the cgroup's charge
less its inactive file cache, as `docker stats` counts it; processor use is the
share of the CPU quota used, so 100% means the container is being throttled.
Each limit applies on its own, only when it is tighter than the machine, and
the machine's page says which limits were applied. A process on the host is
never measured this way, even under a systemd memory cap, and neither is the
agent image reading a host through `/host`. cgroup v1 is not read. Pressure
stall and temperatures inside a container are the host's.

**Filesystems.** An overlay mounted at `/` — the root of a Docker container —
is reported (its free space is the host filesystem the image layers live on);
other overlays are container layers and are skipped. btrfs subvolumes of one
filesystem are the same device and are reported once. ZFS datasets are folded
into one entry per pool, named after the pool (`Device` is `tank`) and listed
under the mount point of the pool's top-level dataset, or the dataset mounted
closest to `/` when that one is not mounted: used is the sum of what the
mounted datasets refer to, free is the pool's free space, and the machine page
says how many datasets were folded in. Snapshots and unmounted datasets are not
in that sum, and ZFS reports no inode figures. When ZFS is mounted and the
`zpool` command is on the path, `zpool list` (given three seconds) supplies
each pool's health as the reading `pool:<name>` — 0 healthy, 1 degraded, 2
faulted or unavailable — and a new hardware check warns at 1 and is critical
at 2. Its raw sizes, parity included, are shown beside the usable figures.
An agent in a container with no `zpool` simply reports no pool health.

Every one of these can be turned off for a machine like any other kind of
reading (`temp`, `psi`, `pool` in `collect`, or the checkboxes on the node).

### Services and programs

A machine can also be told to watch named **services** — "is nginx running?",
"has smbd stopped?" — and named **programs** — "is Plex running, and how many
copies?". Each is a reading of its own on the machine's hardware check:

- `service:<name>` is **1 while the service is running and 0 when it is not**:
  stopped, failed, or not installed at all (the machine page says which, in the
  system's own words: `active (running)`, `failed`, `inactive (dead)`, `not
  found`). A service someone named is one they expect to be up, so a new
  hardware check is **critical at or below 0** — critical when it stops.
- `process:<name>` is **how many processes are running with that executable
  name**, and a new hardware check is **critical at or below 0** — critical
  when none is.

Both are "less is worse" thresholds (`below` in the check's configuration), and
both can be changed like any other: a warning level, an instance entry for one
service that should only warn, or an instance entry with both boxes blank for
one that is never alerted on.

**Nothing is watched until you name it, and nothing is looked for until then.**
A machine nobody asked about runs no `systemctl`, walks no process table and
reports no such readings, so this costs nothing by default. The names are
chosen:

- for a machine with an agent, under **What it collects** on its agent card,
  or in `collect` in `agent.json` (or the control panel's *What this machine
  reports*): `{ "services": ["nginx", "docker", "smbd"], "processes": ["plex"] }`.
  The usual rule holds — names in the machine's own file are both what it
  watches when GWatch has not chosen and all GWatch may choose from;
- for the computer GWatch runs on, under **What to watch on this computer** on
  its hardware panel.

To pick rather than guess, each place offers the machine's own list: an agent
sends every service it has, and every program running at the time, with its
check-in (so the list is at most a quarter of an hour old), and the panels for
this computer and in the agent's control panel make the list when you press
*List what this computer has*. The list is never part of a reading.

How each platform answers:

| | Services | Programs |
| --- | --- | --- |
| Linux | systemd, through `systemctl show` for the watched units (one call, five seconds at most) and `systemctl list-units --type=service --all` for the list. No D-Bus library. `nginx` means `nginx.service`; any other unit type can be named in full (`docker.socket`). The list shows the services systemd has loaded; a disabled one that has never run can still be typed. | `/proc`: the executable name, recovered from the command line when the kernel's 15-character name was cut short. Kernel threads are left out. |
| Windows | The Service Control Manager, asked only to list (no administrator rights needed). A name matches the service name or its display name, without regard to case (`Spooler`, `Print Spooler`). | A Toolhelp snapshot. Case is ignored and `.exe` is optional (`plex media server` matches `Plex Media Server.exe`). |
| macOS | `launchctl list`: a job with a PID is running. A name matches the label or its last part (`com.openssh.sshd` or `sshd`). An agent running as root (as installed) sees the system's daemons. | `ps -axco comm`. |

A machine without systemd (Alpine with OpenRC, most containers) cannot report
services and says so as a warning on the reading rather than calling every
watched service stopped; programs still work. An agent reading its host through
`/host` from a container reports the host's programs (from the host's `/proc`)
but not its services, since `systemctl` in the container would answer for the
container.

Anything a platform cannot report is recorded as a warning on the reading and
shown on the machine's page. It never fails the check on its own: knowing the
disk is full is useful even when the network counters are missing.

### Containers and virtual machines

The same goes for the **Docker containers** a machine runs and the **virtual
machines** its hypervisor hosts: name the ones you care about, and each becomes
readings of that machine's hardware check. There is no separate kind of node for
a Docker host or a hypervisor — it is an ordinary node whose hardware check
watches some containers or guests. A guest (or a container with an address of
its own) can still have a node of its own with ping, TCP or HTTP checks; make the
host its **parent** and the host going down suppresses the guest's alerts.

For each watched **container**:

| Reading | What it is | New checks |
| --- | --- | --- |
| `docker:<name>` | **2** running (and healthy, or with no health check, or one still starting), **1** running but unhealthy, paused, or being restarted by its restart policy, **0** stopped, exited, dead or gone | warning at or below 1, critical at or below 0 |
| `docker-restarts:<name>` | how many times its restart policy restarted it **in the last hour** | warning at 3 |
| `docker-cpu:<name>` | processor use, % of its own limit (`--cpus`), or of the whole machine when it has none | charted, no level |
| `docker-memory:<name>` | memory use (less reclaimable file cache, as `docker stats` counts it), % of its own limit (`--memory`), or of the whole machine | warning 90, critical 97 |

The restart figure is what catches a container stuck in a crash loop: sampled
between crashes it can look running every time, but its restarts keep climbing.
It is counted by the machine from the restart counts it has seen, so the first
reading after the agent starts counts none, and it starts again when the
container is started by hand or recreated (as `docker compose up` does). A
container is matched by name, as `docker ps` shows it, so one Compose recreates
keeps its readings. The machine page shows each with its state and health, its
`docker ps` status line, its image, and its use against its limits.

For each watched **virtual machine** (a Hyper-V guest, for now):

| Reading | What it is | New checks |
| --- | --- | --- |
| `vm:<name>` | **2** running, **1** paused, saved, or part way between states (starting, stopping, saving, …), **0** off or gone | warning at or below 1, critical at or below 0 |
| `vm-cpu:<name>` | how busy its virtual processors are, across all of them | charted, no level |
| `vm-memory:<name>` | how much of the memory the host assigned it the guest is using, when its integration services report it | charted, no level |

The machine page shows each guest's state, how long it has been up, and its
processor and memory figures. A guest that is off has none of those, and is
judged on its state alone.

**A guest or container that is meant to be off** — a lab machine started now
and then, a one-shot job — should not be watched, or should have an instance
threshold of its own with both levels blank (in the check's thresholds, *Add a
threshold for one disk / interface*, family *Virtual machines* or *Containers*,
its name), which keeps it charted and never alerts on it. A hardware check made
before this release has none of the new default levels: add them under
**Containers** and **Virtual machines** in its thresholds, or the readings are
charted but never alerted on.

Names are chosen in the same places as services, and the same lists are offered
to pick from: an agent sends every container its Docker has and every guest its
hypervisor has with its check-in, and the hardware panel and the control panel
make the list when you ask. In `agent.json`:
`{ "containers": ["nextcloud", "nextcloud-db"], "vms": ["dc01"] }`.

**Nothing asks Docker or Hyper-V anything until a name is given.** Then:

- **Docker** (and **Podman**, which serves the same API) is read over the
  daemon's Unix socket: `DOCKER_HOST` when it names one (`unix:///…`), otherwise
  `/var/run/docker.sock`, `/run/podman/podman.sock`, the rootless Podman socket
  under `$XDG_RUNTIME_DIR`, or Docker Desktop's on a Mac. Only `GET` requests
  are made — the container list, then each watched container's inspect record
  and one set of statistics — and the client has no way to start, stop or
  change anything. A daemon reached only over TCP is not read, and neither is
  Docker Desktop's named pipe on Windows.
- **Hyper-V** is read on the Windows host through WMI
  (`root\virtualization\v2`: `Msvm_ComputerSystem` for each guest's state and
  uptime, `Msvm_SummaryInformation` for its processor and memory figures), with
  no PowerShell; if WMI fails for some other reason than Hyper-V being missing
  or the account not being allowed, `Get-VM` is tried instead. libvirt, Proxmox
  and others are not read yet, and a guest watched on another platform says so
  as a warning on the reading.

**Access, and what it means.** Choose the account that reads these
deliberately:

- **The Docker socket is all or nothing.** Read-only use of
  `/var/run/docker.sock` still means whoever can connect to it can read every
  container's configuration, environment variables (and the secrets people put
  in them) included — and the daemon does not tell a reader from a writer, so
  an account that may connect could equally start a privileged container. The
  agent asks only what is listed above, but giving its account the socket (the
  `docker` group, or root) is giving it that much. A packaged agent runs as
  root on Linux and macOS, which can already; an agent run as yourself needs
  you to be in the `docker` group. Rootless Podman's socket shows only that
  user's containers.
- **Hyper-V** needs membership of the local **Hyper-V Administrators** group,
  or an administrator. The installed agent service runs as LocalSystem, which
  may; `gwatch-agent once`, `print` or the control panel run as an ordinary
  user may not, and say so.
- **In a container**, the agent image (see [In a container](#in-a-container))
  needs the socket mounted, `- /var/run/docker.sock:/var/run/docker.sock`, and
  its unprivileged user needs the socket's group: `group_add: ["<gid>"]`, with
  the host's `docker` group id (`getent group docker`). A `:ro` mount of a socket
  does not make the API read-only. GWatch's own image watching its host's
  containers needs the same.

A daemon or hypervisor that cannot be read — not installed, not running, not
allowed — is a warning on the reading, never a list of stopped containers or
guests that are off: "could not tell" is not "down".

### Memory, honestly

"Used" excludes reclaimable cache. On Linux that means it is derived from
`MemAvailable`, so a machine with 30 GB of page cache does not read as full —
because it isn't. On macOS it is wired + active + compressed, which is what
Activity Monitor calls memory used.

### Disk space, honestly

Used and free are what `df` reports, which is not quite what `total` suggests:
free space excludes the root reservation, so the percentage reflects what an
ordinary process can still write rather than what physically remains.

## Checks, warnings and alerts

A hardware check crossing a **warning** threshold makes it degraded; crossing
the **critical** one makes it down. They are different events, so "the disk is
filling" and "the disk is full" do not arrive as the same alert twice. Alerts,
cooldowns, silencing and maintenance windows all work exactly as they do for
any other check.

### One check, many metrics

A machine is a node, and its hardware is one check on that node — not one
check per metric. That is deliberate: a machine either is or is not the thing
being watched, so it gets one row in **Nodes**, one status, and one place to
set "report down after no reading for". Splitting it into a processor check, a
memory check, a disk check and so on would multiply that bookkeeping without
buying anything, since every reading already arrives as a single snapshot of
the whole machine.

What is not shared is anything else. The check collects everything in one
go, but from there on **each metric is its own thing**:

- **Its own key.** `cpu`, `memory`, `swap` and `load` for the readings a
  machine has one of; `disk:/srv`, `inodes:/srv`, `net:eth0.rx`,
  `net:eth0.tx`, `diskio:sda.read`, `diskio:sda.write`, `diskio:sda.busy`,
  and on Linux `temp:coretemp/Package id 0`, `psi:memory.avg10` and
  `pool:tank`, and for watched services and programs `service:nginx` and
  `process:plex`, for the ones it may have several of. The key is how the metric is named
  everywhere: in the last result, in charts, in triggers, in the API.
- **Its own verdict.** Every run judges every metric against the threshold
  that governs it and records the verdict (`up`, `degraded` or `down`) with
  the reading. The check's status is the worst of them — a disk at its
  warning level is a degraded check, a disk at its critical level is a down
  check — but *Inspect last result › Metrics* shows the whole table, so the
  memory that is fine is not hidden behind the disk that is not.
- **Its own thresholds.** The check carries a list of warning/critical pairs,
  one per metric family (Processor, Memory, Swap, Load per core, Disk space,
  Inodes, Network throughput, Disk I/O, Temperature, Pressure stall, ZFS pool
  health, Services, Processes), edited as boxed groups in the check
  editor. Below them, *One disk, interface or device* adds an entry for a
  single instance — `disk:/srv`, `net:eth0` — which replaces the family's
  pair for that instance alone. A media disk that lives at 90% can have its
  own line while every other disk keeps the default; an entry with both boxes
  blank turns alerting off for that one instance. Leave a box blank to turn
  that level off; a family with nothing set is still measured and charted,
  just never alerted on.
- **Its own incidents.** A metric crossing its warning level opens a warning
  on the timeline naming that metric — *Disk /srv warning* — and it closes
  when *that* metric comes back, whatever the others are doing. Two disks
  over their lines are two incidents; the memory clearing does not close the
  disk's. The alert email lists every metric that is not within its
  thresholds, one row each. Going down (a critical level, or a machine that
  stops reporting) and recovering stay per check, as does the alert cooldown.
- **Its own chart.** The node page charts the hardware check's metrics by
  family — processor, memory and swap on one percentage axis, one line per
  filesystem, one per interface direction — from the check's own results, so
  the charted line is the very number the thresholds judged. Each line has a
  CSV export, and `GET /api/history?checkId=…&metric=disk:/srv` serves it.
  The machine panel above still draws the reading-level history charts; its
  meters take their colour from the check's verdicts once a check is watching
  the machine.
- **Its own trigger.** The `metric_over` condition fires when one named
  metric is above a number of the trigger's own; the `{{metric}}`,
  `{{metric.label}}`, `{{metric.value}}` and `{{metric.status}}`
  placeholders name the metric a warning is about, and `{{metrics.<key>}}`
  carries every reading — see [`RECIPES.md`](RECIPES.md#placeholders).
- **Its own bulk edit.** *Bulk edit › Hardware threshold* sets one metric's
  pair across every selected hardware check and leaves their other
  thresholds alone.

One check does not mean one number; it means one place to configure all of
them and one place to see whether the machine, as a whole, is fine.

**A machine that stops reporting is down.** That is the whole point of an agent
that pushes: silence is the signal. By default a check reports down after three
missed intervals (at least a minute); change it under "Report down after no
reading for". This is the one verdict that is the check's rather than any
metric's.

Use "Watch only these mount points" to name the filesystems you care about. A
named mount that is not currently mounted is ignored rather than failed: a
removable volume that is unplugged is not a hardware fault — and a warning it
had open is closed, since there is nothing left to warn about.

Checks saved before the per-metric list existed carried one flat pair per
family (`cpuWarnPct`, `diskCritPct` and so on). They keep working unchanged
— the flat fields are read with the same meaning — and are moved onto the
list the next time the check is saved.

## Storage and retention

A machine's readings are the results of its hardware check: there is no
separate store of them. A machine that no hardware check watches therefore has
no history, only its newest reading.

Hardware check results are kept for 90 days by default, a setting of their own
because each one is a whole snapshot rather than a single number. Change it
under **Settings › Retention › Keep hardware check results for**. Removing a
machine's agent removes its registration and its token (revoking only stops
the token); the node and the history its check recorded stay until you delete
the node.

## Keeping agents up to date

A machine running the agent is usually a machine nobody logs into. So the agent
keeps itself current: every few hours it looks at the agent releases, and if
there is a newer one it installs it and restarts into it. **You install an agent
by hand once.**

It is deliberately the agent, and not GWatch, that decides this:

- The agent checks GitHub directly and verifies the download against signing
  keys built into the agent itself. Nothing unsigned, or signed by anyone else,
  is installed — there is no setting that relaxes that.
- **GWatch is not involved.** It is never asked what version a machine should
  run, is never given a way to push anything, and cannot make an agent install
  anything. A GWatch that someone else got into must not become a way onto every
  machine that reports to it, which is the same reason the agent only ever talks
  outwards.
- What GWatch does with the version each agent reports is *show* it to you, so
  you can see which machines are behind.

Before an agent replaces itself it makes the download prove twice over that it
works on that machine — that it runs and is the version it claims, and that it
can take a real reading the server accepts. Only then is anything swapped, and
the version it replaces is kept next to it:

```
gwatch-agent update           # take the newest release now
gwatch-agent update --check   # say whether there is one, install nothing
gwatch-agent rollback         # put back the version the last update replaced
```

`rollback` needs no network and no download: the previous executable is on the
machine. It is the repair for an agent that installed cleanly and then behaved
badly — and worth knowing before you need it, because by then the machine may
not be reporting.

To turn automatic updates off, install with `--auto-update=false` (or set
`GWATCH_AGENT_AUTO_UPDATE=off`) and run `gwatch-agent update` yourself. An agent
that cannot reach GitHub carries on reporting exactly as before; a failed update
check is not an error on the machine being watched.

An agent installed from a package ([above](#installing-from-a-package-manager))
is the exception: its package manager owns the binary, so it never updates
itself, whatever these settings say. `gwatch-agent update --check` still says
whether a newer release exists; `gwatch-agent update` answers with the package
manager's command (`brew upgrade gwatch-agent`, `winget upgrade GWatch.Agent`,
the next `.deb` or `.rpm`, or `docker pull`), and `gwatch-agent version` says
which package it came from.

Agent releases are tagged `agent-v…` and are separate from GWatch's own — see
[`RELEASING.md`](development/RELEASING.md#releasing-the-agent). An agent is never offered a
GWatch build, or the other way round.

Why it is built this way, including the option deliberately not taken —
GWatch pushing updates to agents — is in
[`AGENT-DECISIONS.md`](development/AGENT-DECISIONS.md).

## Building the agent

The agent is built from this repository for every platform it supports:

```
make agent-all      # dist/gwatch-agent-<os>-<arch>
make agent          # just this platform
make agent-packages # the .deb and .rpm, into dist/packages
make agent-image    # the container image, for this platform
```

You only need this to build from source; the downloads are under
[Getting the agent](#getting-the-agent). The agent's version comes from
`cmd/gwatch-agent/VERSION`, not the project's `VERSION` file, and how the
packaged builds and releases are made is in
[`RELEASING.md`](development/RELEASING.md#the-agent-packages).

## Troubleshooting

**The machine never appears.** Run `gwatch-agent once` on it by hand, as the
account that installed the service (root, or an Administrator prompt) so that
it reads the same `agent.json`; `gwatch-agent config path` says which file it
is using. A rejected token says so plainly; a connection failure names
what went wrong reaching the server. The usual causes are an address that
says `https://` when GWatch serves `http://`, and a GWatch that is not open to
the network (**Settings › Network access**).

**Is that address even a GWatch?** `gwatch-agent probe --server URL
[--insecure]` answers in one line, before any code is spent: whether the
address is reachable, whether its certificate is acceptable, and whether what
answers is a GWatch (its public `GET /api/health` carries `schedulerRunning`).
It exits non-zero when it is not. The Windows setup program's **Test
connection** button runs exactly this.

**Asking for help.** **Copy diagnostics** in the control panel puts everything
someone helping will ask for on the clipboard, with the token taken out; its
**Recent log** card shows the end of `agent.log`.

**"the server rejected this token".** The token was revoked, the machine was
deleted, or it was mistyped. Register the machine again and use the new token.

**Readings arrive but figures are missing.** Check the machine's page for the
warnings the collector recorded — they name what this platform could not read.

**A machine shows as "not reporting".** The agent stopped, lost its route to
GWatch, or the service is not running. `gwatch-agent status` on that machine
says whether the service is up; its log says why it is not reporting.
