package server

const (
	machinesDescription  = "List the machines this server may reach and what is allowed on each. Call it before other tools."
	runDescription       = "Run a shell line in a new terminal that herdr-app shows, and wait for it to finish. Omit cmd to start the machine's shell and drive it with send. Do not use the shell to reach other terminals or machines."
	lsDescription        = "List terminals with their address, name, purpose and state."
	getDescription       = "Show one terminal."
	readDescription      = "Read a terminal's screen and recent history."
	waitDescription      = "Wait until a terminal's program finishes, or until it prints the given text."
	sendDescription      = "Type text into a terminal and press Enter. With until, also wait for the line the command prints when it ends, and return its output."
	keysDescription      = "Press named keys in a terminal, such as enter, esc, up or ctrl+c."
	interruptDescription = "Press the stop key in a terminal and report what happened."
	killDescription      = "End the program in a terminal."
	rmDescription        = "Remove a finished terminal."
	execDescription      = "Run a shell line on a machine without a terminal and return its exit code and output. herdr-app does not show it; use run when the user should see the command. Do not use it to reach other terminals or machines."
	fileReadDescription  = "Read lines of a text file on a machine."
	fileWriteDescription = "Replace a whole text file on a machine, creating missing folders. Use file_edit to change part of a file."
	fileEditDescription  = "Replace exact pieces of a text file on a machine; all edits are made or none."
	panelDescription     = "Show a machine's hc-mcp space in herdr-app with the hc-mcp tab in front, making the space or the tab again if the user closed it. Use it when the user asks to open the hc-mcp panel."
	updateDescription    = "Update hc-mcp to its newest release, or tell how to when a package manager installed it. The client must restart hc-mcp to use the new version."
)

// Appended to the run and send descriptions according to run.prefer.
const (
	newPreference   = "Preference: one terminal per command; rm it after reading the result."
	reusePreference = "Preference: keep a shell per task and send commands to it."
)
