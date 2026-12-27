// The transitions: a second canvas on top of everything, on the same cells as the scene.
//
//   blink    two giant eyelids close over the whole window, the screen changes behind them, and they open again.
//   swallow  the pupil's black grows out of the eye until it covers the window (cover), or lets go of it again (uncover).
//
// Both use the same fixed dither pattern as the scene, so their edges break up into dots instead of fading.

import { program, target } from './glsl.js';

const FRAG = `
uniform float uKind;    // 0 blink, 1 swallow, 2 uncover, 3 dissolve
uniform float uK;       // progress 0..1
uniform vec2  uAt;      // where the swallow starts, in cells

uniform sampler2D uSkin;

void main(){
  vec2 c = vec2(gl_FragCoord.x, uGrid.y - gl_FragCoord.y);
  float th = bayer8(ivec2(floor(c)));
  if (uKind < 0.5) {
    float x = (c.x / uGrid.x - 0.5) * 2.0;
    float bow = (1.0 - x * x) * 0.16;
    float seam = 0.56 + bow * 0.5;
    float top = mix(-0.34 - bow, seam, uK) * uGrid.y, bot = mix(1.34 + bow, seam, uK) * uGrid.y;
    float w = (noise(vec2(c.x * 0.03, 2.0)) - 0.5) * 7.0;
    float dT = top + w - c.y, dB = c.y - bot - w;       // cells inside each lid
    float d = max(dT, dB);
    if (d < 0.0) {                                       // the shadow the lids throw on the screen
      if (exp(d / 26.0) * 0.85 * smoothstep(0.0, 0.2, uK) > th) { outColor = vec4(0.027, 0.008, 0.016, 1.0); return; }
      outColor = vec4(0.0); return;
    }
    // the lids are flesh that was lit once and now only slides: the upper one is in red and green, the lower in blue and alpha
    vec4 skin = texelFetch(uSkin, ivec2(int(c.x), clamp(int(dT > dB ? top - c.y : c.y - bot) + 8, 0, int(uGrid.y) - 1)), 0);
    vec2 lit = dT > dB ? skin.rg : skin.ba;
    float near = exp(-d / (uGrid.y * 0.30)), lum = lit.x * (0.16 + 0.80 * near) + lit.y * 0.42 * near;
    lum += exp(-d / 2.2) * (dT > dB ? 0.30 : 0.62);     // the wet rim of the lid
    outColor = vec4(ramp(0.0, lum, th), 1.0); return;
  }
  if (uKind < 2.5) {
    vec2 d = c - uAt; float a = atan(d.y, d.x), l = length(d);
    float far = length(max(uAt, uGrid - uAt)) * 1.12 + 40.0;
    float wob = (noise3(vec3(cos(a) * 2.2, sin(a) * 2.2, uTime * 1.3)) - 0.5) * 46.0 * smoothstep(0.0, 60.0, l);
    float r = uK * far + wob * (1.0 - uK * 0.6);
    float g = (r - l) / 30.0;                             // above 1 well inside, below 0 not reached yet
    if (uKind < 1.5) {
      if (g > th) { float edge = exp(-max(r - l - 14.0, 0.0) / 9.0); outColor = vec4(ramp(0.0, 0.70 * edge * (1.0 - uK * 0.5), th), 1.0); return; }
      if (exp((r - l) / 34.0) * 0.55 > th && l > r) { outColor = vec4(0.145, 0.020, 0.043, 1.0); return; }
      outColor = vec4(0.0); return;
    }
    if (g > th) { outColor = vec4(0.0); return; }
    float edge = exp(-max(l - r, 0.0) / 12.0);
    outColor = vec4(ramp(0.0, 0.62 * edge * (1.0 - uK), th), 1.0); return;
  }
  // dissolve: the whole window turns to dots, used when the launcher closes
  float v = noise(c * 0.035) * 0.45 + (1.0 - c.y / uGrid.y) * 0.25;
  if (uK * 1.75 - v > th) { outColor = vec4(0.027, 0.008, 0.016, 1.0); return; }
  outColor = vec4(0.0);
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
    this.skinPass = program(gl, SKIN, []); this.u = program(gl, FRAG, ['uKind', 'uK', 'uAt', 'uSkin']);
    gl.bindVertexArray(gl.createVertexArray());
    this.skin = target(gl, 0);
    canvas.hidden = true;
  }
  resize(w, h) {
    const gl = this.gl; this.w = this.canvas.width = w; this.h = this.canvas.height = h; gl.viewport(0, 0, w, h);
    this.skin.size(w, h);
    gl.useProgram(this.skinPass.p); gl.bindFramebuffer(gl.FRAMEBUFFER, this.skin.fb); gl.drawArrays(gl.TRIANGLES, 0, 3); gl.bindFramebuffer(gl.FRAMEBUFFER, null);
    gl.useProgram(this.u.p); gl.uniform1i(this.u.uSkin, 0);
  }
  // show draws one frame: kind is 'blink', 'swallow', 'uncover' or 'dissolve', k runs from 0 to 1.
  show(kind, k, time, x = 0, y = 0) {
    const { gl, u } = this;
    this.canvas.hidden = false;
    gl.uniform2f(u.uGrid, this.w, this.h); gl.uniform1f(u.uTime, time); gl.uniform1f(u.uKind, ['blink', 'swallow', 'uncover', 'dissolve'].indexOf(kind));
    gl.uniform1f(u.uK, k); gl.uniform2f(u.uAt, x, y); gl.drawArrays(gl.TRIANGLES, 0, 3);
  }
  hide() { this.canvas.hidden = true; }
}
