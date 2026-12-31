// The transitions: a second canvas on top of everything, on the same cells as the scene.
//
//   blink    two giant eyelids close over the whole window, the screen changes behind them, and they open again.
//   swallow  the pupil's black grows out of the eye until it covers the window; uncover lets go of it again.
//   dissolve the whole window turns to dots, when the launcher closes.
//
// All use the same fixed dither pattern as the scene, so their edges break up into dots instead of fading. Each has its
// own small shader: a computer without a graphics card would otherwise work through all of them for every cell.

import { program, target } from './glsl.js';

const HEAD = `
uniform float uK;       // progress 0..1
uniform vec2  uAt;      // where the swallow starts, in cells
uniform sampler2D uSkin;
const vec4 DARK = vec4(0.027, 0.008, 0.016, 1.0), CLEAR = vec4(0.0);

// The ragged edge of the pupil's black: how far it has got in this direction, measured from uAt.
float reach(vec2 d, float l){
  float far = length(max(uAt, uGrid - uAt)) * 1.12 + 40.0; vec2 cs = d / max(l, 0.001);
  return uK * far + (noise3(vec3(cs * 2.2, uTime * 1.3)) - 0.5) * 46.0 * smoothstep(0.0, 60.0, l) * (1.0 - uK * 0.6);
}
`;

const BLINK = HEAD + `
void main(){
  vec2 c = vec2(gl_FragCoord.x, uGrid.y - gl_FragCoord.y);
  float th = bayer8(ivec2(floor(c))), x = (c.x / uGrid.x - 0.5) * 2.0, bow = (1.0 - x * x) * 0.16, seam = 0.56 + bow * 0.5;
  float top = mix(-0.34 - bow, seam, uK) * uGrid.y, bot = mix(1.34 + bow, seam, uK) * uGrid.y;
  float w = (noise(vec2(c.x * 0.03, 2.0)) - 0.5) * 7.0, dT = top + w - c.y, dB = c.y - bot - w, d = max(dT, dB); // cells inside each lid
  if (d < 0.0) { outColor = exp(d / 26.0) * 0.85 * smoothstep(0.0, 0.2, uK) > th ? DARK : CLEAR; return; }      // the shadow the lids throw
  // the lids are flesh that was lit once and now only slides: the upper one is in red and green, the lower in blue and alpha
  vec4 skin = texelFetch(uSkin, ivec2(int(c.x), clamp(int(dT > dB ? top - c.y : c.y - bot) + 8, 0, int(uGrid.y) - 1)), 0);
  vec2 lit = dT > dB ? skin.rg : skin.ba;
  float near = exp(-d / (uGrid.y * 0.30)), lum = lit.x * (0.16 + 0.80 * near) + lit.y * 0.42 * near;
  outColor = vec4(ramp(0.0, lum + exp(-d / 2.2) * (dT > dB ? 0.30 : 0.62), th), 1.0);                            // with the wet rim of the lid
}`;

const SWALLOW = HEAD + `
void main(){
  vec2 c = vec2(gl_FragCoord.x, uGrid.y - gl_FragCoord.y), d = c - uAt; float l = length(d), r = reach(d, l), th = bayer8(ivec2(floor(c)));
  if ((r - l) / 30.0 > th) outColor = vec4(ramp(0.0, 0.70 * exp(-max(r - l - 14.0, 0.0) / 9.0) * (1.0 - uK * 0.5), th), 1.0);
  else outColor = l > r && exp((r - l) / 34.0) * 0.55 > th ? vec4(0.145, 0.020, 0.043, 1.0) : CLEAR;
}`;

const UNCOVER = HEAD + `
void main(){
  vec2 c = vec2(gl_FragCoord.x, uGrid.y - gl_FragCoord.y), d = c - uAt; float l = length(d), r = reach(d, l), th = bayer8(ivec2(floor(c)));
  outColor = (r - l) / 30.0 > th ? CLEAR : vec4(ramp(0.0, 0.62 * exp(-max(l - r, 0.0) / 12.0) * (1.0 - uK), th), 1.0);
}`;

const DISSOLVE = HEAD + `
void main(){
  vec2 c = vec2(gl_FragCoord.x, uGrid.y - gl_FragCoord.y);
  outColor = uK * 1.75 - noise(c * 0.035) * 0.45 - (1.0 - c.y / uGrid.y) * 0.25 > bayer8(ivec2(floor(c))) ? DARK : CLEAR;
}`;

const SKIN = `
float folds(vec2 p){
  float w = fbm(p * vec2(0.018, 0.030) + 3.0), s = p.y * 0.075 + w * 3.4;
  return dome(fract(s)) * (0.7 + 0.3 * hash(vec2(floor(s), 7.0))) + 0.30 * noise(p * vec2(0.05, 0.16)) + 0.4 * w;
}
vec2 lit(vec2 p, float sy){
  float h = folds(p);
  vec3 n = normalize(vec3((h - folds(p + vec2(1.0, 0.0))) * 7.0, (h - folds(p + vec2(0.0, 1.0))) * 7.0 * sy, 1.0));
  vec3 key = normalize(vec3(-0.45, -0.70, 0.62));
  return vec2((0.05 + 0.60 * clamp(dot(n, key), 0.0, 1.0)) * (0.5 + 0.5 * smoothstep(0.2, 1.0, h)), pow(clamp(dot(n, normalize(key + vec3(0.0, 0.0, 1.0))), 0.0, 1.0), 34.0));
}
void main(){ outColor = vec4(lit(gl_FragCoord.xy * vec2(1.0, -1.0), 1.0), lit(gl_FragCoord.xy + vec2(0.0, 400.0), 1.0)); }`;

export class Veil {
  constructor(canvas) {
    this.canvas = canvas;
    const gl = this.gl = canvas.getContext('webgl2', { alpha: true, premultipliedAlpha: true, antialias: false, depth: false, stencil: false, powerPreference: 'low-power' });
    if (!gl) throw new Error('no WebGL2');
    this.skinPass = program(gl, SKIN, []);
    this.kinds = Object.fromEntries(Object.entries({ blink: BLINK, swallow: SWALLOW, uncover: UNCOVER, dissolve: DISSOLVE }).map(([k, src]) => [k, program(gl, src, ['uK', 'uAt', 'uSkin'])]));
    gl.bindVertexArray(gl.createVertexArray());
    this.skin = target(gl, 0);
    canvas.hidden = true;
  }
  resize(w, h) {
    const gl = this.gl; this.w = this.canvas.width = w; this.h = this.canvas.height = h; gl.viewport(0, 0, w, h);
    this.skin.size(w, h);
    gl.useProgram(this.skinPass.p); gl.bindFramebuffer(gl.FRAMEBUFFER, this.skin.fb); gl.drawArrays(gl.TRIANGLES, 0, 3); gl.bindFramebuffer(gl.FRAMEBUFFER, null);
  }
  // show draws one frame: kind is 'blink', 'swallow', 'uncover' or 'dissolve', k runs from 0 to 1. It returns the part of
  // the window that can still be seen behind it, as x, y, width and height in cells, so the scene need not draw the rest.
  show(kind, k, time, x = 0, y = 0) {
    const { gl, w, h } = this, u = this.kinds[kind], mix = (a, b) => a + (b - a) * k;
    this.canvas.hidden = false;
    gl.useProgram(u.p); gl.uniform2f(u.uGrid, w, h); gl.uniform1f(u.uTime, time); gl.uniform1f(u.uK, k); gl.uniform2f(u.uAt, x, y); gl.uniform1i(u.uSkin, 0);
    gl.drawArrays(gl.TRIANGLES, 0, 3);
    if (kind === 'blink') { const top = Math.min(mix(-0.34, 0.56), mix(-0.50, 0.64)) * h - 4, bot = Math.max(mix(1.34, 0.56), mix(1.50, 0.64)) * h + 4; return [0, top, w, k < 1 ? bot - top : 0]; }
    if (kind === 'uncover') { const r = k * (Math.hypot(Math.max(x, w - x), Math.max(y, h - y)) * 1.12 + 40) + 24; return [x - r, y - r, 2 * r, 2 * r]; }
    return [0, 0, w, kind === 'swallow' && k >= 1 ? 0 : h];
  }
  hide() { this.canvas.hidden = true; }
}
