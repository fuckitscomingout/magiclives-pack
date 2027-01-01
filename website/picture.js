// The small pictures in the install steps: a window drawn in the site's own dots, with a pointer that shows where to press.

import { page, grid, maskOf, bayer, pick, inked, noise, FLESH, BONE, INK } from './art/pixel.js';

const W = 190, H = 104;
const EYE = ['.....#####.....', '...##ooooo##...', '..#oooo.oooo#..', '.#ooo.###.ooo#.', '#ooo.##o##.ooo#', '.#ooo.###.ooo#.', '..#oooo.oooo#..', '...##ooooo##...', '.....#####.....', '....#..#..#....', '.......#..#....', '.......#.......'];
const PAPER = ['#########....', '#.......##...', '#.......#.#..', '#.......####.', '#..........#.', '#..######..#.', '#..........#.', '#..######..#.', '#..........#.', '#..######..#.', '#..........#.', '############.'];
const HAND = ['#..........', '##.........', '#o#........', '#oo#.......', '#ooo#......', '#oooo#.....', '#ooooo#....', '#oooooo#...', '#ooooooo#..', '#oooooooo#.', '#ooooo#####', '#oo#oo#....', '#o#.#oo#...', '##..#oo#...', '.....##....'];
const ease = (k) => k * k * (3 - 2 * k), clamp = (v) => Math.min(Math.max(v, 0), 1);

export class Picture {
  constructor(host) {
    this.host = host; this.w = W; this.h = H; this.show = this.want = 0; this.k = 1; this.px = new Int32Array(W * H);
    host.style.width = `calc(var(--c) * ${W})`; host.style.height = `calc(var(--c) * ${H})`; host.setAttribute('aria-hidden', 'true');
    this.now = this.old = null;
  }
  set(spec, system) {
    if (spec === this.spec) return;
    this.spec = spec; this.old = this.now; this.k = this.old ? 0 : 1; this.t = 0; this.now = this.draft(spec, system);
  }
  // draft draws everything that stands still once: the window, its words and its buttons.
  draft({ name, parts, twice }, system) {
    const px = new Int32Array(W * H), put = (x, y, v) => { if (x >= 0 && y >= 0 && x < W && y < H) px[y * W + x] = v; }, out = { px, twice, bars: [], hot: null };
    const mac = system === 'mac', round = system === 'windows' ? 0 : 3, bar = name || mac ? 15 : 0;
    for (let y = 0; y < H; y++) for (let x = 0; x < W; x++) {
      const cx = Math.min(x, W - 1 - x), cy = Math.min(y, H - 1 - y); if (cx + cy < round) continue;
      const edge = !cx || !cy || cx + cy === round && round > 0, head = y < bar;
      put(x, y, edge ? FLESH[3] : head ? pick(FLESH, 0.30 - 0.008 * y, bayer(x, y)) : pick(FLESH, 0.10 + 0.05 * noise(x * 0.05, y * 0.05), bayer(x, y)));
    }
    if (bar) for (let x = 1; x < W - 1; x++) put(x, bar, FLESH[2]);
    const write = (text, type, x, y, ink = INK.bone) => {
      const m = maskOf(text, type); // y is the top of the capitals
      for (let k = 0; k < m.cells.length; k += 3) put(m.cells[k] - m.left + x, m.cells[k + 1] - 3 + y, inked(ink, m.cells[k + 2] / 9, bayer(m.cells[k] + x, m.cells[k + 1] + y)));
      return m.right - m.left;
    };
    const art = (rows, x, y, scale, colours) => rows.forEach((r, j) => [...r].forEach((c, i) => { if (colours[c]) for (let b = 0; b < scale; b++) for (let a = 0; a < scale; a++) put(x + i * scale + a, y + j * scale + b, colours[c]); }));
    if (mac) [8, 17, 26].forEach((x, i) => { for (let b = -2; b <= 2; b++) for (let a = -2; a <= 2; a++) if (Math.abs(a) + Math.abs(b) < 4) put(x + a, 7 + b, i ? FLESH[2] : FLESH[4]); });
    else for (let k = -3; k <= 3; k++) { put(W - 11 + k, 8 + k, TAN); put(W - 11 + k, 8 - k, TAN); }
    write(name, 'small', mac ? 38 : 8, 4, INK.dim);
    for (const [kind, x, y, a, b, c] of parts) {
      if (kind === 'icon') art(EYE, x, y, 1.0, { '#': FLESH[4], o: BONE[3] });
      else if (kind === 'file') art(PAPER, x, y, 1, { '#': TAN });
      else if (kind === 'bar') out.bars.push([x, y, a]);
      else if (kind === 'word') { const w = (s) => { const m = maskOf(s, 'title'); return m.right - m.left; }, from = Math.round((W - w('FLESH') - w('CRAFT') - 5) / 2); write('FLESH', 'title', from, y); write('CRAFT', 'title', from + w('FLESH') + 5, y, INK.blood); }
      else if (kind === 'text' || kind === 'small' || kind === 'link') {
        const w = write(a, kind === 'small' ? 'small' : 'text', x, y, kind === 'link' ? INK.blood : INK.bone);
        if (kind === 'link') for (let i = 0; i < w; i++) put(x + i, y + 10, FLESH[4]);
        if (b) out.hot = { x: x - 5, y: y - 3, w: w + 10, h: 15 };
      } else {
        const slab = kind === 'slab', h = slab ? 27 : 17, type = slab ? 'play' : 'text', m = maskOf(b, type), tx = Math.round(x + a / 2 - (m.right - m.left) / 2), ty = slab ? y + 3 : y + 4;
        for (let j = 0; j < h; j++) for (let i = 0; i < a; i++) {
          const edge = !i || !j || i === a - 1 || j === h - 1;
          put(x + i, y + j, slab ? pick(FLESH, 0.30 + 0.34 * noise((x + i) * 0.09, j * 0.35), bayer(x + i, y + j)) : edge ? FLESH[c ? 4 : 2] : pick(FLESH, c ? 0.34 : 0.16, bayer(x + i, y + j)));
        }
        for (let k = 0; k < m.cells.length; k += 3) for (let q = -1; q < 2; q++) for (let p = -1; p < 2; p++) if (slab) put(m.cells[k] - m.left + tx + p, m.cells[k + 1] - 1 + ty + q, FLESH[0]);
        for (let k = 0; k < m.cells.length; k += 3) put(m.cells[k] - m.left + tx, m.cells[k + 1] - (slab ? 1 : 3) + ty, inked(INK[c || slab ? 'bone' : 'dim'], m.cells[k + 2] / (slab ? 21 : 9), bayer(m.cells[k], m.cells[k + 1])));
        if (c) out.hot = { x, y, w: a, h };
      }
    }
    return out;
  }
  appear(v) { this.want = v; }
  place() {
    let x, y; if (this.host.offsetParent) { const r = this.host.getBoundingClientRect(); x = Math.round(r.left / grid.c); y = Math.round(r.top / grid.c); }
    if (x === this.ox && y === this.oy) return false;
    this.wipe(); this.ox = x; this.oy = y; return true;
  }
  forget() { this.ox = this.oy = undefined; }
  each(fn) {
    if (this.ox === undefined) return;
    const from = Math.max(0, -this.ox), n = Math.min(W, page.w - this.ox) - from; if (n <= 0) return;
    for (let y = Math.max(0, -this.oy); y < H && this.oy + y < page.h; y++) fn((this.oy + y) * page.w + this.ox + from, y * W + from, n);
    page.touch(this.oy, H);
  }
  wipe() { this.each((to, from, n) => page.px.fill(0, to, to + n)); }
  // spot is where to press, for the eye to look at.
  spot() { const h = this.now?.hot; return this.ox !== undefined && h && [this.ox + h.x + h.w / 2, this.oy + h.y + h.h / 2]; }
  draw(t, dt, beat = 0, quiet = false) {
    if (!this.now || this.ox === undefined || this.oy > page.h || this.oy + H < 0) return;
    this.t += dt; this.k = Math.min(1, this.k + dt / 0.45); this.show += Math.min(Math.max(this.want - this.show, -dt / 0.22), dt / 0.42);
    const { px, now, old, ox, oy } = this, hot = now.hot, twice = now.twice, round = 3.2, at = quiet ? 0 : this.t % round;
    // the pointer comes in, presses once or twice, and leaves again
    const go = quiet ? 1 : ease(clamp((at - 0.2) / 0.8)) * (1 - ease(clamp((at - 2.7) / 0.5))), taps = twice ? [1.25, 1.5] : [1.3], last = taps.filter((v) => v <= at).pop(), since = quiet || last === undefined ? 9 : at - last;
    for (let i = 0, y = 0; y < H; y++) for (let x = 0; x < W; x++, i++) {
      const th = bayer(x + ox, y + oy);
      if (this.show * 1.5 - 0.5 * (x / W) <= th) { px[i] = 0; continue; }
      const from = !old || this.k * 1.4 - 0.4 * (x / W) > th ? now : old; let v = from.px[i];
      if (from === now && hot && v) {
        const a = x - hot.x, b = y - hot.y, out = Math.max(-a, -b, a - hot.w + 1, b - hot.h + 1), pulse = quiet ? 0.6 : 0.55 + 0.45 * Math.sin(this.t * 4);
        if (out === 2 && pulse > th) v = FLESH[4];
        else if (out <= 0 && since < 0.3 && (0.3 - since) * 2.2 > th) v = v === BONE[4] || v === BONE[2] ? FLESH[0] : FLESH[4];
      }
      px[i] = v;
    }
    for (const [x, y, w] of now.bars) {
      const full = (quiet ? 0.6 : ease(clamp(this.t % 4.2 / 3.4))) * w;
      for (let j = 0; j < 9; j++) for (let i = 0; i < w; i++) { const th = bayer(x + i, y + j), edge = !j || j === 8 || !i || i === w - 1; if (px[(y + j) * W + x + i]) px[(y + j) * W + x + i] = edge ? FLESH[2] : (full - i) / 10 > th ? pick(FLESH, 0.62 + 0.16 * Math.sin(i * 0.12 - t * 4) - 0.03 * j, th) : FLESH[0]; }
    }
    if (hot && this.show > 0.9 && this.k > 0.9) {
      const press = since < 0.12 ? 1 : 0, hx = Math.round(hot.x + hot.w * 0.62 + (1 - go) * 46) + press, hy = Math.round(hot.y + hot.h * 0.55 + (1 - go) * 40) + press;
      HAND.forEach((r, j) => [...r].forEach((c, i) => { const x = hx + i, y = hy + j; if (c !== '.' && x < W && y < H) px[y * W + x] = c === '#' ? FLESH[0] : BONE[4]; }));
    }
    this.each((to, from, n) => page.px.set(px.subarray(from, from + n), to));
  }
}
const TAN = BONE[2];
