// Merges the Go and frontend (npm) Syft CycloneDX scans into legal/bom.cdx.json, the SBOM shipped with AR Watcher
// (Sparks checklist v5 section 4, 7). Run by build-release.ps1, which produces the two input files. Adapted from
// SessionLab's scripts/merge-sbom.js.
//
// The Go scan covers both modules: arwatcher (collector, recommender, viewer server) and cmd/desktop (the Wails
// window). The frontend scan covers the viewer page, embedded in arwatcher.exe.
//
// Added by hand, because no package manager knows them (checklist v5 section 4 "vendored/copied"):
//   - the two fonts that spark-ui vendors and the build bundles (Inter var, Material Symbols Rounded), with the
//     SHA-256 of the exact woff2 files that ship.
// Corrected by hand:
//   - @liquidware/spark-ui declares "SEE LICENSE IN Spark_License(8-4-26).pdf": recorded as the named
//     "Liquidware Sparks Tool License" (Liquidware's own design system, not third-party open source).
//   - PrimeTek packages declare "SEE LICENSE IN LICENSE.md": named as the PrimeUI License (commercial).
const fs = require('node:fs');
const crypto = require('node:crypto');
const path = require('node:path');

const root = path.resolve(__dirname, '..');
const version = fs.readFileSync(path.join(root, 'VERSION'), 'utf8').trim();
const PRODUCT = 'AR Watcher';
const read = (f) => JSON.parse(fs.readFileSync(path.join(root, 'legal', f), 'utf8'));
const goScan = read('.go-sbom.json');
const frontend = read('.frontend-sbom.json');

// Prefer the go.mod (file) cataloguer over the binary cataloguer for the same name@version.
const seen = new Map();
for (const c of goScan.components || []) {
  const key = `${c.name}@${c.version}`;
  const isFile = c.properties?.some((p) => p.name === 'syft:package:foundBy' && p.value === 'go-module-file-cataloger');
  if (!seen.has(key) || isFile) seen.set(key, c);
}
// Our own modules and the stdlib pseudo-component are not third-party dependencies.
const OWN = new Set(['arwatcher', 'arwatcher-desktop', 'arwatcher-viewer', 'stdlib']);
const goComponents = [...seen.values()].filter((c) => !c.name.startsWith('\\') && !OWN.has(c.name));
// Syft lists the `file:` dependency twice: from the lockfile (real version) and as the link target (UNKNOWN).
const realVersion = new Set((frontend.components || []).filter((c) => c.version && c.version !== 'UNKNOWN').map((c) => c.name));
const frontendComponents = (frontend.components || []).filter(
  (c) => !OWN.has(c.name) && !(c.version === 'UNKNOWN' && realVersion.has(c.name)),
);

for (const c of frontendComponents) {
  if (c.name === '@liquidware/spark-ui') {
    c.licenses = [{ license: { name: 'Liquidware Sparks Tool License' } }];
  }
  const pointer = (c.licenses || []).some((l) => /^SEE LICENSE IN/i.test(l.license?.name || l.expression || ''));
  if (pointer && /^(primeng|primeicons|@primeicons\/|@primeui\/|@primeuix\/)/.test(c.name)) {
    c.licenses = [{ license: { name: 'PrimeUI License (PrimeTek Informatics, commercial)' } }];
  }
}

const sparkFonts = path.join(root, 'standards', 'SparkStandards-2.0.0', 'spark-ui', 'fonts');
function fontComponent(name, files, license, note) {
  const hashes = files.map((f) => ({
    alg: 'SHA-256',
    content: crypto.createHash('sha256').update(fs.readFileSync(path.join(sparkFonts, f))).digest('hex'),
  }));
  return {
    'bom-ref': `vendored-font:${name}`,
    type: 'file',
    name,
    version: 'spark-ui-2.0.0',
    purl: `pkg:generic/${encodeURIComponent(name.toLowerCase().replace(/ /g, '-'))}@spark-ui-2.0.0`,
    licenses: [{ license }],
    hashes,
    properties: [{ name: 'arwatcher:note', value: note }],
  };
}
const vendored = [
  fontComponent('Inter var', ['Inter-roman-var.woff2', 'Inter-italic-var.woff2'], { id: 'OFL-1.1' },
    'Vendored in spark-ui 2.0.0 (fonts/Inter-LICENSE.txt: SIL Open Font License 1.1, The Inter Project Authors).'),
  fontComponent('Material Symbols Rounded', ['material-symbols-rounded.woff2'], { id: 'Apache-2.0' },
    'Vendored in spark-ui 2.0.0, which ships no licence text for it; Google publishes Material Symbols under Apache-2.0 (ASSUMED until spark-ui documents it).'),
];

const merged = {
  $schema: 'http://cyclonedx.org/schema/bom-1.6.schema.json',
  bomFormat: 'CycloneDX',
  specVersion: '1.6',
  serialNumber: `urn:uuid:${crypto.randomUUID()}`,
  version: 1,
  metadata: {
    timestamp: new Date().toISOString(),
    tools: {
      components: [{ type: 'application', author: 'anchore', name: 'syft', version: goScan.metadata.tools.components[0].version }],
    },
    component: { 'bom-ref': 'arwatcher', type: 'application', name: PRODUCT, version },
  },
  components: [...goComponents, ...frontendComponents, ...vendored],
  dependencies: [...(frontend.dependencies || []), ...(goScan.dependencies || [])],
};

// Structural checks the checklist asks for per component (section 4). Not a full JSON-schema validation.
const problems = [];
for (const c of merged.components) {
  if (!c.name || !c.version) problems.push(`${c.name || '?'}: name or version missing`);
  if (!c.purl) problems.push(`${c.name}@${c.version}: purl missing`);
  if (!c.licenses || !c.licenses.length) problems.push(`${c.name}@${c.version}: licence missing`);
}
fs.writeFileSync(path.join(root, 'legal', 'bom.cdx.json'), JSON.stringify(merged, null, 2));
console.log(`Merged SBOM: ${merged.components.length} components (Go ${goComponents.length}, frontend ${frontendComponents.length}, vendored ${vendored.length})`);
if (problems.length) {
  console.warn(`SBOM gaps (${problems.length}):\n  ` + problems.join('\n  '));
}
fs.writeFileSync(path.join(root, 'legal', '.sbom-gaps.txt'), problems.join('\n'));
