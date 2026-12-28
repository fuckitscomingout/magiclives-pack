// Everything outside the scene that lives on the same grid of square cells: all of the launcher's text, its buttons and
// the vein that shows progress. The browser never draws a letter itself, so there is no smooth text anywhere.

import { GLYPHS, KERN } from './glyphs.js';

const ORDER = new Float32Array(64);
for (let y = 0; y < 8; y++) for (let x = 0; x < 8; x++) {
  const q = x ^ y, v = ((q & 1) << 5) | ((y & 1) << 4) | ((q & 2) << 2) | ((y & 2) << 1) | ((q & 4) >> 1) | ((y & 4) >> 2);
  ORDER[y * 8 + x] = (v + 0.5) / 64;
}
export const bayer = (x, y) => ORDER[(y & 7) * 8 + (x & 7)];

// A button only shows its keyboard highlight while the keyboard is being used.
let keys = false;
addEventListener('keydown', () => { keys = true; }, true);
for (const e of ['pointermove', 'pointerdown']) addEventListener(e, () => { keys = false; }, true);

const rgb = (...c) => (255 << 24) | (Math.round(c[2] * 255) << 16) | (Math.round(c[1] * 255) << 8) | Math.round(c[0] * 255);
export const FLESH = [rgb(0.027, 0.008, 0.016), rgb(0.145, 0.020, 0.043), rgb(0.384, 0.039, 0.075), rgb(0.725, 0.082, 0.118), rgb(1, 0.294, 0.255), rgb(1, 0.886, 0.804)];
export const BONE = [rgb(0.145, 0.020, 0.043), rgb(0.478, 0.133, 0.129), rgb(0.773, 0.573, 0.463), rgb(0.929, 0.867, 0.776), rgb(1, 0.988, 0.957)];
export const pick = (list, lum, th) => { const v = Math.min(Math.max(lum, 0), 0.999) * (list.length - 1), i = Math.floor(v); return list[v - i > th ? i + 1 : i]; };

const clamp = (v, a = 0, b = 1) => Math.min(Math.max(v, a), b);
export const smooth = (a, b, x) => { const t = clamp((x - a) / (b - a)); return t * t * (3 - 2 * t); };
const TABLE = Float32Array.from({ length: 4096 }, (_, i) => { const s = Math.sin(i * 127.1 + 311.7) * 43758.5453; return s - Math.floor(s); });
export function noise(x, y) {
  const i = Math.floor(x), j = Math.floor(y), f = x - i, g = y - j, u = f * f * (3 - 2 * f), v = g * g * (3 - 2 * g);
  const h = (a, b) => TABLE[((b & 63) << 6) | (a & 63)];
  return (h(i, j) * (1 - u) + h(i + 1, j) * u) * (1 - v) + (h(i, j + 1) * (1 - u) + h(i + 1, j + 1) * u) * v;
}

// The grid: how many device pixels one cell has, and the same in CSS pixels. Everything is a multiple of it. A cell is as
// big as it can be while the layout still fits, which takes 360 by 212 cells; "short" windows get tighter margins.
export const grid = { dev: 3, c: 3, w: 0, h: 0, short: false };
export function measureGrid(cols = 360, rows = 212) {
  const d = window.devicePixelRatio || 1;
  grid.dev = Math.max(2, Math.floor(Math.min(innerWidth / cols, innerHeight / rows) * d + 0.01)); grid.c = grid.dev / d;
  grid.w = Math.ceil(innerWidth / grid.c); grid.h = Math.ceil(innerHeight / grid.c); grid.short = innerHeight / grid.c < 240;
  const s = document.documentElement.style;
  s.setProperty('--c', grid.c + 'px'); s.setProperty('--cols', Math.floor(innerWidth / grid.c)); s.setProperty('--rows', Math.floor(innerHeight / grid.c));
  document.documentElement.classList.toggle('short', grid.short);
}

// ---- letters --------------------------------------------------------------------------------------------------------

// The sizes of the lettering in cells: the room above the capitals, how tall these are, the room below their line, and
// how far it is from one line to the next.
export const TYPE = {
  play: { head: 1, rise: 21, foot: 8, line: 26 }, huge: { head: 1, rise: 36, foot: 9, line: 42 }, title: { head: 1, rise: 15, foot: 8, line: 20 },
  text: { head: 3, rise: 8, foot: 3, line: 12 }, small: { head: 3, rise: 7, foot: 3, line: 11 },
};

// INK says how lettering is coloured: which colours, how bright at the top of a capital, and how much darker at its foot.
// There are only two or three colours in each, far apart, so the way from one to the next shows as dots in every letter.
const [, RAW, TAN, , WHITE] = BONE;
export const INK = {
  bone: { list: [RAW, TAN, WHITE], top: 1.02, fall: 0.50 },         // what matters
  dim: { list: [RAW, TAN, WHITE], top: 0.80, fall: 0.42 },          // the small print
  blood: { list: [FLESH[3], FLESH[4], FLESH[5]], top: 0.80, fall: 0.55 },
  dark: { list: [FLESH[0], FLESH[2], FLESH[3]], top: 0.04, fall: -0.36 }, // on a button that is full of blood
  off: { list: [FLESH[1], RAW], top: 0.86, fall: 0.50 },            // on a button that does nothing now
};
export const inked = (ink, v, th, light = 0) => pick(ink.list, ink.top - ink.fall * v + light, th);

// The light that moves over letters: the pointer's, and a slow band that crosses the window from the top left. FLESH and
// CRAFT get the same two in their shader, so everything written in the launcher lights up together.
export const glow = { x: 0, y: 0, lamp: 0, band: -1e4, moved: false };
function shine(x, y) {
  const far = x + y * 0.8 - glow.band, band = far > -45 && far < 45 ? 0.34 * Math.exp(-((far / 15) ** 2)) : 0;
  return band + (glow.lamp && 0.24 * glow.lamp / (1 + ((x - glow.x) ** 2 + (y - glow.y) ** 2) / 1300));
}

const found = new Map();
// letterOf finds a letter's dots. One that is not in the table, because a file or a folder can have a name in any
// alphabet, is drawn by the browser at one point per cell and then cut to on and off, so it is made of dots as well.
function letterOf(c, type) {
  const known = GLYPHS[type][c] || found.get(type + c); if (known) return known;
  const { rise, line } = TYPE[type], g = document.createElement('canvas').getContext('2d', { willReadFrequently: true }), font = `bold ${Math.round(rise * 1.36)}px serif`;
  g.font = font; const w = Math.ceil(g.measureText(c).width) + 2, h = line + 6; g.canvas.width = w; g.canvas.height = h; g.font = font; g.fillText(c, 1, rise + 4);
  const a = g.getImageData(0, 0, w, h).data; let dots = ''; for (let k = 0; k < w * h; k += 4) dots += [0, 1, 2, 3].reduce((n, b) => n * 2 + (a[(k + b) * 4 + 3] > 110), 0).toString(16);
  const made = [w - 1, -1, rise + 4, w, dots]; found.set(type + c, made); return made;
}
// Letters with their accents, and words in alphabets whose letters join up, stay in one piece.
const lettersOf = (text) => text.match(/[\u0590-\u08ff\u0900-\u0dff]+|\P{M}\p{M}*/gu) || [];
// near is how much closer two letters stand than usual, or how much further apart so that they do not touch.
const bare = (c) => c.normalize('NFD')[0], near = (type, a, b) => (a && KERN[type][bare(a) + bare(b)]) || 0;
function lengthOf(text, type) { let w = 0, last = ''; for (const c of lettersOf(text)) { w += letterOf(c, type)[0] + near(type, last, c); last = c; } return w; }

// linesOf breaks text into lines of at most `wide` cells: between words, and inside a word only when it has no room on a
// line of its own, as a long path or file name. If that makes more than `most` lines, the last one ends in dots.
function linesOf(text, type, wide, most) {
  const out = [], fits = (s) => lengthOf(s, type) <= wide;
  for (const part of text.split('\n')) {
    let line = '';
    for (const word of part.split(' ')) {
      if (line && fits(word) && !fits(line + ' ' + word)) { out.push(line); line = word; continue; }
      line = line ? line + ' ' + word : word;
      while (!fits(line)) {
        let n = line.length - 1; while (n > 1 && !fits(line.slice(0, n))) n--;
        const at = Math.max(...['\\', '/', ' ', '-', '_', '+'].map((c) => line.lastIndexOf(c, n - 1))) + 1; if (at > n / 2) n = at;
        out.push(line.slice(0, n)); line = line.slice(n);
      }
    }
    out.push(line);
  }
  if (out.length > most) { let last = out[most - 1]; while (!fits(last + '\u2026')) last = last.slice(0, -1); out.length = most; out[most - 1] = last.trimEnd() + '\u2026'; }
  return out;
}

const cache = new Map();
// maskOf turns text into a picture with one number per cell: 1 is a letter, 2 is the edge around it, which stays dark so
// that letters can also be read on the flesh. rows says how far below the top of the capitals a cell of a letter is, and
// cells lists all of these as column, row, and that same distance.
export function maskOf(text, type, wide = Infinity, most = Infinity) {
  const key = [type, wide, most, text].join('|'); if (cache.has(key)) return cache.get(key);
  const { head, rise, foot, line } = TYPE[type], lines = linesOf(String(text), type, wide, most), ink = []; let w = 1;
  lines.forEach((l, i) => {
    let pen = 1, last = '';
    for (const c of lettersOf(l)) {
      const [step, x, up, across, dots] = letterOf(c, type); pen += near(type, last, c);
      for (let k = 0; k < dots.length * 4; k++) if (parseInt(dots[k >> 2], 16) >> (3 - (k & 3)) & 1) ink.push(pen + x + k % across, i * line, rise - up + Math.floor(k / across));
      pen += step; last = c;
    }
    w = Math.max(w, pen + 3);
  });
  const h = head + rise + foot + line * (lines.length - 1), bits = new Uint8Array(w * h), rows = new Int8Array(w * h), cells = []; let left = w, right = 0;
  for (let k = 0; k < ink.length; k += 3) {
    const x = ink[k], row = ink[k + 2], y = head + ink[k + 1] + row; if (x < 0 || x >= w || y < 0 || y >= h) continue;
    for (let b = Math.max(0, y - 1); b < Math.min(h, y + 2); b++) for (let a = Math.max(0, x - 1); a < Math.min(w, x + 2); a++) bits[b * w + a] ||= 2;
    bits[y * w + x] = 1; rows[y * w + x] = row; cells.push(x, y, row); left = Math.min(left, x); right = Math.max(right, x);
  }
  const m = { w, h, bits, rows, cells: Int16Array.from(cells), left: Math.min(left, right), right: right + 1 };
  cache.set(key, m); if (cache.size > 300) cache.delete(cache.keys().next().value);
  return m;
}
const at = (m, x, y) => (x >= 0 && y >= 0 && x < m.w && y < m.h ? m.bits[y * m.w + x] : 0);
const rowAt = (m, x, y) => (x >= 0 && y >= 0 && x < m.w && y < m.h ? m.rows[y * m.w + x] : 0);

// ---- the page and its parts -----------------------------------------------------------------------------------------

// The page: one picture of the whole window, one number per cell, that all the parts below draw into. The scene lays
// it over the flesh in its last step, so the browser only ever has one canvas to update.
export const page = {
  w: 0, h: 0, px: new Int32Array(0), from: 0, to: 0,
  size(w, h) { this.w = w; this.h = h; this.px = new Int32Array(w * h); this.from = 0; this.to = h; },
  clear() { this.px.fill(0); this.from = 0; this.to = this.h; },
  touch(y, h) { this.from = Math.min(this.from, Math.max(0, y)); this.to = Math.max(this.to, Math.min(this.h, y + h)); },
  clean() { this.from = this.h; this.to = 0; },
};

class Surface {
  constructor(host) { this.host = host; }
  size(w, h) {
    if (this.w === w && this.h === h) return;
    this.wipe(); this.w = w; this.h = h; this.px = new Int32Array(w * h);
    this.host.style.width = `calc(var(--c) * ${w})`; this.host.style.height = `calc(var(--c) * ${h})`;
  }
  // place finds the part's position on the window's grid, so its dots line up with the scene's. A hidden part has none.
  // It says whether the part has moved.
  place() {
    let x, y; if (this.host.offsetParent) { const r = this.host.getBoundingClientRect(); x = Math.round(r.left / grid.c); y = Math.round(r.top / grid.c); }
    if (x === this.ox && y === this.oy) return false;
    this.wipe(); this.ox = x; this.oy = y; return true;
  }
  forget() { this.ox = this.oy = undefined; }
  // aglow says whether the light on this part is not the same as in the last picture.
  aglow() {
    if (this.ox === undefined) return false;
    const from = this.ox + this.oy * 0.8, band = glow.band > from - 40 && glow.band < from + this.w + this.h * 0.8 + 40;
    const lamp = glow.lamp > 0.01 && Math.max(this.ox - glow.x, glow.x - this.ox - this.w, this.oy - glow.y, glow.y - this.oy - this.h) < 90;
    const now = band || lamp && glow.moved, was = this.wasLit; this.wasLit = band || lamp; return now || was && !this.wasLit;
  }
  // relight colours the letters of a finished picture again, for when nothing but the light on them has changed.
  relight(m, dx, dy) {
    const { px, w, ox, oy, type, ink = INK.bone } = this, { rise } = TYPE[type];
    for (let k = 0; k < m.cells.length; k += 3) { const x = m.cells[k] + dx, y = m.cells[k + 1] + dy; px[y * w + x] = inked(ink, m.cells[k + 2] / rise, bayer(x + ox, y + oy), shine(x + ox, y + oy)); }
  }
  each(fn) {
    if (this.ox === undefined || !this.px) return;
    const { ox, oy, w, h } = this, n = Math.min(w, page.w - ox);
    for (let y = Math.max(0, -oy); y < h && oy + y < page.h; y++) fn((oy + y) * page.w + ox, y * w, n);
    page.touch(oy, h);
  }
  wipe() { this.each((to, from, n) => page.px.fill(0, to, to + n)); }
  flush() { this.each((to, from, n) => page.px.set(this.px.subarray(from, from + n), to)); }
}

// Text drawn on the grid. When the words change, the old ones break up into dots while the new ones condense.
//
// type   one of TYPE                      wide   break lines at this many cells
// ink    one of INK                       most   show no more lines than this
//                                         rows   keep room for this many lines, so that nothing around the text moves
export class PixelText extends Surface {
  constructor(host, { type = 'text', ink = 'bone', wide, most, rows, ...opts } = {}) {
    const text = host.dataset.text || host.textContent.trim(); host.textContent = '';
    const real = host.appendChild(document.createElement('span')); real.className = 'vh';
    super(host); Object.assign(this, { real, type, ink: INK[ink], wide, most, rows, opts, k: 0, show: 0, want: 0, dirty: true });
    this.now = this.old = maskOf('', type); this.set(text, true);
  }
  set(text, quick) {
    if (text === this.text) return;
    this.text = text; this.real.textContent = text.replaceAll('\n', ' ');
    this.old = quick ? maskOf('', this.type) : this.now; this.now = maskOf(text, this.type, this.wide, this.most); this.k = quick ? 1 : 0;
    const { head, rise, foot, line } = TYPE[this.type], room = this.rows ? head + rise + foot + line * (this.rows - 1) : 0;
    this.size(Math.max(this.now.right - this.now.left, this.old.right - this.old.left), Math.max(this.now.h, this.old.h, room)); this.dirty = true;
  }
  // within breaks the lines again, for a window that has become wider or narrower.
  within(wide) { if (wide === this.wide) return; this.wide = wide; const t = this.text; this.text = null; this.set(t, true); }
  appear(v) { this.want = v; this.dirty = true; }
  draw(t, dt) {
    if (!this.dirty && !this.opts.blood) { if (this.aglow() && this.show) { this.relight(this.now, -this.now.left, 0); this.flush(); } return; }
    this.k = Math.min(1, this.k + dt / (this.opts.quick || 0.34)); this.show += clamp(this.want - this.show, -dt / 0.22, dt / 0.42);
    const { w, h, now, old, px, ink } = this, blood = this.opts.blood ? this.opts.blood() : 0, { rise } = TYPE[this.type];
    for (let y = 0, i = 0; y < h; y++) for (let x = 0; x < w; x++, i++) {
      const th = bayer(x + this.ox, y + this.oy), late = 0.35 * (x / w), m = this.k * 1.36 - late > th ? now : old, on = at(m, x + m.left, y);
      if (!on || this.show * 1.36 - late <= th) { px[i] = 0; continue; }
      if (on === 2) { px[i] = FLESH[0]; continue; }
      const v = rowAt(m, x + m.left, y) / rise, surf = 1 - blood * 1.15 + 0.03 * Math.sin(x * 0.12 + t * 2.1);
      px[i] = blood && (v - surf) * 8 > th ? pick(FLESH, 0.76 - 0.22 * v, th) : inked(ink, v, th, shine(x + this.ox, y + this.oy));
    }
    this.flush(); if (this.k >= 1 && Math.abs(this.show - this.want) < 1e-3) { this.show = this.want; this.dirty = false; }
  }
}

// A lit piece of muscle, drawn once and then only slid along: the body of the big buttons.
function muscle(w, h) {
  const H = (x, y) => {
    const n = noise(x * 0.045 + 3, y * 0.09 + 5), s = y * 0.17 + n * 2.7 + 0.5 * Math.sin(x * 0.035), f = s - Math.floor(s), d = 2 * f - 1;
    return Math.sqrt(1 - d * d) * (0.75 + 0.25 * TABLE[(Math.floor(s) * 7) & 4095 & 63]) + 0.35 * noise(x * 0.11, y * 0.5 + 9) + 0.4 * n;
  };
  const out = new Float32Array(w * h);
  for (let y = 0, i = 0; y < h; y++) for (let x = 0; x < w; x++, i++) {
    const a = H(x, y), nx = (a - H(x + 1, y)) * 5.5, ny = (a - H(x, y + 1)) * 5.5, l = Math.hypot(nx, ny, 1);
    const diff = clamp((nx * -0.42 + ny * -0.66 + 0.62) / l), spec = clamp((nx * -0.23 + ny * -0.36 + 0.9) / l) ** 34;
    out[i] = (0.06 + 0.52 * diff) * (0.45 + 0.55 * smooth(0.3, 1.2, a)) + spec * 0.30;
  }
  return out;
}

// A button drawn on the grid. kind: 'slab' (the main action), 'box' (small, outlined), 'row' (a line in a list).
//
// hover    blood spreads through it from the point where the pointer came in, and the letters flip to dark as it passes
// press    the button squeezes together, flashes, and calls onPress so the scene can send out a ring
// focus    a dotted line walks around it (keyboard use)
export class PixelButton extends Surface {
  constructor(el, { w, h, kind = 'box', type = 'text', onPress } = {}) {
    const label = el.dataset.label || el.textContent.trim(); el.textContent = '';
    const real = el.appendChild(document.createElement('span')); real.className = 'vh';
    super(el); Object.assign(this, { el, real, kind, type, onPress, hover: 0, wantHover: 0, press: 0, flash: 0, show: 0, want: 0, k: 1, sel: 0, wantSel: 0, sx: 0, sy: 0, mx: 0, my: 0, wide: w, tall: h });
    this.now = this.old = this.val = this.oldVal = maskOf('', type); this.valK = 1; this.set(label, true);
    el.classList.add('px'); el.dataset.kind = kind;
    const spot = (e) => { const r = el.getBoundingClientRect(); return [(e.clientX - r.left) / grid.c, (e.clientY - r.top) / grid.c]; };
    el.addEventListener('pointerenter', (e) => { [this.sx, this.sy] = spot(e); [this.mx, this.my] = [this.sx, this.sy]; this.wantHover = 1; this.wake(); });
    el.addEventListener('pointermove', (e) => { [this.mx, this.my] = spot(e); });
    el.addEventListener('pointerleave', (e) => { [this.sx, this.sy] = spot(e); this.wantHover = 0; this.held = false; });
    el.addEventListener('pointerdown', (e) => { if (el.disabled || e.button) return; [this.sx, this.sy] = spot(e); this.down(); });
    el.addEventListener('keydown', (e) => { if ((e.key === 'Enter' || e.key === ' ') && !e.repeat && !el.disabled) this.down(); });
    addEventListener('pointerup', () => { this.held = false; }); el.addEventListener('keyup', () => { this.held = false; });
  }
  // hit is a drop of blood that lands on the button at column x: a ring of light runs through the muscle.
  hit(x) { this.drops = [...(this.drops || []), { x: x - this.ox, t: 0 }].slice(-3); }
  down() { this.held = true; this.flash = 1; const r = this.el.getBoundingClientRect(); this.onPress?.(r.left + r.width / 2, r.top + r.height / 2, this.kind); }
  wake() { this.idle = 0; }
  set(label, quick) {
    if (label === this.label) return;
    this.label = label; this.real.textContent = label + (this.value ? ': ' + this.value : ''); this.old = quick ? maskOf('', this.type) : this.now; this.now = maskOf(label, this.type); this.k = quick ? 1 : 0; this.fit(); this.wake();
  }
  setValue(v) {
    if (v === this.value) return;
    this.value = v; this.real.textContent = this.label + ': ' + v; this.oldVal = this.val; this.val = maskOf(v, this.type, this.wide - (this.now.right - this.now.left) - 24, 1); this.valK = 0; this.wake();
  }
  select(v) { this.wantSel = v ? 1 : 0; this.el.setAttribute('aria-pressed', !!v); this.wake(); }
  appear(v) { this.want = v; this.wake(); }
  fit() {
    const m = this.now, w = this.wide || m.right - m.left + 16, h = this.tall || 19;
    this.size(w, h); if (this.kind === 'slab') this.meat = muscle(w * 2, h);
  }
  draw(t, dt, beat = 0) {
    if (this.ox === undefined) return;
    const go = (v, to, up, down) => v + clamp(to - v, -dt / down, dt / up), off = this.el.disabled;
    const lit = keys && document.activeElement === this.el;
    if (lit && !this.keyed) { this.sx = 0; this.sy = this.h / 2; this.wantHover = 1; } else if (!lit && this.keyed && !this.el.matches(':hover')) this.wantHover = 0;
    this.keyed = lit;
    const before = [this.hover, this.press, this.flash, this.show, this.k, this.valK, this.sel].join();
    this.hover = go(this.hover, off ? 0 : this.wantHover, 0.30, 0.42); this.press = go(this.press, this.held ? 1 : 0, 0.05, 0.22); this.flash = Math.max(0, this.flash - dt / 0.34);
    this.show = go(this.show, this.want, 0.42, 0.18); this.k = Math.min(1, this.k + dt / 0.34); this.valK = Math.min(1, this.valK + dt / 0.34); this.sel = go(this.sel, this.wantSel, 0.30, 0.25);
    const busy = before !== [this.hover, this.press, this.flash, this.show, this.k, this.valK, this.sel].join() || this.hover > 0 || this.sel > 0 || this.offWas !== off || this.focus !== lit, aglow = this.aglow();
    this.offWas = off; this.focus = lit;
    if (busy) this.idle = 0; else this.idle = (this.idle || 0) + 1;
    const { w, h, px, now, old, val, oldVal } = this, slab = this.kind === 'slab', row = this.kind === 'row', cx = w / 2, cy = h / 2;
    const far = Math.max(Math.hypot(this.sx, this.sy * 1.6), Math.hypot(w - this.sx, this.sy * 1.6), Math.hypot(this.sx, (h - this.sy) * 1.6), Math.hypot(w - this.sx, (h - this.sy) * 1.6)) + 26;
    const hov = 1 - (1 - this.hover) ** 2, front = hov * far, squeeze = this.press * (slab ? 2 : 1);
    const inkW = now.right - now.left, tx = row ? 7 - now.left + Math.round(hov * 3) : Math.round(cx - inkW / 2) - now.left, { head, rise } = TYPE[this.type], ty = Math.round(cy - (slab ? rise / 2 : 4.5)) - head;
    const ox = tx + now.left - old.left, vx = w - 7 - val.right, vo = w - 7 - oldVal.right, slide = t * 2.4;
    if (!slab && this.idle > 2) { // nothing moves, keep the picture
      if (aglow && !off && this.show) { this.relight(now, tx, ty); this.relight(val, vx, ty); this.flush(); }
      return;
    }
    // the slab's outline breathes: how far each column and row is set in, at this moment
    const wob = (v, n, k) => (noise(v * n, t * 0.45 + k) - 0.5) * 3.2 + 1.4 - beat * 0.9, line = (n, f, k) => (slab ? Float32Array.from({ length: n }, (_, v) => wob(v, f, k)) : new Float32Array(n));
    const topIn = line(w, 0.07, 0), botIn = line(w, 0.07, 9), leftIn = line(h, 0.13, 19), rightIn = line(h, 0.13, 29), grow = (slab ? 0.8 * hov - 1 : 0) - squeeze;
    const drops = this.drops = (this.drops || []).filter((q) => (q.t += dt) < 1.1);
    for (let y = 0, i = 0; y < h; y++) for (let x = 0; x < w; x++, i++) {
      const th = bayer(x + this.ox, y + this.oy);
      if (this.show * 1.6 - 0.6 * Math.abs(y - cy) / cy - 0.25 * (x / w) * (1 - this.show) <= th) { px[i] = 0; continue; }
      const inside = Math.min(y - topIn[x], h - 1 - y - botIn[x], x - leftIn[y], w - 1 - x - rightIn[y]) + grow;
      if (inside < 0) { px[i] = 0; continue; }
      const dist = Math.hypot(x - this.sx, (y - this.sy) * 1.6), filled = clamp((front - dist) / 26) > th, chosen = this.sel * 1.4 - 0.4 * Math.abs(x - cx) / cx > th;
      const ink = (this.k * 1.3 - 0.3 * (x / w) > th ? at(now, x - tx, y - ty) : at(old, x - ox, y - ty)) || (row && (this.valK * 1.3 - 0.3 * (x / w) > th ? at(val, x - vx, y - ty) : at(oldVal, x - vo, y - ty)));
      const lamp = hov && Math.exp(-((x - this.mx) ** 2 + ((y - this.my) * 1.4) ** 2) / 420) * hov;
      const v = (y - ty - head) / rise, letter = () => (off ? inked(INK.off, v, th) : filled || this.flash > 0.5 ? inked(INK.dark, v, th) : inked(INK.bone, v, th, shine(x + this.ox, y + this.oy)));
      if (slab) {
        const u = (x + slide) % (w * 2), f = u - Math.floor(u), a = Math.floor(u), m = this.meat, r = y * w * 2;
        let lum = (m[r + a] * (1 - f) + m[r + ((a + 1) % (w * 2))] * f) * (0.86 + 0.34 * beat) + (inside < 1 ? 0.24 : 0);
        if (filled) lum = 0.60 + lum * 0.30 + 0.16 * lamp;
        else { const e = clamp((front - dist) / 26 + 0.45); lum += e * e * 0.35; }
        for (const q of drops) lum += 0.55 * Math.exp(-(((Math.hypot(x - q.x, y * 1.5) - q.t * 95) / (5 + q.t * 9)) ** 2)) * Math.exp(-q.t * 3.2);
        lum += this.flash * 0.75;
        if (ink === 1) px[i] = letter();
        else if (ink === 2) px[i] = pick(FLESH, filled ? Math.max(lum, 0.8) : lum * 0.25, th); // letters keep a plain edge, dark or bright
        else px[i] = pick(FLESH, off ? lum * 0.35 : lum, th);
        continue;
      }
      let lum = 0, solid = false;
      if (chosen) { solid = true; lum = 0.50 + 0.10 * Math.sin(x * 0.16 - t * 2.4) + 0.08 * beat; }
      if (filled) { solid = true; lum = 0.72 + 0.06 * Math.sin(x * 0.12 - t * 3) + 0.12 * lamp; }
      lum += this.flash * 0.4;
      if (ink === 1) { px[i] = letter(); continue; }
      const edge = row ? y === h - 1 : inside < 1;
      const walk = this.focus && inside < 1 && ((x + y + Math.floor(t * 9)) & 7) < 4;
      if (ink === 2 && solid) lum = filled ? Math.max(lum, 0.8) : 0.2;
      px[i] = walk ? BONE[3] : solid || this.flash > 0.05 ? pick(FLESH, lum, th) : edge ? FLESH[off ? 1 : 2] : row || th > 0.88 ? 0 : FLESH[0];
    }
    this.flush();
  }
}

// The progress bar: a vein that fills with blood. Waves run through the full part, the front breaks up into dots.
export class Vein extends Surface {
  constructor(host, w, h = 13) { super(host); this.wide = w; this.size(w, h); this.k = 0; this.want = 0; this.show = 0; this.wantShow = 0; }
  appear(v) { this.wantShow = v; }
  // hit is a drop of blood that falls into the vein at column x: it swells there, and the swelling moves on with the flow.
  hit(x) { this.drops = [...(this.drops || []), { x: x - this.ox, t: 0 }].slice(-3); }
  draw(t, dt, beat = 0) {
    if (!this.show && !this.wantShow) return;
    const drops = this.drops = (this.drops || []).filter((q) => (q.t += dt) < 1.6);
    this.k += (this.want - this.k) * (1 - Math.exp(-dt * 3.2)); this.show += clamp(this.wantShow - this.show, -dt / 0.2, dt / 0.5);
    const { w, h, px } = this, full = this.k * (w + 10) - 5;
    for (let y = 0, i = 0; y < h; y++) for (let x = 0; x < w; x++, i++) {
      const th = bayer(x + this.ox, y + this.oy);
      if (this.show * 1.5 - 0.5 * (x / w) <= th) { px[i] = 0; continue; }
      const pulse = Math.max(0, Math.sin(x * 0.075 - t * 4.2)) ** 6, mid = h / 2 - 0.5 + 0.9 * Math.sin(x * 0.045 + 1);
      let swell = 0; for (const q of drops) swell += Math.exp(-(((x - q.x - q.t * 55) / 8) ** 2) - q.t * 2.2);
      const r = h * 0.30 + (noise(x * 0.09, 3) - 0.5) * 1.6 + pulse * 1.1 * (x < full ? 1 : 0.2) + 1.6 * swell, d = Math.abs(y - mid);
      if (d > r + 1) { px[i] = 0; continue; }
      const blood = clamp((full - x) / 14) > th, v = (y - mid) / r;
      if (blood) px[i] = pick(FLESH, 0.50 + 0.30 * pulse + 0.35 * swell + 0.06 * beat - 0.16 * v + (d > r ? -0.24 : 0) + (v > -0.75 && v < -0.25 ? 0.16 : 0), th);
      else px[i] = d > r ? pick(FLESH, 0.30 + 0.3 * swell, th) : pick(FLESH, 0.07 + 0.06 * pulse + 0.5 * swell, th);
    }
    this.flush();
  }
}
