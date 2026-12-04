// Regenerates legal/THIRD-PARTY-NOTICES.txt from legal/bom.cdx.json; run by build-release.ps1 after merge-sbom.js.
// Deterministic, alphabetically sorted, one entry per component with its licence(s). Adapted from SessionLab.
const fs = require('node:fs');
const path = require('node:path');

const root = path.resolve(__dirname, '..');
const version = fs.readFileSync(path.join(root, 'VERSION'), 'utf8').trim();
const bom = JSON.parse(fs.readFileSync(path.join(root, 'legal', 'bom.cdx.json'), 'utf8'));

function licenseStr(c) {
  if (!c.licenses || !c.licenses.length) return 'Unknown';
  return c.licenses.map((l) => l.license?.id || l.license?.name || l.expression || 'Unknown').join(' OR ');
}

const sorted = [...bom.components].sort((a, b) => a.name.localeCompare(b.name));
const lines = [];
lines.push('THIRD-PARTY NOTICES');
lines.push(`AR Watcher v${version}`);
lines.push(`Generated ${bom.metadata.timestamp} from bom.cdx.json (CycloneDX 1.6) via Syft.`);
lines.push('');
lines.push('This tool is built with the following third-party / open-source components.');
lines.push('Full machine-readable inventory: bom.cdx.json (this folder).');
lines.push('');
if (sorted.some((c) => /^(primeng|primeicons|@primeui\/|@primeuix\/)/.test(c.name))) {
  lines.push('NOTE on primeng / primeicons / @primeui/* / @primeuix/* (PrimeTek Informatics):');
  lines.push('  These packages ship under the PrimeUI License (Community/Commercial dual license),');
  lines.push('  not a standard open-source license. This project uses them under a purchased');
  lines.push('  Commercial developer license. See LICENSE.md inside the primeng npm package for the');
  lines.push('  full terms.');
  lines.push('');
}
lines.push('='.repeat(78));
lines.push('');

for (const c of sorted) {
  lines.push(`${c.name}@${c.version}`);
  lines.push(`  ${c.purl || ''}`);
  lines.push(`  License: ${licenseStr(c)}`);
  lines.push('');
}

fs.writeFileSync(path.join(root, 'legal', 'THIRD-PARTY-NOTICES.txt'), lines.join('\n'));
console.log(`Wrote THIRD-PARTY-NOTICES.txt: ${sorted.length} entries`);

const unknown = sorted.filter((c) => licenseStr(c) === 'Unknown');
if (unknown.length) {
  console.warn('WARNING: components with unresolved license:', unknown.map((c) => c.name).join(', '));
}
