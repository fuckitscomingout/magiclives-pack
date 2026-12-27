// Everything outside the scene that lives on the same grid of square cells: pixel text, buttons, the vein that shows
// progress, and the dot masks that let ordinary text appear and vanish cell by cell.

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
const pick = (list, lum, th) => { const v = Math.min(Math.max(lum, 0), 0.999) * (list.length - 1), i = Math.floor(v); return list[v - i > th ? i + 1 : i]; };

const clamp = (v, a = 0, b = 1) => Math.min(Math.max(v, a), b);
export const smooth = (a, b, x) => { const t = clamp((x - a) / (b - a)); return t * t * (3 - 2 * t); };
const TABLE = Float32Array.from({ length: 4096 }, (_, i) => { const s = Math.sin(i * 127.1 + 311.7) * 43758.5453; return s - Math.floor(s); });
export function noise(x, y) {
  const i = Math.floor(x), j = Math.floor(y), f = x - i, g = y - j, u = f * f * (3 - 2 * f), v = g * g * (3 - 2 * g);
  const h = (a, b) => TABLE[((b & 63) << 6) | (a & 63)];
  return (h(i, j) * (1 - u) + h(i + 1, j) * u) * (1 - v) + (h(i, j + 1) * (1 - u) + h(i + 1, j + 1) * u) * v;
}

// The grid: how many device pixels one cell has, and the same in CSS pixels. Everything is a multiple of it. A cell is as
// big as it can be while the layout still fits, which takes 360 by 225 cells; "short" windows get tighter margins.
export const grid = { dev: 3, c: 3, w: 0, h: 0, short: false };
export function measureGrid(cols = 360, rows = 225) {
  const d = window.devicePixelRatio || 1;
  grid.dev = Math.max(2, Math.floor(Math.min(innerWidth / cols, innerHeight / rows) * d + 0.01)); grid.c = grid.dev / d;
  grid.w = Math.ceil(innerWidth / grid.c); grid.h = Math.ceil(innerHeight / grid.c); grid.short = innerHeight / grid.c < 240;
  const s = document.documentElement.style;
  s.setProperty('--c', grid.c + 'px'); s.setProperty('--cols', Math.floor(innerWidth / grid.c)); s.setProperty('--rows', Math.floor(innerHeight / grid.c));
  document.documentElement.classList.toggle('short', grid.short);
}

// The sizes of the lettering in cells: how far letters rise above their line, and from one line to the next.
export const TYPE = { play: { rise: 21, line: 26 }, huge: { rise: 36, line: 42 }, title: { rise: 15, line: 20 }, label: { rise: 8, line: 13 } };
const cache = new Map();

// maskOf turns text into a picture of ones and zeros, one per cell, from the ready-made letters in glyphs.js.
export function maskOf(text, type) {
  const key = type + '|' + text; if (cache.has(key)) return cache.get(key);
  const { rise, line } = TYPE[type], near = KERN[type], lines = String(text).split('\n'), ink = []; let w = 1;
  lines.forEach((l, i) => {
    let pen = 1, last = '';
    for (const c of l) {
      const [step, x, up, wide, dots] = GLYPHS[type][c] || GLYPHS[type]['?']; pen += near[last + c] || 0;
      for (let k = 0; k < dots.length * 4; k++) if (parseInt(dots[k >> 2], 16) >> (3 - (k & 3)) & 1) ink.push(pen + x + k % wide, 1 + rise + i * line - up + Math.floor(k / wide));
      pen += step; last = c;
    }
    w = Math.max(w, pen + 3);
  });
  const h = line * lines.length + 4, bits = new Uint8Array(w * h); let left = w, right = 0;
  for (let k = 0; k < ink.length; k += 2) { const x = ink[k], y = ink[k + 1]; if (x >= 0 && x < w && y >= 0 && y < h) { bits[y * w + x] = 1; left = Math.min(left, x); right = Math.max(right, x); } }
  const m = { w, h, bits, left: Math.min(left, right), right: right + 1 };
  cache.set(key, m); if (cache.size > 300) cache.delete(cache.keys().next().value);
  return m;
}
const at = (m, x, y) => (x >= 0 && y >= 0 && x < m.w && y < m.h ? m.bits[y * m.w + x] : 0);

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
  place() {
    const r = this.host.getBoundingClientRect(); if (this.host.hidden) { this.ox = undefined; return; }
    this.ox = Math.round(r.left / grid.c); this.oy = Math.round(r.top / grid.c);
  }
  // reveal shows or hides the part for good, not as part of a screen change.
  reveal(on) { if (this.host.hidden === !on) return; this.wipe(); this.host.hidden = !on; this.place(); this.idle = 0; this.dirty = true; }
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
export class PixelText extends Surface {
  constructor(host, type = 'title', opts = {}) {
    const text = host.dataset.text || host.textContent.trim(); host.textContent = '';
    const real = host.appendChild(document.createElement('span')); real.className = 'vh';
    super(host); this.real = real; this.type = type; this.opts = opts; this.k = 0; this.show = 0; this.want = 0; this.dirty = true;
    this.now = maskOf('', type); this.old = this.now; this.set(text, true);
  }
  set(text, quick) {
    if (text === this.text) return;
    this.text = text; this.real.textContent = text.replace('\n', ' ');
    this.old = quick ? maskOf('', this.type) : this.now; this.now = maskOf(text, this.type); this.k = quick ? 1 : 0;
    this.size(Math.max(this.now.right - this.now.left, this.old.right - this.old.left), Math.max(this.now.h, this.old.h)); this.dirty = true;
  }
  appear(v) { this.want = v; this.dirty = true; }
  draw(t, dt) {
    if (!this.dirty && !this.opts.blood) return;
    this.k = Math.min(1, this.k + dt / (this.opts.quick || 0.34)); this.show += clamp(this.want - this.show, -dt / 0.22, dt / 0.42);
    const { w, h, now, old, px } = this, blood = this.opts.blood ? this.opts.blood() : 0, list = this.opts.flesh ? FLESH : BONE, line = TYPE[this.type].line;
    for (let y = 0, i = 0; y < h; y++) for (let x = 0; x < w; x++, i++) {
      const th = bayer(x + this.ox, y + this.oy), late = 0.35 * (x / w), on = this.k * 1.36 - late > th ? at(now, x + now.left, y) : at(old, x + old.left, y);
      if (!on || this.show * 1.36 - late <= th) { px[i] = 0; continue; }
      const v = (y % line) / line, surf = 1 - blood * 1.15 + 0.03 * Math.sin(x * 0.12 + t * 2.1);
      px[i] = blood && (v - surf) * 8 > th ? pick(FLESH, 0.76 - 0.22 * v, th) : pick(list, this.opts.flesh ? 0.86 - 0.24 * v : 1.03 - (this.opts.fade ?? 0.3) * v * v, th);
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
  constructor(el, { w, h, kind = 'box', type = 'label', onPress } = {}) {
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
  down() { this.held = true; this.flash = 1; const r = this.el.getBoundingClientRect(); this.onPress?.(r.left + r.width / 2, r.top + r.height / 2, this.kind); }
  wake() { this.idle = 0; }
  set(label, quick) {
    if (label === this.label) return;
    this.label = label; this.real.textContent = label + (this.value ? ': ' + this.value : ''); this.old = quick ? maskOf('', this.type) : this.now; this.now = maskOf(label, this.type); this.k = quick ? 1 : 0; this.fit(); this.wake();
  }
  setValue(v) { if (v === this.value) return; this.value = v; this.real.textContent = this.label + ': ' + v; this.oldVal = this.val; this.val = maskOf(v, this.type); this.valK = 0; this.wake(); }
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
    if (lit && !this.lit) { this.sx = 0; this.sy = this.h / 2; this.wantHover = 1; } else if (!lit && this.lit && !this.el.matches(':hover')) this.wantHover = 0;
    this.lit = lit;
    const before = [this.hover, this.press, this.flash, this.show, this.k, this.valK, this.sel].join();
    this.hover = go(this.hover, off ? 0 : this.wantHover, 0.30, 0.42); this.press = go(this.press, this.held ? 1 : 0, 0.05, 0.22); this.flash = Math.max(0, this.flash - dt / 0.34);
    this.show = go(this.show, this.want, 0.42, 0.18); this.k = Math.min(1, this.k + dt / 0.34); this.valK = Math.min(1, this.valK + dt / 0.34); this.sel = go(this.sel, this.wantSel, 0.30, 0.25);
    const busy = before !== [this.hover, this.press, this.flash, this.show, this.k, this.valK, this.sel].join() || this.hover > 0 || this.sel > 0 || this.offWas !== off || this.focus !== lit;
    this.offWas = off; this.focus = lit;
    if (busy) this.idle = 0; else this.idle = (this.idle || 0) + 1;
    if (this.kind !== 'slab' && this.idle > 2) return;                // nothing moves, keep the picture
    const { w, h, px, now, old, val, oldVal } = this, slab = this.kind === 'slab', row = this.kind === 'row', cx = w / 2, cy = h / 2;
    const far = Math.max(Math.hypot(this.sx, this.sy * 1.6), Math.hypot(w - this.sx, this.sy * 1.6), Math.hypot(this.sx, (h - this.sy) * 1.6), Math.hypot(w - this.sx, (h - this.sy) * 1.6)) + 26;
    const hov = 1 - (1 - this.hover) ** 2, front = hov * far, squeeze = this.press * (slab ? 2 : 1);
    const inkW = now.right - now.left, tx = row ? 7 - now.left + Math.round(hov * 3) : Math.round(cx - inkW / 2) - now.left, rise = TYPE[this.type].rise, ty = Math.round(cy - (slab ? rise / 2 : 4.5)) - 1;
    const ox = tx + now.left - old.left, vx = w - 7 - val.right, vo = w - 7 - oldVal.right, slide = t * 2.4;
    // the slab's outline breathes: how far each column and row is set in, at this moment
    const wob = (v, n, k) => (noise(v * n, t * 0.45 + k) - 0.5) * 3.2 + 1.4 - beat * 0.9, line = (n, f, k) => (slab ? Float32Array.from({ length: n }, (_, v) => wob(v, f, k)) : new Float32Array(n));
    const topIn = line(w, 0.07, 0), botIn = line(w, 0.07, 9), leftIn = line(h, 0.13, 19), rightIn = line(h, 0.13, 29), grow = (slab ? 0.8 * hov - 1 : 0) - squeeze;
    for (let y = 0, i = 0; y < h; y++) for (let x = 0; x < w; x++, i++) {
      const th = bayer(x + this.ox, y + this.oy);
      if (this.show * 1.6 - 0.6 * Math.abs(y - cy) / cy - 0.25 * (x / w) * (1 - this.show) <= th) { px[i] = 0; continue; }
      const inside = Math.min(y - topIn[x], h - 1 - y - botIn[x], x - leftIn[y], w - 1 - x - rightIn[y]) + grow;
      if (inside < 0) { px[i] = 0; continue; }
      const dist = Math.hypot(x - this.sx, (y - this.sy) * 1.6), filled = clamp((front - dist) / 26) > th, chosen = this.sel * 1.4 - 0.4 * Math.abs(x - cx) / cx > th;
      const ink = (this.k * 1.3 - 0.3 * (x / w) > th ? at(now, x - tx, y - ty) : at(old, x - ox, y - ty)) || (row && (this.valK * 1.3 - 0.3 * (x / w) > th ? at(val, x - vx, y - ty) : at(oldVal, x - vo, y - ty)));
      const lamp = hov && Math.exp(-((x - this.mx) ** 2 + ((y - this.my) * 1.4) ** 2) / 420) * hov;
      if (slab) {
        const u = (x + slide) % (w * 2), f = u - Math.floor(u), a = Math.floor(u), m = this.meat, r = y * w * 2;
        let lum = (m[r + a] * (1 - f) + m[r + ((a + 1) % (w * 2))] * f) * (0.86 + 0.34 * beat) + (inside < 1 ? 0.24 : 0);
        if (filled) lum = 0.60 + lum * 0.30 + 0.16 * lamp;
        else { const e = clamp((front - dist) / 26 + 0.45); lum += e * e * 0.35; }
        lum += this.flash * 0.75;
        if (ink) px[i] = filled || this.flash > 0.5 ? FLESH[0] : pick(BONE, 1.05 - 0.30 * ((y - ty) / rise) ** 2, th);
        else if (!filled && (at(now, x - tx - 1, y - ty) || at(now, x - tx + 1, y - ty) || at(now, x - tx, y - ty - 1) || at(now, x - tx, y - ty + 1) || at(now, x - tx - 1, y - ty - 1))) px[i] = pick(FLESH, lum * 0.25, th);
        else px[i] = pick(FLESH, off ? lum * 0.35 : lum, th);
        continue;
      }
      let lum = 0, solid = false;
      if (chosen) { solid = true; lum = 0.50 + 0.10 * Math.sin(x * 0.16 - t * 2.4) + 0.08 * beat; }
      if (filled) { solid = true; lum = 0.72 + 0.06 * Math.sin(x * 0.12 - t * 3) + 0.12 * lamp; }
      lum += this.flash * 0.4;
      if (ink) { px[i] = off ? pick(BONE, 0.24, th) : filled || this.flash > 0.5 ? FLESH[0] : pick(BONE, solid ? 1 : 0.90, th); continue; }
      const edge = row ? y === h - 1 : inside < 1;
      const walk = this.focus && inside < 1 && ((x + y + Math.floor(t * 9)) & 7) < 4;
      px[i] = walk ? BONE[3] : solid || this.flash > 0.05 ? pick(FLESH, lum, th) : edge ? FLESH[off ? 1 : 2] : row || th > 0.88 ? 0 : FLESH[0];
    }
    this.flush();
  }
}

// The progress bar: a vein that fills with blood. Waves run through the full part, the front breaks up into dots.
export class Vein extends Surface {
  constructor(host, w, h = 13) { super(host); this.wide = w; this.size(w, h); this.k = 0; this.want = 0; this.show = 0; this.wantShow = 0; }
  appear(v) { this.wantShow = v; }
  draw(t, dt, beat = 0) {
    if (!this.show && !this.wantShow) return;
    this.k += (this.want - this.k) * (1 - Math.exp(-dt * 3.2)); this.show += clamp(this.wantShow - this.show, -dt / 0.2, dt / 0.5);
    const { w, h, px } = this, full = this.k * (w + 10) - 5;
    for (let y = 0, i = 0; y < h; y++) for (let x = 0; x < w; x++, i++) {
      const th = bayer(x + this.ox, y + this.oy);
      if (this.show * 1.5 - 0.5 * (x / w) <= th) { px[i] = 0; continue; }
      const pulse = Math.max(0, Math.sin(x * 0.075 - t * 4.2)) ** 6, mid = h / 2 - 0.5 + 0.9 * Math.sin(x * 0.045 + 1);
      const r = h * 0.30 + (noise(x * 0.09, 3) - 0.5) * 1.6 + pulse * 1.1 * (x < full ? 1 : 0.2), d = Math.abs(y - mid);
      if (d > r + 1) { px[i] = 0; continue; }
      const blood = clamp((full - x) / 14) > th, v = (y - mid) / r;
      if (blood) px[i] = pick(FLESH, 0.50 + 0.30 * pulse + 0.06 * beat - 0.16 * v + (d > r ? -0.24 : 0) + (v > -0.75 && v < -0.25 ? 0.16 : 0), th);
      else px[i] = d > r ? pick(FLESH, 0.30, th) : pick(FLESH, 0.07 + 0.06 * pulse, th);
    }
    this.flush();
  }
}

// Ordinary text becomes visible through a mask of dots that gets denser in seventeen steps.
let masks = [], madeFor = 0;
function dotMasks() {
  if (madeFor === grid.dev) return masks;
  const n = grid.dev, c = document.createElement('canvas'); c.width = c.height = 8 * n; const g = c.getContext('2d'); masks = [];
  for (let s = 0; s < 17; s++) {
    g.clearRect(0, 0, 8 * n, 8 * n); g.fillStyle = '#000';
    for (let y = 0; y < 8; y++) for (let x = 0; x < 8; x++) if (s / 16 > bayer(x, y)) g.fillRect(x * n, y * n, n, n);
    masks.push(`url(${c.toDataURL()})`);
  }
  madeFor = n; return masks;
}
export class DotFade {
  constructor(el) { this.el = el; this.v = 0; this.want = 0; this.last = -1; el.style.visibility = 'hidden'; }
  appear(v) { this.want = v; }
  draw(t, dt) {
    if (this.v === this.want && this.last >= 0) return;
    this.v += clamp(this.want - this.v, -dt / 0.18, dt / 0.36); const step = Math.round(this.v * 16); if (step === this.last) return;
    this.last = step; const s = this.el.style; s.visibility = step ? 'visible' : 'hidden';
    if (step === 0 || step === 16) { s.maskImage = s.webkitMaskImage = 'none'; return; }
    const size = `calc(var(--c) * 8) calc(var(--c) * 8)`; s.maskImage = s.webkitMaskImage = dotMasks()[step]; s.maskSize = s.webkitMaskSize = size;
  }
}
