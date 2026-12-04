// Spark Standards adherence gate for the viewer frontend: applies the restricted-syntax rules of
// standards/SparkStandards-2.0.0/spark-ui/lint/adherence.oxlintrc.json (raw hex colours, raw px values, fonts the
// design system does not provide) to every string literal in frontend/src/**/*.ts. Reads the patterns from that file,
// so a new standard version brings its own rules. oxlint itself is not a dependency of this project; this script
// covers the same literal rules. Any hit stops the release build.
const fs = require('node:fs');
const path = require('node:path');

const root = path.resolve(__dirname, '..');
const cfg = JSON.parse(fs.readFileSync(path.join(root, 'standards', 'SparkStandards-2.0.0', 'spark-ui', 'lint', 'adherence.oxlintrc.json'), 'utf8'));
const rules = (cfg.rules['no-restricted-syntax'] || []).slice(1).map((r) => {
  const m = /^Literal\[value=\/(.*)\/([a-z]*)\]$/.exec(r.selector);
  if (!m) throw new Error(`unsupported selector: ${r.selector}`);
  return { re: new RegExp(m[1].replace(/\\\\/g, '\\'), m[2]), message: r.message };
});

function walk(dir, out = []) {
  for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, e.name);
    if (e.isDirectory()) walk(p, out);
    else if (e.name.endsWith('.ts') && !e.name.endsWith('.spec.ts') && e.name !== 'primeui-license.ts') out.push(p);
  }
  return out;
}

const literal = /'(?:[^'\\\n]|\\.)*'|"(?:[^"\\\n]|\\.)*"|`(?:[^`\\]|\\.)*`/g;
const hits = [];
for (const f of walk(path.join(root, 'frontend', 'src'))) {
  const text = fs.readFileSync(f, 'utf8');
  for (const m of text.matchAll(literal)) {
    const value = m[0].slice(1, -1);
    for (const r of rules) {
      if (r.re.test(value)) {
        const line = text.slice(0, m.index).split('\n').length;
        hits.push(`${path.relative(root, f)}:${line}: ${r.message} (${value.slice(0, 60)})`);
      }
    }
  }
}
console.log(`adherence: ${rules.length} rules, ${hits.length} finding(s)`);
for (const h of hits) console.log('  ' + h);
process.exit(hits.length ? 1 : 0);
