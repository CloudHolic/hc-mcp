#!/usr/bin/env node
"use strict";

const { spawn } = require("node:child_process");
const crypto = require("node:crypto");
const fs = require("node:fs");
const path = require("node:path");

const { version } = require("../package.json");
const checksums = require("../checksums.json");

const goos = { darwin: "darwin", linux: "linux", win32: "windows" }[process.platform];
const goarch = { arm64: "arm64", x64: "amd64" }[process.arch];
const ext = process.platform === "win32" ? ".exe" : "";
const binary = path.join(__dirname, `hc-mcp${ext}`);

async function ensureBinary() {
	if (fs.existsSync(binary))
		return;

	if (!goos || !goarch)
		throw new Error(`no release build for ${process.platform}/${process.arch}`);

	const asset = `hc-mcp_${version}_${goos}_${goarch}${ext}`;
	const want = checksums[asset];
	if (!want)
		throw new Error(`no checksum for ${asset} in this package`);

	const url = `https://github.com/CloudHolic/hc-mcp/releases/download/v${version}/${asset}`;
	process.stderr.write(`hc-mcp: downloading ${url}\n`);

	const res = await fetch(url, { signal: AbortSignal.timeout(120_000) });
	if (!res.ok)
		throw new Error(`download failed with HTTP ${res.status}: ${url}`);

	const data = Buffer.from(await res.arrayBuffer());
	const got = crypto.createHash("sha256").update(data).digest("hex");
	if (got !== want)
		throw new Error(`checksum mismatch for ${asset}: expected ${want}, got ${got}`);

	// Another client may start hc-mcp at the same moment; each writes its own file and the first rename wins.
	const tmp = `${binary}.${process.pid}.tmp`;
	try {
		fs.writeFileSync(tmp, data, { mode: 0o755 });
	} catch (err) {
		if (err.code === "EACCES" || err.code === "EPERM")
			throw new Error(`cannot write ${path.dirname(binary)} (${err.code}); install hc-mcp without sudo, where your user can write`);
		throw err;
	}

	try {
		fs.renameSync(tmp, binary);
	} catch (err) {
		fs.rmSync(tmp, { force: true });
		if (!fs.existsSync(binary))
			throw err;
	}
}

function run() {
	const child = spawn(binary, process.argv.slice(2), { stdio: "inherit", windowsHide: true });

	for (const signal of ["SIGINT", "SIGTERM", "SIGHUP"])
		process.on(signal, () => child.kill(signal));

	child.on("error", err => {
		process.stderr.write(`hc-mcp: cannot start ${binary}: ${err.message}\n`);
		process.exit(1);
	});

	child.on("exit", (code, signal) => {
		if (signal) {
			process.removeAllListeners(signal);
			process.kill(process.pid, signal);
			return;
		}

		process.exit(code ?? 1);
	});
}

ensureBinary().then(run, err => {
	process.stderr.write(`hc-mcp: ${err.message}\n`);
	process.exit(1);
});
