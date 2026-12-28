// The living background: one WebGL2 picture drawn on a coarse grid of square cells.
//
// How it gets its look: for every cell the shader works out a brightness between 0 and 1 (the flesh, the eye, the
// wet highlights) and which short list of colours that material uses. It then compares the brightness with a fixed
// 8x8 threshold pattern (Bayer ordered dithering) to pick one of the two nearest colours. The pattern never moves.
// Only the brightness underneath moves, so the dots flow in a controlled way instead of flickering like noise.
//
// It draws in layers, each with its own small shader that only touches its own area: first how high the flesh stands
// at every cell (kept in a texture, refreshed less often because it changes slowly), then the flesh lit from that
// height, then the eye, then the letters. The throat replaces flesh and eye while the game is loading. A click bends
// where each layer looks, so its ring costs next to nothing.

import { program, texture, target } from './glsl.js';

const SHAPE = `
uniform vec2  uEye;       // eye centre in cells
uniform float uEyeR;      // half the width of the eye in cells
uniform float uOpen;      // lids: 0 shut, 1 open
uniform float uBeat;      // heartbeat, 0..1
uniform vec4  uShock[4];  // x, y, age in seconds, strength
uniform int   uShocks;
uniform float uTravel;    // distance travelled down the throat

// A click sends a ring through the picture that pushes the cells outwards as it passes.
vec2 shocked(vec2 c, out float ring){
  ring = 0.0;
  for (int i = 0; i < uShocks; i++) {
    vec2 d = c - uShock[i].xy; float l = length(d) + 0.001, age = uShock[i].z;
    float front = age * 300.0, wide = 9.0 + age * 26.0;
    float g = exp(-pow((l - front) / wide, 2.0)) * exp(-age * 2.4) * uShock[i].w;
    c -= d / l * g * 9.0; ring += g;
  }
  return c;
}

// How far outside the eye a place is, as a number that grows from 1: the first half of around(), without the slow parts.
float away(vec2 p){ float A = max((length(p - vec2(1.0, 0.0)) + length(p + vec2(1.0, 0.0))) * 0.5, 1.0); return A + sqrt(max(A * A - 1.0, 0.0)); }

// Elliptic coordinates with the two corners of the eye as focal points: x grows away from the eye, y runs around it.
vec2 around(vec2 p){
  float a = length(p - vec2(1.0, 0.0)), b = length(p + vec2(1.0, 0.0));
  float A = max((a + b) * 0.5, 1.0), B = clamp((b - a) * 0.5, -1.0, 1.0);
  return vec2(log(A + sqrt(max(A * A - 1.0, 0.0))), acos(B) * (p.y < 0.0 ? -1.0 : 1.0));
}

// Height of the twisted muscle strands around the eye.
float strands(vec2 p, float t){
  vec2 e = around(p);
  float w = fbm(p * 1.7 + vec2(0.0, t * 0.035));
  float w2 = noise(p * 3.6 - vec2(t * 0.05, 4.0));
  float s = e.x * 5.4 + e.y / (2.0 * PI) * 3.0 + w * 2.3 + w2 * 0.35 - t * 0.02;
  float id = floor(s), rope = dome(fract(s));
  float s2 = e.x * 2.6 - e.y / (2.0 * PI) * 5.0 + w * 3.1 + 9.0;
  float over = dome(fract(s2)) * smoothstep(0.52, 0.72, noise(vec2(floor(s2) * 3.7, e.y * 1.3 + 2.0)));
  float fine = noise(vec2(e.y * 9.0 + id * 5.3, s * 5.0));
  return rope * (0.72 + 0.28 * hash(vec2(id, 4.0))) + over * 0.75 + fine * 0.22 + w * 0.5;
}

// Where the edges of the upper and lower lid are, at this place along the eye.
vec2 lids(vec2 p){
  float x = min(abs(p.x), 1.0), sh = pow(1.0 - x * x, 0.86) * (1.0 - 0.16 * x);
  float wob = (noise(vec2(p.x * 5.0 + 3.0, uTime * 0.25)) - 0.5) * 0.035;
  float sag = 0.032 * sin(p.x * 3.4 + 0.9) * sh * (1.0 - uOpen); // half shut, a lid would otherwise be as straight as a ruler
  return sag + vec2(mix(0.17 * sh, -0.56 * sh, uOpen) + wob * (0.4 + uOpen), mix(0.17 * sh + 0.004, 0.44 * sh, uOpen) - wob);
}
float eyeR(){ return uEyeR * (1.0 + 0.010 * (sin(uTime * 0.8) * 0.5 + 0.5) + 0.012 * uBeat); }

// Height of the throat's wall. a runs around it, z runs down it. Rings of muscle with fibres that follow the way down.
float throatWall(float a, float z){
  vec2 cs = vec2(cos(a), sin(a));
  float w = noise3(vec3(cs * 1.5, z * 0.45));
  float s = z * 1.25 + w * 2.1 + 0.12 * sin(a * 3.0 + z * 0.8), id = floor(s);
  float fib = noise3(vec3(cs * 8.0, z * 0.9 + id * 3.1)), knot = noise3(vec3(cs * 3.2, z * 2.6));
  return dome(fract(s)) * (0.72 + 0.28 * hash(vec2(id, 3.0))) + fib * 0.62 + knot * 0.40;
}

// Turns a cell into a place on the throat's wall: angle, depth, distance from the middle, angle on screen.
vec4 down(vec2 c){
  vec2 q = (c - uEye) / (uGrid.y * 0.5); float r0 = length(q);
  q += 0.12 * vec2(sin(uTime * 0.43), cos(uTime * 0.37)) * (1.0 - smoothstep(0.0, 1.3, r0));
  float a = atan(q.y, q.x);
  float r = length(q) * (1.0 + 0.10 * sin(a * 2.0 + uTime * 0.21) + 0.05 * sin(a * 5.0 - uTime * 0.33)) + 1e-4;
  float z = -2.3 * log(r) + uTravel;
  return vec4(a + 0.30 * sin(z * 0.4), z, r, a);
}
`;

const RELIEF_EYE = SHAPE + `
void main(){ outColor = packH(strands((vec2(gl_FragCoord.x, uGrid.y - gl_FragCoord.y) - uEye) / eyeR(), uTime)); }`;
const RELIEF_THROAT = SHAPE + `
void main(){
  vec4 d = down(vec2(gl_FragCoord.x, uGrid.y - gl_FragCoord.y));
  outColor = packH(throatWall(d.x, d.y));
}`;

const PAINT = SHAPE + `
uniform vec2  uGaze;      // where it looks, -1..1
uniform float uPupil;     // 0 pinpoint, 1 huge
uniform float uRage;      // how bloodshot
uniform vec3  uLight;     // cursor in cells, and its strength
uniform vec2  uCalm;      // how strongly the text side is darkened, and up to which cell
uniform float uEnd;       // size of the light at the end of the throat, 0..1
uniform float uLevel;     // overall brightness
uniform sampler2D uRelief;
uniform sampler2D uWord;  // the wordmark, one texel per cell: red = letters, blue = shadow behind them
uniform vec4  uWordRect;  // x, y, w, h in cells
uniform float uWordInk;   // how much of the wordmark has condensed, 0..1
uniform float uWordBlood; // blood level inside FLESH, 0..1
const vec3 KEY = vec3(-0.4224, -0.6571, 0.6242), HALFWAY = vec3(-0.2344, -0.3646, 0.9012);

// How high the flesh stands at place c, and how it slopes there: x and y are the slope, z is the height.
vec3 relief(vec2 c){
  ivec2 at = ivec2(floor(vec2(c.x, uGrid.y - c.y))), top = ivec2(uGrid) - 1;
  float h = unpackH(texelFetch(uRelief, clamp(at, ivec2(0), top), 0));
  return vec3(h - unpackH(texelFetch(uRelief, clamp(at + ivec2(1, 0), ivec2(0), top), 0)), h - unpackH(texelFetch(uRelief, clamp(at - ivec2(0, 1), ivec2(0), top), 0)), h);
}
float rim(vec2 c){ return min(min(c.x, uGrid.x - c.x), min(c.y, uGrid.y - c.y)) / uGrid.y; }

// The last step for every layer: darken the text side, add the click ring and the letters' shadow, pick the colour.
void paint(float mat, float lum, vec2 c, float ring, float th){
  lum *= 1.0 - (mat < 0.5 ? 0.80 : 0.70) * uCalm.x * (1.0 - smoothstep(uCalm.y * 0.62, uCalm.y * 1.22, c.x));
  lum = (lum + ring * 0.42 * (mat < 0.5 ? 1.0 : 0.3)) * uLevel;
  vec2 wp = c - uWordRect.xy;
  float shade = texelFetch(uWord, clamp(ivec2(floor(wp)), ivec2(0), ivec2(uWordRect.zw) - 1), 0).b;
  if (wp.x >= 0.0 && wp.y >= 0.0 && wp.x < uWordRect.z && wp.y < uWordRect.w && shade * 1.25 * clamp(uWordInk * 1.6 - 0.6 * (wp.x / uWordRect.z), 0.0, 1.0) > th) { lum *= 0.10; mat = 0.0; }
  outColor = vec4(ramp(mat, lum, th), 1.0);
}
`;

const EYE = PAINT + `
void main(){
  vec2 cell = vec2(gl_FragCoord.x, uGrid.y - gl_FragCoord.y);
  float ring; vec2 c = shocked(cell, ring), p = (c - uEye) / eyeR(), l = lids(p);
  float dTop = l.x - p.y, dBot = p.y - l.y;
  if (max(dTop, dBot) >= 0.0 || abs(p.x) >= 1.0) discard;
  float t = uTime, mat = 0.0, lum = 0.0, lamp = uLight.z / (1.0 + dot(uLight.xy - c, uLight.xy - c) / 5200.0);
  vec3 n = vec3(p.x / 1.06, p.y / 0.98, 0.0); n.z = sqrt(max(1.0 - dot(n.xy, n.xy), 0.0)); n = normalize(n);
  vec3 g = normalize(vec3(uGaze.x * 0.52, uGaze.y * 0.36, 1.0));
  vec3 t1 = normalize(cross(vec3(0.0, 1.0, 0.0), g)), t2 = cross(g, t1);
  vec2 dir = vec2(dot(n, t1), dot(n, t2)), cs = normalize(dir + 1e-5);
  float q = acos(clamp(dot(n, g), -1.0, 1.0)) / 0.435;
  // the lids' shadow fits the opening: through a slit the ball still runs from dark to light, so it stays round
  float gap = l.y - l.x, slit = 1.0 - smoothstep(0.10, 0.50, gap);
  float lidShade = smoothstep(0.0, min(gap * 0.95, 0.26), -dTop) * (0.45 + 0.55 * smoothstep(0.0, min(gap * 0.5, 0.10), -dBot)) * (1.0 - 0.38 * slit);
  float diff = clamp(dot(n, KEY), 0.0, 1.0);
  if (q < 1.0) {
    float fib = noise3(vec3(cs * 7.0, q * 2.2)) * 0.6 + noise3(vec3(cs * 17.0, q * 3.0 + 5.0)) * 0.4;
    float pr = mix(0.10, 0.92, uPupil) + (noise3(vec3(cs * 1.6, t * 0.5)) - 0.5) * 0.07;
    float glow = 0.30 + 0.62 * clamp(dot(cs, -normalize(KEY.xy)) * 0.5 + 0.5, 0.0, 1.0);
    lum = (0.16 + 0.60 * fib) * glow * 1.12;
    lum += 0.34 * exp(-pow((q - pr - 0.10) / 0.10, 2.0));
    lum *= 1.0 - 0.80 * smoothstep(0.80, 0.98, q);
    lum *= smoothstep(pr - 0.02, pr + 0.05, q);
    lum = lum * (0.45 + 0.75 * lidShade) + lamp * 0.12 * smoothstep(pr, pr + 0.1, q);
  } else {
    mat = 1.0;
    lum = (0.26 + 0.80 * diff) * (0.26 + 0.74 * lidShade);
    lum -= 0.34 * exp(-pow((q - 1.0) / 0.13, 2.0));
    lum -= 0.42 * smoothstep(0.62, 1.0, abs(p.x)) + 0.10 * smoothstep(0.35, 0.8, abs(p.x)) + 0.10 * uRage * smoothstep(0.2, 0.9, abs(p.x));
    vec2 vp = p * vec2(3.2, 5.6); vp += 0.9 * vec2(noise(p * 6.0 + 11.0), noise(p * 6.0 + 31.0));
    float v1 = 1.0 - abs(2.0 * noise(vp) - 1.0), v2 = 1.0 - abs(2.0 * noise(vp * 2.3 + 17.0) - 1.0);
    float far = smoothstep(1.02, 2.1, q);
    float vein = smoothstep(0.965 - 0.055 * uRage - 0.02 * uBeat, 1.0, v1) + 0.8 * smoothstep(0.975 - 0.06 * uRage, 1.0, v2) * far;
    if (vein * (0.35 + 0.65 * far) > 0.22) { mat = 0.0; lum = 0.46 + 0.22 * lidShade + 0.10 * uBeat; }
    lum += lamp * 0.12;
  }
  // wet highlights sit on the cornea and barely move with the gaze
  vec2 h = p - vec2(-0.150 + uGaze.x * 0.10, -0.180 + uGaze.y * 0.05);
  h.x += h.y * 0.22;
  float hl = length(max(abs(h) - vec2(0.040, 0.030), 0.0)) / 0.024;
  if (hl < 1.0 && uOpen > 0.45) { mat = 1.0; lum = 1.0; }
  vec2 h2 = p - vec2(0.17 + uGaze.x * 0.12, 0.16 + uGaze.y * 0.06);
  if (length(h2 / vec2(0.050, 0.024)) < 1.0 && uOpen > 0.6) { mat = 1.0; lum = 0.62; }
  paint(mat, lum * (0.35 + 0.65 * smoothstep(0.0, 0.24, rim(c))), c, ring, bayer8(ivec2(floor(cell))));
}`;

const FLESH = PAINT + `
void main(){
  vec2 cell = vec2(gl_FragCoord.x, uGrid.y - gl_FragCoord.y);
  float ring; vec2 c = shocked(cell, ring), p = (c - uEye) / eyeR(), l = lids(p), ld = uLight.xy - c;
  float outside = max(max(l.x - p.y, p.y - l.y), 0.0), lum = 0.0;
  vec3 r0 = relief(c); float h0 = r0.z; vec2 slope = r0.xy;
  vec3 n = normalize(vec3(slope * 13.0, 1.0));
  float diff = clamp(dot(n, KEY), 0.0, 1.0);
  float spec = pow(clamp(dot(n, HALFWAY), 0.0, 1.0), 38.0);
  float d = outside; if (abs(p.x) > 1.0) d = max(d, length(vec2(abs(p.x) - 1.0, p.y)) * 0.8);
  float near = pow(away(p), -1.55), inx = 1.0 - smoothstep(0.985, 1.0, abs(p.x));
  lum = (0.05 + 0.62 * diff) * (0.10 + 1.15 * near) * (0.55 + 0.45 * smoothstep(0.15, 0.95, h0));
  lum += spec * (0.55 * near + 0.05) + 0.10 * uBeat * near;
  lum *= 0.38 + 0.62 * smoothstep(0.0, 0.055, d);
  lum += exp(-d * 26.0) * (p.y > l.y - 0.02 ? 0.62 : 0.20) * inx * step(0.05, uOpen);
  float lampLit = clamp(dot(n, normalize(vec3(ld, 34.0))), 0.0, 1.0);
  lum += uLight.z / (1.0 + dot(ld, ld) / 5200.0) * (0.42 * lampLit * lampLit + 0.10) * (0.35 + 0.65 * smoothstep(0.1, 1.0, h0));
  lum *= 0.95 + 0.05 * sin(uTime * 0.8);
  paint(0.0, lum * (0.35 + 0.65 * smoothstep(0.0, 0.24, rim(c))), c, ring, bayer8(ivec2(floor(cell))));
}`;

const THROAT = PAINT + `
void main(){
  vec2 cell = vec2(gl_FragCoord.x, uGrid.y - gl_FragCoord.y);
  float ring, mat = 0.0, lum; vec2 c = shocked(cell, ring), ld = uLight.xy - c;
  vec3 r0 = relief(c); float h0 = r0.z; vec2 slope = r0.xy;
  vec4 d = down(c); float z = d.y, r = d.z; vec2 cs = vec2(cos(d.w), sin(d.w));
  vec3 n = normalize(vec3(slope * mix(5.0, 13.0, smoothstep(0.05, 0.9, r)), 1.0));
  float squeeze = 0.5 + 0.5 * sin(z * 1.3 - uTime * 1.7);
  float depth = smoothstep(0.02, 0.62, r), diff = clamp(dot(n, KEY), 0.0, 1.0);
  float spec = pow(clamp(dot(n, HALFWAY), 0.0, 1.0), 34.0);
    lum = (0.05 + 0.66 * diff) * depth * (0.42 + 0.58 * smoothstep(0.35, 1.35, h0)) * (0.66 + 0.34 * squeeze);
  lum += spec * 0.46 * depth * (0.6 + 0.4 * squeeze) + 0.10 * uBeat * depth;
  lum *= 0.45 + 0.55 * smoothstep(0.0, 0.32, rim(c));
  // the light at the end shines back up along the wall
  float endR = uEnd * 0.50 + 0.012, back = clamp(dot(n, normalize(vec3(-cs, 0.45))), 0.0, 1.0);
  lum += back * back * (0.10 + 0.95 * uEnd) * exp(-r * (3.4 - 1.6 * uEnd)) + 0.42 * exp(-pow(r / (endR + 0.06), 2.0));
  if (r < endR) { mat = 1.0; lum = mix(0.30, 1.0, smoothstep(endR, endR * 0.35, r)) * (0.72 + 0.28 * uEnd); }
  lum += uLight.z * 0.22 / (1.0 + dot(ld, ld) / 3600.0) * smoothstep(0.3, 1.4, h0);
  paint(mat, lum, c, ring, bayer8(ivec2(floor(cell))));
}`;

// Blood that hangs from the letters of CRAFT, grows heavy, lets go and falls. Per drip: x, full length, seconds per cycle, offset.
const DRIPS = [[30.5, 9, 11, 0.10], [55.5, 17, 17, 0.62], [84.5, 7, 9, 0.35], [114.5, 12, 13, 0.80], [131.5, 25, 21, 0.22], [175.5, 10, 12, 0.50]];
const FALL = 130; // cells per second, per second, halved

const LETTERS = PAINT + `
uniform vec2 uDrip;       // how long the drips get, and how far below the letters a drop lands
uniform float uBand;      // where the slow band of light is, far away in calm
const vec4 DRIPS[6] = vec4[6](${DRIPS.map((d) => `vec4(${d.map((v) => v.toFixed(2))})`)});
float drips(vec2 p, float t){
  float tone = 0.0;
  for (int i = 0; i < 6; i++) {
    vec4 d = DRIPS[i]; float x = abs(p.x - d.x), ph = fract(t / d.z + d.w); if (x > 9.0) continue;
    d.y *= uDrip.x;
    float len = d.y * (ph < 0.8 ? mix(0.30, 1.0, smoothstep(0.0, 0.8, ph)) : mix(1.0, 0.30, smoothstep(0.80, 0.84, ph)));
    float bulb = 0.9 + 1.0 * smoothstep(0.2, 0.8, ph) * step(ph, 0.8);
    if (p.y < len && x < mix(1.6, 0.7, clamp(p.y / len, 0.0, 1.0))) tone = max(tone, 0.80 - 0.012 * p.y);
    if (length(vec2(x, (p.y - len) * 0.75)) < bulb) tone = max(tone, x < 0.6 && p.y < len ? 0.92 : 0.70);
    if (ph < 0.8) continue;
    float k = (ph - 0.8) * d.z, y = d.y + ${FALL}.0 * k * k, s = k - sqrt((uDrip.y - d.y) / ${FALL}.0);
    if (s < 0.0) { if (length(vec2(x, (p.y - y) * 0.55)) < 1.5) tone = max(tone, 0.80); }
    else if (s < 0.5) for (int j = 0; j < 4; j++) { // it lands and throws four small ones up
      vec2 to = vec2(d.x, uDrip.y) + vec2(float(j) * 13.0 - 21.0, float(j % 2) * 14.0 - 50.0) * s + vec2(0.0, ${FALL}.0 * s * s);
      if (length(p - to) < 0.9 && p.y < uDrip.y) tone = max(tone, 0.80);
    }
  }
  return tone;
}

void main(){
  vec2 cell = vec2(gl_FragCoord.x, uGrid.y - gl_FragCoord.y);
  float ring, th = bayer8(ivec2(floor(cell))); vec2 c = shocked(cell, ring), wp = c - uWordRect.xy;
  if (wp.x < 0.0 || wp.y < 0.0 || wp.x >= uWordRect.z || uWordInk * 1.6 - 0.6 * (wp.x / uWordRect.z) <= th) discard;
  float t = uTime, mat = 0.0, lum, lamp = uLight.z / (1.0 + dot(uLight.xy - c, uLight.xy - c) / 4200.0);
  if (wp.y < uWordRect.w && texelFetch(uWord, ivec2(floor(wp)), 0).r > 0.5) {
    bool craft = wp.y > 53.0;
    float v = clamp((wp.y - (craft ? 57.0 : 14.0)) / 36.0, 0.0, 1.0);
    float sheen = exp(-pow((c.x + c.y * 0.8 - uBand) / 16.0, 2.0));
    if (craft) lum = 0.80 - 0.26 * v + 0.14 * lamp + 0.22 * sheen + 0.05 * uBeat;
    else {
      mat = 1.0; lum = 1.02 - 0.50 * v + 0.16 * lamp + 0.34 * sheen;
      float surf = 1.0 - uWordBlood * 1.12 + 0.035 * sin(wp.x * 0.11 + t * 2.1) + 0.02 * sin(wp.x * 0.27 - t * 3.3);
      if ((v - surf) * 9.0 > th) { mat = 0.0; lum = 0.74 - 0.24 * v + 0.22 * exp(-max(v - surf, 0.0) * 16.0); }
    }
    lum += ring * 0.3;
  } else {
    float drip = wp.y > 93.0 && uWordInk > 0.9 ? drips(floor(wp) + 0.5 - vec2(0.0, 93.0), uBand > -9e3 ? t : 0.0) : 0.0; // calm: they only hang
    if (drip <= 0.0) discard;
    lum = drip * (0.80 + 0.25 * lamp);
  }
  outColor = vec4(mat > 0.5 ? ink(lum * uLevel, th) : ramp(0.0, lum * uLevel, th), 1.0);
}`;

// The page's own parts (type, buttons, the vein) come as a finished picture. The click ring bends them like the rest, and
// its light is made of dots as well: it gives single cells the brightest red or white, so that no other shade appears.
const PAGE = SHAPE + `
uniform sampler2D uPage;
void main(){
  vec2 cell = vec2(gl_FragCoord.x, uGrid.y - gl_FragCoord.y); float ring; vec2 c = shocked(cell, ring);
  vec4 px = texelFetch(uPage, clamp(ivec2(floor(c)), ivec2(0), ivec2(uGrid) - 1), 0);
  if (px.a < 0.5) discard;
  bool lit = px.r > 0.45 && ring * 0.5 > bayer8(ivec2(floor(cell))), bone = px.g > 0.5 || px.r < 0.5;
  outColor = vec4(!lit ? px.rgb : bone ? ink(1.0, 0.5) : ramp(0.0, 0.82, 0.5), 1.0);
}`;

const PLACE = ['uEye', 'uEyeR', 'uOpen', 'uBeat', 'uShock', 'uShocks', 'uTravel'];
const LOOK = ['uGaze', 'uPupil', 'uRage', 'uLight', 'uCalm', 'uEnd', 'uLevel', 'uRelief', 'uWord', 'uWordRect', 'uWordInk', 'uWordBlood', 'uPage', 'uDrip', 'uBand'];

// look is everything the page tells the scene: where the eye is, how it feels, and what the letters do.
export const look = () => ({ eyeX: 0, eyeY: 0, eyeR: 100, gx: 0, gy: 0, open: 0, pupil: 0.3, beat: 0, rage: 0.3, lx: 0, ly: 0, lamp: 0, calm: 1, calmX: 0,
  throat: 0, travel: 0, end: 0, level: 1, wordX: 0, wordY: 0, wordW: 1, wordH: 1, wordInk: 0, wordBlood: 0, drip: 1, land: 60, band: -1e4 });

// landings lists the columns where a drop of blood has landed during the last dt seconds.
export function landings(v, time, dt) {
  return DRIPS.filter(([, len, every, from]) => {
    const now = ((time / every + from) % 1 - 0.8) * every, lands = Math.sqrt((v.land - len * v.drip) / FALL);
    return now >= lands && now - dt < lands;
  }).map(([x]) => x + v.wordX);
}

export class Scene {
  constructor(canvas) {
    this.canvas = canvas;
    const gl = canvas.getContext('webgl2', { alpha: false, antialias: false, depth: false, stencil: false, powerPreference: 'low-power' });
    if (!gl) throw new Error('no WebGL2');
    this.gl = gl; this.made = {};
    gl.bindVertexArray(gl.createVertexArray());
    this.word = texture(gl, 0); this.relief = target(gl, 1); this.sheet = texture(gl, 2); this.page = null;
    for (const n of ['reliefEye', 'flesh', 'eye', 'letters', 'page']) this.pass(n);
    this.shocks = []; this.every = 2; this.count = 0;
    this.v = look();
  }
  // pass compiles a layer's shader the first time it is needed.
  pass(name) {
    const src = { reliefEye: RELIEF_EYE, reliefThroat: RELIEF_THROAT, flesh: FLESH, eye: EYE, throat: THROAT, letters: LETTERS, page: PAGE }[name];
    return this.made[name] ||= program(this.gl, src, [...PLACE, ...LOOK]);
  }
  setWord(img) {
    const gl = this.gl; gl.activeTexture(gl.TEXTURE0); gl.bindTexture(gl.TEXTURE_2D, this.word);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, img);
    this.v.wordW = img.width; this.v.wordH = img.height;
  }
  resize(w, h) {
    this.w = this.canvas.width = w; this.h = this.canvas.height = h; this.count = 0; this.seen = [0, 0, w, h];
    this.gl.viewport(0, 0, w, h); this.relief.size(w, h);
  }
  // see says which part of the window is not hidden behind the transition: x, y, width and height, or nothing for all of it.
  see(box) { this.seen = box || [0, 0, this.w, this.h]; }
  shock(x, y, strength = 1) { this.shocks.push({ x, y, t: 0, s: strength }); if (this.shocks.length > 4) this.shocks.shift(); }
  // lay sends the rows of the page that changed since the last frame to the graphics card.
  lay() {
    const { gl, page: p } = this;
    gl.activeTexture(gl.TEXTURE2); gl.bindTexture(gl.TEXTURE_2D, this.sheet);
    if (this.sheetFor !== p.px) { gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, p.w, p.h, 0, gl.RGBA, gl.UNSIGNED_BYTE, new Uint8Array(p.px.buffer)); this.sheetFor = p.px; }
    else if (p.to > p.from) gl.texSubImage2D(gl.TEXTURE_2D, 0, 0, p.from, p.w, p.to - p.from, gl.RGBA, gl.UNSIGNED_BYTE, new Uint8Array(p.px.buffer, p.from * p.w * 4, (p.to - p.from) * p.w * 4));
    p.clean();
  }
  // layer runs one shader over a rectangle of cells, or what can be seen of it. Without one it fills everything.
  layer(name, time, box) {
    const { gl, v } = this, u = this.pass(name), s = new Float32Array(16);
    this.shocks.forEach((k, i) => s.set([k.x, k.y, k.t, k.s], i * 4));
    gl.useProgram(u.p); gl.uniform2f(u.uGrid, this.w, this.h); gl.uniform1f(u.uTime, time);
    gl.uniform2f(u.uEye, v.eyeX, v.eyeY); gl.uniform1f(u.uEyeR, v.eyeR); gl.uniform1f(u.uOpen, v.open); gl.uniform1f(u.uBeat, v.beat);
    gl.uniform4fv(u.uShock, s); gl.uniform1i(u.uShocks, this.shocks.length); gl.uniform1f(u.uTravel, v.travel);
    gl.uniform2f(u.uGaze, v.gx, v.gy); gl.uniform1f(u.uPupil, v.pupil); gl.uniform1f(u.uRage, v.rage); gl.uniform3f(u.uLight, v.lx, v.ly, v.lamp);
    gl.uniform2f(u.uCalm, v.calm, v.calmX); gl.uniform1f(u.uEnd, v.end); gl.uniform1f(u.uLevel, v.level);
    gl.uniform4f(u.uWordRect, v.wordX, v.wordY, v.wordW, v.wordH); gl.uniform1f(u.uWordInk, v.wordInk); gl.uniform1f(u.uWordBlood, v.wordBlood);
    gl.uniform2f(u.uDrip, v.drip, v.land); gl.uniform1f(u.uBand, v.band);
    gl.uniform1i(u.uWord, 0); gl.uniform1i(u.uRelief, 1); gl.uniform1i(u.uPage, 2);
    if (box) {
      const [x, y, w, h] = box, [a, b, c, d] = this.seen, l = Math.round(Math.max(x, a)), t = Math.round(Math.max(y, b));
      gl.enable(gl.SCISSOR_TEST); gl.scissor(l, this.h - Math.round(Math.min(y + h, b + d)), Math.max(Math.round(Math.min(x + w, a + c)) - l, 0), Math.max(Math.round(Math.min(y + h, b + d)) - t, 0));
    }
    gl.drawArrays(gl.TRIANGLES, 0, 3); gl.disable(gl.SCISSOR_TEST);
  }
  draw(time, dt) {
    const { gl, v } = this, throat = v.throat > 0.5, R = v.eyeR * 1.03, push = this.shocks.length ? 10 : 0;
    this.shocks = this.shocks.filter((k) => (k.t += dt) < 2.2);
    if (this.seen[3] <= 0) return; // the lids are shut
    const still = !throat && v.eyeX === this.lastX && v.eyeY === this.lastY && v.eyeR === this.lastR && !this.wasThroat;
    if (!still || this.count++ % this.every === 0) {
      gl.bindFramebuffer(gl.FRAMEBUFFER, this.relief.fb); this.layer(throat ? 'reliefThroat' : 'reliefEye', time); gl.bindFramebuffer(gl.FRAMEBUFFER, null);
    }
    this.lastX = v.eyeX; this.lastY = v.eyeY; this.lastR = v.eyeR; this.wasThroat = throat;
    const all = [0, 0, this.w, this.h];
    if (throat) this.layer('throat', time, all);
    else {
      this.layer('flesh', time, all);
      if (v.open > 0.01) this.layer('eye', time, [v.eyeX - R - push, v.eyeY - R * 0.60 - push, 2 * (R + push), R * 1.08 + 2 * push]);
    }
    if (v.wordInk > 0) this.layer('letters', time, [v.wordX - push, v.wordY - push, v.wordW + 2 * push, v.wordH + 62]);
    if (this.page) this.lay();
    if (this.page) { this.layer('page', time, [0, 0, this.pageW + push, this.h]); this.layer('page', time, [this.pageW + push, this.h - 32, this.w, 32]); }
  }
}
