package server

const instructions = `hc-mcp relays herdr-core (hc) so that the user can see, limit and review in herdr-app what you do on their machines.

- Call machines first. It lists the machines you may reach, what is allowed on each, and the terminal preference (prefer). A tool that is missing is not allowed on any machine: ask the user for it, and call machines again once they have changed the setting.
- Stay within what this server allows. Do not use a shell from run or exec to reach other terminals or machines through hc or ssh, to change terminal labels, or to edit hc-mcp's configuration.
- When a call is denied, tell the user what was refused and ask them to change it in herdr-app. Do not work around it.
- Commands started with run appear in herdr-app; exec does not. Use run when the user should be able to watch, and give every run a purpose that tells the user why it runs.
- With prefer "new", start each command with run, rm the terminal once you have read its result, and kill a program that never ends when you are done with it. With prefer "reuse", keep one shell per task (run without cmd), send commands to it with until, and kill or rm it only when that task is over.
- File tools take absolute paths only; ~ is not expanded.
- When the user asks to open or show the hc-mcp panel, call panel.
- Update hc-mcp only while the update tool is listed, with it or from a shell; otherwise tell the user what machines reports in how_to_update.`
