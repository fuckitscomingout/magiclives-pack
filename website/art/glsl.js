// Shared WebGL helpers: the dither pattern, the colours and the noise that both canvases (scene.js and veil.js) use.

export const VERT = `#version 300 es
void main(){ vec2 p = vec2((gl_VertexID << 1) & 2, gl_VertexID & 2); gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0); }`;

export const COMMON = `#version 300 es
precision highp float;
precision highp int;
out vec4 outColor;
uniform vec2 uGrid;   // size in cells
uniform float uTime;
const float PI = 3.14159265;

// Bayer 8x8 ordered dithering: every cell of the grid owns a fixed threshold between 0 and 1.
float bayer8(ivec2 p){
  int x = p.x & 7, y = p.y & 7, q = x ^ y;
  int v = ((q & 1) << 5) | ((y & 1) << 4) | ((q & 2) << 2) | ((y & 2) << 1) | ((q & 4) >> 1) | ((y & 4) >> 2);
  return (float(v) + 0.5) / 64.0;
}

float hash(vec2 p){ p = fract(p * vec2(123.34, 456.21)); p += dot(p, p + 45.32); return fract(p.x * p.y); }
float hash3(vec3 p){ p = fract(p * vec3(127.1, 311.7, 74.7)); p += dot(p, p.yzx + 19.19); return fract((p.x + p.y) * p.z); }
float noise(vec2 p){
  vec2 i = floor(p), f = fract(p); f = f * f * (3.0 - 2.0 * f);
  return mix(mix(hash(i), hash(i + vec2(1, 0)), f.x), mix(hash(i + vec2(0, 1)), hash(i + vec2(1, 1)), f.x), f.y);
}
float noise3(vec3 p){
  vec3 i = floor(p), f = fract(p); f = f * f * (3.0 - 2.0 * f);
  return mix(mix(mix(hash3(i), hash3(i + vec3(1,0,0)), f.x), mix(hash3(i + vec3(0,1,0)), hash3(i + vec3(1,1,0)), f.x), f.y),
             mix(mix(hash3(i + vec3(0,0,1)), hash3(i + vec3(1,0,1)), f.x), mix(hash3(i + vec3(0,1,1)), hash3(i + vec3(1,1,1)), f.x), f.y), f.z);
}
float fbm(vec2 p){ return 0.55 * noise(p) + 0.29 * noise(p * 2.07 + 3.1) + 0.16 * noise(p * 4.3 + 7.7); }

// Two short colour lists. The threshold th decides between the two neighbours of a brightness.
// mat 0 is flesh (black, oxblood, blood, arterial, hot, wet glint); mat 1 is bone (oxblood, raw, tan, bone, white).
vec3 ramp(float mat, float lum, float th){
  float v = clamp(lum, 0.0, 0.999) * (mat < 0.5 ? 5.0 : 4.0), k = floor(v) + (fract(v) > th ? 1.0 : 0.0);
  vec3 f = k < 0.5 ? vec3(0.027,0.008,0.016) : k < 1.5 ? vec3(0.145,0.020,0.043) : k < 2.5 ? vec3(0.384,0.039,0.075) : k < 3.5 ? vec3(0.725,0.082,0.118) : k < 4.5 ? vec3(1.0,0.294,0.255) : vec3(1.0,0.886,0.804);
  vec3 b = k < 0.5 ? vec3(0.145,0.020,0.043) : k < 1.5 ? vec3(0.478,0.133,0.129) : k < 2.5 ? vec3(0.773,0.573,0.463) : k < 3.5 ? vec3(0.929,0.867,0.776) : vec3(1.0,0.988,0.957);
  return mat < 0.5 ? f : b;
}
// ink is how everything written is coloured: raw, tan and white, far enough apart that the dots show in every letter.
vec3 ink(float lum, float th){
  float v = clamp(lum, 0.0, 0.999) * 2.0, k = floor(v) + (fract(v) > th ? 1.0 : 0.0);
  return k < 0.5 ? vec3(0.478,0.133,0.129) : k < 1.5 ? vec3(0.773,0.573,0.463) : vec3(1.0,0.988,0.957);
}
float dome(float f){ f = 2.0 * f - 1.0; return sqrt(max(1.0 - f * f, 0.0)); }

// A height between 0 and 4 stored in two 8-bit channels, so it survives in an ordinary texture.
vec4 packH(float h){ float v = clamp(h, 0.0, 3.999) * 16384.0, hi = floor(v / 256.0); return vec4(hi, floor(v - hi * 256.0), 0.0, 255.0) / 255.0; }
float unpackH(vec4 t){ return (t.r * 65280.0 + t.g * 255.0) / 16384.0; }
`;

export function program(gl, frag, names) {
  const sh = (type, src) => {
    const s = gl.createShader(type); gl.shaderSource(s, src); gl.compileShader(s);
    if (!gl.getShaderParameter(s, gl.COMPILE_STATUS) && !gl.isContextLost()) throw new Error(gl.getShaderInfoLog(s));
    return s;
  };
  const p = gl.createProgram();
  gl.attachShader(p, sh(gl.VERTEX_SHADER, VERT)); gl.attachShader(p, sh(gl.FRAGMENT_SHADER, COMMON + frag)); gl.linkProgram(p);
  if (!gl.getProgramParameter(p, gl.LINK_STATUS) && !gl.isContextLost()) throw new Error(gl.getProgramInfoLog(p));
  return { p, ...Object.fromEntries(['uGrid', 'uTime', ...names].map((n) => [n, gl.getUniformLocation(p, n)])) };
}

export function texture(gl, unit) {
  const t = gl.createTexture();
  gl.activeTexture(gl.TEXTURE0 + unit); gl.bindTexture(gl.TEXTURE_2D, t);
  for (const k of [gl.TEXTURE_MIN_FILTER, gl.TEXTURE_MAG_FILTER]) gl.texParameteri(gl.TEXTURE_2D, k, gl.NEAREST);
  for (const k of [gl.TEXTURE_WRAP_S, gl.TEXTURE_WRAP_T]) gl.texParameteri(gl.TEXTURE_2D, k, gl.CLAMP_TO_EDGE);
  return t;
}

// target is an off-screen picture that one pass draws and the next one reads.
export function target(gl, unit) {
  const tex = texture(gl, unit), fb = gl.createFramebuffer();
  return {
    fb,
    size(w, h) {
      gl.activeTexture(gl.TEXTURE0 + unit); gl.bindTexture(gl.TEXTURE_2D, tex);
      gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, w, h, 0, gl.RGBA, gl.UNSIGNED_BYTE, null);
      gl.bindFramebuffer(gl.FRAMEBUFFER, fb); gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, tex, 0);
      gl.bindFramebuffer(gl.FRAMEBUFFER, null);
    },
  };
}
