// Generates the Go data of the two-tone style (双色面性) from a checkout of kubai087/kubai-icons.
//
//   node gen/duotone.mjs --upstream ../kubai-icons [--only heart,folder] [--check]
//
// Upstream's duoMarkup() turns an icon's layer data into markup whose moving parts are tagged
// data-l, and duoPose() gives each of those parts its transform, opacity and stroke dash at a
// point of the hover motion. Both are pure functions of that point, so this renders the whole
// markup at keyframes along the motion and splits it into fixed text and numbers, as the
// layered generator does. The Go runtime interpolates between the keys, so none of the
// motion's easing has to be ported: the curve is in the samples.

import fs from 'node:fs';
import zlib from 'node:zlib';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const TOL = 0.004;
const MIN_DEPTH = 3;
const MAX_DEPTH = 9;

const args = process.argv.slice(2);
const opt = (name, fallback) => {
  const i = args.indexOf(`--${name}`);
  return i >= 0 ? args[i + 1] : fallback;
};
const upstream = path.resolve(opt('upstream', '../kubai-icons'));
const here = path.dirname(fileURLToPath(import.meta.url));
const outDir = path.resolve(opt('out', path.join(here, '..')));
const only = opt('only') ? new Set(opt('only').split(',')) : null;
const check = args.includes('--check');

const { duoMarkup, duoPose, duoDuration } = await import(path.join(upstream, 'packages/core/src/duotone.js'));
const pkg = JSON.parse(fs.readFileSync(path.join(upstream, 'packages/core/package.json'), 'utf8'));
const pinned = JSON.parse(fs.readFileSync(path.join(here, 'upstream.json'), 'utf8'));
if (pinned.tag !== `kubai-icons@${pkg.version}`) {
  const msg = `${upstream} holds kubai-icons ${pkg.version}, but gen/upstream.json pins ${pinned.tag}`;
  if (check) throw new Error(msg);
  console.warn(`${msg}: update gen/upstream.json to the release generated from.`);
}

const files = fs.readdirSync(path.join(upstream, 'icons-duotone')).filter((n) => n.endsWith('.json')).sort();
const fmt = (n) => String(+n.toFixed(4));

// ---------- Markup at one point of the motion ----------
// Every <g data-l="k"> takes the pose's attributes, replacing any it had: transform always,
// opacity and the stroke dash when the pose has them.
const POSE_ATTRS = ['transform', 'opacity', 'stroke-dasharray', 'stroke-opacity'];
function applyPose(markup, poses) {
  return markup.replace(/<g data-l="([^"]*)"([^>]*)>/g, (all, key, rest) => {
    const p = poses[key];
    if (!p) return all;
    let attrs = ` transform="${p.transform}"`;
    if (p.opacity !== undefined) attrs += ` opacity="${p.opacity}"`;
    if (p['stroke-dasharray'] !== undefined) attrs += ` stroke-dasharray="${p['stroke-dasharray']}" stroke-opacity="${p['stroke-opacity']}"`;
    let kept = rest.trim();
    if (kept) {
      const out = [];
      for (const m of kept.matchAll(/([\w-]+)="([^"]*)"/g)) if (!POSE_ATTRS.includes(m[1])) out.push(m[0]);
      kept = out.length ? ' ' + out.join(' ') : '';
    }
    return `<g data-l="${key}"${attrs}${kept}>`;
  });
}

// ---------- Splitting markup into fixed text and moving numbers ----------
const NUMERIC = new Set(['d', 'transform', 'x', 'y', 'width', 'height', 'cx', 'cy', 'r', 'rx', 'ry', 'x1', 'y1', 'x2', 'y2', 'opacity', 'fill-opacity', 'stroke-opacity', 'stroke-width', 'stroke-dashoffset', 'stroke-dasharray', 'offset', 'points']);
const NUM = /-?(?:\d+\.?\d*|\.\d+)(?:e-?\d+)?/gy;

// Splits path data into text and numbers, keeping arc flags in the text: they cannot be interpolated.
function splitPath(d, text, nums) {
  let cmd = '', argi = 0, i = 0, lit = '';
  while (i < d.length) {
    const ch = d[i];
    if (/[A-Za-z]/.test(ch)) { cmd = ch.toUpperCase(); argi = 0; lit += ch; i++; continue; }
    if (/[-.\d]/.test(ch)) {
      const flag = cmd === 'A' && (argi % 7 === 3 || argi % 7 === 4);
      let tok = ch;
      if (!flag) { NUM.lastIndex = i; tok = NUM.exec(d)[0]; }
      if (flag) lit += tok;
      else { text.push(lit); lit = ''; nums.push(+tok); }
      argi++;
      i += tok.length;
      continue;
    }
    lit += ch;
    i++;
  }
  return lit;
}

function tokenize(markup) {
  const text = [], nums = [];
  let lit = '', last = 0;
  for (const m of markup.matchAll(/([:\w-]+)="([^"]*)"/g)) {
    lit += markup.slice(last, m.index);
    last = m.index + m[0].length;
    const [, name, value] = m;
    if (!NUMERIC.has(name)) { lit += m[0]; continue; }
    lit += `${name}="`;
    if (name === 'd') {
      const sub = [];
      const tail = splitPath(value, sub, nums);
      if (sub.length) { sub[0] = lit + sub[0]; text.push(...sub); lit = tail; } else lit += tail;
    } else {
      let j = 0;
      for (const n of value.matchAll(/-?(?:\d+\.?\d*|\.\d+)(?:e-?\d+)?/g)) {
        text.push(lit + value.slice(j, n.index));
        lit = '';
        nums.push(+n[0]);
        j = n.index + n[0].length;
      }
      lit += value.slice(j);
    }
    lit += '"';
  }
  text.push(lit + markup.slice(last));
  return { text, nums, key: text.join('\u0002') };
}

// ---------- Adaptive keyframes ----------
function track(base, def, long) {
  const cache = new Map();
  const at = (t) => {
    const k = +t.toFixed(4);
    if (!cache.has(k)) cache.set(k, tokenize(applyPose(base, duoPose(def, k))));
    return cache.get(k);
  };
  const keys = new Set([0, 1]);
  const fits = (a, b) => {
    const A = at(a), B = at(b);
    if (A.key !== B.key) return false;
    for (const q of [0.25, 0.5, 0.75]) {
      const m = at(a + (b - a) * q);
      if (m.key !== A.key) return false;
      for (let i = 0; i < A.nums.length; i++) if (Math.abs(A.nums[i] + (B.nums[i] - A.nums[i]) * q - m.nums[i]) > TOL) return false;
    }
    return true;
  };
  const split = (a, b, depth) => {
    if (depth >= MAX_DEPTH || (depth >= MIN_DEPTH && fits(a, b))) return;
    const m = +((a + b) / 2).toFixed(4);
    keys.add(m);
    split(a, m, depth + 1);
    split(m, b, depth + 1);
  };
  split(0, 1, 0);
  return [...keys].sort((x, y) => x - y).map((q) => ({ v: q, ...at(q) }));
}

// The templates shared by an icon's keys, as in the layered generator: numbers that never move
// fold into the text, and numbers that always move together share one slot.
function pack(keys) {
  const tpls = new Map();
  for (const k of keys) {
    if (!tpls.has(k.key)) tpls.set(k.key, { text: k.text, frames: [] });
    tpls.get(k.key).frames.push(k.nums);
  }
  const out = [];
  for (const tpl of tpls.values()) {
    const n = tpl.frames[0].length;
    const slots = [], bySeries = new Map(), refs = [];
    const text = [tpl.text[0]];
    for (let i = 0; i < n; i++) {
      const series = tpl.frames.map((f) => fmt(f[i]));
      if (series.every((v) => v === series[0])) { text[text.length - 1] += series[0] + tpl.text[i + 1]; continue; }
      const key = series.join(',');
      if (!bySeries.has(key)) { bySeries.set(key, slots.length); slots.push(i); }
      refs.push(bySeries.get(key));
      text.push(tpl.text[i + 1]);
    }
    tpl.index = out.length;
    tpl.slots = slots;
    out.push({ text, refs });
  }
  return {
    templates: out,
    tracks: [{ keys: keys.map((k) => {
      const tpl = tpls.get(k.key);
      return [+fmt(k.v), tpl.index, ...tpl.slots.map((i) => +fmt(k.nums[i]))];
    }) }]
  };
}

const goBlob = (buf) => {
  const b = buf.toString('base64');
  const lines = [];
  for (let i = 0; i < b.length; i += 120) lines.push(b.slice(i, i + 120));
  return '`\n' + lines.join('\n') + '`';
};
const INITIALISMS = new Set(['api', 'ascii', 'cpu', 'css', 'dns', 'eof', 'faq', 'gps', 'gpu', 'html', 'http', 'https', 'id', 'ip', 'json', 'pdf', 'qr', 'ram', 'rss', 'sql', 'ssh', 'tcp', 'tv', 'ui', 'uri', 'url', 'usb', 'vpn', 'xml', 'ai', 'nfc', 'sms']);
function goName(name) {
  const parts = name.split('-');
  let s = '';
  for (let i = 0; i < parts.length; i++) {
    const p = parts[i];
    if (i && /^\d/.test(p) && /\d$/.test(parts[i - 1])) s += '_';
    s += INITIALISMS.has(p) ? p.toUpperCase() : p.charAt(0).toUpperCase() + p.slice(1);
  }
  return /^\d/.test(s) ? 'Icon' + s : s;
}

const names = new Map();
const index = [];
let keyframes = 0, raw = 0, packed = 0;
const started = Date.now();
const icons = [];
for (const f of files) {
  const name = f.slice(0, -5);
  if (only && !only.has(name)) continue;
  const def = JSON.parse(fs.readFileSync(path.join(upstream, 'icons-duotone', f), 'utf8'));
  const go = goName(name);
  if (names.has(go)) throw new Error(`Go name ${go} of ${name} collides with ${names.get(go)}`);
  names.set(go, name);
  const base = duoMarkup(def);
  const keys = track(base, def, true);
  keyframes += keys.length;
  const data = pack(keys);
  const json = JSON.stringify({ viewBox: '0 0 16 16', duration: duoDuration(def), ...data });
  const blob = zlib.deflateRawSync(Buffer.from(json), { level: 9 });
  raw += json.length;
  packed += blob.length;
  icons.push({ name, go, def, blob });
  index.push({ name, go, zh: def.zh || '', key: def.key || '', moves: Object.keys(def.moves || {}).length });
}

const header = `// Code generated by gen/duotone.mjs from kubai-icons ${pkg.version}; DO NOT EDIT.\n\npackage duotone\n\n`;
const chunks = icons.map(({ go, name, blob }) => {
  return `// ${go} is the ${name} icon, in the two-tone style.\nfunc ${go}() *Icon {\n\treturn f${go}.icon(f${go}Data, ${JSON.stringify(name)})\n}\n\nvar f${go} family\n\nconst f${go}Data = ${goBlob(blob)}\n`;
}).join('\n');

const catalog = `// Code generated by gen/duotone.mjs from kubai-icons ${pkg.version}; DO NOT EDIT.\n\npackage duotone\n\n// Version is the kubai-icons release the icons were generated from.\nconst Version = ${JSON.stringify(pkg.version)}\n\n// Count is the number of two-tone icons.\nconst Count = ${index.length}\n`;

// The registry in all/, so a gallery can list the two-tone icons beside the layered ones.
const registry = `// Code generated by gen/duotone.mjs from kubai-icons ${pkg.version}; DO NOT EDIT.\n\npackage all\n\nimport "github.com/yldm-tech/mygo-kubai-icons/duotone"\n\n// A DuotoneEntry is one two-tone icon: its upstream name, the name of its function in package duotone, upstream's Simplified Chinese name and the function.\ntype DuotoneEntry struct {\n\tName   string\n\tGoName string\n\tZh     string\n\tIcon   func() *duotone.Icon\n}\n\n// Duotone lists every two-tone icon in name order.\nvar Duotone = []DuotoneEntry{\n${index.map((e) => `\t{${JSON.stringify(e.name)}, ${JSON.stringify(e.go)}, ${JSON.stringify(e.zh)}, duotone.${e.go}},\n`).join('')}}\n`;

const want = new Map();
want.set(path.join(outDir, 'duotone', 'icons_gen.go'), header + chunks);
if (!only) want.set(path.join(outDir, 'duotone', 'version_gen.go'), catalog);
if (!only) want.set(path.join(outDir, 'all', 'duotone_gen.go'), registry);

if (check) {
  const stale = [];
  for (const [file, src] of want) if (!fs.existsSync(file) || fs.readFileSync(file, 'utf8') !== src) stale.push(path.relative(outDir, file));
  if (stale.length) { console.error(`Generated files are stale:\n  ${stale.join('\n  ')}`); process.exit(1); }
  console.log(`${want.size} generated files are up to date.`);
} else {
  for (const [file, src] of want) { fs.mkdirSync(path.dirname(file), { recursive: true }); fs.writeFileSync(file, src); }
  console.log(`${index.length} two-tone icons, ${keyframes} keyframes, ${(raw / 1e6).toFixed(2)} MB of data packed into ${(packed / 1e6).toFixed(2)} MB, in ${((Date.now() - started) / 1000).toFixed(1)}s.`);
}
