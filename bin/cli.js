#!/usr/bin/env node
// Copies the kit into <cwd>/.spring-sdd-kit/ so Claude Code can follow INSTALL.md, and installs the sdd
// binary of the same version for this OS.
// ponytail: no template rendering here; the install is an agent interview by design (see INSTALL.md).
const crypto = require('crypto');
const fs = require('fs');
const os = require('os');
const path = require('path');
const { version } = require('../package.json');

const windows = process.platform === 'win32';
const exe = windows ? 'sdd.exe' : 'sdd';
const pathDirs = (process.env.PATH || '').split(path.delimiter).filter(Boolean);
const sha256 = (data) => crypto.createHash('sha256').update(data).digest('hex');

async function download(file) {
  const url = `https://github.com/RKOrtega94/spring-sdd-kit/releases/download/v${version}/${file}`;
  const res = await fetch(url, { signal: AbortSignal.timeout(120000) });
  if (!res.ok) throw new Error(`HTTP ${res.status} for ${url}`);
  return Buffer.from(await res.arrayBuffer());
}

// An sdd already on PATH is updated in place, so that two versions never coexist.
function target() {
  const found = pathDirs.map((d) => path.join(d, exe)).find((f) => fs.existsSync(f));
  if (!found) {
    // npm's global folder is on PATH on Windows; ~/.local/bin is the user folder elsewhere.
    return path.join(windows ? path.join(process.env.APPDATA, 'npm') : path.join(os.homedir(), '.local', 'bin'), exe);
  }
  // Go embeds the module path in the binary: this tells our sdd from another program with that name.
  if (!fs.readFileSync(found).includes('RKOrtega94/spring-sdd-kit')) throw new Error(`${found} is another program, left as it is`);
  return fs.realpathSync(found);
}

async function installSdd() {
  const file = target();
  const goos = windows ? 'windows' : process.platform;
  const goarch = process.arch === 'x64' ? 'amd64' : process.arch;
  const asset = `sdd-${goos}-${goarch}${windows ? '.exe' : ''}`;
  const line = (await download('checksums.txt')).toString().split('\n').find((l) => l.trim().endsWith(` ${asset}`));
  if (!line) throw new Error(`there is no binary for ${goos}/${goarch}`);
  const want = line.split(' ')[0];
  if (fs.existsSync(file) && sha256(fs.readFileSync(file)) === want) return console.log(`sdd ${version} already installed: ${file}`);
  const data = await download(asset);
  if (sha256(data) !== want) throw new Error(`wrong checksum for ${asset}`);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  const tmp = `${file}.${process.pid}.tmp`; // rename, so a failed write never leaves a broken sdd
  try {
    fs.writeFileSync(tmp, data, { mode: 0o755 });
    fs.renameSync(tmp, file);
  } finally {
    fs.rmSync(tmp, { force: true });
  }
  console.log(`sdd ${version} installed: ${file}`);
  if (!pathDirs.some((d) => path.resolve(d) === path.dirname(file)) && !pathDirs.some((d) => fs.existsSync(path.join(d, exe)))) {
    console.log(`Add ${path.dirname(file)} to your PATH to use it.`);
  }
}

async function main() {
  const src = path.join(__dirname, '..');
  const dest = path.join(process.cwd(), '.spring-sdd-kit');
  if (fs.existsSync(dest) && !process.argv.includes('--force')) {
    console.error(`${dest} already exists, kept as it is. Re-run with --force to overwrite it.`);
  } else {
    for (const f of ['INSTALL.md', 'templates']) {
      fs.rmSync(path.join(dest, f), { recursive: true, force: true }); // no leftovers from an older version
      fs.cpSync(path.join(src, f), path.join(dest, f), { recursive: true, force: true });
    }
    console.log(`Kit copied to ${dest}`);
  }
  try {
    await installSdd();
  } catch (e) { // sdd is optional: the kit works without it
    console.error(`sdd not installed: ${e.message}${e.cause ? ` (${e.cause.message})` : ''}`);
  }
  console.log(`
Next, in this project, tell Claude Code:
  follow .spring-sdd-kit/INSTALL.md`);
}

main();
