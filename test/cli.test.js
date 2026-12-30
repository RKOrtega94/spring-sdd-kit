// Runs bin/cli.js with a fake HOME, PATH and fetch: no network, nothing outside a temporary folder.
const assert = require('assert');
const crypto = require('crypto');
const { spawnSync } = require('child_process');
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
