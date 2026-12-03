#!/usr/bin/env node
// Copies the kit into <cwd>/.sdd-orchestrator/ so Claude Code can follow INSTALL.md.
// ponytail: no template rendering here; the install is an agent interview by design (see INSTALL.md).
const fs = require('fs');
const path = require('path');

const src = path.join(__dirname, '..');
const dest = path.join(process.cwd(), '.sdd-orchestrator');

if (fs.existsSync(dest) && !process.argv.includes('--force')) {
  console.error(`${dest} already exists. Re-run with --force to overwrite it.`);
  process.exit(1);
}
for (const f of ['INSTALL.md', 'templates']) {
  fs.cpSync(path.join(src, f), path.join(dest, f), { recursive: true, force: true });
}
console.log(`Kit copied to ${dest}

Next, in this project, tell Claude Code:
  follow .sdd-orchestrator/INSTALL.md`);
