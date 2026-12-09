# Installs hc-mcp to ~\.config\hc-mcp\hc-mcp.exe.
# Set $env:HC_MCP_VERSION to a tag such as v0.1.0 to install that release instead of the latest one.

# Run as a script block so that, when piped to Invoke-Expression, nothing is left in the caller's
# session and an error does not close it.
& {
	$ErrorActionPreference = 'Stop'
	# Windows PowerShell 5.1 draws a progress bar that slows downloads by orders of magnitude.
	$ProgressPreference = 'SilentlyContinue'
	[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

	$repo = 'CloudHolic/hc-mcp'
	$dir = Join-Path $HOME '.config\hc-mcp'
	$exe = Join-Path $dir 'hc-mcp.exe'

	function Fail($message)
	{
		throw "hc-mcp install: $message"
	}

	function Get-Url($url, $outFile)
	{
		try
		{
			if ($outFile)
			{
				Invoke-WebRequest -UseBasicParsing $url -OutFile $outFile
			} else
			{
				Invoke-WebRequest -UseBasicParsing $url
			}
		} catch
		{
			Fail "cannot download ${url}: $($_.Exception.Message)"
		}
	}

	$arch = switch ([Runtime.InteropServices.RuntimeInformation]::OSArchitecture)
	{
		'X64' { 'amd64' }
		'Arm64' { 'arm64' }
		default { Fail "unsupported architecture $_" }
	}

	if ($env:HC_MCP_VERSION)
	{
		$tag = $env:HC_MCP_VERSION
		if ($tag -notlike 'v*')
		{
			Fail 'HC_MCP_VERSION must be a release tag such as v0.1.0'
		}
	} else
	{
		try
		{
			$tag = (Invoke-RestMethod -UseBasicParsing "https://api.github.com/repos/$repo/releases/latest").tag_name
		} catch
		{
			Fail "cannot find the latest release: $($_.Exception.Message)"
		}
	}

	$version = $tag.Substring(1)
	$asset = "hc-mcp_${version}_windows_$arch.exe"
	$base = "https://github.com/$repo/releases/download/$tag"
	$new = "$exe.new"

	New-Item -ItemType Directory -Force $dir | Out-Null

	Write-Host "Downloading hc-mcp $tag for windows/$arch"
	Get-Url "$base/$asset" $new
	$sums = (Get-Url "$base/hc-mcp_${version}_checksums.txt").Content
	if ($sums -is [byte[]])
	{
		$sums = [Text.Encoding]::UTF8.GetString($sums)
	}

	$want = foreach ($line in $sums -split "`n")
	{
		$f = -split $line
		if ($f.Count -eq 2 -and $f[1] -eq $asset)
		{
			$f[0]
		}
	}
	if (-not $want)
	{
		Remove-Item $new
		Fail "the checksums of $tag do not list $asset"
	}
	if ((Get-FileHash -Algorithm SHA256 $new).Hash -ne $want)
	{
		Remove-Item $new
		Fail "$asset does not match its checksum; nothing was installed"
	}

	# A running executable cannot be overwritten but can be renamed; hc-mcp deletes the .old file
	# the next time it starts.
	if (Test-Path $exe)
	{
		$old = "$exe.old"
		if (Test-Path $old)
		{
			try
			{
				Remove-Item $old
			} catch
			{
				Remove-Item $new
				Fail "an earlier hc-mcp ($old) is still running; restart the MCP clients that use hc-mcp and run this again"
			}
		}
		Move-Item $exe $old
	}
	Move-Item $new $exe

	Write-Host "Installed $exe"
	Write-Host "Register this path with your MCP client. Later releases: & `"$exe`" update"
}
