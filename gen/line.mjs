// Generates the Go data of the line style (线性) from a checkout of kubai087/kubai-icons.
//
//   node gen/line.mjs --upstream ../kubai-icons [--only heart,book] [--check]
//
// A line icon's geometry depends on its stroke, so upstream keeps each icon's layers at strokes
// 1.5, 2 and 2.5 and draws any width with the nearest of them; four variants share one motion.
// This renders every width and variant with upstream's lineMarkup() and plays the icon's motion
// exactly as line-motion.js does: it merges its effects' poses per part and writes each part's
// transform, opacity, dash and clip into its tag. Two poses are left as attributes for the Go
// runtime, which is where their work has to happen:
//
//   - data-bend="gx gy ox oy" for a part whose pose scales it: MyGo draws no such transform over
//     path data, so the runtime scales the path's coordinates as upstream's scalePath does.
//   - an inline clipPath whose rect the runtime resizes, for scan and leaf.
//
// The markup at keyframes along the motion is then split into fixed text and numbers, and the
// Go side interpolates between them, so no motion trigonometry is ported and every curve is
// reproduced as sampled.

import fs from 'node:fs';
import zlib from 'node:zlib';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const TOL = 0.006;
const MIN_DEPTH = 3;
const MAX_DEPTH = 9;
// A looping motion, or a long spring, is sampled evenly: it has periodic features that adaptive
// splitting would either chase one by one or smooth away.
const SAMPLES = 96;
const LONG = 1200;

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

const { lineMarkup, LINE_VARIANTS } = await import(path.join(upstream, 'packages/core/src/line.js'));
const { EFFECTS, transform } = await import(path.join(upstream, 'packages/core/src/line-motion.js'));
const pkg = JSON.parse(fs.readFileSync(path.join(upstream, 'packages/core/package.json'), 'utf8'));
const pinned = JSON.parse(fs.readFileSync(path.join(here, 'upstream.json'), 'utf8'));
if (pinned.tag !== `kubai-icons@${pkg.version}`) {
  const msg = `${upstream} holds kubai-icons ${pkg.version}, but gen/upstream.json pins ${pinned.tag}`;
  if (check) throw new Error(msg);
  console.warn(`${msg}: update gen/upstream.json to the release generated from.`);
}

// The widths the style is drawn for; any other width draws with the nearest of them.
const WIDTHS = [1.5, 2, 2.5];
const files = fs.readdirSync(path.join(upstream, 'icons-line')).filter((n) => n.endsWith('.json')).sort();
const fmt = (n) => String(+n.toFixed(4));
const clamp = (v, a = 0, b = 1) => Math.min(b, Math.max(a, v));

// ---------- The motion, as line-motion.js plays it ----------
function groups(spec) {
  if (spec.on === 'all' || !spec.on) return [['all']];
  const list = spec.on.map((g) => [].concat(g));
  return spec.by || ['draw', 'variable', 'turn', 'leaf', 'scan'].includes(spec.t) ? list : [list.flat()];
}

const mergePose = (a, b) => ({
  x: (a.x ?? 0) + (b.x ?? 0), y: (a.y ?? 0) + (b.y ?? 0), r: (a.r ?? 0) + (b.r ?? 0),
  s: (a.s ?? 1) * (b.s ?? 1), sx: (a.sx ?? 1) * (b.sx ?? 1), sy: (a.sy ?? 1) * (b.sy ?? 1),
  a: a.a == null ? b.a : b.a == null ? a.a : a.a * b.a, w: a.w == null ? b.w : b.w == null ? a.w : Math.min(a.w, b.w),
  gx: a.gx == null ? b.gx : b.gx == null ? a.gx : a.gx * b.gx, gy: a.gy == null ? b.gy : b.gy == null ? a.gy : a.gy * b.gy,
  clip: a.clip == null ? b.clip : b.clip == null ? a.clip : Math.min(a.clip, b.clip),
  clipY: a.clipY == null ? b.clipY : b.clipY == null ? a.clipY : Math.min(a.clipY, b.clipY),
  o: b.o ?? a.o
});

// The animation upstream attaches, replayed to give the markup at one moment of it.
function motionOf(def) {
  const list = [].concat(def.fx || []);
  if (!list.length) return null;
  const parts = list.map((spec) => {
    const E = EFFECTS[spec.t];
    if (!E) throw new Error(`${def.name}: unknown effect ${spec.t}`);
    const gs = groups(spec);
    return { spec, gs, E, len: E.len(spec, gs.length) };
  });
  const loops = parts.some((p) => p.E.loop);
  const span = Math.max(...parts.map((p) => p.len));
  // The pose of every part at t, merged over all of the icon's effects.
  const poses = (t) => {
    const pose = {};
    for (const p of parts) {
      p.gs.forEach((grp, i) => {
        const q = p.E.pose(p.spec, t, i, p.gs.length) || {};
        for (const name of grp) pose[name] = mergePose(pose[name] || {}, { ...q, o: p.spec.o });
      });
    }
    return pose;
  };
  return { poses, length: span, loops };
}

// Writes poses into a markup: each part's transform, opacity, dash and clip.
const POSE_ATTRS = ['transform', 'opacity', 'stroke-dasharray', 'stroke-opacity', 'clip-path', 'data-bend'];
function write(base, pose) {
  let bent = false, clipped = false;
  let out = base.replace(/<g data-l="([^"]+)"([^>]*)>/g, (all, key, rest) => {
    const q = pose[key] || {};
    const gx = q.gx ?? 1, gy = q.gy ?? 1, isBent = Math.abs(gx - 1) > 1e-6 || Math.abs(gy - 1) > 1e-6;
    const attrs = [];
    if (isBent) {
      bent = true;
      const o = q.o || [12, 12];
      attrs.push(`data-bend="${fmt(gx)} ${fmt(gy)} ${fmt(o[0])} ${fmt(o[1])}"`);
    } else {
      attrs.push(`transform="${transform(q)}"`);
    }
    if (q.a != null) attrs.push(`opacity="${fmt(clamp(q.a))}"`);
    if (q.w != null) {
      attrs.push(`stroke-dasharray="${fmt(clamp(q.w))} 2"`);
      attrs.push(`stroke-opacity="${q.w < 0.01 ? 0 : 1}"`);
    }
    if (q.clip != null || q.clipY != null) {
      clipped = true;
      attrs.push(`clip-path="url(#__K__c)"`);
    }
    const kept = [];
    for (const m of rest.matchAll(/([\w-]+)="([^"]*)"/g)) if (!POSE_ATTRS.includes(m[1])) kept.push(m[0]);
    return `<g data-l="${key}" ${attrs.join(' ')}${kept.length ? ' ' + kept.join(' ') : ''}>`;
  });
  if (clipped) {
    // One rect serves every clipped part of an icon, as upstream's one clipRect serves each paint.
    const w = 36, h = 36;
    out = `<defs><clipPath id="__K__c" clipPathUnits="userSpaceOnUse"><rect x="-6" y="-6" width="${fmt(w)}" height="${fmt(h)}" data-cw="1" data-ch="1"/></clipPath></defs>` + out;
  }
  return { markup: out, bent, clipped };
}

// The rect of the clip is what the motion varies, and it is the only number in the defs that
// moves; it is written from the pose rather than fixed, so the runtime can interpolate it.
function writeClip(base, q) {
  if (q.clip == null && q.clipY == null) return base;
  const w = q.clip == null ? 36 : Math.max(0, q.clip + 6);
  const h = q.clipY == null ? 36 : Math.max(0, q.clipY + 6);
  return base.replace(/<rect x="-6" y="-6" width="[^"]*" height="[^"]*"/, `<rect x="-6" y="-6" width="${fmt(w)}" height="${fmt(h)}"`);
}

// ---------- Splitting markup into fixed text and moving numbers ----------
const NUMERIC = new Set(['d', 'transform', 'x', 'y', 'width', 'height', 'cx', 'cy', 'r', 'rx', 'ry', 'x1', 'y1', 'x2', 'y2', 'opacity', 'fill-opacity', 'stroke-opacity', 'stroke-width', 'stroke-dashoffset', 'stroke-dasharray', 'offset', 'points', 'data-bend']);
const NUM = /-?(?:\d+\.?\d*|\.\d+)(?:e-?\d+)?/gy;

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

// ---------- Keyframes ----------
function track(m, base) {
  const cache = new Map();
  const at = (u) => {
    const k = +u.toFixed(5);
    if (!cache.has(k)) {
      const pose = m.poses(k * m.length);
      const { markup } = write(base, pose);
      cache.set(k, tokenize(writeClip(markup, pose.__clip || {})));
    }
    return cache.get(k);
  };
  const keys = new Set([0, 1]);
  if (m.loops || m.length > LONG) {
    for (let i = 1; i < SAMPLES; i++) keys.add(+(i / SAMPLES).toFixed(5));
  } else {
    const fits = (a, b) => {
      const A = at(a), B = at(b);
      if (A.key !== B.key) return false;
      for (const q of [0.25, 0.5, 0.75]) {
        const mid = at(a + (b - a) * q);
        if (mid.key !== A.key) return false;
        for (let i = 0; i < A.nums.length; i++) if (Math.abs(A.nums[i] + (B.nums[i] - A.nums[i]) * q - mid.nums[i]) > TOL) return false;
      }
      return true;
    };
    const split = (a, b, depth) => {
      if (depth >= MAX_DEPTH || (depth >= MIN_DEPTH && fits(a, b))) return;
      const mid = +((a + b) / 2).toFixed(5);
      keys.add(mid);
      split(a, mid, depth + 1);
      split(mid, b, depth + 1);
    };
    split(0, 1, 0);
  }
  return [...keys].sort((x, y) => x - y).map((u) => ({ v: u, ...at(u) }));
}

// The templates shared by an icon's keys, as in the layered generator.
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
    keys: keys.map((k) => {
      const tpl = tpls.get(k.key);
      return [+fmt(k.v), tpl.index, ...tpl.slots.map((i) => +fmt(k.nums[i]))];
    })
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
  const def = JSON.parse(fs.readFileSync(path.join(upstream, 'icons-line', f), 'utf8'));
  const go = goName(name);
  if (names.has(go)) throw new Error(`Go name ${go} of ${name} collides with ${names.get(go)}`);
  names.set(go, name);
  // The markup at rest for every width and variant: the geometry follows the width, the paint
  // the variant. The motion is sampled into each of the twelve, as both the paths and the ways
  // parts nest differ between them (the fill variant lifts a group out of the whole).
  const marks = WIDTHS.map((w) => LINE_VARIANTS.map((v) => lineMarkup(def, { s: w, variant: v })));
  // The geometry snaps to the nearest of the three widths, but a stroke-width attribute is drawn
  // at the width asked for, whatever it is: upstream writes (s + extra) / scale, which is affine
  // in s. Each occurrence's two coefficients are read off two nearby renders, so the Go runtime
  // draws any width exactly, not only the three the geometry comes in.
  const widthOf = (m) => [...m.matchAll(/stroke-width="([^"]*)"/g)].map((x) => +x[1]);
  const coefs = WIDTHS.map((w) => LINE_VARIANTS.map((v) => {
    const d = 0.01;
    const v0 = widthOf(marks[WIDTHS.indexOf(w)][LINE_VARIANTS.indexOf(v)]);
    const v1 = widthOf(lineMarkup(def, { s: w - d, variant: v }));
    if (v0.length !== v1.length) throw new Error(`${name}: stroke widths differ in count`);
    return v0.map((a, i) => {
      const k = (a - v1[i]) / d;
      return [+fmt(k), +fmt(a - k * w)];
    });
  }));
  const m = motionOf({ ...def, name });
  const combos = WIDTHS.map((w, i) => LINE_VARIANTS.map((v, j) => {
    const keys = m ? track(m, marks[i][j]) : null;
    if (keys) keyframes += keys.length;
    return keys ? pack(keys) : { templates: [], keys: [] };
  }));
  const json = JSON.stringify({
    viewBox: '0 0 24 24',
    widths: WIDTHS,
    variants: LINE_VARIANTS,
    marks,
    coefs,
    length: m ? m.length : 0,
    loops: m ? m.loops : false,
    combos
  });
  const blob = zlib.deflateRawSync(Buffer.from(json), { level: 9 });
  raw += json.length;
  packed += blob.length;
  icons.push({ name, go, blob });
  index.push({ name, go, zh: def.zh || '', category: def.category || '', fx: [].concat(def.fx || []).map((x) => x.t).join(','), key: def.key || '' });
}

const header = `// Code generated by gen/line.mjs from kubai-icons ${pkg.version}; DO NOT EDIT.\n\npackage line\n\n`;
const chunks = icons.map(({ go, name, blob }) => {
  return `// ${go} is the ${name} icon, in the line style.\nfunc ${go}() *Icon {\n\treturn f${go}.icon(f${go}Data, ${JSON.stringify(name)})\n}\n\nvar f${go} family\n\nconst f${go}Data = ${goBlob(blob)}\n`;
}).join('\n');

const catalog = `// Code generated by gen/line.mjs from kubai-icons ${pkg.version}; DO NOT EDIT.\n\npackage line\n\n// Version is the kubai-icons release the icons were generated from.\nconst Version = ${JSON.stringify(pkg.version)}\n\n// Count is the number of line icons.\nconst Count = ${index.length}\n`;

// The registry in all/, so a gallery can list the line icons beside the others.
const registry = `// Code generated by gen/line.mjs from kubai-icons ${pkg.version}; DO NOT EDIT.\n\npackage all\n\nimport "github.com/yldm-tech/mygo-kubai-icons/line"\n\n// A LineEntry is one line icon: its upstream name, the name of its function in package line, upstream's Simplified Chinese name, its category and the effects its motion plays, and the function.\ntype LineEntry struct {\n\tName     string\n\tGoName   string\n\tZh       string\n\tCategory string\n\tFx       string\n\tIcon     func() *line.Icon\n}\n\n// Line lists every line icon in name order.\nvar Line = []LineEntry{\n${index.map((e) => `\t{${JSON.stringify(e.name)}, ${JSON.stringify(e.go)}, ${JSON.stringify(e.zh)}, ${JSON.stringify(e.category)}, ${JSON.stringify(e.fx)}, line.${e.go}},\n`).join('')}}\n`;

const want = new Map();
want.set(path.join(outDir, 'line', 'icons_gen.go'), header + chunks);
if (!only) want.set(path.join(outDir, 'line', 'version_gen.go'), catalog);
if (!only) want.set(path.join(outDir, 'all', 'line_gen.go'), registry);

if (check) {
  const stale = [];
  for (const [file, src] of want) if (!fs.existsSync(file) || fs.readFileSync(file, 'utf8') !== src) stale.push(path.relative(outDir, file));
  if (stale.length) { console.error(`Generated files are stale:\n  ${stale.join('\n  ')}`); process.exit(1); }
  console.log(`${want.size} generated files are up to date.`);
} else {
  for (const [file, src] of want) { fs.mkdirSync(path.dirname(file), { recursive: true }); fs.writeFileSync(file, src); }
  console.log(`${index.length} line icons, ${keyframes} keyframes, ${(raw / 1e6).toFixed(2)} MB of data packed into ${(packed / 1e6).toFixed(2)} MB, in ${((Date.now() - started) / 1000).toFixed(1)}s.`);
}
