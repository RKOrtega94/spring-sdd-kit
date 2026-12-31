// Runs bin/cli.js with a fake HOME, PATH and fetch: no network, nothing outside a temporary folder.
const assert = require('assert');
const crypto = require('crypto');
const { spawn, spawnSync } = require('child_process');
const fs = require('fs');
const os = require('os');
const path = require('path');
const test = require('node:test');

const asset = `sdd-${process.platform}-${process.arch === 'x64' ? 'amd64' : process.arch}`;
const marker = 'RKOrtega94/spring-sdd-kit';

function run(t, { sum, before, kit } = {}) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'sdd-cli-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  const bin = path.join(dir, 'bin');
  fs.mkdirSync(bin);
  if (kit) {
    fs.mkdirSync(path.join(dir, '.spring-sdd-kit'));
    fs.writeFileSync(path.join(dir, '.spring-sdd-kit', 'INSTALL.md'), kit);
  }
  if (before) fs.writeFileSync(path.join(bin, 'sdd'), before);
  const body = `new ${marker}`;
  sum = sum || crypto.createHash('sha256').update(body).digest('hex');
  const stub = path.join(dir, 'stub.js');
  fs.writeFileSync(stub, `global.fetch = async (u) => new Response(u.endsWith('checksums.txt') ? '${sum}  ${asset}\\n' : '${body}');`);
  const r = spawnSync(process.execPath, ['--require', stub, path.join(__dirname, '..', 'bin', 'cli.js')], {
    cwd: dir, encoding: 'utf8', env: { HOME: dir, PATH: bin },
  });
  assert.strictEqual(r.status, 0, r.stderr);
  assert.ok(fs.existsSync(path.join(dir, '.spring-sdd-kit', 'INSTALL.md')));
  const read = (...p) => { try { return fs.readFileSync(path.join(dir, ...p), 'utf8'); } catch { return null; } };
  return { dir, body, out: r.stdout + r.stderr, onPath: read('bin', 'sdd'), local: read('.local', 'bin', 'sdd') };
}

const opts = { skip: process.platform === 'win32' };

test('installs an executable in ~/.local/bin and warns about PATH', opts, (t) => {
  const r = run(t);
  assert.strictEqual(r.local, r.body);
  assert.ok(fs.statSync(path.join(r.dir, '.local/bin/sdd')).mode & 0o100);
  assert.match(r.out, /to your PATH/);
});

test('without --force keeps an existing kit and still installs sdd', opts, (t) => {
  const r = run(t, { kit: 'mine' });
  assert.strictEqual(fs.readFileSync(path.join(r.dir, '.spring-sdd-kit', 'INSTALL.md'), 'utf8'), 'mine');
  assert.strictEqual(r.local, r.body);
  assert.match(r.out, /--force/);
});

test('updates the sdd already on PATH in place', opts, (t) => {
  const r = run(t, { before: `old ${marker}` });
  assert.strictEqual(r.onPath, r.body);
  assert.strictEqual(r.local, null);
  assert.doesNotMatch(r.out, /to your PATH/);
});

test('leaves another program called sdd alone', opts, (t) => {
  const r = run(t, { before: 'other' });
  assert.strictEqual(r.onPath, 'other');
  assert.strictEqual(r.local, null);
  assert.match(r.out, /another program/);
});

test('rejects a wrong checksum', opts, (t) => {
  const r = run(t, { sum: '0'.repeat(64) });
  assert.strictEqual(r.local, null);
  assert.match(r.out, /wrong checksum/);
});

// Answers each prompt when it appears, as a person in a terminal does.
function answer(t, answers, prepare = () => {}) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'sdd-cli-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  spawnSync('git', ['init', '-q'], { cwd: dir });
  prepare(dir);
  const body = `new ${marker}`;
  const sum = crypto.createHash('sha256').update(body).digest('hex');
  const stub = path.join(dir, 'stub.js');
  fs.writeFileSync(stub, `process.stdin.isTTY = process.stdout.isTTY = true;
    global.fetch = async (u) => new Response(u.endsWith('checksums.txt') ? '${sum}  ${asset}\\n${sum}  ${asset.replace('sdd', 'db-mcp')}\\n' : '${body}');`);
  const git = path.dirname(spawnSync('which', ['git'], { encoding: 'utf8' }).stdout.trim());
  const child = spawn(process.execPath, ['--require', stub, path.join(__dirname, '..', 'bin', 'cli.js')], {
    cwd: dir, env: { HOME: dir, PATH: git },
  });
  t.after(() => child.kill('SIGKILL'));
  let out = '';
  let seen = 0;
  child.stderr.on('data', (d) => { out += d; });
  child.stdout.on('data', (d) => {
    out += d;
    if (/: $/.test(out.slice(seen).replace(/\x1b\[\d*[A-Z]/g, '')) && answers.length) {
      seen = out.length;
      child.stdin.write(answers.shift());
    }
  });
  const read = (f) => { try { return fs.readFileSync(path.join(dir, f), 'utf8'); } catch { return null; } };
  return new Promise((resolve) => child.on('close', (code) => resolve({ dir, code, out, read })));
}

const connection = ['\r', 'y\r', 'y\r', 'migrate\r', '\r', '\r', 'my db\r', 'ana\r', "p@s:s/w#%'é\r"];

test('asks, hides the password and ignores .env.db', { ...opts, timeout: 20000 }, async (t) => {
  const r = await answer(t, [...connection], (d) => fs.writeFileSync(path.join(d, '.gitignore'), 'build/'));
  assert.strictEqual(r.code, 0, r.out);
  assert.strictEqual(r.read('.gitignore'), 'build/\n.env.db\n');
  assert.strictEqual(r.read('.env.db'), "DB_DSN=postgres://ana:p%40s%3As%2Fw%23%25'%C3%A9@localhost:5432/my%20db\nDB_ACCESS=migrate\n");
  assert.strictEqual(fs.statSync(path.join(r.dir, '.env.db')).mode & 0o777, 0o600);
  assert.ok(!r.out.includes('p@s') && !r.out.includes('p%40s'));
  assert.ok(r.read('.local/bin/sdd') && r.read('.local/bin/db-mcp'));
  assert.match(r.out, /also want the database agent/);
});

test('does not write credentials that git would track', { ...opts, timeout: 20000 }, async (t) => {
  const r = await answer(t, [...connection], (d) => {
    fs.writeFileSync(path.join(d, '.env.db'), '');
    spawnSync('git', ['add', '.env.db'], { cwd: d });
    fs.rmSync(path.join(d, '.env.db'));
  });
  assert.strictEqual(r.read('.env.db'), null);
  assert.match(r.out, /Connection not saved: git does not ignore/);
});

test('keeps an existing .env.db', { ...opts, timeout: 20000 }, async (t) => {
  const r = await answer(t, ['n\r', 'y\r'], (d) => fs.writeFileSync(path.join(d, '.env.db'), 'mine'));
  assert.strictEqual(r.read('.env.db'), 'mine');
  assert.strictEqual(r.read('.local/bin/sdd'), null);
});

test('Ctrl+C installs nothing', { ...opts, timeout: 20000 }, async (t) => {
  const r = await answer(t, ['\r', '\x03']);
  assert.strictEqual(r.code, 130);
  assert.strictEqual(r.read('.spring-sdd-kit/INSTALL.md'), null);
});
