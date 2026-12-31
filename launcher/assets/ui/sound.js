// What the launcher sounds like. A low hum lies under everything while the window is open, and the flesh answers to what
// is touched and pressed. tools/make-sounds.py makes the files, each as loud as it is played; here they are only faded,
// and varied a little, so that nothing sounds the same twice in a row.

const files = {
  hum: ['sounds/hum.flac'],
  touch: ['sounds/touch-1.flac', 'sounds/touch-2.flac', 'sounds/touch-3.flac', 'sounds/touch-4.flac', 'sounds/touch-5.flac', 'sounds/touch-6.flac'],
  press: ['sounds/press-1.flac', 'sounds/press-2.flac', 'sounds/press-3.flac'], back: ['sounds/back-1.flac', 'sounds/back-2.flac'],
  on: ['sounds/on.flac'], off: ['sounds/off.flac'], swallow: ['sounds/swallow.flac'], thud: ['sounds/thud.flac'], wake: ['sounds/wake.flac'],
};
const RATE = 48000, ROUND = 30, SPARE = 0.25; // the hum's round in seconds, and how much more of it the file has before and after it
const TOP = -9, RATIO = 12; // the limiter: nothing gets much louder than TOP dB, whatever comes together

let ctx = null, way, bed, lean; // the audio context, there only while Sound is on; everybody's way out; the hum's level, and its swelling
let sounds = null, loading = null; // name -> its versions, decoded
let known = null;               // the switches in Options, as the launcher last told them
let asleep = false, humming = false, over = false; // no hum yet; it is there; no sound at all any more
let round = [];                // the hum's two players
let nap = 0, keyed = -1e9, spot = '', touched = 0, crowd = 0, eager = false;
const last = {};

// ---- what the page calls --------------------------------------------------------------------------------------------
// hear gets the launcher's state each time it comes in. "Start right away" is already starting the game when the window
// opens: then there is no hum, unless the player comes back. It also comes back when the game did not start after all.
export function hear(s, calm) {
  const first = !known, was = known?.sound, busy = s.phase === 'launching' || s.phase === 'playing';
  known = { auto: s.auto, motion: !calm, sound: s.sound };
  if (first) asleep = busy; else if (asleep && !busy) { asleep = false; hum(2.5); }
  if (s.alone && !asleep) { asleep = true; rest(0.9); } // the game's own window comes any moment, and it doesn't hum
  if (over || s.sound === was) return;
  if (s.sound) begin(first ? 2.5 : 1.2, !first); else end(0.12);
}
// turn is told about every change of screen, when it begins.
export function turn(from, to) {
  if (!from) return;
  if (to === 'launching') play('swallow'); else if (to === 'error') play('thud'); else if (from === 'working') play('wake');
}
// hush ends it all: the game is here.
export function hush(seconds = 1.3) { over = true; end(seconds); }

// ---- on and off -----------------------------------------------------------------------------------------------------
async function begin(soft, pressed) {
  let mine;
  try {
    try { mine = new AudioContext({ sampleRate: RATE }); } catch { mine = new AudioContext(); }
    ctx = mine;
    // browsers make everything louder again behind a limiter, by this much; the last step takes that back
    const limiter = new DynamicsCompressorNode(mine, { threshold: TOP, knee: 0, ratio: RATIO, attack: 0.003, release: 0.25 }), level = new GainNode(mine, { gain: 10 ** (0.6 * TOP * (1 - 1 / RATIO) / 20) });
    way = new GainNode(mine); bed = new GainNode(mine, { gain: 0 }); lean = new GainNode(mine); humming = eager = false;
    bed.connect(lean).connect(way).connect(limiter).connect(level).connect(mine.destination);
    if (document.hidden) { way.gain.value = 0; still(); } else awake();
    sounds = await (loading ||= load());
    if (ctx !== mine) return; // switched off again meanwhile
    if (pressed) play('on');
    hum(soft);
  } catch (e) { console.warn('no sound:', e.message); loading = null; mine?.close(); if (ctx === mine) ctx = null; }
}
function end(seconds) {
  const old = ctx; if (!old) return;
  fade(way, 0, seconds); ctx = null; setTimeout(() => old.close(), seconds * 1000 + 80);
}
async function load() {
  const decoder = new OfflineAudioContext(1, 1, RATE);
  const one = async (f) => { const r = await fetch(f); if (!r.ok) throw new Error(f); return decoder.decodeAudioData(await r.arrayBuffer()); };
  return Object.fromEntries(await Promise.all(Object.entries(files).map(async ([name, list]) => [name, await Promise.all(list.map(one))])));
}
// The hum has one channel. A second player half a round further on is added on the left and taken away on the right: that
// gives it some width, and on a single loudspeaker the two cancel out.
function hum(soft) {
  if (!ctx || !sounds || asleep || humming) return;
  humming = true;
  const player = (at) => { const p = new AudioBufferSourceNode(ctx, { buffer: sounds.hum[0], loop: true, loopStart: SPARE, loopEnd: SPARE + ROUND }); p.start(0, SPARE + at); return p; };
  const sides = new ChannelMergerNode(ctx, { numberOfInputs: 2 }), far = player(ROUND / 2), near = player(0); round = [near, far];
  far.connect(new GainNode(ctx, { gain: 0.3 })).connect(sides, 0, 0); far.connect(new GainNode(ctx, { gain: -0.3 })).connect(sides, 0, 1);
  near.connect(bed); sides.connect(bed); fade(bed, 1, soft);
}
function rest(seconds) {
  if (!ctx || !humming) return;
  humming = false; fade(bed, 0, seconds); for (const p of round) p.stop(ctx.currentTime + seconds);
}
// fade goes from where the level is now, slowly near silence and faster near full, as an ear expects it.
function fade({ gain, context }, to, seconds) {
  const now = context.currentTime, from = gain.value, low = Math.min(from, to), high = Math.max(from, to);
  gain.cancelScheduledValues(now); gain.setValueAtTime(from, now);
  for (const k of [0.25, 0.5, 0.75, 1]) gain.linearRampToValueAtTime(low + (high - low) * (to > from ? k : 1 - k) ** 2, now + k * seconds);
}
// still and awake stop the audio context and let it go on. A browser that wants to see a press first makes awake wait for it.
const still = () => ctx?.suspend().catch(() => {}), awake = () => ctx?.resume().catch(() => {});
// A window that cannot be seen is silent, and its audio context stands still.
document.addEventListener('visibilitychange', () => {
  clearTimeout(nap); if (!ctx) return;
  if (document.hidden) { fade(way, 0, 0.25); nap = setTimeout(still, 350); }
  else { awake(); fade(way, 1, 1); }
});
// Closing would cut the hum off with a click, also while it fades already. The page holds on for as long as the audio's own
// thread needs to end it.
addEventListener('pagehide', () => {
  if (way?.context.state !== 'running' || way.gain.value < 0.01) return;
  fade(way, 0, 0.2); for (const until = performance.now() + 240; performance.now() < until;);
});

// ---- the answers ----------------------------------------------------------------------------------------------------
function play(name, db = 0) {
  if (!sounds || ctx?.state !== 'running' || document.hidden) return;
  const list = sounds[name], n = list.length, i = last[name] = n < 2 ? 0 : name in last ? (last[name] + 1 + Math.floor(Math.random() * (n - 1))) % n : Math.floor(Math.random() * n);
  const swing = (v) => (Math.random() * 2 - 1) * v, some = n > 1 ? 1 : 0.4; // the rare ones vary less
  const p = new AudioBufferSourceNode(ctx, { buffer: list[i], playbackRate: 1 + swing(0.05) * some });
  p.connect(new GainNode(ctx, { gain: 10 ** ((db + swing(1.5) * some) / 20) })).connect(way); p.start();
}
// touch: the pointer or the keys come to a button. Whoever sweeps over many hears them get quieter, and never more than
// a dozen in a second.
function touch() {
  const now = performance.now(), gap = now - touched; if (gap < 85) return;
  crowd = Math.max(0, crowd - gap / 350); touched = now; play('touch', -1.5 * Math.min(crowd, 5)); crowd++;
}
const live = (e) => { const b = e.target.closest?.('.live button'); return b && !b.disabled ? b : null; };
const sound = (b) => ('back' in b.dataset || b.dataset.do === 'stop' ? 'back' : b.dataset.do in known ? (known[b.dataset.do] ? 'off' : 'on') : 'press');
// answer plays what a press sounds like. The very first one may have to wake the audio, which must not take too long.
async function answer(b) { const at = performance.now(); if (ctx?.state !== 'running') await awake(); if (performance.now() - at < 300) play(sound(b)); }

addEventListener('pointerover', (e) => {
  const b = live(e), here = e.clientX + ' ' + e.clientY, moved = spot && here !== spot; spot = here; // a new screen under a resting pointer is no touch
  if (b && moved && e.pointerType !== 'touch' && !b.contains(e.relatedTarget)) touch();
  const now = b?.id === 'play' || b?.id === 'setup-go'; // the big button makes the hum swell a little, and the pupil widen
  if (ctx && now !== eager) { eager = now; fade(lean, eager ? 1.3 : 1, 1.4); }
});
addEventListener('pointermove', (e) => { spot = e.clientX + ' ' + e.clientY; });
addEventListener('pointerdown', (e) => { const b = live(e); if (b && !e.button) answer(b); else if (ctx?.state !== 'running') awake(); });
addEventListener('focusin', (e) => { if (performance.now() - keyed < 100 && live(e)) touch(); }); // not when a new screen picks its button itself
addEventListener('keydown', (e) => {
  if (e.key.startsWith('Arrow') || e.key === 'Tab') keyed = performance.now();
  const b = e.key === 'Escape' ? document.querySelector('.live :is([data-back], [data-do=stop]:not([hidden]))') : e.key === 'Enter' || e.key === ' ' ? live(e) : null;
  if (b && !e.repeat) answer(b); else if (ctx?.state !== 'running') awake();
}, true);
