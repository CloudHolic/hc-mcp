# Build the hc-mcp monitor mod for herdr-app

Give this whole file to a coding agent running on the computer where herdr-app is installed. The agent builds a herdr-app mod that shows what hc-mcp does and edits its settings, or updates the one that is already there.

hc-mcp writes this file to `~/.config/hc-mcp/MOD_PROMPT.md` every time it starts, so that copy always matches the installed hc-mcp. Give it to the agent the first time, after every hc-mcp update, and when the mod breaks after a herdr-app update. The request is the same each time, whichever version the mod was built for: this file is all the agent needs.

---

You are building a herdr-app mod for hc-mcp. hc-mcp is an MCP server that gives AI models access to this computer and to other machines through herdr-core (`hc`). The point of hc-mcp is that people can see and control that access in herdr-app. This mod is where they do it: it shows the terminals the model started and the log of every call the model made, and it edits hc-mcp's settings.

## Before you start

1. Read `~/.config/herdr-app/AGENTS.md`, `~/.config/herdr-app/herdr.d.ts` and `~/.config/herdr-app/gpui-kit.d.ts`, and follow them. They describe the herdr-app version installed here and they take precedence over anything you remember. Do not edit them.
2. Put the mod in `~/.config/herdr-app/mods/hc-mcp/`. hc-mcp opens it by that folder name, so do not pick another one. Set `mod.json` `"place": "none"`: the mod appears where hc-mcp opens it, in the global launcher slot you set up, and in the global overlay (see "Where the mod appears").
3. `herdr-app check` runs `init()` for real. While `checking()` is true, do not write files or run `exec` or `hc`.
4. You are not done until `herdr-app check ~/.config/herdr-app/mods/hc-mcp` passes and the mod works in the running app. The check renders once with no live data, so also look at the mod in the app (`herdr-app shot` captures the window) to confirm what this prompt asks you to confirm there. If this computer has an hc-mcp space (see "Spaces"), look at the mod there. Otherwise open a copy for testing with `herdr-app do tab.new '{"mod":"hc-mcp","props":{"machine":""},"name":"mod test"}'` and close that tab when you are done. Keep that tab name: hc-mcp takes a tab named `hc-mcp` that holds only a mod for its own. Look at the global view with `herdr-app do mod.open '{"name":"hc-mcp"}'`, and close it with `herdr-app do overlay.close '{}'`. Also confirm that the always-visible global launcher appears cleanly in the window (including when the sidebar is collapsed, if placed in the sidebar) and opens the global view. Do not create, close or change hc-mcp's spaces yourself.
5. The log and the settings you test with are the user's real ones, and entries about a remote machine disappear on every device that reaches it. To test clearing a machine's log, clearing the whole log, resetting the settings or removing the mod, open the confirmation dialog, check it and cancel it. To test deleting one entry, ask the user which entry may go. Put back any setting you change for a test. What a machine keeps for itself applies to every device that reaches it, so test writing it on this computer only, and leave moving settings out of `config.json` to the user.

### New mod or update

This file describes the mod as it must be now. It does not list what changed, because the mod may be missing or may come from any earlier copy of this file. Look at `~/.config/herdr-app/mods/hc-mcp/` first, and do not ask the user which case it is:

- **No such folder**: build the mod from this file. The user may still have settings, entries or a launcher block from before; keep them.
- **The folder exists**: update that mod, however old or unfinished it is. Do not start over and do not build a second one.
  1. Read this whole file and all of the mod's code before you change anything. Then go through the file section by section and compare each statement with what the mod does. Do not go by a version number or by comments in the mod.
  2. Change what differs and add what is missing. This file wins over the mod's code: hc-mcp may have changed where it keeps data, which commands it has and which settings exist.
  3. Delete what the mod still does but this file no longer describes: reading files or fields, settings controls, and text keys that are not in `locales/*.json` anymore. A feature the user asked for beyond this file stays, as long as it does not depend on something that is gone.
  4. Leave the screens, layout and behavior that already match as they are, including where the launcher is, and keep what is stored under `monitor`. Treat a value an earlier mod stored in a form the code no longer understands, such as the launcher's watermark, as missing.

In both cases, handle what earlier versions left as described under "What earlier versions left". At the end, tell the user what you built, changed and removed, and what you could not confirm in the running app.

If `~/.config/hc-mcp/` does not exist, hc-mcp has not run on this computer yet. Ask the user to start it once before you continue, because it writes the files described below.

Everything hc-mcp guarantees to the mod is in the next section. Do not read or depend on anything else about hc-mcp.

## The contract

### Files

All in `~/.config/hc-mcp/` (on Windows, `%USERPROFILE%\.config\hc-mcp\`):

- `config.json`: the settings. hc-mcp only reads it; people and this mod write it. It may not exist, in which case every default below applies.
- `locales/`: JSON translation catalogs for the mod's UI, described under "Localization". hc-mcp writes the bundled ones (`en.json`, `ko.json`, etc.) on every start and preserves any extra `*.json` files added by the user. The mod only reads this folder.
- `settings-changed`: hc-mcp rewrites it each time `hc-mcp settings --set` changes a machine's own settings from this computer. When its content changes, read the settings of the machines you show again. The mod never writes it.
- `executable`: the absolute path of the hc-mcp executable, with no trailing newline. hc-mcp writes it every time its server starts. The mod only reads it, to run hc-mcp (see "Running hc-mcp").
- `update.json` and `MOD_PROMPT.md`: hc-mcp's own files. Leave them alone.

The activity log, the settings that each machine keeps for itself and the record of its hc-mcp space are not in this folder. Read the first two as described under "Running hc-mcp", and find the space as described under "Spaces". Anything else in the folder comes from another version of hc-mcp or from the user: leave it alone.

On Windows when Herdr runs in WSL mode (`settings()?.wsl` is set), hc-mcp still runs on Windows and keeps these files in Windows `%USERPROFILE%\.config\hc-mcp\`, while `home()` returns the WSL Linux home and `appHome()` stays on Windows (`%USERPROFILE%\.config\herdr-app` by default). In WSL mode, locate the Windows hc-mcp folder (for example, the sibling `hc-mcp` directory next to `appHome()` when `appHome()` is under `.config`) instead of `home()`, and confirm in the running app that reading and writing that folder work under WSL. Watching it does not; see "Staying current".

hc-mcp checks `config.json` again before each tool call, so a saved change applies to the next call without a restart. Two exceptions: `tools.prefix` applies only when hc-mcp restarts, and some clients only see newly allowed tools after a restart, because they ignore the notice that the tool list changed.

### Settings file

`config.json` holds everything except what each machine keeps for itself, which is described under "Machine settings". JSON, UTF-8. This is every key, with its default:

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

A key that is missing takes its default. Every value has the type of its default; write no `null` except for `monitor`, and remove a key instead to give it its default. For the hc-mcp version this prompt came with, any key that is not in this list makes the whole file invalid, except inside `monitor` and except the retired keys under "What earlier versions left". `monitor` belongs to this mod: hc-mcp never reads what is in it. Keep all of the mod's own settings there.

What the keys mean:

- `owner`: the value of the `owner` label on terminals that hc-mcp starts. Terminals with this label are "own" terminals.
- `name_prefix`: the prefix of the names of those terminals.
- `space_name`: the name hc-mcp gives the space it makes for each machine. Changing it renames nothing; it applies to spaces made after that.
- `allow_without_space`: allow `run` on a machine for which hc-mcp has no space and cannot make one now (herdr-app is not open and no space was made earlier, or herdr-app is not on hc-mcp's `PATH`). Terminals started that way are not shown in herdr-app.
- `time_zone`: the zone for every time hc-mcp writes. `"Local"`, `"UTC"` or an IANA name such as `"Asia/Seoul"`.
- `device_name`: this device's name in the activity log. Other devices that reach the same machine see it as the origin of a call. Empty records no origin; everything else works the same.
- `tools.expose`: `"allowed"` lists only the tools that some reachable machine allows. `"all"` lists every tool and refuses disallowed calls when they are made.
- `tools.prefix`: a prefix for every tool name, for clients that do not group tools by server.
- `config.on_invalid`: what happens when hc-mcp finds an invalid `config.json` while running. `"deny_all"` refuses every call; `"keep_last"` keeps the last valid settings. If the file is invalid when hc-mcp starts, hc-mcp does not start.
- `run`: `wait_seconds` is how long `run` waits for a command; `tail_lines` is how many output lines it returns; `prefer` tells the model to start a new terminal per command (`"new"`) or reuse one shell (`"reuse"`); `keep_finished` is how many finished own terminals hc-mcp keeps per machine before it removes the oldest (0 keeps all); `on_name_conflict` gives a name that is taken a number (`"suffix"`) or refuses it (`"error"`).
- `wait.default_seconds`, `read.default_lines`, `file_read.default_lines`: default limits of those tools.
- `log`: the activity log. `doc` is the name of the document, in the herdr-core of each machine, that holds the log; devices share a machine's log only when they use the same name. `size` is how many of the most recent entries each document keeps; `summary_chars` is the length limit of `args_summary` and `detail`; `on_failure` either runs a call whose log entry could not be written on its machine and warns (`"warn"`), or refuses it (`"deny"`).
- `update.check`: hc-mcp asks GitHub for a newer release once a day. `update.tool`: the model may update hc-mcp itself.
- `machines`: which machines the model can reach. `local` is this computer. A remote machine is reachable when `all_remote` is true or its name is in `allow`. Remote machine names are the ones `hc machine ls` shows.
- `defaults`: what applies on every reachable machine unless the machine's own settings say otherwise:
  - `permissions.own` covers terminals with this `owner` label: start (`run`), read, wait for, list, send input to, and kill or remove them.
  - `permissions.others` covers every other terminal, such as the user's own shells and agents.
  - `exec` runs a command that is not shown in herdr-app. `file_read`, `file_write` and `file_edit` act on files.
  - `deny_paths`: path patterns the file tools refuse. Elements are separated by `/`. `*`, `?` and `[...]` match within one element, and `**` matches any number of elements. A pattern that does not start with `/` matches at any depth, so `*.pem` matches every `.pem` file. Case is ignored.
  - `cwd_roots`: the folders where `run` and `exec` may start. An empty list means anywhere when `cwd_roots_empty` is `"allow"`, and nowhere when it is `"deny"`.
  - `exec_timeout_seconds`: the time limit of `exec`.
- `per_machine` and `local_machine`: settings of one machine that were never moved to it; see "What earlier versions left". Never add anything to them.

hc-mcp refuses a file that breaks any of these rules:

- `owner`: 1 to 64 characters from `A-Z a-z 0-9 . _ -`.
- `name_prefix`: 0 to 16 characters from `a-z 0-9 _ -`.
- `space_name`: not empty, and not only whitespace.
- `time_zone`: not empty, and `"Local"`, `"UTC"` or an IANA zone name, with its exact case (`"Asia/Seoul"`). An offset such as `"+09:00"` is not a zone name. If the runtime cannot tell whether a name exists (for example `Intl` is missing), accept it and say it was not checked.
- `device_name`: at most 64 characters, with no control characters. Spaces around it are ignored.
- `tools.expose`: `"allowed"` or `"all"`. `tools.prefix`: 0 to 16 characters from `A-Z a-z 0-9 _ -`.
- `config.on_invalid`: `"deny_all"` or `"keep_last"`.
- `run`:
  - `wait_seconds` is at least 1.
  - `tail_lines` and `keep_finished` are at least 0.
  - `prefer` is `"new"` or `"reuse"`.
  - `on_name_conflict` is `"suffix"` or `"error"`.
- `wait.default_seconds` is at least 1, `read.default_lines` is at least 0, and `file_read.default_lines` is at least 1.
- `log`:
  - `doc` is 1 to 32 characters from `a-z 0-9 . _ -`, starts with a letter or digit, and is not shaped like a terminal id: `t`, then a digit from 1 to 9, then only letters and digits (`t7`, `t2m`).
  - `size` and `summary_chars` are at least 1.
  - `on_failure` is `"warn"` or `"deny"`.
- `machines.allow`: names that are not empty, each listed once.
- `cwd_roots`: absolute paths only, either `/…` or `C:\…`, `C:/…` or `\\…`.
- `deny_paths`: no `\`, no empty elements (`a//b` and a trailing `/` are not allowed; a leading `/` is), and each element a valid pattern of Go's `path.Match`: `*`, `?`, and classes such as `[abc]`, `[a-z]` and `[^a-z]`, where a class must be closed and must not be empty, and a range must not run backward.
- `cwd_roots_empty`: `"allow"` or `"deny"`. `exec_timeout_seconds`: 1 to 600.
- Numbers are whole numbers.

### Machine settings

What should differ from `defaults` on one machine is kept by that machine itself, in its herdr-core. Every device that reaches the machine through hc-mcp follows the same settings, and this computer keeps its own the same way. The mod reads and writes them with `hc-mcp settings` (see "Running hc-mcp"), never in `config.json`.

The value is an object with any of `permissions`, `deny_paths`, `cwd_roots`, `cwd_roots_empty` and `exec_timeout_seconds`, in the same form as in `defaults` and under the same rules:

```json
{"permissions": {"own": {"kill": false}, "exec": true}, "deny_paths": ["*.pem", "**/secrets/**"]}
```

These rules decide what applies on a machine:

- Each permission switch is decided separately. A switch the machine sets wins, and a switch it does not set comes from `defaults`. For example, `"permissions": { "others": { "read": true } }` changes only that one switch.
- A list the machine sets replaces the global list as a whole, and an empty list stays empty. That means writing `"deny_paths": []` for a machine removes every protected pattern there.
- `null` or `{}` means that the machine sets nothing, and `defaults` applies.
- `defaults` belongs to each device, so what a machine leaves out may differ between devices.
- These settings never make a machine reachable. Only `machines` in each device's `config.json` does.
- While a machine's settings cannot be read, or are invalid (any other key makes them so), hc-mcp refuses every call that needs them. It does not fall back to `defaults`.
- A change made from this computer applies to the next call. Other devices follow it within 30 seconds.
- In WSL mode, this computer's herdr-core is the one inside the distribution. Windows has another one, so this computer has separate settings in each mode.

### Terminals

- hc-mcp starts every terminal with these labels: `owner=<owner>`, `purpose=<why the model runs it>`, and `herdr.space=<space id>` when it has a space for that machine. With that last label, herdr-app shows the terminal as a tab in that space. The label holds the id local to its machine: the id herdr-app shows for a space on another machine starts with `<machine>/`, and that prefix is not in the label.
- A terminal is own when its `owner` label equals `owner`. Anything that can run `hc` can set labels, so this is a convention and not proof of origin.
- Names are `<name_prefix><name>`, at most 32 characters from `a-z 0-9 - _`. `<name>` is chosen by the model, or made from the purpose. When the name is taken, a number is added (`-2`, `-3`, …). Names are unique only within a machine.
- A terminal on this computer is addressed `t7` or by name. A terminal on another machine is addressed `<machine>/t7` or `<machine>/<name>`.
- A command the model runs has the argv `[<COMSPEC>, "/d", "/s", "/c", "<command>"]` on Windows, where the first element is a full path such as `C:\WINDOWS\system32\cmd.exe`, and `["sh", "-c", "<command>"]` elsewhere; show the last element. Recognize the Windows form by its last four elements and a first element whose file name is `cmd.exe`, ignoring case. Any other argv is a terminal the model started without a command, which runs the machine's shell: show it as a shell, not by its argv.
- When its program ends, a terminal stays in herdr-core as finished, with its exit code and reason, until it is removed. Its tab in herdr-app closes. hc-mcp removes the oldest finished own terminals beyond `run.keep_finished` and never stops running ones.
- herdr-core describes a terminal with these fields, among others: `address`, `name` (or `null`), `labels`, `argv`, `cwd`, `state` (`"live"` or `"finished"`), `exit_code`, `signal` and `reason` (set once finished; `"exited"` for a normal exit), and `created_ms` and `finished_ms` (milliseconds since the epoch). `hc get --json <address>` shows them all for one terminal. Whether `terminals()` includes finished terminals depends on the herdr-app version, so list finished own terminals with `hc ls --all --json --label owner=<owner>` (its entries carry neither labels nor argv) and read each with `hc get --json <address>`. Check in the running app that `terminals()` entries carry these fields; for one that is missing, read it with `hc get --json <address>`.
- Tab titles in herdr-app are numbers, not terminal names, so this mod is the only place where a person sees the names. The model and the person use those names to talk about a terminal.

### Spaces

hc-mcp makes one space per machine, named `space_name`, whose first tab holds this mod. The terminals the model starts appear as the tabs after it. hc-mcp makes the space at the model's first `run` on that machine, or when the model calls hc-mcp's `panel` tool, and makes it again after the user closes it. Closing the mod's tab closes the space when it is the only tab there; when other tabs are left, `panel` puts the mod's tab back in front.

Every device that reaches a machine shows the same spaces and tabs there, and hc-mcp on each of them uses the same hc-mcp space. The record of which one that is lies in the machine's herdr-core, where a mod cannot read it. Find it in the live data instead: an hc-mcp space of a machine is an entry of `spaces()` with that `machine` (`null` for this computer) that has a tab with a pane in `panes()` whose `mod` is `hc-mcp`. Do not go by the names of the space or the tab, because people can rename both.

### Running hc-mcp

A mod cannot read herdr-core documents, so it runs hc-mcp to read and clear the activity log, and to read and write what each machine keeps for itself. Read `executable` and run `exec(<that path>, [<arguments>])`:

- `logs [--machine=<name>] [--limit=<n>]` prints the log as one JSON object, described under "Activity log". Without `--machine` it covers this computer and every allowed machine; without `--limit` it prints 200 entries.
- `clear-logs --id=<id> [--machine=<name>]` removes one entry. Pass the entry's `machine`, and leave `--machine` out when that is `null`.
- `clear-logs --machine=<name>` removes every entry about one machine.
- `clear-logs --all` removes everything `logs` can show, plus the log files that an earlier version may have left. Do not run `clear-logs` without any option.
- `settings --machine=<name>` prints `{"version":3,"settings":{…}}`, the settings that machine keeps. `settings` is `null` when it keeps none. When they are invalid, the object also has `error` with the reason, and the exit code is still 0. `--machine` is required. It works for a machine the settings do not allow, so its rules can be set before it is allowed.
- `settings --machine=<name> --set=<JSON> --version=<n>` replaces all of that machine's settings and prints `{"version":4}`. Pass the JSON as it is, without quotes around it, and as `<n>` the version you read. `--set=null` removes them all. When someone changed them since that version, when the JSON breaks a rule, or when the machine does not answer, nothing is written, the reason is on stderr and the exit code is 1.

Rules for running it:

- Write each option as one argument with `=`. `--machine=` with nothing after it means this computer.
- If `executable` does not exist, say that hc-mcp has not recorded its path yet and that restarting hc-mcp once records it.
- If the output of `logs` or `settings` is not one JSON object although the exit code is 0, hc-mcp is older than this mod: say that hc-mcp must be updated and its clients restarted. An exit code of 2, which means an unknown option, says the same for all of them.
- If `exec` rejects or the exit code is not 0, show the exit code and stderr. Do not retry on your own.
- `logs` can take over 5 seconds, and `clear-logs` and `settings` over 10 seconds, while a machine does not answer. Never start a run while the same copy's previous one is still going, and keep showing the entries you have until the new ones arrive.
- In WSL mode, check in the running app where the mod's local `exec` runs. `executable` holds a Windows path. If `exec` runs inside WSL, convert the path with `wslpath -u` and run it there through Windows interop.

### Activity log

hc-mcp records every tool call, including refused ones. It keeps an entry in the herdr-core of the machine the call was about, so calls that other devices made to that machine are in its log too. Calls not about one machine, calls about a machine the settings do not allow, and entries that could not be written on their machine stay on the computer that made the call. `logs` joins all of these into one list, removes duplicates and sorts it, so the mod only displays it.

```json
{
  "entries": [
    {"id":"…","ts":"2026-11-19T14:03:22.418+09:00","from":"laptop","tool":"run","machine":"edgexpert-dev","target":"edgexpert-dev/t7","args_summary":"{\"cmd\":\"make test\",\"purpose\":\"run the tests\"}","result":"ok"}
  ],
  "more": true,
  "errors": {"edgexpert": "hc doc.get: context deadline exceeded"}
}
```

- `entries`: newest first. In each entry:
  - `id`: an opaque string. Do not assume its length.
  - `ts`: when the call started, with a UTC offset. Parse it before you compare: offsets differ between devices and change with daylight saving time.
  - `from`: the `device_name` of the device that made the call. Absent when that device has none.
  - `tool`: the tool name without `tools.prefix`. `"cleanup"` marks a finished terminal that hc-mcp removed by itself.
  - `machine`: the machine name, `""` for this computer, or `null` when the call is not about one machine.
  - `target`: the terminal address or file path, or `""`.
  - `args_summary`: the arguments as compact JSON, cut to `log.summary_chars`, with file contents replaced by their size.
  - `result`: one of these four:
    - `"ok"`.
    - `"denied"`: refused by the settings.
    - `"error"`: failed for another reason.
    - `"pending"`: written before the call ran, under `log.on_failure: "deny"`. The result replaces it.
  - `detail`: present for `denied` and `error`. It is the message.
- `more`: whether older entries were left out. Run `logs` again with a larger `--limit` to get them.
- `errors`: the machines whose log could not be read, with the reason. `""` is this computer, including a `config.json` that could not be read. The entries of the other machines are still complete, and the exit code is still 0.
- Anything on stderr with exit code 0 is a note, such as how many malformed entries were skipped.
- `logs` connects only to machines the settings allow, unless `--machine` names one. What a machine logged while it was allowed stays on that machine after it is turned off.
- If `log.enabled` is false, hc-mcp records nothing new: say so above the entries that are still there.

### What earlier versions left

Any of these may be on this computer, whichever version the user had before. None of them needs to exist, so do not depend on one and do not mention one that is missing.

- `~/.config/hc-mcp/logs/`: log files. hc-mcp no longer writes or reads them, so the mod must not read them either. Leave them alone; `clear-logs --all` deletes them.
- `log.files` in `config.json`: settings of those files, accepted without any effect. Do not show them, do not report them as unknown, and leave them in the file.
- `per_machine.<name>` (a remote machine) and `local_machine` (this computer) in `config.json`: where the settings of one machine used to be, in the form described under "Machine settings". While one of them still sets a value, hc-mcp follows it on this computer and ignores what the machine keeps for itself. Offer to move it as described under "Settings"; do not move it without the user. One that sets nothing (`{}`, or only empty objects) has no effect.
- `monitor.space_name` in `config.json`: replaced by `space_name`. Remove it from `monitor` when you update the mod.
- `~/.config/hc-mcp/spaces.json`: hc-mcp no longer writes or reads it, and it does not know the spaces other devices made. The mod must not read it either. Leave the file alone.
- A second hc-mcp space on the same machine, made by another device. hc-mcp uses only one of them. Show it as described under "Spaces" in "What the mod does", and leave closing it to the user.
- hc-mcp tabs whose props have no `space`. They work, but see "Machine view" for the name they show.

## What the mod does

### Where the mod appears

The mod has three views. Read the props with `props()` or in `init(props, cx)` and pick the view from them:

- **Machine view**, when the props have a `machine` string (`typeof props?.machine === "string"`). hc-mcp opens the mod this way as the first tab of each machine's hc-mcp space, with the props `{"machine": "<name>", "space": "sp…"}` (`""` for the computer that opened it).
  - Every device that reaches the machine shows this same tab, and `props.machine` is only the name that the device which opened it uses. So take the machine from the entry of `spaces()` whose id, without any `<machine>/` prefix, equals `props.space`: its `machine`, or `""` when that is `null`. Look it up when rendering, because `spaces()` may fill in later. Use `props.machine` only when the props have no `space`, and show loading, not another machine's data, while the space is not listed yet.
  - Show that machine's name at the top, then its own terminals and its activity: run `logs` with `--machine=<that machine>`. Each machine has a space of its own—this computer is a managed machine too, not a global hub—so there is no control for picking another machine and no settings button here.
  - Keep the root container background square with no outer rounded corners or outer border, so layouts that use `corners` (such as Herdr's default `main` layout) cut the pane cleanly without disabling corner rounding.
  - Do not rename or move the tab. hc-mcp names it and keeps it first.
- **Global view (overlay)**, when the props have `overlay` (its overlay id), no `machine` string, and `view` is neither `"launcher"` nor `"remove"`. That is a copy opened with `mod.open`, which the command palette entry below runs, or the dialog that the global launcher opens.
  - Title it with `space_name`. Split it into two parts the user switches between: **Activity** (the logs of all machines as one list in time order, including entries whose `machine` is `null`, as described under "Activity log") and **Settings** (as described under "Settings"). Support an optional `tab` prop (`"activity"` or `"settings"`) so the global launcher can open directly to the section the user clicked. It shows no terminals.
  - In `mod.json`, add two command palette entries: `hc-mcp: Settings & Activity` (`"command": "mod.open"`, `"args": { "name": "hc-mcp" }`, `"words": "mcp settings activity log permissions"`), so the global view opens from any space, and `hc-mcp: Remove mod` (`"command": "hc-mcp.uninstall"`, no `args`, `"words": "remove uninstall delete clean reset"`), described under "Removing the mod". Give the overlay a size that fits the settings, through `mod.json` `"overlay"` for `mod.open` and through `width` and `height` for `openOverlay`; read `~/.config/herdr-app/AGENTS.md` for what these accept, and confirm the size in the app.
- **Always-visible global launcher**, when `props?.view === "launcher"`, or when the props have neither a `machine` string nor `overlay` (such as a layout block without props or `herdr-app check`).
  - Lives outside every machine space so global activity and settings are always one click away from any space.
  - Shows a clean, quiet summary at a glance: the official `hc-mcp` icon (see "Icon"), `hc-mcp`, and the count of currently running own terminals across machines (or a quiet idle state when 0). Do **not** show total recent call counts or routine settings warning counts on the launcher—those warnings belong inside Settings. Show a config error indicator on the launcher only when `config.json` is invalid.
  - For `denied` and `error` log entries, show **only unseen counts** since the user last viewed Global Activity (counting across all machines, including disabled or removed ones, so blocked attempts against disabled machines never go unnoticed). Run `logs` once a minute for this. Calls that other devices made count too. Keep the last-seen watermark (for example the latest seen entry's parsed timestamp or `id`) in `shared(...)` so opening or viewing Global Activity clears the badge immediately across every copy without writing `config.json`. When no watermark is stored yet on first launch, initialize it to the latest existing entry (or current time) so old historical logs do not light up the badge right away. Clicking opens the Global view overlay (`openOverlay({ mod: "hc-mcp", kind: "dialog", width, height, props: { tab } })` or `run("mod.open", { name: "hc-mcp" })`).
  - **Placement** (follow the layout rules in `~/.config/herdr-app/AGENTS.md`):
    - Preferred spot: a compact block in the sidebar right above `sidebar-footer` (outside the spaces list, at the same global level as Herdr's own Settings), with `"props": { "view": "launcher" }`. Match the sidebar's style and collapse to an icon with a compact status/warning indicator and tooltip when the sidebar is narrow (such as `< 160` px, as `sheet-side` and `workspace-chrome` do; check via `on_size_change` or `layout()`). If the sidebar is hidden (for example under `sidebar_button: "hide"`), the command palette entry remains available to open the global view. If the active layout has no sidebar, use an equivalent global bar or `floating` block that fits that layout.
    - Check the active layout (`shared("layout")`). If it is a personal layout, add the launcher block to it. Never edit Herdr's shipped read-only layouts (`main`, `terminals`, `win98`) directly, because Herdr resets them on restart: if a shipped layout is active, ask the user whether to clone it (`layout.clone`) and add the sidebar launcher block to the clone, or leave the shipped layout untouched and use a persistent floating launcher window instead (`openOverlay({ mod: "hc-mcp", props: { view: "launcher" }, kind: "window", key: "hc-mcp-launcher", keep: true })`, toggled from inside the Global view and closable when `props.overlay` is set).
- Settings exist only in the global view: they belong to hc-mcp on this computer, not to any one machine's space.
- Several copies run at once: the global launcher, one tab per machine, and maybe the global overlay. Each writes `config.json` as described under "Writing the settings", so they do not overwrite each other's changes.

### Settings

- Show and edit every setting above. Remote machines come from `machines()` in `herdr.d.ts`, which leaves out temporary ones. Also show the names in `machines.allow` or `per_machine` that it does not list, marked as unknown.
- For each machine, show what actually applies: whether it is reachable, each permission, the lists, and its space. Mark where each value comes from: one that the machine's own settings contain is set on the machine (`machines.overridden`), even when it equals the one in `defaults`; any other follows `defaults` (`machines.inherited`). The difference matters, because a later change of `defaults` does not reach a value set on the machine. Explain this once next to the rules (`machines.source_note`).
- Read a machine's own settings when its rules or warnings are shown, when `settings-changed` changes, and every 30 seconds while its rules are shown, because other devices can change them. Say next to the rules that they are kept on the machine and apply to every device (`machines.kept_note`).
- When a machine's settings cannot be read, show the reason (`machines.rules_unreadable`) and disable editing its rules. Never show `defaults`, or values read earlier, as if they applied. Whether the machine is reachable can still be changed.
- When `settings` reports `error`, show it (`machines.rules_invalid`) with the value as it is, and offer to remove all of the machine's settings after confirming (`machines.rules_clear`). The dialog says that the machine then follows `defaults`, which may allow more.
- **Moving settings out of `config.json`.** While `per_machine.<name>` or `local_machine` sets a value, show that machine's rules from there, read-only, with a note that they apply only on this computer and that what the machine keeps is ignored (`machines.legacy_note`), and a button to move them (`machines.move`):
  1. Read what the machine keeps. If that fails, show the reason and change nothing.
  2. Open a dialog that shows what will be moved and says that it then applies on every device that reaches the machine. If the machine already sets values of its own, show both side by side and let the user choose which to keep; do not merge them. For this computer in WSL mode, also say that the settings apply only in this mode (`machines.move_wsl`).
  3. If the user keeps those from `config.json`, write them with `settings --set`. Only after that succeeds, or when the user keeps the machine's own, remove the entry from `config.json`. If that last step fails, say so: the entry in `config.json` still applies, and the user can try again.
  4. When hc does not know the machine (its name is not in `machines()`), there is nowhere to move them: offer to remove them from `config.json` instead, after confirming.
- When a machine sets a list for the first time, start from a copy of the global list, so that adding one pattern does not silently drop the global ones. After that, what the user removes stays removed.
- Offer a way back for every value. A value is a switch, a number, a string or a whole list.
  - In `config.json`, outside `per_machine`, `local_machine` and `monitor`, show "Use default" (`common.use_default`) for a value that differs from its default above. It removes the key, so that default applies again. Two lists are equal when they hold the same entries, in any order. A value set to exactly its default gets no such action: show it as the default.
  - In a machine's own settings, show "Follow global" (`machines.follow_defaults`) for every value set there, also when it equals the one in `defaults`. It removes the key, so the value from `defaults` applies, now and after later changes. Only this action and `machines.rules_clear` remove a key: when the user changes a value to the one in `defaults`, keep it as set on the machine.
  - Remove every object that the removal leaves empty, such as `run` or `permissions.others`. When nothing is left of a machine's own settings, write `null`.
  - Offer no such action for keys this prompt does not list.
- Validate with the rules above before saving, and show the problem instead of saving invalid settings.
- Show a warning next to each of these for as long as it is on:
  - The local machine reachable with `own.run` or `exec` on: a shell can edit `config.json`, so hc-mcp's settings no longer protect themselves.
  - `run` or `exec` on any machine: a shell there can reach other terminals and machines through `hc` or `ssh` without hc-mcp, and change the settings that machine keeps.
  - `exec`, or `allow_without_space`: what the model runs this way is not shown in herdr-app.
  - Any `others` permission: the model can touch terminals it did not start, including the user's agents.
  - A machine whose `deny_paths` lacks any of the four default patterns, or with `file_write` or `file_edit` on.
  - `update.tool`: the model can replace the hc-mcp executable.

### Writing the settings

For `config.json`:

- Write with `writeTextFile(path, text, expected)`. Pass the exact text you read, or `null` when there was no file. It replaces the file in one step, and only if nobody changed it since you read it. If it rejects, read the file again: if the text changed, apply the user's change to what is there now and try again; if it did not, the write failed for another reason, so show the error.
- `~/.config/hc-mcp/` exists once hc-mcp has run on this computer. If it does not exist, say so instead of creating it.
- Change only the keys the user changed. Keep every other key as it is. Writing the whole file back with your own indentation is fine. A key this prompt does not list, not even as retired, may come from a newer hc-mcp than the one this mod was built for: keep it, do not block saving, and suggest giving an agent the current `~/.config/hc-mcp/MOD_PROMPT.md` to update the mod. Never add a key outside `monitor`.
- A file that is not valid JSON cannot be edited key by key. Show the parse error, and let the user fix the file or, after confirming, replace it with `{}` (every default).

For a machine's own settings:

- Start from the object and version you last read, change only what the user changed, and write the whole object with `settings --set`. Use the version it prints for the next write, and never run two writes for the same machine at once.
- If the exit code is 1, read the settings again. If the version changed, apply the user's change to what is there now and try again; if it did not, show stderr and the value that still applies.

### Spaces

In the global view's settings, show for each reachable machine the state of its hc-mcp space, found as described under "Spaces" in the contract:

- One: it is open (`machines.space_open`).
- More than one: hc-mcp uses only one of them. Name them, and say that asking the model to open the hc-mcp panel shows the one in use, so that the user can close the others (`machines.space_several`).
- None, and `machines()` gives `ready` as that machine's `layout`: say that hc-mcp makes the space at the next `run` on that machine when there is none, and that asking the model to open the hc-mcp panel brings back the space and its mod tab now (`machines.space_none`).
- None, while that `layout` is `loading`: show loading. While it is `unavailable`, or the machine is not in `machines()`: say that its spaces cannot be read now (`machines.space_unknown`), not that there is no space.

### Terminals

In the machine view, show that machine's own terminals, newest first.

- Running: name, address, purpose, how long it has run. Clicking it peeks at it (`terminal.peek`).
- Finished: name, purpose, command, exit code and reason, how long it ran, and the last `run.tail_lines` lines of its output on request. `hc read <address> --lines <n>` prints the screen plus `n` lines of history above it, so drop the blank lines at the end and keep the last ones. Mark failures (a nonzero exit code, or a reason other than a normal exit). A button removes it (`hc rm <address>`).
- `terminals()` updates live, so do not poll it. Poll `hc` only for what it leaves out.

### Activity log

- Show the most recent 200 entries, newest first, and older ones on request: time, tool, machine, target, result, the `from` device when there is one, and the summary and detail on request. Show `ts` as written: it is in the `time_zone` of the device that made the call. Add its offset when it differs from that of the entries next to it. Make `denied` and `error` stand out. Show `pending` as still running.
- The global view shows one list with the entries of every machine, in time order. Do not split it by machine.
- Let the user filter by result, and by `from` when the loaded entries carry more than one value of it (an absent `from` is a choice too).
- Show the machines in `errors` above the list with their reasons, next to the entries that could be read.
- In the global view, define **active** machines as currently reachable machines: this computer (`""`) when `machines.local` is true, plus remote machines currently in `machines()` when `machines.all_remote` is true or their name is in `machines.allow`.
  - Default the machine filter to **Active**: active machines plus entries whose `machine` is `null` (non-machine calls).
  - When the loaded entries include calls for inactive (disabled or removed) machines that the current filter hides, show a banner above the list reporting how many inactive-machine entries are hidden, highlighting how many of them are `denied` (so blocked attempts against a disabled machine never go unnoticed), with a button to switch to **All**.
  - Offer machine filter choices for **Active**, **All**, **No machine** (`machine: null`), each active machine, and (visually separated or muted) inactive machines that appear in the loaded log or config so the user can still inspect a specific past machine's history. When one machine is chosen, run `logs` with `--machine=<name>`: for an inactive machine this is the only way to read what is kept on it. When hc no longer knows that machine, only the entries kept on this computer are left; show them without treating the error as a failure.
  - Whenever an entry for an inactive machine is shown (under **All** or when filtered to that machine), mark its machine name with a subtle badge: `off` if the machine is still in `machines()`, or `removed` if it is not.
- Let the user delete entries at three levels. Each asks for confirmation, says that the entries cannot be restored, and, when they are about a remote machine, that they disappear on every device that reaches it:
  - **One entry**: an action on each entry runs `clear-logs` with `--id` and that entry's `machine`.
  - **One machine**: an action in the machine view, and in the global view while one machine is chosen in the filter, runs `clear-logs` with `--machine`. Name the machine in the dialog.
  - **Everything**: "Clear activity log" in the Danger Zone.
  - Afterwards, run `logs` again whatever the exit code was, because some entries may be gone even when a machine failed. Show stderr when the exit code is not 0.

### Staying current

- Terminals and spaces: rely on the live data in `herdr.d.ts`.
- `config.json`, `settings-changed` and `locales/`: wait on `watchFolder` for `~/.config/hc-mcp/`, and reload what changed (including added or edited `*.json` files under `locales/`). Reload everything each time a watch starts, and when a batch contains the folder itself. On Windows, paths may use `\` and any case, so compare them that way. If the folder does not exist yet or the watch fails, fall back to a slow timer.
- In WSL mode, `watchFolder` can wait forever without reporting a change or failing, for the Windows hc-mcp folder as well as for Linux paths. Do not rely on it there: while a view is shown, reload `config.json`, `settings-changed` and `locales/` every 5 seconds.
- Activity log: nothing reports a new entry. Run `logs` when a view that shows the log opens, and every 15 seconds while it is shown. Do not run it for a view that is not shown, except for the launcher's count.

### Icon

Save the official monochrome hc-mcp glyph below to `~/.config/herdr-app/mods/hc-mcp/icon.svg` and render it with `svg("mods/hc-mcp/icon.svg")` so Herdr tints it to match both light and dark themes:

```svg
<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
  <rect x="2.5" y="4" width="19" height="16" rx="3"/>
  <path d="M8.5 4.25V19.75"/>
  <circle cx="5.5" cy="9" r="1.15" fill="currentColor" stroke="none"/>
  <path d="M11.75 9.5L14.5 12L11.75 14.5"/>
  <path d="M15.75 14.5H18.5"/>
</svg>
```

### Localization

hc-mcp ships file-based UI translation catalogs under `~/.config/hc-mcp/locales/` (by default `en.json` and `ko.json`), written on every start. Any extra `*.json` files placed in that folder are preserved by hc-mcp so new languages can be added without modifying or rebuilding the mod.

- **Catalog format**: Each `*.json` file contains `_meta` (`{ "code": "ko", "name": "한국어", "english_name": "Korean" }`) and 2-level nested string sections (`common`, `launcher`, `nav`, `machine_view`, `activity`, `settings`, `machines`, `fields`, `warnings`, `remove_dialog`, `danger_zone`). Placeholders use `{name}` syntax (for example `"{count} running"`).
- **Dynamic discovery**: Read `~/.config/hc-mcp/locales/en.json` when building the mod so your UI strings use its keys through a `t(key, params, fallback)` helper (`section.name` lookup, falling back to `en.json`, then `fallback`). At runtime, scan `~/.config/hc-mcp/locales/` with `readdir` and load `*.json` files with `readFile` from `fs/promises` (skipping malformed files gracefully; fall back to the filename stem if `_meta.code` or `_meta.name` is missing). Reload locales when `watchFolder` reports changes under `locales/`.
- **Language selector**: Provide a language selector in Global Settings (showing each discovered locale's `_meta.name` and code), stored under `monitor.language` in `config.json` (default `"en"`). Keep technical identifiers untranslated in every language: `hc-mcp`, `config.json`, config key names (`deny_paths`, `cwd_roots`, `tools.prefix`, `own.run`, etc.), tool names, terminal addresses, and log `result` values (`ok`, `denied`, `error`, `pending`). `mod.json` `"palette"` titles are static JSON read by Herdr and stay in English.
- **Adding a new language (for users and coding agents)**: To add another language locally without editing mod code, copy `~/.config/hc-mcp/locales/en.json` to `~/.config/hc-mcp/locales/<code>.json`, update `_meta` (`code`, `name`, `english_name`), and translate the string values while preserving `{placeholder}` tokens and technical identifiers. The new language appears in Settings automatically and is preserved across hc-mcp startups and updates.

### Danger Zone

Give the **Danger Zone** a section of its own in the global view's Settings, placed last and visibly apart from the other settings (for example with a red accent). If Settings is split into sections that the user switches between, the Danger Zone is one of them and is shown only while it is selected; do not append it to the other sections. It holds three actions. Each one opens a confirmation dialog first, and its confirm button is red. Nothing happens on a single click.

1. **Clear activity log**
   - The dialog says that the activity log of this computer and of every allowed machine is deleted and cannot be restored, and that it disappears on every device that reaches those machines. Name the machines. It also says that settings are not changed, and that hc-mcp keeps recording new calls while logging is on.
   - On confirm, run `clear-logs --all` as described under "Running hc-mcp". It prints `removed <n> log files` and `removed <n> entries`. If it cannot reach a machine, it still clears the rest, writes the failures to stderr and exits with code 1.
   - On exit code 0, show how many entries were removed. On exit code 1, show which machines failed. In both cases, move the unseen `denied`/`error` watermark to now and reload the log.
2. **Reset settings**
   - The dialog says that every setting in `config.json` returns to its default, and that the defaults reach no machine at all (`machines.local` is false and `machines.allow` is empty). It also says that a running hc-mcp applies this from its next call, that `monitor` (the mod's own settings, such as the language) is kept, and that what each machine keeps for itself stays too, while machine settings still in `config.json` are removed (`danger_zone.reset_keeps_machines`). If `config.json` is not valid JSON, it says instead that `monitor` cannot be kept and the file becomes `{}`.
   - On confirm, write `config.json` as an object that holds only `monitor`, or `{}` when there is no `monitor` or the file is not valid JSON, with `writeTextFile` as under "Writing the settings". This also removes keys this prompt does not list.
   - When there is no `config.json`, every setting is already at its default: disable the action and say so.
3. **Remove hc-mcp mod**: the button described under "Removing the mod".

### Removing the mod

Provide a removal action so the user can cleanly strip hc-mcp's UI from herdr-app—either to rebuild from scratch after a large herdr-app change, or to stop using hc-mcp.

- **Entry points**:
  - Command palette entry `hc-mcp: Remove mod` (`"command": "hc-mcp.uninstall"`, no `args`, `"words": "remove uninstall delete clean reset"`). Listen with `nextCommand()` on shown copies; when `"uninstall"` arrives, open the removal confirmation dialog (`openOverlay({ mod: "hc-mcp", props: { view: "remove" }, kind: "dialog", ... })`). Because every shown copy receives a mod command at once, deduplicate (for example with a module-level flag or timestamp) so only one dialog opens.
  - A `Remove hc-mcp mod` button in the Danger Zone of the global view's Settings (see "Danger Zone") that opens the same confirmation dialog, so removal still works when no launcher or machine tab is visible (for example when the sidebar is hidden).
- **Confirmation**: Always show a confirmation dialog (`props?.view === "remove"`) listing what will be removed and what will be kept, with an optional checkbox (off by default) to also clear `monitor` from `config.json`. Never remove anything on a single click.
- **What confirmed removal does, in order**:
  1. If the user checked the option, remove the `monitor` key from `config.json` through `writeTextFile` as under "Writing the settings". Leave every other key in `config.json` intact.
  2. Remove any `hc-mcp` entries (`content?.mod === "hc-mcp"`, both in `children` and in `floating`—note that `floating` items omit `"type"`) from personal layout files under `${appHome()}/layouts/`. Skip Herdr's shipped layouts (`main`, `terminals`, `win98`, or any layout listed as `"layout:<name>"` in `${appHome()}/installed.json`). Apply the updated active personal layout via `run("layout.set", { layout })` and write any other modified personal layout files with `writeTextFile`.
  3. Close open `hc-mcp` mod panes and tabs: for each pane in `panes()` with `mod === "hc-mcp"`, close its tab with `run("tab.close", { id: p.tab, confirmed: true })` when it is the tab's only pane (if that was the space's only tab, Herdr closes the empty space automatically; any space that still has running terminals stays open so terminals are not killed), or close only that pane with `run("pane.close", { pane: p.pane })` when the tab is split.
  4. If a persistent floating launcher window (`keep: true`) is open, close it with `closeOverlay` (track its overlay id in `shared(...)`) so Herdr clears its kept state.
  5. Close any other open `hc-mcp` overlay (such as the global overlay) with `closeOverlay`, delete `${appHome()}/mods/hc-mcp/` recursively using `readdir(..., { withFileTypes: true })`, `unlink`, and `rmdir` from `fs/promises` (`fs/promises` has no `rm`), post a `notify` toast confirming removal and noting that `~/.config/hc-mcp/` (`config.json`, `locales/`, `MOD_PROMPT.md`), the activity log and the settings each machine keeps were preserved, and close the confirmation dialog last with `closeOverlay` so the removal task is not canceled before deletion completes.
- **What it keeps**: Never delete `~/.config/hc-mcp/` or anything inside it (such as `config.json`, `locales/` and `MOD_PROMPT.md`). The user can either rebuild the mod cleanly from `~/.config/hc-mcp/MOD_PROMPT.md` with their settings intact, or remove the hc-mcp binary and `~/.config/hc-mcp/` to uninstall completely.

## Do not

- Do not act for the model: the mod never starts terminals, sends input, or runs commands on its behalf. It shows, removes finished terminals, edits settings and clears the log when the user asks.
- Do not make, close or change spaces or tabs, except closing hc-mcp's own mod tabs or panes during the user-confirmed removal action under "Removing the mod". hc-mcp manages its spaces.
- Do not change terminal labels.
- Do not touch other mods, Herdr's shipped read-only layouts, or Herdr's generated files (`AGENTS.md`, `*.d.ts`, `frame/`), and write nothing in `~/.config/hc-mcp/` other than `config.json`. Only edit a personal layout (or clone a shipped layout with the user's approval) to place or remove the global launcher. Run no hc-mcp command other than `logs`, `clear-logs` and `settings`, as under "Running hc-mcp". Run `clear-logs` only after the user confirms, and `settings --set` only for a change the user made.
