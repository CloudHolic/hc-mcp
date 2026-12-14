# <img src="https://raw.githubusercontent.com/CloudHolic/hc-mcp/main/assets/icon.svg" alt="" width="40" height="40" align="top"> hc-mcp

<a href="https://serverdex.io/server/io-github-cloudholic-hc-mcp?utm_source=badge"><img src="https://serverdex.io/brand/badge.svg" alt="hc-mcp — listed on Serverdex" width="123" height="40" loading="lazy"></a>

English | [한국어](README.ko.md)

hc-mcp is a stdio [MCP](https://modelcontextprotocol.io) server that lets AI models work on your computer and your other machines through herdr-core (`hc`), the terminal daemon behind the [herdr](https://herdr.dev) desktop app (herdr-app).

When a model opens SSH on its own, nobody sees what it does. hc-mcp routes that access through `hc` instead, so that you can:

- **see it**: every terminal the model starts appears as a tab in herdr-app, in a space hc-mcp keeps for each machine;
- **limit it**: every machine and every permission is off until you turn it on;
- **review it**: every call, including refused ones, is written to an activity log.

![The monitor mod in an hc-mcp space: the terminals the model started, and its calls with their results, including denied and failed ones](https://raw.githubusercontent.com/CloudHolic/hc-mcp/main/assets/screenshot.png)

hc-mcp keeps a cooperative model in view and within limits. It is not a security boundary; see [Threat model](#threat-model).

## Contents

- [Requirements](#requirements)
- [Install](#install)
- [Register with a client](#register-with-a-client)
- [Getting started](#getting-started)
- [The monitor mod](#the-monitor-mod)
- [Tools](#tools)
- [Configuration](#configuration)
- [herdr-app spaces](#herdr-app-spaces)
- [Activity log](#activity-log)
- [Updates](#updates)
- [Windows WSL mode](#windows-wsl-mode)
- [Threat model](#threat-model)
- [Files](#files)
- [Uninstall](#uninstall)
- [License](#license)

## Requirements

- herdr-app installed on the same computer: its folder `~/.config/herdr-app` (or `HERDR_APP_HOME`) must exist. hc-mcp checks only that it is installed, not that it is running.
- `hc` on `PATH`, or its path passed with `--hc`. In [WSL mode](#windows-wsl-mode), `hc` inside the WSL distribution.
- `herdr-app` on `PATH` and its window open, so that hc-mcp can make its spaces. Without them, `run` only uses spaces made earlier (see `allow_without_space`).
- Windows, macOS or Linux.

## Install

### Install script

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/CloudHolic/hc-mcp/main/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/CloudHolic/hc-mcp/main/install.ps1 | iex
```

To install a particular release, set `HC_MCP_VERSION` to its tag:

```sh
curl -fsSL https://raw.githubusercontent.com/CloudHolic/hc-mcp/main/install.sh | HC_MCP_VERSION=v0.1.0 sh
```

```powershell
$env:HC_MCP_VERSION = 'v0.1.0'; irm https://raw.githubusercontent.com/CloudHolic/hc-mcp/main/install.ps1 | iex
```

### Homebrew

```sh
brew install --cask cloudholic/tap/hc-mcp
```

### Scoop

```powershell
scoop bucket add cloudholic https://github.com/CloudHolic/scoop-bucket
scoop install hc-mcp
```

### Chocolatey

```powershell
choco install hc-mcp
```

### npm

With Node.js 22 or later, a client can start hc-mcp through `npx` with nothing installed beforehand; see [Register with a client](#register-with-a-client). To install it instead:

```sh
npm install -g hc-mcp
```

Behind a proxy, set `NODE_USE_ENV_PROXY=1` together with `HTTPS_PROXY` for the client that starts hc-mcp (Node.js 22.21, 24.5 or later); otherwise Node.js ignores the proxy variables.

hc-mcp is listed in the [MCP Registry](https://registry.modelcontextprotocol.io) as `io.github.CloudHolic/hc-mcp`, which points at this npm package.

### Go

```sh
go install github.com/CloudHolic/hc-mcp/cmd/hc-mcp@latest
```

### Manual download

Each [GitHub release](https://github.com/CloudHolic/hc-mcp/releases) has the executable for every system, both alone and in an archive, and a checksums file.

## Register with a client

hc-mcp speaks MCP over stdio. Register the executable as a stdio server.

The examples below use `hc-mcp` as the command, which works when the executable is on `PATH`, as it is after Homebrew, Scoop, Chocolatey or `npm install -g`. After the install script, write its full path instead, such as `/home/me/.config/hc-mcp/hc-mcp` or `C:\\Users\\me\\.config\\hc-mcp\\hc-mcp.exe` in JSON; clients do not expand `~`.

Claude Code:

```sh
claude mcp add --scope user hc-mcp -- hc-mcp
```

Claude Desktop (`claude_desktop_config.json`), or any client that uses the same shape:

```json
{
  "mcpServers": {
    "hc-mcp": {
      "command": "hc-mcp",
      "args": []
    }
  }
}
```

To start hc-mcp through npx, use `npx` as the command with `-y hc-mcp` as its arguments. npx looks for the latest version each time it starts hc-mcp, so restarting the client is enough to pick up a new release.

```sh
claude mcp add --scope user hc-mcp -- npx -y hc-mcp
```

```json
{
  "mcpServers": {
    "hc-mcp": {
      "command": "npx",
      "args": ["-y", "hc-mcp"]
    }
  }
}
```

Command-line options:

| Option | Meaning |
|---|---|
| `--config <path>` | Settings file. Default: `~/.config/hc-mcp/config.json`. A missing default file means every default applies; a missing file given here is an error. |
| `--hc <path>` | The `hc` executable. Default: `hc` on `PATH`, or in WSL mode the `core` set in herdr-app's `settings.json`. |

## Getting started

Out of the box, hc-mcp reaches no machine, so the model sees only the `machines` tool. Turn on what you want in `~/.config/hc-mcp/config.json`. For example, to let the model run commands on the remote machine `my-server` (a name from `hc machine ls`):

```json
{
  "machines": { "allow": ["my-server"] }
}
```

Keys you leave out keep their defaults. With the defaults, the model can start, read, wait for, send input to and remove its own terminals on `my-server`, and read files there, except paths matching `deny_paths`. It cannot touch your own terminals, run hidden commands with `exec`, or write files.

To let the model work on this computer too, add `"local": true` to `machines`. A shell on this computer can edit hc-mcp's own settings, so consider turning off `run` there with [settings of its own](#settings-of-one-machine) (see [Threat model](#threat-model)).

Then ask the model to call `machines`. If your client does not react to tool list changes, restart it first (see [Configuration](#configuration)).

Rather than editing the file by hand, you can build the monitor mod and change settings in herdr-app.

## The monitor mod

[`MOD_PROMPT.md`](MOD_PROMPT.md) is a prompt for a coding agent. Give the whole file to an agent on the computer where herdr-app is installed, and it builds a herdr-app mod that:

- shows, in the first tab of each machine's hc-mcp space, the terminals the model started and that machine's activity log, including calls made from your other devices;
- adds a launcher to the sidebar and a command palette entry (`hc-mcp: Settings & Activity`) that open a global view with the activity log of every machine and every setting. The launcher counts new `denied` and `error` entries until you look at them;
- warns about risky settings, marks the values that differ from their defaults, and sets any of them back to the default, or a machine's own value back to the global one;
- edits the settings each machine keeps for itself, and moves the ones still in `config.json` to their machine;
- shows its text in any language under `~/.config/hc-mcp/locales/`. English and Korean ship with hc-mcp; add a `<lang>.json` there to add a language without rebuilding the mod;
- removes single activity log entries or all of one machine's;
- keeps clearing the whole activity log, resetting `config.json` (the mod's own `monitor` settings and what each machine keeps for itself stay) and removing the mod in a Danger Zone at the end of Settings;
- can remove itself from herdr-app (Danger Zone, or command palette: `hc-mcp: Remove mod`), keeping `~/.config/hc-mcp/`.

The prompt fixes what the mod shows and does, not its exact layout, so your mod may look different from the screenshot.

hc-mcp writes the prompt that matches its version to `~/.config/hc-mcp/MOD_PROMPT.md` and syncs the bundled locale files under `~/.config/hc-mcp/locales/` every time it starts, preserving any extra locale files you added. To change the prompt, copy it elsewhere first. Give the current copy to the agent again after every hc-mcp update, and when the mod breaks after a herdr-app update. The request is the same as the first time: the prompt covers both a new mod and an update from any earlier version.

## Tools

Tool names below are without `tools.prefix`. A terminal is addressed as `t7` or by name on this computer, and as `<machine>/t7` or `<machine>/<name>` on another machine. A machine is named as in `hc machine ls`, and `""` is this computer.

| Tool | Needs | What it does |
|---|---|---|
| `machines` | always listed | The machines the model may reach, what is allowed on each, the terminal preference, and the hc-mcp version. |
| `run(machine, purpose, cmd?, cwd?, name?, wait?)` | `own.run` | Starts a terminal in the machine's hc-mcp space and waits up to `run.wait_seconds` for it. Without `cmd`, starts the machine's shell for reuse. |
| `ls(machine?)` | `list` | Terminals with their address, name, purpose, folder, state and command. Others' terminals only where `others.list` is on. |
| `get(terminal)`, `read(terminal, lines?)` | `read` | One terminal's details, or its screen and history. |
| `wait(terminal, timeout?, output?)` | `wait` | Waits for a terminal to end, or to print some text. |
| `send(terminal, text, until?, timeout?)` | `input` (and `read` with `until`) | Types a line. With `until`, waits for a marker line the command prints when it ends. |
| `keys(terminal, keys)`, `interrupt(terminal)` | `input` | Presses keys, or interrupts the program. |
| `kill(terminal)`, `rm(terminal)` | `kill` | Stops a terminal, or removes a finished one. |
| `exec(machine, cmd, cwd?)` | `exec` | Runs a command and returns its output. **Not shown in herdr-app.** |
| `file_read(machine, path, offset?, limit?)` | `file_read` | Reads a text file. |
| `file_write(machine, path, data)` | `file_write` | Writes a file. |
| `file_edit(machine, path, edits)` | `file_edit` | Replaces exact text in a file. |
| `panel(machine)` | a reachable machine | Opens the machine's hc-mcp space and mod tab in herdr-app, making them if needed. |
| `update()` | `update.tool` | Updates hc-mcp itself. |

`own.*` applies to the model's own terminals and `others.*` to every other terminal. File tools take absolute paths only; `~` is not expanded.

## Configuration

The settings file is JSON. hc-mcp only reads it; you and the monitor mod write it. Every key, with its default:

```json
{
  "owner": "hc-mcp",
  "name_prefix": "mcp-",
  "space_name": "hc-mcp",
  "allow_without_space": false,
  "time_zone": "Local",
  "device_name": "",
  "tools": { "expose": "allowed", "prefix": "" },
  "config": { "on_invalid": "deny_all" },
  "run": { "wait_seconds": 170, "tail_lines": 50, "prefer": "new", "keep_finished": 20, "on_name_conflict": "suffix" },
  "wait": { "default_seconds": 170 },
  "read": { "default_lines": 200 },
  "file_read": { "default_lines": 2000 },
  "log": { "enabled": true, "doc": "hc-mcp-log", "size": 500, "summary_chars": 200, "on_failure": "warn" },
  "update": { "check": true, "tool": false },
  "machines": { "all_remote": false, "allow": [], "local": false },
  "defaults": {
    "permissions": {
      "own": { "run": true, "read": true, "wait": true, "list": true, "input": true, "kill": true },
      "others": { "read": false, "wait": false, "list": false, "input": false, "kill": false },
      "exec": false, "file_read": true, "file_write": false, "file_edit": false
    },
    "deny_paths": [".env*", "**/.ssh/**", "*.pem", "*.key"],
    "cwd_roots": [],
    "cwd_roots_empty": "allow",
    "exec_timeout_seconds": 60
  },
  "per_machine": {},
  "local_machine": {},
  "monitor": null
}
```

| Key | Meaning |
|---|---|
| `owner` | The `owner` label on terminals hc-mcp starts. Terminals with this label are the model's own. |
| `name_prefix` | Prefix of those terminals' names. |
| `space_name` | Name of the space hc-mcp makes for each machine. Applies to spaces made afterwards. |
| `allow_without_space` | Let `run` start terminals when hc-mcp has no space for the machine and cannot make one. Those terminals are not shown in herdr-app. |
| `time_zone` | Zone of every time hc-mcp writes: `"Local"`, `"UTC"` or an IANA name such as `"Asia/Seoul"`. |
| `device_name` | This device's name in the activity log, so that the log of a shared machine shows where each call came from. At most 64 characters. Empty records no origin. |
| `tools.expose` | `"allowed"` lists only tools some reachable machine allows; `"all"` lists every tool and refuses disallowed calls. |
| `tools.prefix` | Prefix for every tool name, for clients that do not group tools by server. |
| `config.on_invalid` | When the file becomes invalid while running: `"deny_all"` refuses every call, `"keep_last"` keeps the last valid settings. |
| `run` | `wait_seconds`: how long `run` waits. `tail_lines`: output lines returned. `prefer`: tell the model to start a new terminal per command (`"new"`) or reuse a shell (`"reuse"`). `keep_finished`: finished own terminals kept per machine (0 keeps all). `on_name_conflict`: number a taken name (`"suffix"`) or refuse it (`"error"`). |
| `wait`, `read`, `file_read` | Default limits of those tools. |
| `log` | The activity log; see [Activity log](#activity-log). |
| `update` | `check`: look for a newer release once a day. `tool`: let the model update hc-mcp. |
| `machines` | Which machines are reachable. `local` is this computer. A remote machine is reachable when `all_remote` is true or its name is in `allow`. |
| `defaults` | Permissions and limits on every reachable machine, unless the machine has [settings of its own](#settings-of-one-machine). `cwd_roots` limits where `run` and `exec` may start; an empty list means anywhere when `cwd_roots_empty` is `"allow"` and nowhere when it is `"deny"`. |
| `per_machine.<name>`, `local_machine` | Where hc-mcp 0.1.0 kept the settings of one remote machine, or of this computer. Values here still work, and win over the [settings the machine keeps](#settings-of-one-machine). |
| `monitor` | Belongs to the monitor mod. hc-mcp ignores its contents. |

### Settings of one machine

What should differ from `defaults` on one machine is kept on that machine, in the document `hc-mcp-settings` of its herdr-core. Every device that reaches the machine through hc-mcp follows it. This computer keeps its own settings the same way. Change it in the monitor mod, or with:

```sh
hc-mcp settings --machine=my-server  # {"version":0,"settings":null}; --machine= is this computer
hc-mcp settings --machine=my-server --set='{"permissions":{"exec":true}}' --version=0
hc-mcp settings --machine=my-server --set=null --version=1  # follow defaults again
```

`--set` replaces all of the machine's settings, so include the ones to keep. `--version` is the version you last read; if someone changed the settings since, nothing is written. Windows PowerShell 5.1 and `cmd.exe` need each `"` inside the JSON written as `\"`.

The settings take `permissions`, `deny_paths`, `cwd_roots`, `cwd_roots_empty` and `exec_timeout_seconds`, in the same form as `defaults`. They do not make a machine reachable; that stays in each device's `config.json`.

- Each permission switch is decided on its own: a switch the machine sets wins, one left out comes from `defaults`. As `defaults` belongs to each device, what a machine leaves out may differ between devices. A switch the machine sets stays when you change `defaults`, even if the two were equal.
- A list the machine sets replaces the global list. `"deny_paths": []` for a machine removes every protected pattern there.

`deny_paths` patterns are split on `/`. `*`, `?` and `[...]` match within one element, `**` matches any number of elements, and a pattern that does not start with `/` matches at any depth. Case is ignored on every machine, and so are the trailing dots, trailing spaces and `::$DATA` suffixes that Windows drops when it opens a file. The full validation rules are in the contract section of [`MOD_PROMPT.md`](MOD_PROMPT.md). A key hc-mcp does not know makes the file, or the machine's settings, invalid.

### When changes apply

hc-mcp checks the file before each request, so a saved change applies to the next call without a restart, with these exceptions:

- `tools.prefix` applies when hc-mcp restarts.
- Turning something **off** takes effect at once in every client, because every call is checked when it is made.
- Turning something **on** adds tools and sends `notifications/tools/list_changed`. Clients that ignore that notice see the new tools only after they restart hc-mcp.
- If the file is invalid when hc-mcp starts, hc-mcp exits with the error.

The settings a machine keeps are read again when they are older than 30 seconds:

- A change made on this computer applies to the next call. A change made on another device can take up to 30 seconds, even when it turns something off.
- While a machine's settings cannot be read or are invalid, hc-mcp refuses the calls that need them instead of falling back to `defaults`. `machines` shows the reason.
- While `config.json` still has values for a machine under `per_machine` or `local_machine`, only those apply and what the machine keeps is ignored. `machines` marks such a machine with `settings_in_config`. The monitor mod can move them.
- hc-mcp 0.1.0 ignores what a machine keeps and uses its own `config.json`, so update hc-mcp on every device.

## herdr-app spaces

hc-mcp keeps one space per machine in herdr-app, named `space_name`. Its first tab holds the monitor mod, and the terminals the model starts appear as the tabs after it. hc-mcp makes the space at the first `run` on that machine, or when the model calls `panel`, and makes it again after you close it.

Which space it is, is recorded on the machine, in the document `hc-mcp-space` of its herdr-core, so every device that reaches the machine through hc-mcp uses the same one. You can rename the space. hc-mcp 0.2.0 and earlier kept this record on each device and could make a second space, so update hc-mcp on every device. If a machine already has two, ask the model to open the hc-mcp panel: it shows the one in use, and you can close the other.

Making a space needs `herdr-app` on `PATH` and its window open. When hc-mcp cannot get a space, `run` is refused unless `allow_without_space` is on.

## Activity log

Every tool call is logged, including refused ones and finished terminals hc-mcp removes by itself. An entry is kept in the herdr-core of the machine the call was about, in the document `log.doc`, so every device that reaches that machine through hc-mcp sees the same log. These entries stay in this computer's herdr-core instead:

- calls about this computer, and calls not about one machine;
- calls about a machine the settings do not allow, which hc-mcp never contacts;
- entries that could not be written on their machine.

```json
{"id":"…","ts":"2026-11-19T14:03:22.418+09:00","from":"laptop","tool":"run","machine":"my-server","target":"my-server/t7","args_summary":"{\"cmd\":\"make test\",\"purpose\":\"run the tests\"}","result":"ok"}
```

`from` is the `device_name` of the device that made the call, and is left out when that is empty. `result` is `ok`, `denied` (refused by the settings), `error` (failed otherwise) or `pending`. `machine` is `""` for this computer and `null` for calls not about one machine.

With `log.on_failure: "deny"`, hc-mcp writes a `pending` entry on the machine before a call runs, refuses the call if it cannot, and replaces the entry with the result afterwards. With `"warn"`, a call whose entry cannot be written on its machine still runs, with a warning.

```sh
hc-mcp logs                                      # the newest 200 entries of this computer and every allowed machine, as JSON
hc-mcp logs --machine=my-server --limit=50       # only one machine; --machine= is this computer
hc-mcp clear-logs --id=<id> --machine=my-server  # remove one entry
hc-mcp clear-logs --machine=my-server            # remove every entry about one machine
hc-mcp clear-logs --all                          # remove everything hc-mcp logs can show
hc-mcp clear-logs                                # remove only what this computer's herdr-core keeps
```

The monitor mod uses these commands. They need herdr-app, and `hc` on `PATH`. Clearing a machine's entries removes them for every device. A machine that cannot be reached does not stop the others: `logs` reports it under `errors`, and `clear-logs` clears the rest and exits with status 1. The last two forms also delete the log files that hc-mcp 0.1.0 left in `~/.config/hc-mcp/logs/`.

Limits:

- Each document holds the most recent `log.size` entries, or fewer when they would exceed 1 MiB.
- To share a machine's log, every device needs hc-mcp 0.2.0 or later and the same `log.doc`. When their `log.size` differs, the smallest one decides how many entries are kept.
- Anyone who can use that machine's herdr-core can read and change its log, and `from` is whatever the calling device says it is. The log is a record for you, not evidence.
- The `log.files` settings of hc-mcp 0.1.0 are still accepted but have no effect.

## Updates

```sh
hc-mcp update          # replace this executable with the latest release
hc-mcp update --check  # only report whether a newer release exists
```

`hc-mcp update` works without herdr-app or `hc`. When hc-mcp was installed by a package manager or with `go install`, it does not replace itself and prints the command that updates it instead; when it runs through npx, restarting the clients is enough. A replaced executable is used once the clients restart hc-mcp.

With `update.check` on, hc-mcp asks GitHub for the latest release once a day, and `machines` tells the model when a newer one exists and how to update, so that it can tell you. Turn `update.check` off to stop these requests. With `update.tool` on, the model may update hc-mcp itself, with the `update` tool or from a shell.

## Windows WSL mode

When herdr-app on Windows runs in WSL mode (`"wsl": "<distro>"` in herdr-app's `settings.json`), this computer's herdr-core runs inside that WSL distribution while the herdr-app window stays on Windows. hc-mcp follows it:

- hc-mcp stays a Windows executable, and its files stay in `%USERPROFILE%\.config\hc-mcp\`.
- At startup it reads herdr-app's `settings.json` and runs `hc` inside the distribution through `wsl.exe`. It finds `hc` from `--hc`, the `core` in `settings.json`, the distribution's `PATH`, or common install folders such as `~/.local/bin`.
- Paths on this computer are Linux paths, such as `/home/me/project` or `/mnt/c/Users/me`.
- After switching herdr-app into or out of WSL mode, restart the clients so that hc-mcp starts again.
- Windows and the distribution each have a herdr-core of their own, so this computer's own settings and activity log are separate in each mode. What you turned off for this computer in one mode is not turned off in the other.

## Threat model

hc-mcp is a **guardrail and a visibility tool for a cooperative model, not a security boundary.** A model that is determined to get around it can.

What hc-mcp guarantees regardless of settings:

- The file tools always refuse hc-mcp's own configuration directory (`~/.config/hc-mcp/`), the file given with `--config`, and the running hc-mcp executable. The check compares file identity, not only path strings, so short names, case changes and links are caught too.
- On every machine, the file tools refuse the `docs.json` in which herdr-core keeps its documents, among them the activity log and the machine's own settings. They also refuse a path with an element that looks like a Windows short name (`SSH~1`), because it hides the real name from `deny_paths`. This applies to files that are really named that way too.
- Commands always run as shell lines in the target machine's shell, never as herdr-core templates.
- Terminals hc-mcp starts never become children of the client's own terminal and never send it notifications.
- The model cannot set terminal labels.
- hc-mcp refuses to start when herdr-app is not installed, when `hc` speaks another protocol generation, or when `config.json` is invalid at startup.

What it cannot stop:

- **Label forgery.** "Own" terminals are those whose `owner` label matches the configured `owner`. Anything that can run `hc` can set that label.
- **Shell escapes.** On a machine where `run` or `exec` is allowed, the model has a shell with that user's full rights. From there it can use `hc` to reach other terminals and machines, relabel terminals, or `cd` outside `cwd_roots`.
- **Editing the settings.** If `run` or `exec` is allowed on this computer, a shell can edit `config.json`, so the settings no longer protect themselves.
- **Editing a machine's own settings.** On a machine where `run` or `exec` is allowed, a shell can change the settings that machine keeps. That affects only this machine, for every device. It cannot make other machines reachable.
- **Other tools.** The client's own shell tools and plain SSH are outside hc-mcp.
- **Other ways to a file in `deny_paths`.** Links are not followed, and a pattern that names a drive, such as `C:/secret/**`, does not cover the same folder reached through a network share (`\\host\C$\secret`).
- **Launchers.** Only the real executable is protected, not a wrapper that starts it, such as a Scoop shim or an npm launcher script.

hc-mcp also tells the model these rules through the MCP `instructions` and tool descriptions. Whether a client passes them to the model depends on the client.

## Files

The activity log, the settings of each machine and the record of its hc-mcp space are in herdr-core. Everything else hc-mcp keeps is in `~/.config/hc-mcp/` (on Windows, `%USERPROFILE%\.config\hc-mcp\`), which hc-mcp creates at startup:

| File | Written by | Contents |
|---|---|---|
| `config.json` | you and the monitor mod | The settings, except those each machine keeps. |
| `logs/` | hc-mcp 0.1.0 | Log files of that version. Later versions do not use them; `hc-mcp clear-logs` deletes them. |
| `spaces.json` | hc-mcp 0.2.0 and earlier | The spaces that version made. Later versions do not use it, so you can delete it once hc-mcp is updated. |
| `locales/` | hc-mcp, at every start | The monitor mod's translations. Bundled files are updated; files you added are kept. |
| `MOD_PROMPT.md` | hc-mcp, at every start | The prompt for the monitor mod. |
| `executable` | hc-mcp, at every start | The path of the running executable, which the monitor mod uses to run hc-mcp. |
| `settings-changed` | `hc-mcp settings` | When a machine's settings were last changed from this computer, so that running servers read them again. |
| `update.json` | hc-mcp | When hc-mcp last looked for a release, and what it found. |
| `hc-mcp` (`hc-mcp.exe`) | the install script | The executable, when installed with the install script. |

## Uninstall

1. Remove the monitor mod (command palette: `hc-mcp: Remove mod`).
2. Uninstall hc-mcp the way you installed it. After the install script, delete the executable in `~/.config/hc-mcp/`.
3. Delete `~/.config/hc-mcp/`. With Homebrew, `brew uninstall --zap --cask hc-mcp` deletes it for you.

## License

[MIT](LICENSE)
