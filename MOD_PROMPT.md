# Build the hc-mcp monitor mod for herdr-app

Give this whole file to a coding agent running on the computer where herdr-app is installed. The agent builds a herdr-app mod that shows what hc-mcp does and edits its settings.

hc-mcp writes this file to `~/.config/hc-mcp/MOD_PROMPT.md` every time it starts, so that copy always matches the installed hc-mcp. If the mod breaks after a herdr-app update, or after hc-mcp is updated, give the file to the agent again. If a mod built from an earlier copy exists, update that mod instead of building a second one, and keep what it stored under `monitor`.

---

You are building a herdr-app mod for hc-mcp. hc-mcp is an MCP server that gives AI models access to this computer and to other machines through herdr-core (`hc`). The point of hc-mcp is that people can see and control that access in herdr-app. This mod is where they do it: it shows the terminals the model started and the log of every call the model made, and it edits hc-mcp's settings.

## Before you start

1. Read `~/.config/herdr-app/AGENTS.md`, `~/.config/herdr-app/herdr.d.ts` and `~/.config/herdr-app/gpui-kit.d.ts`, and follow them. They describe the herdr-app version installed here and they take precedence over anything you remember. Do not edit them.
2. Put the mod in `~/.config/herdr-app/mods/hc-mcp/`, unless the user picks another name.
3. `herdr-app check` runs `init()` for real. While `checking()` is true, do not write files, run `exec` or `hc`, or create spaces.
4. You are not done until `herdr-app check ~/.config/herdr-app/mods/<name>` passes and the mod works in the running app.

Everything hc-mcp guarantees to the mod is in the next section. Do not read or depend on anything else about hc-mcp.

## The contract

### Files

All in `~/.config/hc-mcp/` (on Windows, `%USERPROFILE%\.config\hc-mcp\`):

- `config.json`: the settings. hc-mcp only reads it; people and this mod write it. It may not exist, in which case every default below applies.
- `logs/`: the activity log, described below.
- `update.json` and `MOD_PROMPT.md`: hc-mcp's own files. Leave them alone.

hc-mcp checks `config.json` again before each tool call, so a saved change applies to the next call without a restart. Two exceptions: `tools.prefix` applies only when hc-mcp restarts, and some clients only see newly allowed tools after a restart, because they ignore the notice that the tool list changed.

### Settings file

JSON, UTF-8. This is every key, with its default:

```json
{
  "owner": "hc-mcp",
  "name_prefix": "mcp-",
  "allow_without_space": false,
  "time_zone": "Local",
  "tools": { "expose": "allowed", "prefix": "" },
  "config": { "on_invalid": "deny_all" },
  "run": { "wait_seconds": 170, "tail_lines": 50, "prefer": "new", "keep_finished": 20, "on_name_conflict": "suffix" },
  "wait": { "default_seconds": 170 },
  "read": { "default_lines": 200 },
  "file_read": { "default_lines": 2000 },
  "log": {
    "enabled": true, "doc": "hc-mcp-log", "size": 500, "summary_chars": 200, "on_failure": "warn",
    "files": { "enabled": true, "max_bytes": 10485760, "retention_days": 30 }
  },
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

A key that is missing takes its default. Any key that is not in this list makes the whole file invalid, except inside `monitor`. `monitor` belongs to this mod: hc-mcp never reads what is in it. Keep all of the mod's own settings there.

What the keys mean:

- `owner`: the value of the `owner` label on terminals that hc-mcp starts. Terminals with this label are "own" terminals.
- `name_prefix`: the prefix of the names of those terminals.
- `allow_without_space`: allow `run` on a machine that has no `space_id`. Terminals started that way are not shown in herdr-app.
- `time_zone`: the zone for every time hc-mcp writes. `"Local"`, `"UTC"` or an IANA name such as `"Asia/Seoul"`.
- `tools.expose`: `"allowed"` lists only the tools that some reachable machine allows. `"all"` lists every tool and refuses disallowed calls when they are made.
- `tools.prefix`: a prefix for every tool name, for clients that do not group tools by server.
- `config.on_invalid`: what happens when hc-mcp finds an invalid `config.json` while running. `"deny_all"` refuses every call; `"keep_last"` keeps the last valid settings. If the file is invalid when hc-mcp starts, hc-mcp does not start.
- `run`: `wait_seconds` is how long `run` waits for a command; `tail_lines` is how many output lines it returns; `prefer` tells the model to start a new terminal per command (`"new"`) or reuse one shell (`"reuse"`); `keep_finished` is how many finished own terminals hc-mcp keeps per machine before it removes the oldest (0 keeps all); `on_name_conflict` gives a name that is taken a number (`"suffix"`) or refuses it (`"error"`).
- `wait.default_seconds`, `read.default_lines`, `file_read.default_lines`: default limits of those tools.
- `log`: the activity log. `doc` is a document in the local herdr-core that holds the most recent `size` entries; `summary_chars` is the length limit of `args_summary` and `detail`; `on_failure` either runs a call whose log entry could not be written and warns (`"warn"`), or refuses it (`"deny"`). `files` is the file log the mod reads.
- `update.check`: hc-mcp asks GitHub for a newer release once a day. `update.tool`: the model may update hc-mcp itself.
- `machines`: which machines the model can reach. `local` is this computer. A remote machine is reachable when `all_remote` is true or its name is in `allow`. Remote machine names are the ones `hc machine ls` shows. An entry in `per_machine` does not make a machine reachable.
- `defaults`: what applies on every reachable machine unless overridden:
  - `permissions.own` covers terminals with this `owner` label: start (`run`), read, wait for, list, send input to, and kill or remove them.
  - `permissions.others` covers every other terminal, such as the user's own shells and agents.
  - `exec` runs a command that is not shown in herdr-app. `file_read`, `file_write` and `file_edit` act on files.
  - `deny_paths`: path patterns the file tools refuse. Elements are separated by `/`. `*`, `?` and `[...]` match within one element, and `**` matches any number of elements. A pattern that does not start with `/` matches at any depth, so `*.pem` matches every `.pem` file. Windows paths are matched without regard to case.
  - `cwd_roots`: the folders where `run` and `exec` may start. An empty list means anywhere when `cwd_roots_empty` is `"allow"`, and nowhere when it is `"deny"`.
  - `exec_timeout_seconds`: the time limit of `exec`.
- `per_machine.<name>` overrides `defaults` for one remote machine, and `local_machine` does the same for this computer. Both take `space_id` and any of `permissions`, `deny_paths`, `cwd_roots`, `cwd_roots_empty` and `exec_timeout_seconds`.

These rules decide what applies on a machine:

- Each permission switch is decided separately. A switch set in the override wins, and a switch that is not set comes from `defaults`. For example, `"permissions": { "others": { "read": true } }` changes only that one switch.
- A list set in the override replaces the global list as a whole, and an empty list stays empty. That means writing `"deny_paths": []` for a machine removes every protected pattern there.
- `space_id` exists only per machine. There is no global one.

hc-mcp refuses a file that breaks any of these rules:

- `owner`: 1 to 64 characters from `A-Z a-z 0-9 . _ -`.
- `name_prefix`: 0 to 16 characters from `a-z 0-9 _ -`.
- `time_zone`: not empty, and a name the system knows.
- `tools.expose`: `"allowed"` or `"all"`. `tools.prefix`: 0 to 16 characters from `A-Z a-z 0-9 _ -`.
- `config.on_invalid`: `"deny_all"` or `"keep_last"`.
- `run`:
  - `wait_seconds` is at least 1.
  - `tail_lines` and `keep_finished` are at least 0.
  - `prefer` is `"new"` or `"reuse"`.
  - `on_name_conflict` is `"suffix"` or `"error"`.
- `wait.default_seconds` is at least 1, `read.default_lines` is at least 0, and `file_read.default_lines` is at least 1.
- `log`:
  - `doc` is 1 to 32 characters from `a-z 0-9 . _ -`, starts with a letter or digit, and is not shaped like a terminal id (`t` followed only by digits).
  - `size` and `summary_chars` are at least 1.
  - `on_failure` is `"warn"` or `"deny"`.
  - `files.max_bytes` is at least 1024, and `files.retention_days` is at least 1.
- `machines.allow`: names that are not empty, each listed once. `per_machine` keys are not empty either.
- `cwd_roots`: absolute paths only, either `/…` or `C:\…`, `C:/…` or `\\…`.
- `deny_paths`: no `\`, no empty elements (`a//b` and a trailing `/` are not allowed; a leading `/` is), and valid patterns.
- `cwd_roots_empty`: `"allow"` or `"deny"`. `exec_timeout_seconds`: 1 to 600.
- Numbers are whole numbers.

### Terminals

- hc-mcp starts every terminal with these labels: `owner=<owner>`, `purpose=<why the model runs it>`, and `herdr.space=<space_id>` when that machine has a `space_id`. With that last label, herdr-app shows the terminal as a tab in that space. A space id is the id local to its machine: the id herdr-app shows for a space on another machine starts with `<machine>/`, and that prefix is not part of the id.
- A terminal is own when its `owner` label equals `owner`. Anything that can run `hc` can set labels, so this is a convention and not proof of origin.
- Names are `<name_prefix><name>`, at most 32 characters from `a-z 0-9 - _`. `<name>` is chosen by the model, or made from the purpose. When the name is taken, a number is added (`-2`, `-3`, …). Names are unique only within a machine.
- A terminal on this computer is addressed `t7` or by name. A terminal on another machine is addressed `<machine>/t7` or `<machine>/<name>`.
- The command a terminal runs is the last element of its argv: `["cmd.exe", "/d", "/s", "/c", "<command>"]` on Windows and `["sh", "-c", "<command>"]` elsewhere. A terminal the model started without a command runs the machine's shell.
- When its program ends, a terminal stays in herdr-core as finished, with its exit code and reason, until it is removed. Its tab in herdr-app closes. hc-mcp removes the oldest finished own terminals beyond `run.keep_finished` and never stops running ones.
- Tab titles in herdr-app are numbers, not terminal names, so this mod is the only place where a person sees the names. The model and the person use those names to talk about a terminal.

### Activity log

hc-mcp records every tool call, including refused ones. The mod reads the file log, not the document in herdr-core, because a mod cannot read core documents without a helper process.

- Location: `~/.config/hc-mcp/logs/`. If `log.enabled` or `log.files.enabled` is false, nothing is written there: say so instead of showing an empty log.
- Files are named by date, in `time_zone`: `YYYY-MM-DD.jsonl`. When a file would grow past `log.files.max_bytes`, the next ones are `YYYY-MM-DD.1.jsonl`, `YYYY-MM-DD.2.jsonl`, and so on. Newer entries are at the end of the file with the highest number for the latest date. hc-mcp deletes files older than `log.files.retention_days`.
- Each line is one JSON object:

```json
{"id":"…","ts":"2026-11-19T14:03:22.418+09:00","tool":"run","machine":"edgexpert-dev","target":"edgexpert-dev/t7","args_summary":"{\"cmd\":\"make test\",\"purpose\":\"run the tests\"}","result":"ok"}
```

  - `id`: an opaque string. Do not assume its length.
  - `ts`: when the call started, with a UTC offset. Parse it before you compare: offsets change with daylight saving time.
  - `tool`: the tool name without `tools.prefix`. `"cleanup"` marks a finished terminal that hc-mcp removed by itself.
  - `machine`: the machine name, `""` for this computer, or `null` when the call is not about one machine.
  - `target`: the terminal address or file path, or `""`.
  - `args_summary`: the arguments as compact JSON, cut to `log.summary_chars`, with file contents replaced by their size.
  - `result`: one of these four:
    - `"ok"`.
    - `"denied"`: refused by the settings.
    - `"error"`: failed for another reason.
    - `"pending"`: written before the call ran, under `log.on_failure: "deny"`.
  - `detail`: present for `denied` and `error`. It is the message.
- A `pending` line is followed later by a line with the same `id` and the result. The last line with an `id` is that call's result.
- A file can be larger than `readTextFile` allows. Read with `readFile` from `fs/promises`.

## What the mod does

### Settings

- Show and edit every setting above. Machines come from `hc machine ls` (or `machines()` in `herdr.d.ts`); show the ones in `per_machine` or `machines.allow` that `hc` does not know as well.
- For each machine, show what actually applies: whether it is reachable, each permission, the lists, and its space. Mark which values come from an override.
- When a machine gets its first override of a list, start from a copy of the global list, so that adding one pattern does not silently drop the global ones. After that, what the user removes stays removed.
- Validate with the rules above before saving, and show the problem instead of saving an invalid file.
- Warn, next to the switch, when the user turns these on:
  - The local machine: if `run` or `exec` is also allowed there, a shell can edit `config.json`, so hc-mcp's settings no longer protect themselves.
  - `run` or `exec` on any machine: a shell there can reach other terminals and machines through `hc` or `ssh` without hc-mcp.
  - `exec`, or `allow_without_space`: what the model runs this way is not shown in herdr-app.
  - Any `others` permission: the model can touch terminals it did not start, including the user's agents.
  - Removing `deny_paths` entries, `file_write` or `file_edit`.
  - `update.tool`: the model can replace the hc-mcp executable.

### Writing the settings

- Write with `writeTextFile(path, text, expected)`. Pass the exact text you read, or `null` when there was no file. It replaces the file in one step, and only if nobody changed it since you read it. If it rejects, read the file again, apply the user's change to what is there now, and try again.
- Change only the keys the user changed. Keep every other key as it is, including ones this prompt does not list: a newer hc-mcp may have added them. Never add a key outside `monitor`.
- A file that is not valid JSON cannot be edited key by key. Show the parse error, and do not overwrite the file unless the user says to.

### Spaces

A machine needs a `space_id` before the model can start terminals there (unless `allow_without_space`).

- Offer to prepare a space for a machine. Use a name the user can recognize; if a space with that name already exists on that machine, use it instead of making another.
- Before creating a space with a folder on another machine, make sure the folder exists there (for example `mkdir -p` through `exec` with `on`), since a space cannot be created in a missing folder.
- Create it with the `space.new` command, without taking focus, then find it in `spaces()` by machine and name. Store its id without the `<machine>/` prefix: `per_machine.<machine>.space_id`, or `local_machine.space_id` for this computer.
- Show when a stored `space_id` is not among the open spaces.

### Terminals

Show own terminals on every machine, newest first, grouped or filtered by machine.

- Running: name, address, purpose, how long it has run. Clicking it shows it in the app (for example with `pane.focus` or `terminal.peek`).
- Finished: name, purpose, command, exit code and reason, how long it ran, and the last lines of its output on request (`hc read <address> --lines <n>`). Mark failures (a nonzero exit code, or a reason other than a normal exit). A button removes it (`hc rm <address>`).
- `terminals()` already includes labels and updates live, so do not poll it. Look at one entry in the running app to see which fields hold the start and end times.

### Activity log

- Show the most recent entries, newest first: time, tool, machine, target, result, and the summary and detail on request. Make `denied` and `error` stand out. Show `pending` as still running.
- Let the user filter by result and machine.

### Staying current

- Terminals and spaces: rely on the live data in `herdr.d.ts`.
- Settings and log: wait on `watchFolder` for `~/.config/hc-mcp/`, and reload what changed. If the folder does not exist yet or the watch fails, fall back to a slow timer.

## Do not

- Do not act for the model: the mod never starts terminals, sends input, or runs commands on its behalf. It shows, removes finished terminals, prepares spaces and edits settings.
- Do not change terminal labels.
- Do not touch other mods, herdr-app's own files, or anything in `~/.config/hc-mcp/` other than `config.json`.
