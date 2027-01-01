// The launcher's page. It asks the launcher program (on this computer) what is going on a few times a second, shows
// the matching screen, and sends button presses back. It never talks to anything else.

import './keys.js';
import { Scene, landings } from './scene.js';
import { Veil } from './veil.js';
import { Plain } from './plain.js';
import { hear, turn, hush } from './sound.js';
import { grid, page, glow, INK, TYPE, measureGrid, smooth, PixelText, PixelButton, Vein } from './pixel.js';

const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
const token = new URLSearchParams(location.search).get('t') || '';
const lessMotion = matchMedia('(prefers-reduced-motion: reduce)'), calm = () => (state?.motion ? state.motion === 'calm' : lessMotion.matches);
const screen_ = window.screen, wait = (ms) => new Promise((r) => setTimeout(r, ms));
const clamp = (v, a = 0, b = 1) => Math.min(Math.max(v, a), b);

// ---- where the eye is and how it feels on every screen. x, y and size are fractions of the window -------------------
const VIEWS = {
  home: { x: 0.715, y: 0.46, r: 0.31, open: 1, pupil: 0.32, word: 1, rage: 0.35, fed: 1 },
  setup: { x: 0.715, y: 0.46, r: 0.31, open: 0, pupil: 0.3, word: 1, rage: 0.3 },
  memory: { x: 0.755, y: 0.50, r: 0.33, open: 0.92, pupil: 0.3, word: 0, rage: 0.3 },
  options: { x: 0.80, y: 0.40, r: 0.30, open: 0.50, pupil: 0.35, word: 0, rage: 0.4 },
  working: { x: 0.735, y: 0.48, r: 0.33, open: 0, pupil: 0.25, word: 0, rage: 0.2 },
  launching: { x: 0.66, y: 0.47, r: 0.31, open: 1, pupil: 0.3, word: 1, rage: 0.4, throat: 1, fed: 1 },
  signin: { x: 0.755, y: 0.46, r: 0.32, open: 0.42, pupil: 0.45, word: 0, rage: 0.3 },
  error: { x: 0.735, y: 0.46, r: 0.33, open: 0.86, pupil: 0.06, word: 0, rage: 1, up: 1 },
};

// ---- parts ----------------------------------------------------------------------------------------------------------
let scene = null, veil = null, state = null, screen = null, back = 'home', turning = false, blood = 0, bloodWant = 0;
const parts = new Map();       // screen name -> list of its parts in reading order
const partOf = new Map();      // element -> part
const mouse = { x: 0, y: 0, seen: false, at: 0 };

function build() {
  for (const s of $$('.screen')) {
    const list = [];
    for (const el of $$('[data-px], [data-vein]', s)) list.push(make(el));
    parts.set(s.id, list);
  }
}
function make(el) {
  const { px: kind, vein, ink, wide = kind === 'title' ? 188 : 179, most, rows } = el.dataset; let p;
  if (vein) p = new Vein(el, +vein);
  else if (TYPE[kind]) p = new PixelText(el, { type: kind, ink, wide: +wide, most: +most || undefined, rows: +rows, ...(el.id === 'working-big' && { blood: () => blood, quick: 0.09 }) });
  else p = new PixelButton(el, { kind, type: kind === 'slab' ? 'play' : 'text', w: { slab: 179, row: 179 }[kind], h: { slab: 34, row: 16 }[kind], onPress: ring });
  partOf.set(el, p); return p;
}
const part = (id) => partOf.get(typeof id === 'string' ? $(id) : id);
const text = (id, v) => part(id).set(v);
function ring(x, y, kind) { scene.shock(x / grid.c, y / grid.c, kind === 'slab' ? 1 : 0.55); feel.flinch = kind === 'slab' ? 0.5 : 1; }

// ---- talking to the launcher program --------------------------------------------------------------------------------
async function send(name, value = '') {
  try {
    const r = await fetch(`do/${name}?v=${encodeURIComponent(value)}`, { method: 'POST', headers: { 'X-FleshCraft': token } });
    if (r.ok) return await r.json();
    return { error: await r.text() };
  } catch { return { error: 'The launcher program stopped answering.' }; }
}
async function poll() {
  try { const r = await fetch('state' + look(), { cache: 'no-store', headers: { 'X-FleshCraft': token } }); if (r.ok) take(await r.json()); } catch { /* the program is closing */ }
  setTimeout(poll, state && ['working', 'launching'].includes(state.phase) ? 120 : 350);
}

// look is this picture in numbers, while the game starts. The game's own window goes on from them (see handoff.go).
function look() {
  if (state?.phase !== 'launching' || !state.goesOn || screen !== 'launching' || turning) return '';
  const v = scene.v, d = devicePixelRatio, side = Math.max(0, (outerWidth - innerWidth) / 2);
  const [x, y, width, height, maximized] = window.place || [(screenX + side) * d, (screenY + outerHeight - innerHeight - side) * d, innerWidth * d, innerHeight * d, outerWidth >= screen_.availWidth && outerHeight >= screen_.availHeight];
  return '?look=' + encodeURIComponent(JSON.stringify({ when: Date.now(), calm: +calm(), x, y, width, height, maximized: +maximized, clock, heart: feel.heart, travel: v.travel, end: v.end,
    progress: feel.progress, blood: v.wordBlood, vein: part('#launching-vein').k, lampX: v.lx, lampY: v.ly, lamp: v.lamp }));
}

const GB = (mb) => Math.round(mb / 1024);
function take(s) {
  const first = !state; state = s;
  if (first) chips();
  $$('.version').forEach((v) => part(v).set(s.game ? `Version ${s.game}` : ''));
  const ram = s.ram.chosen || s.ram.auto, auto = !s.ram.chosen;
  part('#home-memory').set(`Memory ${GB(ram)} GB`); part('#setup-memory').set(`Memory ${GB(ram)} GB`);
  text('#memory-big', `${GB(ram)} GB`);
  text('#memory-text', `How much of this computer's ${GB(s.ram.total)} GB Minecraft may use while it runs. Automatic is right for almost everyone.`);
  $$('#memory-chips button').forEach((b) => partOf.get(b).select(+b.dataset.mb === (auto ? 0 : s.ram.chosen)));
  feel.memory = clamp((GB(ram) - 2) / 6);
  row('auto', s.auto ? 'On' : 'Off'); row('motion', calm() ? 'Calm' : 'Full'); row('sound', s.sound ? 'On' : 'Off'); row('choose', 'Choose'); row('folder', 'Open', !s.installed); row('icon', s.icon ? 'Done' : 'Add', !s.installed);
  row('signin', s.account || 'Sign in', !s.installed); row('copy', copied > performance.now() ? 'Copied' : 'Copy');
  const kit = s.kit;
  text('#setup-lead', s.update ? `FleshCraft ${kit.version} is new.` : kit ? 'Ready to install.' : s.locked ? 'The game files are locked.' : 'The game files are missing.');
  text('#setup-text', s.update ? 'Your worlds and settings stay.' : s.checking ? 'Looking for the newest version.' : kit ? (kit.own ? `FleshCraft ${kit.version}, Minecraft ${kit.minecraft}.` : `FleshCraft ${kit.version}, from ${kit.name}.`)
    : s.locked ? 'Move FleshCraft into a new folder in your home folder.'
    : 'Download FleshCraft again, or choose the file you have here.');
  part('#setup-go').set(s.update ? 'UPDATE' : kit ? 'INSTALL' : 'CHOOSE'); $('#setup-choose').hidden = !kit || kit.own && !s.update; part('#setup-choose').set(s.update ? 'Later' : 'Browse');
  part('#signin-text').ink = INK[s.note ? 'blood' : 'bone'];
  text('#signin-text', s.note || 'Minecraft has to know that you own it. This button opens Prism. Press Add Microsoft account there, then Sign in with Microsoft. When you are done, this screen moves on by itself.');
  text('#home-foot', s.first ? 'The first start fetches Minecraft. It needs internet.' : 'No internet? Single-player still works.');
  const j = s.job || {};
  if (s.phase === 'working') {
    text('#working-big', `${Math.floor(j.percent || 0)}%`); text('#working-status', j.status || ''); text('#working-detail', j.detail || '');
    part('#working-vein').want = bloodWant = (j.percent || 0) / 100; feel.progress = bloodWant;
  } else if (s.phase === 'launching' || s.phase === 'playing') {
    text('#launching-status', j.status || 'Waking it up'); text('#launching-ask', j.ask || ''); text('#launching-detail', s.alone ? '' : j.detail || '');
    if (feel.step !== j.percent) { feel.step = j.percent; feel.since = clock; } // between two real steps it creeps on a little, so a long step does not look stuck
    feel.progress = Math.min(1, (j.percent || 0) / 100 + (j.percent < 100 ? 0.07 * s.share * (1 - Math.exp((feel.since - clock) / 6)) : 0));
    part('#launching-vein').want = bloodWant = feel.progress; $('#launching-stop').hidden = s.phase !== 'playing' && !s.canStop;
    $('#launching-stop').disabled = s.alone; if (s.alone && screen === 'launching') part('#launching-stop').appear(0); // Escape still stops it
  } else bloodWant = 0;
  text('#error-text', s.error || ''); text('#error-t', s.errorTitle || 'It would not start');
  hear(s, calm()); place(); follow(first);
}
function row(name, value, off = false) { const b = $(`#options [data-do="${name}"]`); b.disabled = off; part(b).setValue(value); }
function chips() {
  const box = $('#memory-chips');
  for (const mb of [0, 3072, 4096, 6144, 8192]) {
    const b = box.appendChild(document.createElement('button')); b.dataset.mb = mb; b.dataset.label = mb ? `${GB(mb)}` : 'Automatic'; b.disabled = mb > state.ram.total - 2048;
    b.setAttribute('aria-label', mb ? `${GB(mb)} gigabytes` : 'Automatic');
    const p = new PixelButton(b, { kind: 'box', w: mb ? 23 : 71, h: 24, onPress: ring }); partOf.set(b, p); parts.get('memory').splice(-1, 0, p);
    b.addEventListener('click', async () => { const r = await send('memory', mb); if (r.state) take(r.state); });
  }
}

// ---- which screen ---------------------------------------------------------------------------------------------------
// The launcher program decides the big steps (its phase); memory and options are only the page's own.
let asked = '', leaving = false;
function follow(first) {
  const p = state.phase;
  if (p === 'playing') return finish();
  const base = p === 'idle' ? (state.installed && !state.update ? 'home' : 'setup') : p;
  if (base === asked && !first) return;
  asked = base; if (base === 'home' || base === 'setup') back = base;
  show(base, first ? 'wake' : base === 'launching' ? 'swallow' : 'blink');
}
const main = { home: '#play', setup: '#setup-go', memory: '#memory-chips [aria-pressed=true]', options: '#options .rows button', signin: '#signin-go', error: '#error-go', launching: '#launching-stop' };
let next = null;
async function show(name, how = 'blink') {
  if (turning) { next = [name, how]; return; }
  if (name === screen) return;
  turning = true;
  const gone = parts.get(screen) || [], from = screen; turn(from, name);
  $('.screen.live')?.classList.remove('live');
  gone.forEach((p) => p.appear(0));
  if (from === 'launching' && how === 'blink') how = 'swallow';
  const soft = calm(); if (soft && how === 'swallow') how = 'blink';
  if (veil && how !== 'wake') {
    if (how === 'swallow') { feel.dive = 1; await play(560, (k) => cover('swallow', k * k * (0.4 + 0.6 * k), scene.v.eyeX + scene.v.gx * scene.v.eyeR * 0.45, scene.v.eyeY + scene.v.gy * scene.v.eyeR * 0.3)); }
    else if (soft) await play(200, (k) => cover('dissolve', k));
    else await play(210, (k) => cover('blink', k * k * (3 - 2 * k)));
  } else await wait(how === 'wake' ? 0 : 180);
  $('.screen.on')?.classList.remove('on');
  page.clear(); gone.forEach((p) => p.forget?.()); screen = name; $('#' + name).classList.add('on', 'live'); feel.dive = 0; settle(how === 'wake'); hint('');
  const here = parts.get(name); place();
  here.forEach((p, i) => setTimeout(() => { if (screen === name) p.appear(1); }, (how === 'wake' ? 420 : how === 'swallow' ? 420 : 150) + i * (here.length > 7 ? 30 : 55)));
  $(main[name])?.focus({ preventScroll: true });
  if (veil && how !== 'wake') {
    if (how === 'swallow') await play(760, (k) => cover('uncover', 1 - (1 - k) ** 2.2, scene.v.eyeX, scene.v.eyeY));
    else if (soft) await play(300, (k) => cover('dissolve', 1 - k));
    else { await wait(40); await play(300, (k) => cover('blink', (1 - k) ** 2 * (1 + 2 * k))); }
    veil.hide(); scene.see();
  }
  turning = false;
  if (next) { const n = next; next = null; show(...n); }
}
async function finish() {
  if (leaving) return; leaving = true; hush(state.goesOn ? 0.35 : undefined);
  if (state.goesOn) { await wait(400); await send('quit'); window.close(); return; } // the game's window stands in front of this one and shows the same
  feel.flood = 1; parts.get(screen)?.forEach((p) => p.appear(0)); await wait(900);
  if (veil) await Promise.race([play(420, (k) => cover('dissolve', k)), wait(1000)]); // behind the game's window nothing is drawn any more
  await send('quit'); window.close(); // a browser that serves as our window stays open when the launcher ends
}
const cover = (kind, k, x, y) => scene.see(veil.show(kind, k, clock, x, y));
// play runs one animation: step gets a number that goes from 0 to 1.
function play(ms, step) {
  return new Promise((done) => { running = { t: 0, ms, step, done }; });
}
let running = null;

// ---- the eye --------------------------------------------------------------------------------------------------------
const feel = { flinch: 0, memory: 0.5, progress: 0, dive: 0, flood: 0, eager: 0, heart: 0, beat: 0, blink: 1, blinkAt: 3, lookAt: 0, gx: 0, gy: 0, wx: 0, wy: 0, woke: 0 };
let clock = 0;
const land = { y: 143, gap: 40 };
function settle(first) {
  const v = scene.v, w = VIEWS[screen];
  v.eyeX = grid.w * w.x; v.eyeY = grid.h * w.y; v.eyeR = grid.w * w.r; v.throat = w.throat || 0; v.wordInk = w.word ? (first ? 0 : 1) : 0; v.calmX = Math.min(grid.w * 0.47, 200);
  v.wordX = 0; v.wordY = w.fed ? Math.round(land.y - land.gap - 94) : grid.short ? -4 : -2; v.drip = w.fed ? 1 : 0.4;
  v.calm = w.throat ? 0.85 : 1; if (first) { v.open = 0; v.level = 0; }
  if (w.throat) { v.travel = 0; v.end = 0; }
}
function beatOf(p) { return Math.exp(-(((p - 0.10) / 0.055) ** 2)) + 0.62 * Math.exp(-(((p - 0.33) / 0.07) ** 2)); }
function live(dt) {
  const v = scene.v, w = VIEWS[screen], quiet = calm(), ease = (k) => 1 - Math.exp(-dt * k);
  feel.woke += dt;
  const eager = partOf.get($('#play')).wantHover && screen === 'home' ? 1 : partOf.get($('#setup-go')).wantHover && screen === 'setup' ? 1 : 0;
  feel.eager += (eager - feel.eager) * ease(5);
  feel.heart = (feel.heart + dt * (0.95 + 0.75 * feel.eager + (w.throat ? 0.6 + feel.progress : 0) + (w.up ? 0.5 : 0))) % 1;
  feel.beat = quiet ? 0 : beatOf(feel.heart); v.beat = feel.beat * (0.55 + 0.45 * feel.eager);
  // where it looks: at the pointer, and around on its own when nobody moves it
  const idle = performance.now() - mouse.at > 6000 || !mouse.seen;
  if (idle && clock > feel.lookAt) { feel.lookAt = clock + 1.2 + Math.random() * 3; feel.wx = (Math.random() - 0.62) * 1.5; feel.wy = (Math.random() - 0.4) * 0.9; }
  let gx = idle ? feel.wx : clamp((mouse.x - v.eyeX) / (grid.w * 0.42), -1, 1), gy = idle ? feel.wy : clamp((mouse.y - v.eyeY) / (grid.h * 0.5), -1, 1);
  if (w.up) { gx = 0.15 + 0.1 * Math.sin(clock * 9) * (Math.sin(clock * 0.9) > 0.6 ? 1 : 0); gy = -1.15; }
  if (quiet) { gx = -0.3; gy = 0.1; }
  feel.gx += (gx - feel.gx) * ease(idle ? 16 : 11); feel.gy += (gy - feel.gy) * ease(idle ? 16 : 11);
  v.gx = feel.gx + 0.012 * Math.sin(clock * 7.3); v.gy = feel.gy + 0.012 * Math.sin(clock * 5.9);
  // lids: how far this screen opens them, now and then a blink, a flinch when poked
  if (clock > feel.blinkAt) { feel.blink = 0; feel.blinkAt = clock + (Math.random() < 0.18 ? 0.35 : 3.5 + Math.random() * 5); }
  feel.blink = Math.min(1, feel.blink + dt / 0.26); feel.flinch = Math.max(0, feel.flinch - dt / 0.5);
  const lid = quiet ? 1 : Math.abs(feel.blink * 2 - 1), pinch = 1 - 0.55 * smooth(0, 1, feel.flinch) * (1 - feel.flinch * 0.3);
  let open = w.open; if (screen === 'working') open = 0.05 + 0.95 * feel.progress; if (screen === 'setup') open = 0.10 + 0.05 * Math.sin(clock * 1.1) + 0.42 * feel.eager;
  v.open += ((open > 0.2 ? open * smooth(0, 0.8, lid) : open) * pinch * smooth(0.25, 1.1, feel.woke) - v.open) * ease(lid < 1 ? 38 : screen === 'working' ? 3 : 9);
  let pupil = w.pupil + 0.03 * Math.sin(clock * 0.9) + 0.42 * feel.eager; if (screen === 'memory') pupil = 0.04 + 0.86 * feel.memory;
  v.pupil += ((feel.dive ? 1.15 : pupil * (1 - 0.8 * feel.flinch)) - v.pupil) * ease(feel.dive ? 9 : feel.flinch > 0.3 ? 14 : 4.5);
  v.rage += (w.rage - v.rage) * ease(3); if (feel.dive) v.eyeR *= 1 + dt * 0.55;
  v.lx += (mouse.x - v.lx) * ease(18); v.ly += (mouse.y - v.ly) * ease(18); v.lamp += ((mouse.seen ? 1 : 0) - v.lamp) * ease(5);
  glow.moved = glow.x !== v.lx || glow.y !== v.ly || glow.lamp !== v.lamp; glow.x = v.lx; glow.y = v.ly; glow.lamp = v.lamp; v.band = glow.band = quiet || !veil ? -1e4 : (clock * 60) % 900 - 120 + v.wordY * 0.8;
  // letters: they condense at the start; blood rises in FLESH when Play is touched, or with the loading; it drips from
  // CRAFT onto the big button, or into the vein while the game loads
  if (w.word) v.wordInk = Math.min(1, v.wordInk + (feel.woke > 0.35 ? dt / 0.9 : 0));
  const under = partOf.get($({ home: '#play', setup: '#setup-go', launching: '#launching-vein' }[screen] || '#play'));
  if (w.word && under.oy !== undefined) { v.land = under.oy + (w.throat ? 4 : 2) - v.wordY - 93; if (veil && !quiet && v.wordInk > 0.9) for (const x of landings(v, clock, dt)) under.hit(x); }
  blood += (bloodWant - blood) * ease(3); v.wordBlood += ((w.throat ? feel.progress : 0.62 * feel.eager) - v.wordBlood) * ease(w.throat ? 2.5 : 4);
  v.level += (1 - v.level) * ease(4);
  // the throat: faster and brighter the further the game has loaded
  if (w.throat) { v.travel += dt * (quiet ? 0.1 : 0.55 + 0.9 * feel.progress + 0.35 * feel.beat + 5 * feel.flood); v.end += ((feel.flood ? 3.2 : 0.06 + 0.62 * feel.progress) - v.end) * ease(feel.flood ? 2.6 : 1.6); }
}

// ---- drawing --------------------------------------------------------------------------------------------------------
let before = performance.now(), drawn = 0, half = false, seen = -30, spent = 0;
function frame(now) {
  requestAnimationFrame(frame);
  const real = (now - before) / 1000; before = now;
  if (document.hidden) return;
  tune(real);
  if (half && now - drawn < 28) return;
  const dt = Math.min((now - drawn) / 1000, 0.05); drawn = now; clock += dt;
  if (running) { const r = running; r.t += dt * 1000; const k = Math.min(1, r.t / r.ms); r.step(k); if (k >= 1) { running = null; r.done(); } }
  if (screen) { for (const p of parts.get(screen)) p.draw(clock, dt, feel.beat); live(dt); scene.draw(clock, dt); }
}
// tune keeps weak computers smooth. If thirty frames in a row were slow on average, the flesh's relief is refreshed less
// often; if that was not enough, it settles for a steady 30 pictures a second.
function tune(real) {
  if (real > 0.25 || half) return;
  if (++seen > 0) spent += real;
  if (seen < 30) return;
  if (spent / seen > 0.021) { if (scene.every < 4) scene.every = 4; else half = true; }
  seen = 0; spent = 0;
}
// place puts the parts of this screen where the page's layout has them now. A longer text or a button that appears moves
// its neighbours, so this runs after every update.
function place() {
  const here = parts.get(screen) || []; let moved = false;
  for (const p of here) if (p.place?.()) moved = true;
  if (moved) for (const p of here) { p.dirty = true; p.idle = 0; }
}
function resize() {
  measureGrid();
  const rows = Math.floor(innerHeight / grid.c), foot = grid.short ? 18 : 22; land.gap = Math.round(clamp((rows - 172) * 0.55, 24, 44)); land.y = Math.round((rows - foot - 140 - land.gap) / 2) + 80 + land.gap;
  document.documentElement.style.setProperty('--land', land.y);
  for (const f of $$('.foot')) { const [a, b] = [...f.children].map((e) => partOf.get(e)); a.within(Math.floor(innerWidth / grid.c) - 28 - (b ? 68 : 0)); }
  for (const b of $$('#options .rows button')) { part(b).tall = grid.short ? 15 : 16; part(b).fit(); }
  page.size(grid.w, grid.h); scene.page = page; scene.pageW = Math.min(grid.w, 200);
  for (const k of [scene, veil]) if (k) { k.canvas.style.width = grid.w * grid.c + 'px'; k.canvas.style.height = grid.h * grid.c + 'px'; k.resize(grid.w, grid.h); }
  if (screen) { const ink = scene.v.wordInk; settle(); scene.v.wordInk = ink; place(); parts.get(screen).forEach((p) => { p.dirty = true; p.idle = 0; }); }
}

// ---- input ----------------------------------------------------------------------------------------------------------
let copied = 0;
async function act(name) {
  const r = await send(name, name === 'motion' ? (calm() ? 'full' : 'calm') : ''), b = part('#error-copy');
  if (name === 'copy' && !r.error) { copied = performance.now() + 2500; b.set('Copied'); setTimeout(() => b.set('Copy details'), 2500); }
  if (r.state) take(r.state);
  else if (screen === 'options') hint(name === 'copy' ? 'Copying did not work.' : 'That did not work. Details copies the reason.');
}
const hint = (v) => text('#options-hint', v);
function goBack() {
  if (state?.phase === 'launching') { if (state.canStop) act('stop'); } // also while the screen is still changing
  else if (screen === 'memory' || screen === 'options') show(back);
  else if (screen === 'signin' || screen === 'error') act('back');
}
addEventListener('click', (e) => {
  const b = e.target.closest('button'); if (!b || b.disabled || !b.closest('.live')) return;
  if (b.id === 'setup-go') act(state.kit ? 'install' : 'choose');
  else if (b.id === 'setup-choose' && state.update) act('later');
  else if (b.dataset.do) act(b.dataset.do);
  else if (b.dataset.go) show(b.dataset.go);
  else if ('back' in b.dataset) goBack();
});
addEventListener('pointermove', (e) => { mouse.x = e.clientX / grid.c; mouse.y = e.clientY / grid.c; mouse.seen = true; mouse.at = performance.now(); });
document.documentElement.addEventListener('pointerleave', () => { mouse.seen = false; });
addEventListener('pointerdown', (e) => {
  if (e.target.closest('button') || !screen) return;
  const x = e.clientX / grid.c, y = e.clientY / grid.c, v = scene.v; scene.shock(x, y, 0.6);
  if (!v.throat && Math.hypot((x - v.eyeX) / v.eyeR, (y - v.eyeY) / (v.eyeR * 0.5)) < 1) { feel.flinch = 1; feel.blink = 0; }
});
for (const b of $$('#options .rows button')) { b.addEventListener('pointerenter', () => hint(b.dataset.hint)); b.addEventListener('focus', () => { if (screen === 'options') hint(b.dataset.hint); }); }
addEventListener('keydown', (e) => {
  if (e.key === 'Escape') return goBack();
  const step = { ArrowDown: 1, ArrowRight: 1, ArrowUp: -1, ArrowLeft: -1 }[e.key]; if (!step) return;
  const all = $$('.live button').filter((b) => !b.disabled && b.offsetParent), i = all.indexOf(document.activeElement);
  e.preventDefault(); all[(i + step + all.length) % all.length]?.focus();
});
addEventListener('resize', resize);

// ---- start ----------------------------------------------------------------------------------------------------------
async function start() {
  measureGrid();
  build();
  try {
    scene = new Scene($('#scene')); veil = new Veil($('#veil'));
    const im = new Image(); im.src = 'word.png'; await im.decode(); scene.setWord(im); 
    $('#scene').addEventListener('webglcontextlost', () => location.reload());
  } catch (e) { console.warn('no WebGL, using the plain look:', e.message); veil = null; const c = $('#scene'), n = c.cloneNode(); c.replaceWith(n); scene = new Plain(n); await scene.load('word.png'); }
  resize(); requestAnimationFrame(frame); poll();
  setTimeout(() => { scene.pass?.('throat'); scene.pass?.('reliefThroat'); }, 2500); // compiled ahead of time, so Play never stutters
}
start();
