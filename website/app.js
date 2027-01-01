// The site: one page with four screens on the grid of square cells that the launcher draws on too (art/). The address says
// which screen is open: nothing for the home screen, #mac-3 for the third step on a Mac, #guide-mac, #changelog, #credits.

import { config } from './config.js';
import { systems, credits } from './guide.js';
import { changelog } from './changelog.js';
import { Picture } from './picture.js';
import { Scene, landings } from './art/scene.js';
import { Veil } from './art/veil.js';
import { Plain } from './art/plain.js';
import { grid, page, glow, INK, TYPE, measureGrid, smooth, PixelText, PixelButton } from './art/pixel.js';

const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
const still = matchMedia('(prefers-reduced-motion: reduce)'), calm = () => still.matches;
const wait = (ms) => new Promise((r) => setTimeout(r, ms));
const clamp = (v, a = 0, b = 1) => Math.min(Math.max(v, a), b);

// ---- the visitor's computer -----------------------------------------------------------------------------------------
const ua = navigator.userAgent, phone = /Android|iPhone|iPad|iPod|Mobile/i.test(ua) || /Macintosh/.test(ua) && navigator.maxTouchPoints > 1;
let system = /Mac/i.test(ua) ? 'mac' : /Linux|X11|CrOS/i.test(ua) && !/Android/i.test(ua) ? 'linux' : 'windows';
const megabytes = (s) => `${Math.round(config.downloads[s].bytes / 1e6)} MB`;
const filled = (text, s) => text.replaceAll('{size}', megabytes(s));

// ---- where the eye is and how it feels on every screen. x, y and size are fractions of the window -------------------
const WIDE = {
  home: { x: 0.715, y: 0.46, r: 0.31, open: 1, pupil: 0.32, word: 1, rage: 0.35 },
  steps: { x: 0.735, y: 0.25, r: 0.21, open: 0.95, pupil: 0.3, rage: 0.3 },
  guide: { x: 0.735, y: 0.30, r: 0.24, open: 0.9, pupil: 0.35, rage: 0.3, scrolls: 1 },
  credits: { x: 0.735, y: 0.46, r: 0.31, open: 0.6, pupil: 0.45, rage: 0.25 },
  changelog: { x: 0.735, y: 0.30, r: 0.24, open: 0.8, pupil: 0.4, rage: 0.3, scrolls: 1 },
};
const TALL = {
  home: { x: 0.5, y: 0.21, r: 0.47, open: 1, pupil: 0.32, word: 1, rage: 0.35 },
  steps: { x: 0.5, y: 50, r: 0.36, open: 0.95, pupil: 0.3, rage: 0.3, scrolls: 1 },
  guide: { x: 0.5, y: 58, r: 0.44, open: 0.9, pupil: 0.35, rage: 0.3, scrolls: 1 },
  credits: { x: 0.5, y: 58, r: 0.44, open: 0.6, pupil: 0.45, rage: 0.25, scrolls: 1 },
  changelog: { x: 0.5, y: 58, r: 0.44, open: 0.8, pupil: 0.4, rage: 0.3, scrolls: 1 },
};
let tall = false;
const view = () => (tall ? TALL : WIDE)[screen];

// ---- parts ----------------------------------------------------------------------------------------------------------
let scene = null, veil = null, screen = null, turning = false, step = 1;
const parts = new Map(), partOf = new Map(), mouse = { x: 0, y: 0, seen: false, at: 0 };

function make(el) {
  const { px: kind, ink, wide = 179, rows } = el.dataset; let p;
  if ('picture' in el.dataset) p = new Picture(el);
  else if (TYPE[kind]) p = new PixelText(el, { type: kind, ink, wide: +wide, rows: +rows });
  else p = new PixelButton(el, { kind, type: kind === 'slab' ? 'play' : 'text', w: { slab: 191, row: 179 }[kind], h: { slab: 34, row: 17 }[kind], onPress: ring });
  if (el.dataset.value) p.setValue(el.dataset.value);
  partOf.set(el, p); return p;
}
const part = (id) => partOf.get($(id)), text = (id, v) => part(id).set(v);
function gather(name) { parts.set(name, $$('[data-px], [data-picture]', $('#' + name)).map((el) => partOf.get(el) || make(el))); }
function ring(x, y, kind) { scene.shock(x / grid.c, y / grid.c, kind === 'slab' ? 1 : 0.55); feel.flinch = kind === 'slab' ? 0.5 : 1; }
const add = (to, tag, set = {}, words = '') => { const e = to.appendChild(document.createElement(tag)); for (const [k, v] of Object.entries(set)) e.setAttribute(k, v); e.textContent = words; return e; };

function build() {
  for (const [id, s] of Object.entries(systems)) add($('#systems'), 'button', { 'data-px': 'box', 'data-system': id }, s.name);
  if (phone) {
    $('#get').textContent = 'COPY LINK'; $('#get').setAttribute('role', 'button'); $('#systems').hidden = true;
    $('#which').dataset.rows = 2; $('#need').textContent = 'You also need a Microsoft account that has Minecraft: Java Edition.';
  }
  const c = $('#credits');
  add(c, 'h1', { 'data-px': 'title', id: 'credits-title' }, 'Credits');
  for (const [title, words, links] of credits) {
    const box = add(c, 'section', { class: 'part' });
    add(box, 'h2', { 'data-px': 'title' }, title); add(box, 'p', { 'data-px': 'text' }, words);
    const rows = links.length && add(box, 'div', { class: 'rows' });
    for (const [label, value, url] of links) add(rows, 'a', { 'data-px': 'row', 'data-value': value, href: url, target: '_blank', rel: 'noopener' }, label);
  }
  add(add(c, 'div', { class: 'pair' }), 'a', { 'data-px': 'box', href: '#' }, '\u2190 Back');
  const l = $('#changelog');
  add(l, 'h1', { 'data-px': 'title', id: 'changelog-title' }, 'Changelog');
  for (const { version, date, about, groups } of changelog) {
    const box = add(l, 'section', { class: 'part' });
    add(box, 'h2', { 'data-px': 'title' }, version); add(box, 'p', { 'data-px': 'small', 'data-ink': 'dim' }, date); add(box, 'p', { 'data-px': 'text' }, about);
    for (const [group, changes, intro] of groups) {
      add(box, 'h3', { 'data-px': 'small', 'data-ink': 'dim', class: 'group' }, group.toUpperCase());
      if (intro) add(box, 'p', { 'data-px': 'text', class: 'change' }, intro);
      for (const [name, words] of changes) {
        if (!words) { add(box, 'p', { 'data-px': 'small', class: 'change' }, name); continue; }
        add(box, 'p', { 'data-px': 'text', class: 'change' }, name); add(box, 'p', { 'data-px': 'small', 'data-ink': 'dim' }, words);
      }
    }
  }
  add(add(l, 'div', { class: 'pair' }), 'a', { 'data-px': 'box', href: '#' }, '\u2190 Back');
  for (const name of ['home', 'steps', 'credits', 'changelog']) gather(name);
}

// the guide has every step of one system on one page, for reading or for keeping open next to the installation
let guided = null;
function writeGuide(s) {
  if (guided === s) return; guided = s;
  const g = $('#guide'), { name, needs, steps, help } = systems[s];
  (parts.get('guide') || []).forEach((p) => { p.wipe(); p.forget(); partOf.delete(p.host); }); g.textContent = '';
  add(g, 'h1', { 'data-px': 'title', id: 'guide-title' }, `FleshCraft on ${name === 'Mac' ? 'a Mac' : name}`);
  add(g, 'p', { 'data-px': 'text' }, `You need ${needs}`);
  add(g, 'p', { 'data-px': 'text', style: 'margin-top: calc(var(--c) * 4)' }, 'You also need a Microsoft account that has Minecraft: Java Edition.');
  const pick = add(g, 'div', { class: 'pair', role: 'group', 'aria-label': 'Your computer' });
  for (const [id, o] of Object.entries(systems)) add(pick, 'a', { 'data-px': 'box', href: `#guide-${id}`, ...(id === s && { 'aria-current': 'page' }) }, o.name);
  if (!phone) add(add(g, 'div', { class: 'pair tight' }), 'a', { 'data-px': 'box', href: config.downloads[s].url }, `Download for ${name}, ${megabytes(s)}`);
  steps.forEach((t, i) => {
    const box = add(g, 'section', { class: 'part step' });
    add(box, 'h2', { 'data-px': 'title' }, `${i + 1}. ${t.title}`); add(box, 'p', { 'data-px': 'text' }, filled(t.text, s)); add(box, 'div', { 'data-picture': i });
  });
  const h = add(g, 'section', { class: 'part' });
  add(h, 'h2', { 'data-px': 'title' }, 'If it goes wrong');
  help.forEach(([q, a]) => { add(h, 'p', { 'data-px': 'text', style: 'margin-top: calc(var(--c) * 11)' }, q); add(h, 'p', { 'data-px': 'small', 'data-ink': 'dim' }, a); });
  const f = add(g, 'section', { class: 'part' }), d = config.downloads[s];
  add(f, 'h2', { 'data-px': 'title' }, 'The file'); add(f, 'p', { 'data-px': 'text' }, `${d.file}, version ${config.version}, ${d.bytes.toLocaleString('en')} bytes. Its SHA-256 checksum is`);
  add(f, 'p', { 'data-px': 'small', 'data-ink': 'dim' }, d.sha256);
  const last = add(g, 'div', { class: 'pair' });
  add(last, 'a', { 'data-px': 'box', href: '#' }, '\u2190 Back'); add(last, 'button', { 'data-px': 'box', 'data-copy': d.sha256 }, 'Copy checksum');
  gather('guide');
  $$('[data-picture]', g).forEach((e) => partOf.get(e).set({ ...steps[+e.dataset.picture].picture, parts: steps[+e.dataset.picture].picture.parts.map((q) => q.map((v) => (typeof v === 'string' ? filled(v, s) : v))) }, s));
  $$('.pair [aria-current]', g).forEach((e) => { partOf.get(e).wantSel = 1; });
}

function choose(s) {
  system = s; const { name } = systems[s], d = config.downloads[s];
  if (!phone) { $('#get').href = d.url; part('#get').real.textContent = `Download FleshCraft for ${name}`; }
  text('#which', phone ? 'FleshCraft is played on a computer. Copy this link and open it there.' : `Version ${config.version}, ${megabytes(s)}`);
  for (const b of $$('#systems button')) partOf.get(b).select(b.dataset.system === s);
  $('#to-guide').href = `#guide-${s}`;
}
function takeStep(s, n) {
  const { name, steps } = systems[s], t = steps[n - 1]; step = n; choose(s);
  text('#step-count', `${name}, step ${n} of ${steps.length}`); text('#step-title', t.title); text('#step-text', filled(t.text, s));
  const key = `${s}-${n}`, pic = part('#step-picture');
  if (pic.key !== key) { pic.key = key; pic.set({ ...t.picture, parts: t.picture.parts.map((p) => p.map((v) => (typeof v === 'string' ? filled(v, s) : v))) }, s); }
  part('#next').set(n === steps.length ? 'DONE' : 'NEXT');
  $('#again').hidden = n > 1; $('#again').href = config.downloads[s].url; $('#all').hidden = n === 1; $('#all').href = `#guide-${s}`;
  place();
}

// ---- which screen ---------------------------------------------------------------------------------------------------
function read() {
  const [, s, n] = location.hash.match(/^#(windows|mac|linux)-(\d+)$/) || [], [, g] = location.hash.match(/^#guide-(windows|mac|linux)$/) || [];
  if (s) return { name: 'steps', s, n: clamp(+n, 1, systems[s].steps.length) };
  return g ? { name: 'guide', s: g } : { name: ['#credits', '#changelog'].includes(location.hash) ? location.hash.slice(1) : 'home' };
}
// go opens an address without a real navigation, so a download that has just been started is not called off.
function go(hash) { history.pushState(null, '', hash === '#' ? location.pathname + location.search : hash); route(); }
let next = null;
async function route(how = 'blink') {
  const to = read(), prepare = () => { if (to.name === 'steps') takeStep(to.s, to.n); else if (to.name === 'guide') { choose(to.s); writeGuide(to.s); } };
  document.title = to.name === 'steps' ? `FleshCraft: install on ${systems[to.s].name}` : to.name === 'guide' ? `FleshCraft: ${systems[to.s].name} guide` : to.name === 'credits' ? 'FleshCraft: credits' : to.name === 'changelog' ? 'FleshCraft: changelog' : 'FleshCraft';
  if (turning) { next = how; return; }
  if (to.name === screen && (to.name !== 'guide' || to.s === guided)) return prepare(); // from step to step only the words and the picture change
  turning = true;
  const gone = parts.get(screen) || []; $('.screen.live')?.classList.remove('live'); gone.forEach((p) => p.appear(0));
  if (veil && how !== 'wake') { if (calm()) await run(200, (k) => cover('dissolve', k)); else await run(210, (k) => cover('blink', k * k * (3 - 2 * k))); } else await wait(how === 'wake' ? 0 : 180);
  $('.screen.on')?.classList.remove('on'); page.clear(); gone.forEach((p) => p.forget());
  screen = to.name; $('#' + screen).classList.add('on', 'live'); prepare(); scrollTo(0, 0); settle(how === 'wake'); place();
  parts.get(screen).forEach((p, i) => { const mine = screen; setTimeout(() => { if (screen === mine) p.appear(1); }, (how === 'wake' ? 420 : 150) + Math.min(i, 8) * 55); });
  if (how !== 'wake') $({ home: '#get', steps: '#next', guide: '#guide a', credits: '#credits .pair a', changelog: '#changelog .pair a' }[screen])?.focus({ preventScroll: true });
  if (veil && how !== 'wake') {
    if (calm()) await run(300, (k) => cover('dissolve', 1 - k)); else { await wait(40); await run(300, (k) => cover('blink', (1 - k) ** 2 * (1 + 2 * k))); }
    veil.hide(); scene.see();
  }
  turning = false;
  if (next) { const h = next; next = null; route(h); }
}
const cover = (kind, k) => scene.see(veil.show(kind, k, clock));
let running = null;
const run = (ms, step) => new Promise((done) => { running = { t: 0, ms, step, done }; }); // step gets a number that goes from 0 to 1

// ---- the eye --------------------------------------------------------------------------------------------------------
const feel = { flinch: 0, eager: 0, heart: 0, beat: 0, blink: 1, blinkAt: 3, lookAt: 0, gx: 0, gy: 0, wx: 0, wy: 0, woke: 0 };
let clock = 0;
const land = { y: 130, gap: 24 };
const scrolled = () => Math.round(scrollY / grid.c);
function aim() { const v = scene.v, w = view(); v.eyeY = (w.y < 1 ? grid.h * w.y : w.y) - (w.scrolls ? scrolled() : 0); v.wordY = land.y - land.gap - 94 - scrolled(); }
function settle(first) {
  const v = scene.v, w = view();
  v.eyeX = Math.round(grid.w * w.x); v.eyeR = grid.w * w.r; v.wordInk = w.word ? (first ? 0 : 1) : 0; v.wordX = tall ? grid.side : 0; v.drip = 1;
  v.calm = tall ? 0 : 1; v.calmX = Math.min(grid.w * 0.47, 200); if (first) { v.open = 0; v.level = 0; }
  aim();
}
const beatOf = (p) => Math.exp(-(((p - 0.10) / 0.055) ** 2)) + 0.62 * Math.exp(-(((p - 0.33) / 0.07) ** 2));
function live(dt) {
  const v = scene.v, w = view(), quiet = calm(), ease = (k) => 1 - Math.exp(-dt * k); aim();
  feel.woke += dt;
  const main = part(screen === 'home' ? '#get' : '#next'), eager = (screen === 'home' || screen === 'steps') && main.wantHover ? 1 : 0;
  feel.eager += (eager - feel.eager) * ease(5); feel.heart = (feel.heart + dt * (0.95 + 0.75 * feel.eager)) % 1;
  feel.beat = quiet ? 0 : beatOf(feel.heart); v.beat = feel.beat * (0.55 + 0.45 * feel.eager);
  // where it looks: at the pointer. When nobody moves it, at the place to press in the picture, or around on its own
  const idle = performance.now() - mouse.at > (screen === 'steps' ? 2500 : 6000) || !mouse.seen, spot = screen === 'steps' && part('#step-picture').spot();
  if (idle && clock > feel.lookAt) { feel.lookAt = clock + 1.2 + Math.random() * 3; feel.wx = (Math.random() - (tall ? 0.5 : 0.62)) * 1.5; feel.wy = (Math.random() - 0.4) * 0.9; }
  const at = idle ? spot : [mouse.x, mouse.y]; let gx = feel.wx, gy = feel.wy;
  if (at) { gx = clamp((at[0] - v.eyeX) / (grid.w * (tall ? 0.6 : 0.42)), -1, 1); gy = clamp((at[1] - v.eyeY) / (grid.h * 0.5), -1, 1); }
  if (quiet) { gx = tall ? 0 : -0.3; gy = 0.1; }
  feel.gx += (gx - feel.gx) * ease(idle ? 16 : 11); feel.gy += (gy - feel.gy) * ease(idle ? 16 : 11);
  v.gx = feel.gx + (quiet ? 0 : 0.012 * Math.sin(clock * 7.3)); v.gy = feel.gy + (quiet ? 0 : 0.012 * Math.sin(clock * 5.9));
  // lids: how far this screen opens them, now and then a blink, a flinch when poked
  if (clock > feel.blinkAt) { feel.blink = 0; feel.blinkAt = clock + (Math.random() < 0.18 ? 0.35 : 3.5 + Math.random() * 5); }
  feel.blink = Math.min(1, feel.blink + dt / 0.26); feel.flinch = Math.max(0, feel.flinch - dt / 0.5);
  const lid = quiet ? 1 : Math.abs(feel.blink * 2 - 1), pinch = 1 - 0.55 * smooth(0, 1, feel.flinch) * (1 - feel.flinch * 0.3);
  v.open += (w.open * smooth(0, 0.8, lid) * pinch * smooth(0.25, 1.1, feel.woke) - v.open) * ease(lid < 1 ? 38 : 9);
  v.pupil += ((w.pupil + (quiet ? 0 : 0.03 * Math.sin(clock * 0.9)) + 0.42 * feel.eager) * (1 - 0.8 * feel.flinch) - v.pupil) * ease(feel.flinch > 0.3 ? 14 : 4.5);
  v.rage += (w.rage - v.rage) * ease(3);
  v.lx += (mouse.x - v.lx) * ease(18); v.ly += (mouse.y - v.ly) * ease(18); v.lamp += ((mouse.seen ? 1 : 0) - v.lamp) * ease(5);
  glow.moved = glow.x !== v.lx || glow.y !== v.ly || glow.lamp !== v.lamp; glow.x = v.lx; glow.y = v.ly; glow.lamp = v.lamp; v.band = glow.band = quiet || !veil ? -1e4 : (clock * 60) % 900 - 120 + v.wordY * 0.8;
  // letters: they condense at the start, blood rises in FLESH when the big button is touched, and drips from CRAFT onto it
  if (w.word) {
    v.wordInk = Math.min(1, v.wordInk + (feel.woke > 0.35 ? dt / 0.9 : 0)); const under = part('#get');
    if (under.oy !== undefined) { v.land = under.oy + 2 - v.wordY - 93; if (veil && !quiet && v.wordInk > 0.9) for (const x of landings(v, clock, dt)) under.hit(x); }
  }
  v.wordBlood += (0.62 * feel.eager - v.wordBlood) * ease(4); v.level += (1 - v.level) * ease(4);
}

// ---- drawing --------------------------------------------------------------------------------------------------------
let before = performance.now(), drawn = 0, half = false, seen = -30, spent = 0, moved = false;
function frame(now) {
  requestAnimationFrame(frame);
  const real = (now - before) / 1000; before = now;
  if (document.hidden) return;
  tune(real);
  if (half && now - drawn < 28) return;
  const dt = Math.min((now - drawn) / 1000, 0.05); drawn = now; clock += dt;
  if (running) { const r = running; r.t += dt * 1000; const k = Math.min(1, r.t / r.ms); r.step(k); if (k >= 1) { running = null; r.done(); } }
  if (!screen) return;
  if (moved) { moved = false; place(); }
  const time = calm() ? 4 : clock; // with reduced motion the flesh and the buttons hold still
  for (const p of parts.get(screen)) if (p.oy < page.h && p.oy + p.h > 0) p.draw(time, dt, feel.beat, calm());
  live(dt); scene.draw(time, dt);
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
// place puts the parts of this screen where the page has them now. It runs after every scroll and every new text.
function place() {
  const here = parts.get(screen) || []; let any = false;
  for (const p of here) if (p.place()) any = true;
  if (any) for (const p of here) { p.dirty = true; p.idle = 0; }
}
const full = add(document.body, 'div', { style: 'position:fixed;top:0;width:1px;height:100vh;height:100lvh;visibility:hidden' });
let wide = 0, high = 0;
function resize() {
  if (phone && innerWidth === wide && Math.abs(innerHeight - high) < 160) return; // the browser's own bars came or went
  wide = innerWidth; high = innerHeight;
  tall = innerWidth < innerHeight * 1.05; document.documentElement.classList.toggle('tall', tall);
  if (tall) measureGrid(207, phone ? 300 : 410); // beside another window, NEXT has to be in view without scrolling
  else measureGrid(412, 212);
  const w = document.documentElement.clientWidth, cols = Math.floor(w / grid.c), rows = Math.floor(innerHeight / grid.c), css = document.documentElement.style;
  grid.w = Math.ceil(w / grid.c); grid.h = Math.ceil(Math.max(innerHeight, full.offsetHeight) / grid.c); grid.side = tall ? Math.max(0, Math.floor((cols - 207) / 2)) : 0;
  land.gap = tall ? 26 : Math.round(clamp((rows - 196) * 0.5, 22, 40)); land.y = tall ? Math.max(rows - (phone ? 202 : 212), 214) : Math.round((rows - 26 - 82 - land.gap) / 2) + 46 + land.gap;
  css.setProperty('--cols', cols); css.setProperty('--rows', tall ? Math.max(rows, land.y + 202) : rows); css.setProperty('--side', grid.side); css.setProperty('--land', land.y);
  part('#need').within(tall ? 179 : 190); $$('.notice').forEach((e) => partOf.get(e).within(tall ? 179 : 170));
  page.size(grid.w, grid.h); scene.page = page; scene.pageW = grid.w;
  for (const k of [scene, veil]) if (k) { k.canvas.style.width = grid.w * grid.c + 'px'; k.canvas.style.height = grid.h * grid.c + 'px'; k.resize(grid.w, grid.h); }
  for (const list of parts.values()) list.forEach((p) => p.forget());
  if (screen) { const ink = scene.v.wordInk; settle(); scene.v.wordInk = ink; place(); parts.get(screen).forEach((p) => { p.dirty = true; p.idle = 0; }); }
}

// ---- input ----------------------------------------------------------------------------------------------------------
async function copy(what, button, usual) {
  let done = true;
  try { await navigator.clipboard.writeText(what); } catch { // no permission, or an old browser
    const t = add(document.body, 'textarea', { style: 'position:fixed;top:0;opacity:0' }); t.value = what; t.select(); done = document.execCommand('copy'); t.remove();
  }
  const p = partOf.get(button), slab = button.id === 'get'; p.set(done ? slab ? 'COPIED' : 'Copied' : slab ? 'NOT COPIED' : 'Not copied'); setTimeout(() => p.set(usual), 2500);
}
addEventListener('click', (e) => {
  const b = e.target.closest('a, button'); if (!b || !b.closest('.live')) { if (b) e.preventDefault(); return; }
  if (e.ctrlKey || e.metaKey || e.shiftKey) return;
  const href = b.getAttribute('href');
  if (b.id === 'get' && phone) { e.preventDefault(); copy(location.href.split('#')[0], b, 'COPY LINK'); }
  else if (b.id === 'get') setTimeout(() => go(`#${system}-1`), 250); // the link itself starts the download
  else if (b.dataset.system) choose(b.dataset.system);
  else if (b.dataset.copy) copy(b.dataset.copy, b, 'Copy checksum');
  else if (b.id === 'next') go(step < systems[system].steps.length ? `#${system}-${step + 1}` : '#');
  else if (b.id === 'step-back') go(step > 1 ? `#${system}-${step - 1}` : '#');
  else if (href?.startsWith('#')) { e.preventDefault(); go(href); }
});
addEventListener('popstate', () => route());
addEventListener('pointermove', (e) => { if (e.pointerType === 'touch') return; mouse.x = e.clientX / grid.c; mouse.y = e.clientY / grid.c; mouse.seen = true; mouse.at = performance.now(); });
document.documentElement.addEventListener('pointerleave', () => { mouse.seen = false; });
addEventListener('pointerdown', (e) => {
  if (!screen) return;
  const x = e.clientX / grid.c, y = e.clientY / grid.c, v = scene.v;
  if (e.pointerType === 'touch') { mouse.x = x; mouse.y = y; mouse.at = performance.now(); mouse.seen = true; setTimeout(() => { mouse.seen = false; }, 1500); }
  if (e.target.closest('a, button')) return;
  if (!calm()) scene.shock(x, y, 0.6);
  if (Math.hypot((x - v.eyeX) / v.eyeR, (y - v.eyeY) / (v.eyeR * 0.5)) < 1) { feel.flinch = 1; feel.blink = 0; }
});
addEventListener('keydown', (e) => { if (e.key === 'Escape' && screen !== 'home') go('#'); });
addEventListener('scroll', () => { moved = true; }, { passive: true });
addEventListener('resize', resize);

// ---- start ----------------------------------------------------------------------------------------------------------
history.scrollRestoration = 'manual';
measureGrid(412, 212); build();
try {
  scene = new Scene($('#scene')); veil = new Veil($('#veil'));
  const im = new Image(); im.src = 'art/word.png'; await im.decode(); scene.setWord(im);
  $('#scene').addEventListener('webglcontextlost', () => location.reload());
} catch (e) { // no WebGL2: the same page on a still, dark background
  veil = null; const c = $('#scene'), n = c.cloneNode(); c.replaceWith(n); scene = new Plain(n); await scene.load('art/word.png');
}
choose(system); resize(); requestAnimationFrame(frame); route('wake');
