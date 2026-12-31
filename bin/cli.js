#!/usr/bin/env node
// Copies the kit into <cwd>/.spring-sdd-kit/ so Claude Code can follow INSTALL.md, and installs the sdd
// binary of the same version for this OS. In a terminal it asks first, and can also set up the database agent.
// ponytail: no template rendering here; the install is an agent interview by design (see INSTALL.md).
const { spawnSync } = require('child_process');
const crypto = require('crypto');
const fs = require('fs');
const os = require('os');
const path = require('path');
const readline = require('readline/promises');
const { Writable } = require('stream');
const { version } = require('../package.json');

const windows = process.platform === 'win32';
const envFile = '.env.db';
const pathDirs = (process.env.PATH || '').split(path.delimiter).filter(Boolean);
const sha256 = (data) => crypto.createHash('sha256').update(data).digest('hex');

async function download(file) {
  const url = `https://github.com/RKOrtega94/spring-sdd-kit/releases/download/v${version}/${file}`;
  const res = await fetch(url, { signal: AbortSignal.timeout(120000) });
  if (!res.ok) throw new Error(`HTTP ${res.status} for ${url}`);
  return Buffer.from(await res.arrayBuffer());
}

// A binary already on PATH is updated in place, so that two versions never coexist.
function target(exe) {
  const found = pathDirs.map((d) => path.join(d, exe)).find((f) => fs.existsSync(f));
  if (!found) {
    // npm's global folder is on PATH on Windows; ~/.local/bin is the user folder elsewhere.
    return path.join(windows ? path.join(process.env.APPDATA, 'npm') : path.join(os.homedir(), '.local', 'bin'), exe);
  }
  // Go embeds the module path in the binary: this tells our binary from another program with that name.
  if (!fs.readFileSync(found).includes('RKOrtega94/spring-sdd-kit')) throw new Error(`${found} is another program, left as it is`);
  return fs.realpathSync(found);
}

async function install(name) {
  const exe = windows ? `${name}.exe` : name;
  const file = target(exe);
  const goos = windows ? 'windows' : process.platform;
  const goarch = process.arch === 'x64' ? 'amd64' : process.arch;
  const asset = `${name}-${goos}-${goarch}${windows ? '.exe' : ''}`;
  const line = (await download('checksums.txt')).toString().split('\n').find((l) => l.trim().endsWith(` ${asset}`));
  if (!line) throw new Error(`there is no binary for ${goos}/${goarch}`);
  const want = line.split(' ')[0];
  if (fs.existsSync(file) && sha256(fs.readFileSync(file)) === want) return console.log(`${name} ${version} already installed: ${file}`);
  const data = await download(asset);
  if (sha256(data) !== want) throw new Error(`wrong checksum for ${asset}`);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  const tmp = `${file}.${process.pid}.tmp`; // rename, so a failed write never leaves a broken binary
  try {
    fs.writeFileSync(tmp, data, { mode: 0o755 });
    fs.renameSync(tmp, file);
  } finally {
    fs.rmSync(tmp, { force: true });
  }
  console.log(`${name} ${version} installed: ${file}`);
  if (!pathDirs.some((d) => path.resolve(d) === path.dirname(file)) && !pathDirs.some((d) => fs.existsSync(path.join(d, exe)))) {
    console.log(`Add ${path.dirname(file)} to your PATH to use it.`);
  }
}

// The password is never echoed, and nothing is installed until the last answer.
async function interview(kitExists) {
  let hidden = false;
  let done = false;
  const output = new Writable({ write(chunk, enc, cb) { if (!hidden) process.stdout.write(chunk); cb(); } });
  const rl = readline.createInterface({ input: process.stdin, output, terminal: true, historySize: 0 });
  rl.on('close', () => {
    if (done) return;
    console.log('\nCancelled: nothing was installed.');
    process.exit(130);
  });
  const text = async (label, valid, fallback) => {
    for (;;) {
      const a = (await rl.question(`${label}${fallback ? ` [${fallback}]` : ''}: `)).trim() || fallback || '';
      if (valid.test(a)) return a;
    }
  };
  const yes = async (label, fallback) => /^[ys]/i.test(await text(`${label} (y/n)`, /^(y|yes|n|no|s|si|sí)$/i, fallback));

  const a = { kit: !kitExists || await yes(`.spring-sdd-kit/ already exists. Replace it with version ${version}?`, 'y') };
  a.sdd = await yes('Install or update sdd, the CLI that saves tokens in builds and tests?', 'y');
  a.db = await yes('Set up the database agent (PostgreSQL)?', 'n');
  if (a.db && fs.existsSync(envFile)) {
    console.log(`${envFile} already exists and is kept as it is.`);
  } else if (a.db && await yes(`Save the connection now? It is written only to ${envFile}, which git will ignore`, 'y')) {
    console.log(`Use a development database. Access:
  read     schema, diagrams and read-only queries
  test     also tries migrations on a disposable copy
  migrate  also changes the database, asking you each time`);
    const c = { access: await text('Access', /^(read|test|migrate)$/, 'read') };
    c.host = await text('Host', /^[\w.-]+$/, 'localhost');
    c.port = await text('Port', /^\d{1,5}$/, '5432');
    c.database = await text('Database', /./);
    c.user = await text('User', /./);
    process.stdout.write('Password (hidden): ');
    hidden = true;
    c.password = await rl.question('');
    hidden = false;
    console.log();
    a.connection = c;
  }
  done = true;
  rl.close();
  return a;
}

// git must ignore the file before it exists.
function ignore(file) {
  const git = (...args) => spawnSync('git', args, { encoding: 'utf8' });
  const ignored = () => git('check-ignore', '-q', file).status === 0;
  const repo = (git('rev-parse', '--is-inside-work-tree').stdout || '').trim() === 'true';
  if (repo && ignored()) return;
  const now = fs.existsSync('.gitignore') ? fs.readFileSync('.gitignore', 'utf8') : '';
  if (!now.split(/\r?\n/).includes(file)) {
    fs.appendFileSync('.gitignore', `${now && !now.endsWith('\n') ? '\n' : ''}${file}\n`);
  }
  if (repo && !ignored()) throw new Error(`git does not ignore ${file}; if it is tracked, run: git rm --cached ${file}`);
}

function saveConnection(c) {
  ignore(envFile);
  const e = encodeURIComponent;
  const dsn = `postgres://${e(c.user)}${c.password && `:${e(c.password)}`}@${c.host}:${c.port}/${e(c.database)}`;
  fs.writeFileSync(envFile, `DB_DSN=${dsn}\nDB_ACCESS=${c.access}\n`, { mode: 0o600, flag: 'wx' });
  console.log(`Connection saved in ${envFile}, ignored by git. It was not tested.`);
}

async function main() {
  const src = path.join(__dirname, '..');
  const dest = path.join(process.cwd(), '.spring-sdd-kit');
  const kept = fs.existsSync(dest) && !process.argv.includes('--force');
  const want = process.stdin.isTTY && process.stdout.isTTY ? await interview(kept) : { kit: !kept, sdd: true };
  if (!want.kit) {
    console.error(`${dest} already exists, kept as it is. Re-run with --force to overwrite it.`);
  } else {
    for (const f of ['INSTALL.md', 'templates']) {
      fs.rmSync(path.join(dest, f), { recursive: true, force: true }); // no leftovers from an older version
      fs.cpSync(path.join(src, f), path.join(dest, f), { recursive: true, force: true });
    }
    console.log(`Kit copied to ${dest}`);
  }
  for (const name of [want.sdd && 'sdd', want.db && 'db-mcp'].filter(Boolean)) {
    try {
      await install(name);
    } catch (e) { // both are optional: the kit works without them
      console.error(`${name} not installed: ${e.message}${e.cause ? ` (${e.cause.message})` : ''}`);
    }
  }
  if (want.connection) {
    try {
      saveConnection(want.connection);
    } catch (e) {
      console.error(`Connection not saved: ${e.message}`);
    }
  }
  console.log(`
Next, in this project, tell Claude Code:
  follow .spring-sdd-kit/INSTALL.md${want.db ? '. I also want the database agent' : ''}`);
}

main();
