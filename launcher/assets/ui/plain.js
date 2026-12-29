// The fallback for computers whose browser engine has no WebGL2: the same page and letters on a still, dark background.
// It takes the same instructions as Scene and ignores the ones about the eye.

import { bayer, pick, inked, FLESH, INK } from './pixel.js';
import { look } from './scene.js';

export class Plain {
  constructor(canvas) { this.canvas = canvas; this.ctx = canvas.getContext('2d', { alpha: false }); this.v = look(); this.every = 9; this.page = null; this.word = null; }
  async load(src) {
    const im = new Image(); im.src = src; await im.decode();
    const c = document.createElement('canvas'); c.width = im.width; c.height = im.height; const g = c.getContext('2d'); g.drawImage(im, 0, 0);
    this.word = { w: im.width, h: im.height, d: g.getImageData(0, 0, im.width, im.height).data };
  }
  shock() {}
  see() {}
  resize(w, h) {
    this.w = this.canvas.width = w; this.h = this.canvas.height = h; this.img = this.ctx.createImageData(w, h); this.px = new Int32Array(this.img.data.buffer); this.back = new Int32Array(w * h);
    for (let y = 0, i = 0; y < h; y++) for (let x = 0; x < w; x++, i++) {
      const d = Math.hypot((x - w * 0.72) / w, (y - h * 0.46) / h * 0.7), v = Math.max(0, 0.75 - d * 1.9);
      this.back[i] = v > bayer(x, y) ? 0xff0b0525 | 0 : 0xff040207 | 0;
    }
    this.last = '';
  }
  draw() {
    const { page: p, px, w, h, word, v } = this, key = [v.wordInk > 0, v.wordY].join(); if (p.to <= p.from && key === this.last) return;
    this.last = key; px.set(this.back);
    if (v.wordInk > 0) for (let y = Math.max(0, -v.wordY); y < word.h; y++) for (let x = 0; x < word.w; x++) if (word.d[(y * word.w + x) * 4] > 127) {
      const th = bayer(x, y + v.wordY); px[(y + v.wordY) * w + x] = y > 53 ? pick(FLESH, 0.80 - 0.26 * (y - 57) / 36, th) : inked(INK.bone, (y - 14) / 36, th);
    }
    for (let i = 0; i < px.length; i++) if (p.px[i]) px[i] = p.px[i];
    this.ctx.putImageData(this.img, 0, 0); p.clean();
  }
}
