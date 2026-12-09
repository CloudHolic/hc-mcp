# Build the hc-mcp monitor mod for herdr-app

Give this whole file to a coding agent running on the computer where herdr-app is installed. The agent builds a herdr-app mod that shows what hc-mcp does and edits its settings.

hc-mcp writes this file to `~/.config/hc-mcp/MOD_PROMPT.md` every time it starts, so that copy always matches the installed hc-mcp. If the mod breaks after a herdr-app update, or after hc-mcp is updated, give the file to the agent again. If a mod built from an earlier copy exists, update that mod instead of building a second one, and keep what it stored under `monitor`.

---

You are building a herdr-app mod for hc-mcp. hc-mcp is an MCP server that gives AI models access to this computer and to other machines through herdr-core (`hc`). The point of hc-mcp is that people can see and control that access in herdr-app. This mod is where they do it: it shows the terminals the model started and the log of every call the model made, and it edits hc-mcp's settings.

## Before you start

1. Read `~/.config/herdr-app/AGENTS.md`, `~/.config/herdr-app/herdr.d.ts` and `~/.config/herdr-app/gpui-kit.d.ts`, and follow them. They describe the herdr-app version installed here and they take precedence over anything you remember. Do not edit them.
2. Put the mod in `~/.config/herdr-app/mods/hc-mcp/`. hc-mcp opens it by that folder name, so do not pick another one. Set `mod.json` `"place": "none"`: the mod appears where hc-mcp opens it, in the global launcher slot you set up, and in the global overlay (see "Where the mod appears").
3. `herdr-app check` runs `init()` for real. While `checking()` is true, do not write files or run `exec` or `hc`.
4. You are not done until `herdr-app check ~/.config/herdr-app/mods/hc-mcp` passes and the mod works in the running app. The check renders once with no live data, so also look at the mod in the app (`herdr-app shot` captures the window) to confirm what this prompt asks you to confirm there. If `spaces.json` (below) records a space for this computer whose tab is open, look at the mod there. Otherwise open a copy for testing with `herdr-app do tab.new '{"mod":"hc-mcp","props":{"machine":""}}'` and close that tab when you are done. Look at the global view with `herdr-app do mod.open '{"name":"hc-mcp"}'`, and close it with `herdr-app do overlay.close '{}'`. Also confirm that the always-visible global launcher appears cleanly in the window (including when the sidebar is collapsed, if placed in the sidebar) and opens the global view. Do not create, close or change hc-mcp's spaces yourself.

Everything hc-mcp guarantees to the mod is in the next section. Do not read or depend on anything else about hc-mcp.

## The contract

### Files

All in `~/.config/hc-mcp/` (on Windows, `%USERPROFILE%\.config\hc-mcp\`):

- `config.json`: the settings. hc-mcp only reads it; people and this mod write it. It may not exist, in which case every default below applies.
- `logs/`: the activity log, described below.
- `spaces.json`: the spaces hc-mcp made, described under "Spaces". hc-mcp writes it; the mod only reads it.
- `locales/`: JSON translation catalogs for the mod's UI, described under "Localization". hc-mcp writes the bundled ones (`en.json`, `ko.json`, etc.) on every start and preserves any extra `*.json` files added by the user. The mod only reads this folder.
- `executable`: the absolute path of the hc-mcp executable, with no trailing newline. hc-mcp writes it every time its server starts. The mod only reads it, to run `clear-logs` (see "Danger Zone").
- `update.json` and `MOD_PROMPT.md`: hc-mcp's own files. Leave them alone.

On Windows when Herdr runs in WSL mode (`settings()?.wsl` is set), hc-mcp still runs on Windows and keeps these files in Windows `%USERPROFILE%\.config\hc-mcp\`, while `home()` returns the WSL Linux home and `appHome()` stays on Windows (`%USERPROFILE%\.config\herdr-app` by default). In WSL mode, locate the Windows hc-mcp folder (for example, the sibling `hc-mcp` directory next to `appHome()` when `appHome()` is under `.config`) instead of `home()`, and confirm in the running app that reading and writing that folder work under WSL. Watching it does not; see "Staying current".

hc-mcp checks `config.json` again before each tool call, so a saved change applies to the next call without a restart. Two exceptions: `tools.prefix` applies only when hc-mcp restarts, and some clients only see newly allowed tools after a restart, because they ignore the notice that the tool list changed.

### Settings file

JSON, UTF-8. This is every key, with its default:

```json
{
  "owner": "hc-mcp",
  "name_prefix": "mcp-",
  "space_name": "hc-mcp",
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

A key that is missing takes its default. Every value has the type of its default; write no `null` except for `monitor`, and remove a key instead to give it its default. For the hc-mcp version this prompt came with, any key that is not in this list makes the whole file invalid, except inside `monitor`. `monitor` belongs to this mod: hc-mcp never reads what is in it. Keep all of the mod's own settings there. Mods built from earlier copies of this prompt stored `monitor.space_name`; `space_name` replaces it, so remove it from `monitor` when you update such a mod.

What the keys mean:

- `owner`: the value of the `owner` label on terminals that hc-mcp starts. Terminals with this label are "own" terminals.
- `name_prefix`: the prefix of the names of those terminals.
- `space_name`: the name hc-mcp gives the space it makes for each machine. Changing it renames nothing; it applies to spaces made after that.
- `allow_without_space`: allow `run` on a machine for which hc-mcp has no space and cannot make one now (herdr-app is not open and no space was made earlier, or herdr-app is not on hc-mcp's `PATH`). Terminals started that way are not shown in herdr-app.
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
- `per_machine.<name>` overrides `defaults` for one remote machine, and `local_machine` does the same for this computer. Both take any of `permissions`, `deny_paths`, `cwd_roots`, `cwd_roots_empty` and `exec_timeout_seconds`.

These rules decide what applies on a machine:

- Each permission switch is decided separately. A switch set in the override wins, and a switch that is not set comes from `defaults`. For example, `"permissions": { "others": { "read": true } }` changes only that one switch.
- A list set in the override replaces the global list as a whole, and an empty list stays empty. That means writing `"deny_paths": []` for a machine removes every protected pattern there.

hc-mcp refuses a file that breaks any of these rules:

- `owner`: 1 to 64 characters from `A-Z a-z 0-9 . _ -`.
- `name_prefix`: 0 to 16 characters from `a-z 0-9 _ -`.
- `space_name`: not empty, and not only whitespace.
- `time_zone`: not empty, and `"Local"`, `"UTC"` or an IANA zone name, with its exact case (`"Asia/Seoul"`). An offset such as `"+09:00"` is not a zone name. If the runtime cannot tell whether a name exists (for example `Intl` is missing), accept it and say it was not checked.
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
  - `files.max_bytes` is at least 1024, and `files.retention_days` is at least 1.
- `machines.allow`: names that are not empty, each listed once. `per_machine` keys are not empty either.
- `cwd_roots`: absolute paths only, either `/…` or `C:\…`, `C:/…` or `\\…`.
- `deny_paths`: no `\`, no empty elements (`a//b` and a trailing `/` are not allowed; a leading `/` is), and each element a valid pattern of Go's `path.Match`: `*`, `?`, and classes such as `[abc]`, `[a-z]` and `[^a-z]`, where a class must be closed and must not be empty, and a range must not run backward.
- `cwd_roots_empty`: `"allow"` or `"deny"`. `exec_timeout_seconds`: 1 to 600.
- Numbers are whole numbers.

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

`spaces.json` records these spaces:

```json
{"": {"space": "sp…", "tab": "tb…"}, "edgexpert": {"space": "edgexpert/sp…", "tab": "edgexpert/tb…"}}
```

- Keys are machine names, `""` for this computer. Values are the ids that herdr-app's command line uses, where a space or tab on another machine starts with `<machine>/`.
- A machine without a key has no hc-mcp space yet. A recorded space may have been closed since; it is then missing from `spaces()`.
- hc-mcp replaces the file in one step. A missing file means no records. A file that is not valid JSON means no records too: show the problem; hc-mcp rewrites the file the next time it makes a space.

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

### Where the mod appears

The mod has three views. Read the props with `props()` or in `init(props, cx)` and pick the view from them:

- **Machine view**, when the props have a `machine` string (`typeof props?.machine === "string"`). hc-mcp opens the mod this way as the first tab of each machine's hc-mcp space, with the props `{"machine": "<name>"}` (`""` for this computer).
  - Show that machine's name at the top, then its own terminals and its activity: only log entries whose `machine` is that machine. Each machine has a space of its own—this computer is a managed machine too, not a global hub—so there is no control for picking another machine and no settings button here.
  - Keep the root container background square with no outer rounded corners or outer border, so layouts that use `corners` (such as Herdr's default `main` layout) cut the pane cleanly without disabling corner rounding.
  - Do not rename or move the tab. hc-mcp names it and keeps it first.
- **Global view (overlay)**, when the props have `overlay` (its overlay id), no `machine` string, and `view` is neither `"launcher"` nor `"remove"`. That is a copy opened with `mod.open`, which the command palette entry below runs, or the dialog that the global launcher opens.
  - Title it with `space_name`. Split it into two parts the user switches between: **Activity** (cross-machine activity log, including entries whose `machine` is `null`, as described under "Activity log") and **Settings** (as described under "Settings"). Support an optional `tab` prop (`"activity"` or `"settings"`) so the global launcher can open directly to the section the user clicked. It shows no terminals.
  - In `mod.json`, add two command palette entries: `hc-mcp: Settings & Activity` (`"command": "mod.open"`, `"args": { "name": "hc-mcp" }`, `"words": "mcp settings activity log permissions"`), so the global view opens from any space, and `hc-mcp: Remove mod` (`"command": "hc-mcp.uninstall"`, no `args`, `"words": "remove uninstall delete clean reset"`), described under "Removing the mod". Give the overlay a size that fits the settings, through `mod.json` `"overlay"` for `mod.open` and through `width` and `height` for `openOverlay`; read `~/.config/herdr-app/AGENTS.md` for what these accept, and confirm the size in the app.
- **Always-visible global launcher**, when `props?.view === "launcher"`, or when the props have neither a `machine` string nor `overlay` (such as a layout block without props or `herdr-app check`).
  - Lives outside every machine space so global activity and settings are always one click away from any space.
  - Shows a clean, quiet summary at a glance: the official `hc-mcp` icon (see "Icon"), `hc-mcp`, and the count of currently running own terminals across machines (or a quiet idle state when 0). Do **not** show total recent call counts or routine settings warning counts on the launcher—those warnings belong inside Settings. Show a config error indicator on the launcher only when `config.json` is invalid.
  - For `denied` and `error` log entries, show **only unseen counts** since the user last viewed Global Activity (counting across all machines, including disabled or removed ones, so blocked attempts against disabled machines never go unnoticed). Keep the last-seen watermark (for example the latest seen entry's parsed timestamp or `id`) in `shared(...)` so opening or viewing Global Activity clears the badge immediately across every copy without writing `config.json`. When no watermark is stored yet on first launch, initialize it to the latest existing entry (or current time) so old historical logs do not light up the badge right away. Clicking opens the Global view overlay (`openOverlay({ mod: "hc-mcp", kind: "dialog", width, height, props: { tab } })` or `run("mod.open", { name: "hc-mcp" })`).
  - **Placement** (follow the layout rules in `~/.config/herdr-app/AGENTS.md`):
    - Preferred spot: a compact block in the sidebar right above `sidebar-footer` (outside the spaces list, at the same global level as Herdr's own Settings), with `"props": { "view": "launcher" }`. Match the sidebar's style and collapse to an icon with a compact status/warning indicator and tooltip when the sidebar is narrow (such as `< 160` px, as `sheet-side` and `workspace-chrome` do; check via `on_size_change` or `layout()`). If the sidebar is hidden (for example under `sidebar_button: "hide"`), the command palette entry remains available to open the global view. If the active layout has no sidebar, use an equivalent global bar or `floating` block that fits that layout.
    - Check the active layout (`shared("layout")`). If it is a personal layout, add the launcher block to it. Never edit Herdr's shipped read-only layouts (`main`, `terminals`, `win98`) directly, because Herdr resets them on restart: if a shipped layout is active, ask the user whether to clone it (`layout.clone`) and add the sidebar launcher block to the clone, or leave the shipped layout untouched and use a persistent floating launcher window instead (`openOverlay({ mod: "hc-mcp", props: { view: "launcher" }, kind: "window", key: "hc-mcp-launcher", keep: true })`, toggled from inside the Global view and closable when `props.overlay` is set).
- Settings exist only in the global view: they belong to hc-mcp on this computer, not to any one machine's space.
- Several copies run at once: the global launcher, one tab per machine, and maybe the global overlay. Each writes `config.json` as described under "Writing the settings", so they do not overwrite each other's changes.

### Settings

- Show and edit every setting above. Remote machines come from `machines()` in `herdr.d.ts`, which leaves out temporary ones. Also show the names in `per_machine` or `machines.allow` that it does not list, marked as unknown.
- For each machine, show what actually applies: whether it is reachable, each permission, the lists, and its space. Mark which values come from an override. An override that sets a value to exactly what applies without it is marked as the default (`machines.inherited`), not as an override.
- When a machine gets its first override of a list, start from a copy of the global list, so that adding one pattern does not silently drop the global ones. After that, what the user removes stays removed.
- Offer a way back for every value set in the file that differs from what applies without it. A value is a switch, a number, a string or a whole list; two lists are equal when they hold the same entries, in any order. Use the "Use default" label (`common.use_default`) for this action. A value set to exactly what applies without it gets no such action: show it as the default.
  - Outside `per_machine`, `local_machine` and `monitor`, the action removes the key, so its default above applies again.
  - Inside `per_machine.<name>` and `local_machine`, it removes the key from the override, so the value from `defaults` applies again.
  - Remove every object that the removal leaves empty, such as `run`, `permissions.others` or `per_machine.<name>`.
  - Offer no such action for keys this prompt does not list.
- Validate with the rules above before saving, and show the problem instead of saving an invalid file.
- Show a warning next to each of these for as long as it is on:
  - The local machine reachable with `own.run` or `exec` on: a shell can edit `config.json`, so hc-mcp's settings no longer protect themselves.
  - `run` or `exec` on any machine: a shell there can reach other terminals and machines through `hc` or `ssh` without hc-mcp.
  - `exec`, or `allow_without_space`: what the model runs this way is not shown in herdr-app.
  - Any `others` permission: the model can touch terminals it did not start, including the user's agents.
  - A machine whose `deny_paths` lacks any of the four default patterns, or with `file_write` or `file_edit` on.
  - `update.tool`: the model can replace the hc-mcp executable.

### Writing the settings

- Write with `writeTextFile(path, text, expected)`. Pass the exact text you read, or `null` when there was no file. It replaces the file in one step, and only if nobody changed it since you read it. If it rejects, read the file again: if the text changed, apply the user's change to what is there now and try again; if it did not, the write failed for another reason, so show the error.
- `~/.config/hc-mcp/` exists once hc-mcp has run on this computer. If it does not exist, say so instead of creating it.
- Change only the keys the user changed. Keep every other key as it is. Writing the whole file back with your own indentation is fine. A key this prompt does not list may come from a newer hc-mcp than the one this mod was built for: keep it, do not block saving, and suggest rebuilding the mod from the current `~/.config/hc-mcp/MOD_PROMPT.md`. Never add a key outside `monitor`.
- A file that is not valid JSON cannot be edited key by key. Show the parse error, and let the user fix the file or, after confirming, replace it with `{}` (every default).

### Spaces

In the global view's settings, show for each reachable machine the state of its hc-mcp space from `spaces.json` and `spaces()`:

- Find a recorded space in `spaces()` by its `machine` (`null` for this computer) and its id. Compare ids with any `<machine>/` prefix removed from both, so that it does not matter whether `spaces()` reports ids with that prefix. Compare tab ids the same way.
- Recorded and open: say so, and say when its recorded tab is missing from it.
- Not recorded, or recorded but no longer open: say that hc-mcp makes it at the next `run` on that machine, and that asking the model to open the hc-mcp panel makes it now.

### Terminals

In the machine view, show that machine's own terminals, newest first.

- Running: name, address, purpose, how long it has run. Clicking it peeks at it (`terminal.peek`).
- Finished: name, purpose, command, exit code and reason, how long it ran, and the last `run.tail_lines` lines of its output on request. `hc read <address> --lines <n>` prints the screen plus `n` lines of history above it, so drop the blank lines at the end and keep the last ones. Mark failures (a nonzero exit code, or a reason other than a normal exit). A button removes it (`hc rm <address>`).
- `terminals()` updates live, so do not poll it. Poll `hc` only for what it leaves out.

### Activity log

- Show the most recent 200 entries, newest first, and older ones on request: time, tool, machine, target, result, and the summary and detail on request. Show `ts` as written; it is already in the user's `time_zone`. Make `denied` and `error` stand out. Show `pending` as still running.
- Let the user filter by result.
- In the global view, define **active** machines as currently reachable machines: this computer (`""`) when `machines.local` is true, plus remote machines currently in `machines()` when `machines.all_remote` is true or their name is in `machines.allow`.
  - Default the machine filter to **Active**: active machines plus entries whose `machine` is `null` (non-machine calls).
  - When the loaded entries include calls for inactive (disabled or removed) machines that the current filter hides, show a banner above the list reporting how many inactive-machine entries are hidden, highlighting how many of them are `denied` (so blocked attempts against a disabled machine never go unnoticed), with a button to switch to **All**.
  - Offer machine filter choices for **Active**, **All**, **No machine** (`machine: null`), each active machine, and (visually separated or muted) inactive machines that appear in the loaded log or config so the user can still inspect a specific past machine's history.
  - Whenever an entry for an inactive machine is shown (under **All** or when filtered to that machine), mark its machine name with a subtle badge: `off` if the machine is still in `machines()`, or `removed` if it is not.

### Staying current

- Terminals and spaces: rely on the live data in `herdr.d.ts`.
- Settings, `spaces.json`, `locales/` and log: wait on `watchFolder` for `~/.config/hc-mcp/`, and reload what changed (including added or edited `*.json` files under `locales/`). Reload everything each time a watch starts, and when a batch contains the folder itself. On Windows, paths may use `\` and any case, so compare them that way. If the folder does not exist yet or the watch fails, fall back to a slow timer.
- In WSL mode, `watchFolder` can wait forever without reporting a change or failing, for the Windows hc-mcp folder as well as for Linux paths. Do not rely on it there: while a view is shown, reload the settings, `spaces.json`, `locales/` and the log every 5 seconds.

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
   - The dialog says that every hc-mcp log file in `~/.config/hc-mcp/logs/` is deleted and cannot be restored, that settings are not changed, and that hc-mcp keeps recording new calls while logging is on.
   - On confirm, read `executable` and run `exec(<that path>, ["clear-logs"])`. hc-mcp deletes only its own log files and prints `removed <n> log files`. If it cannot delete some files, it still deletes the rest, writes the failures to stderr and exits with code 1.
   - On exit code 0, show how many files were removed, move the unseen `denied`/`error` watermark to now, and reload the log.
   - If `executable` does not exist, say that hc-mcp has not recorded its path yet and that restarting hc-mcp once records it. If `exec` rejects or the exit code is not 0, show the exit code and stderr. Do not retry on your own.
   - In WSL mode, check in the running app where the mod's local `exec` runs. `executable` holds a Windows path. If `exec` runs inside WSL, convert the path with `wslpath -u` and run it there through Windows interop.
2. **Reset settings**
   - The dialog says that every setting returns to its default, and that the defaults reach no machine at all (`machines.local` is false and `machines.allow` is empty). It also says that a running hc-mcp applies this from its next call, and that `monitor` (the mod's own settings, such as the language) is kept. If `config.json` is not valid JSON, it says instead that `monitor` cannot be kept and the file becomes `{}`.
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
  5. Close any other open `hc-mcp` overlay (such as the global overlay) with `closeOverlay`, delete `${appHome()}/mods/hc-mcp/` recursively using `readdir(..., { withFileTypes: true })`, `unlink`, and `rmdir` from `fs/promises` (`fs/promises` has no `rm`), post a `notify` toast confirming removal and noting that `~/.config/hc-mcp/` (`config.json`, `logs/`, `locales/`, `MOD_PROMPT.md`) was preserved, and close the confirmation dialog last with `closeOverlay` so the removal task is not canceled before deletion completes.
- **What it keeps**: Never delete `~/.config/hc-mcp/` or anything inside it (`config.json`, `logs/`, `spaces.json`, `locales/`, `MOD_PROMPT.md`). The user can either rebuild the mod cleanly from `~/.config/hc-mcp/MOD_PROMPT.md` with their settings intact, or remove the hc-mcp binary and `~/.config/hc-mcp/` to uninstall completely.

## Do not

- Do not act for the model: the mod never starts terminals, sends input, or runs commands on its behalf. It shows, removes finished terminals, edits settings and clears the log when the user asks.
- Do not make, close or change spaces or tabs, except closing hc-mcp's own mod tabs or panes during the user-confirmed removal action under "Removing the mod". hc-mcp manages its spaces.
- Do not change terminal labels.
- Do not touch other mods, Herdr's shipped read-only layouts, or Herdr's generated files (`AGENTS.md`, `*.d.ts`, `frame/`), and write nothing in `~/.config/hc-mcp/` other than `config.json`. Only edit a personal layout (or clone a shipped layout with the user's approval) to place or remove the global launcher. Delete log files only with `clear-logs` as under "Danger Zone", and run no other hc-mcp command.
