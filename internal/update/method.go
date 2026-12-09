package update

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

// Method is how the running executable was installed.
type Method string

const (
	standalone Method = "standalone"
	homebrew   Method = "homebrew"
	scoop      Method = "scoop"
	winget     Method = "winget"
	chocolatey Method = "chocolatey"
	npx        Method = "npx"
	npm        Method = "npm"
	goInstall  Method = "go install"
	system     Method = "system package"
)

// detect tells the installation from where the executable lives, since each package manager keeps
// what it installs under a folder of its own.
func detect(exe string, module bool) Method {
	p := strings.ToLower(filepath.ToSlash(exe))

	switch {
	case strings.Contains(p, "/cellar/"), strings.Contains(p, "/caskroom/"):
		return homebrew
	case strings.Contains(p, "/scoop/apps/"):
		return scoop
	case strings.Contains(p, "/winget/packages/"):
		return winget
	case strings.Contains(p, "/chocolatey/lib/"):
		return chocolatey
	case strings.Contains(p, "/_npx/"):
		return npx
	case strings.Contains(p, "/node_modules/"):
		return npm
	case module:
		return goInstall
	case runtime.GOOS == "linux" && (strings.HasPrefix(p, "/usr/bin/") || strings.HasPrefix(p, "/usr/lib/")):
		return system
	}

	return standalone
}

// howTo names what brings this installation to latest.
func (u *Updater) howTo(latest string) string {
	switch u.method {
	case homebrew:
		return "brew upgrade --cask hc-mcp"
	case scoop:
		return "scoop update hc-mcp"
	case winget:
		return "winget upgrade --id CloudHolic.hc-mcp"
	case chocolatey:
		return "choco upgrade hc-mcp"
	case npx:
		return "restart the MCP client; npx -y hc-mcp fetches the latest release when the client starts it"
	case npm:
		return "npm install -g hc-mcp@latest"
	case goInstall:
		return "go install github.com/CloudHolic/hc-mcp/cmd/hc-mcp@" + latest
	case system:
		return fmt.Sprintf("install the package for this system from https://github.com/%s/releases/tag/%s, or update hc-mcp-bin with an AUR helper", repo, latest)
	}

	return `"` + u.exe + `" update`
}
