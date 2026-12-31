"""Makes the launcher's sounds, assets/ui/sounds/*.flac: the hum, and the answers to what is touched and pressed.

usage: python3 make-sounds.py --hum crimson_hum.ogg --recordings folder [--out ../assets/ui/sounds]      (needs ffmpeg, numpy, scipy)

--hum         FleshCraft's own hum: assets/fleshmenu/sounds/crimson_hum.ogg in the mod's jar. It was calculated for the mod.
--recordings  a folder for the recordings below. What is missing there is downloaded from Freesound. All of them are CC0.

Nothing here is random from one run to the next: the few random numbers come from fixed seeds. Every sound is stored as
loud as it is played, so what this prints is what is heard, and assets/ui/sound.js only fades and varies. Loudness is
that of the loudest 0.4 seconds (the hum: of the whole round), with the one channel on both speakers.
"""
import argparse, hashlib, os, subprocess, urllib.request
import numpy as np
from scipy.interpolate import CubicSpline
from scipy.signal import butter, fftconvolve, lfilter, resample_poly, sosfilt

RATE = 48000

# Freesound's number and the author's number (they make the address), the author, the title, and the file's SHA-256.
RECORDINGS = {
    "meat": (381789, 7027937, "BoredtoInsanity", "Thwapping meat", "4b64ba993315d932"),
    "leather": (501015, 3544425, "Crinkem", "Leather Stress 1 (Short)", "d6da432aefd95b7d"),
    "clay": (847272, 9790572, "HighWaistedPants", "wet clay thud", "52720295c2879943"),
    "gel": (593990, 723858, "mincedbeats", "Gel Squelches", "c5b5daa894d443ac"),
    "gulp": (531755, 11537497, "magnuswaker", "Gulp - Hard Swallow", "ecb89b67ef08c0c1"),
    "deep": (470084, 3248005, "Sheyvan", "Underwater Deep Impact", "804b40fbd628ecf7"),
    "slab": (626405, 1181959, "puppetmaster685719", "Heavy, wet impact", "d8512e45b5adad7f"),
    "heart": (570983, 97550, "TRP", "180514 Heartbeat real TRP low freq loop", "c7cfdd05073ae816"),
    "sleeper": (843078, 18341386, "Humankind_01", "Snorring", "1283726468d157a3"),
    "crypt": (131107, 623488, "blaukreuz", "02 Mainz Cathedral western crypt", "f54cae9999ad53cd"),
}
source = {}  # name -> the recording, one channel


def read(path):
    raw = subprocess.run(["ffmpeg", "-v", "error", "-nostdin", "-i", path, "-ac", "1", "-ar", str(RATE), "-f", "f32le", "-"], stdout=subprocess.PIPE, check=True).stdout
    return np.frombuffer(raw, "<f4").astype(float)


def fetch(folder):
    os.makedirs(folder, exist_ok=True)
    for name, (number, author, _, _, digest) in RECORDINGS.items():
        path = os.path.join(folder, f"{number}.mp3")
        if not os.path.exists(path):
            address = f"https://cdn.freesound.org/previews/{number // 1000}/{number}_{author}-hq.mp3"
            with urllib.request.urlopen(urllib.request.Request(address, headers={"User-Agent": "Mozilla/5.0"}), timeout=60) as r, open(path, "wb") as f:
                f.write(r.read())
        if not hashlib.sha256(open(path, "rb").read()).hexdigest().startswith(digest):
            raise SystemExit(f"{path} is not the recording this was made for")
        source[name] = read(path)


# ---- tools ----------------------------------------------------------------------------------------------------------
def low(x, f, order=2): return sosfilt(butter(order, f, "low", fs=RATE, output="sos"), x)
def high(x, f, order=2): return sosfilt(butter(order, f, "high", fs=RATE, output="sos"), x)
def gain(db): return 10 ** (db / 20)
def ease(n): return 0.5 - 0.5 * np.cos(np.pi * (np.arange(n) + 0.5) / max(n, 1))


def heard(x):
    """x the way an ear weighs it (ITU-R BS.1770, the filters for 48 kHz)"""
    x = lfilter([1.53512485958697, -2.69169618940638, 1.19839281085285], [1, -1.69065929318241, 0.73248077421585], x)
    return lfilter([1, -2, 1], [1, -1.99004745483398, 0.99007225036621], x)


def loudness(x, seconds=0.4):
    """in LUFS, of the loudest stretch of that length; 0 means all of it"""
    n = int(seconds * RATE) or len(x)
    power = np.concatenate([[0], np.cumsum(2 * heard(np.concatenate([x, np.zeros(RATE // 10)])) ** 2)])
    return -0.691 + 10 * np.log10(max(power[n:] - power[:-n]) / n) if len(power) > n else -0.691 + 10 * np.log10(power[-1] / n)


def speed(x, start, end=None):
    """x played slower (below 1) or faster, like a tape; with an end the speed glides there"""
    end = end or start
    n = int(2 * len(x) / (start + end))
    at = np.concatenate([[0], np.cumsum(np.linspace(start, end, n))])
    return CubicSpline(np.arange(len(x)), x)(at[at <= len(x) - 1])


def closing(x, start, end):
    """a low pass that moves from start to end"""
    steps = np.geomspace(start, end, 7)
    place = np.linspace(0, len(steps) - 1, len(x))
    return sum(low(x, f) * np.clip(1 - abs(place - i), 0, 1) for i, f in enumerate(steps))


def warm(x, drive):
    """bends the peaks of a deep sound: that adds overtones, which small speakers can play"""
    top = abs(x).max()
    return np.tanh(x / top * drive) * top / np.tanh(drive)


def piece(name, at, long, slow=1.0, to=None, under=None, over=60, rise=0.004, fall=0.04, level=0.0):
    """A stretch of a recording: at and long in its own seconds, played at the speed slow (gliding to "to"), only what is
    between over and under Hz, faded in and out, and made as loud as the others, plus level."""
    lead = 0.03  # the filters settle in it
    x = source[name][max(0, int((at - lead) * RATE)):int((at + long) * RATE)]
    x = high(speed(x, slow, to), over)
    if under:
        x = closing(x, *under) if isinstance(under, tuple) else low(x, under)
    x = x[int(min(lead, at) / slow * RATE):].copy()
    a, b = min(int(rise * RATE), len(x) // 2), min(int(fall * RATE), len(x))
    x[:a] *= ease(a)
    x[-b:] *= ease(b)[::-1]
    return x * gain(-20 + level - loudness(x))


def mix(*parts):
    out = np.zeros(max(int(t * RATE) + len(x) for t, x in parts))
    for t, x in parts:
        out[int(t * RATE):][:len(x)] += x
    return out


def inside(x, seconds, level, dark=700, seed=1):
    """adds a small, dark, soft-walled room: the inside of something"""
    n = int(seconds * RATE)
    echo = np.random.default_rng(seed).normal(size=n) * np.exp(-6.9 * np.arange(n) / n) * np.minimum(1, np.arange(n) / (0.006 * RATE))
    echo = low(high(echo, 70), dark)
    wet = fftconvolve(x, echo)
    return mix((0, x), (0, wet * gain(loudness(x) + level - loudness(wet))))


def done(x, level, at_once=True):
    """without a constant part, from where it begins to where nothing is left to hear, and as loud as it will be played"""
    x = high(x, 36, 3)
    if at_once:
        near = fftconvolve(abs(x), np.hanning(96) / 48, "same")
        x = x[max(0, np.argmax(near > 0.16 * near.max()) - 200):]
    rest = np.sqrt(np.cumsum(x[::-1] ** 2)[::-1])
    x = x[:max(int(0.05 * RATE), np.searchsorted(-rest, -rest[0] * gain(-52)))].copy()
    n = min(int(0.03 * RATE), len(x) // 3)
    x[-n:] *= ease(n)[::-1]
    x[:120] *= ease(120)
    return x * gain(level - loudness(x))


# ---- what is touched and pressed ------------------------------------------------------------------------------------
def touch(first, second, slow, level=-36.0):
    """The pointer comes over a button: a fingertip on something moist. Two moments of someone stirring raw meat fall into
    one, over a hint of something that gives way."""
    return done(inside(mix((0, piece("clay", 0.052, 0.05, 1.1 * slow, under=260, over=90, rise=0.010, fall=0.045, level=-5)),
                           (0.002, piece("meat", first, 0.05, slow, 0.86 * slow, under=(1500, 800), over=170, rise=0.013, fall=0.040)),
                           (0.012, piece("meat", second, 0.05, 0.8 * slow, under=1000, over=170, rise=0.013, fall=0.040, level=-5))), 0.07, -11, dark=800), level)


def press(at, pinch, level=-26.0):
    """A press: a palm sinks into leather with something soft and wet under it. The moments of the leather are chosen with
    care: around 0.6 s it creaks long and low, and that sounds comical; after 0.26 s it comes twice."""
    return done(inside(mix((0, piece("clay", 0.052, 0.10, 0.92, 0.78, under=430, over=55, rise=0.003, fall=0.09, level=1)),
                           (0.004, piece("leather", at, 0.15, 0.92, 0.8, under=(2100, 700), over=120, rise=0.006, fall=0.10, level=-2.5)),
                           (0.018, piece("meat", pinch, 0.06, 0.8, under=1900, over=250, rise=0.005, fall=0.03, level=-7))), 0.16, -15), level)


def back(at, deep, level=-27.0):
    """The way back: the same press, lower, and drawing away."""
    return done(inside(mix((0, piece("clay", 0.050, 0.17, 0.72 * deep, 0.52 * deep, under=(420, 170), over=52, rise=0.012, fall=0.20, level=1)),
                           (0, piece("leather", at, 0.21, 0.70, 0.46, under=(1300, 260), over=90, rise=0.018, fall=0.24, level=-4))), 0.26, -13, dark=420), level)


def toggle(on, level=-26.5):
    """A switch: on, something takes hold; off, it lets go. The same two parts, the other way round."""
    if on:
        return done(inside(mix((0, piece("clay", 0.055, 0.07, 0.78, under=300, over=60, rise=0.004, fall=0.05, level=0)),
                               (0.082, piece("gel", 3.987, 0.055, 0.50, 0.66, under=1700, over=220, rise=0.005, fall=0.05, level=-3)),
                               (0.088, piece("clay", 0.055, 0.06, 1.02, under=420, over=80, rise=0.004, fall=0.05, level=-3))), 0.16, -15), level)
    return done(inside(mix((0, piece("gel", 3.987, 0.055, 0.56, 0.36, under=(1500, 500), over=180, rise=0.005, fall=0.07, level=-3)),
                           (0.004, piece("clay", 0.055, 0.06, 0.92, 0.8, under=360, over=70, rise=0.004, fall=0.05, level=-4)),
                           (0.092, piece("clay", 0.055, 0.09, 0.62, 0.52, under=230, over=50, rise=0.006, fall=0.10, level=0))), 0.20, -14, dark=450), level)


def swallow(level=-19.5):
    """PLAY: the flesh opens, closes over the player and swallows. The throat closes at 0.5 s, when the picture is gone."""
    opening = piece("leather", 0.46, 0.34, 0.62, 0.8, under=(320, 1100), over=80, rise=0.36, fall=0.12, level=-6)
    wet = piece("gel", 0.235, 0.12, 0.34, 0.42, under=(500, 1500), over=150, rise=0.20, fall=0.10, level=-11)
    throat = piece("gulp", 0.135, 0.285, 0.72, 0.54, under=(1900, 900), over=70, rise=0.03, fall=0.08, level=3)
    shut = piece("gulp", 0.490, 0.055, 0.60, 0.5, under=620, over=80, rise=0.006, fall=0.05, level=-8)
    body = warm(piece("clay", 0.050, 0.50, 0.56, 0.42, under=(360, 130), over=42, rise=0.012, fall=0.60, level=0), 1.9)
    below = warm(piece("deep", 0.020, 0.80, 0.90, 0.62, under=(190, 90), over=42, rise=0.05, fall=0.75, level=-5), 1.6)
    return done(inside(mix((0, opening), (0.10, wet), (0.24, throat), (0.45, body), (0.44, below), (0.84, shut)), 0.55, -12, dark=480), level, at_once=False)


def thud(level=-22.5):
    """Something went wrong: a dull, heavy fall, and nothing after it."""
    return done(inside(mix((0, warm(piece("clay", 0.050, 0.42, 0.62, 0.5, under=(420, 130), over=38, rise=0.005, fall=0.45, level=1), 1.5)),
                           (0.006, piece("slab", 0.155, 0.16, 0.7, 0.6, under=330, over=60, rise=0.006, fall=0.12, level=-4))), 0.45, -13, dark=330), level)


def wake(level=-24.5):
    """Installed: it breathes in, and its heart beats twice."""
    beat = lambda at, to, up: warm(piece("heart", at, 0.44, 0.9, 0.84, under=260, over=44, rise=0.012, fall=0.10, level=up), to)
    breath = piece("sleeper", 8.12, 0.95, 0.62, 0.55, under=(300, 620), over=80, rise=0.75, fall=0.70, level=-8)
    return done(inside(mix((0, breath), (0.28, beat(0.868, 2.6, -3)), (1.02, beat(1.748, 3.0, 0))), 0.45, -14, dark=420), level, at_once=False)


# ---- the hum --------------------------------------------------------------------------------------------------------
ROUND, SPARE = 30, 0.25  # seconds: one round, and how much of the round before and after it lies around it in the file


def hum(own, level=-32.0):
    """Something huge, asleep. Everything is laid on a ring of 30 seconds: whatever runs over its end goes on at its
    beginning, every tone fits into it a whole number of times, and the filters run round it twice. So it has no seam."""
    n, t = ROUND * RATE, np.arange(ROUND * RATE) / RATE
    rng = np.random.default_rng(1231)

    def curve(points):
        at, value = zip(*points)
        return CubicSpline([*at, at[0] + ROUND], [*value, value[0]], bc_type="periodic")((t - at[0]) % ROUND + at[0])

    def around(x, f): return f(np.tile(x, 2))[n:]

    def lay(x, at, onto): np.add.at(onto, (int(at * RATE) + np.arange(len(x))) % n, x)

    # four breaths, none like the other: when each begins, how long it goes in and out, how deep it is
    breaths = [(1.2, 2.7, 3.5, 1.0), (8.6, 3.1, 3.9, 0.8), (17.0, 2.5, 3.2, 1.1), (23.7, 3.0, 3.7, 0.9)]
    chest = np.zeros(n)
    for at, into, out, deep in breaths:
        lay(deep * np.concatenate([ease(int(into * RATE)), ease(int(out * RATE))[::-1]]), at, chest)

    # The voice has the overtones of FleshCraft's own hum, as strong as they are there while it is held. They are multiples
    # of 20.6 Hz, which itself is missing. Around each lies a haze of tones a hair apart, so its strength wanders; the
    # higher, the wider the haze and the less steady the tone, as in a throat. Steady ones would sound like a motor.
    held = own[int(1.2 * RATE):int(2.7 * RATE)]
    power = abs(np.fft.rfft(held * np.hanning(len(held)))) ** 2
    f = np.fft.rfftfreq(len(held), 1 / RATE)
    drift = 0.004 * curve([(0, 0.2), (4.1, 0.9), (9.5, -0.5), (15.2, 0.4), (19.8, -1.0), (25.3, 0.1)])
    voice = np.zeros(n)
    for k in range(2, 17):
        there = np.sqrt(power[abs(f - 20.35 * k) < 5].sum())
        lift = 1 + min(1.2, max(0, k - 5) * 0.2)  # a little more warmth than in the game, for small speakers
        brighter = 1 + chest * min(0.9, 0.10 * (k - 1))
        steady, wide = max(0.35, 1.05 - 0.07 * k), 1 + 1.6 * (k - 2)  # wide counts the rounds' own steps, 1/30 Hz
        off = np.arange(-int(3 * wide), int(3 * wide) + 1)
        haze = (rng.normal(size=len(off)) + 1j * rng.normal(size=len(off))) * np.exp(-0.5 * (off / wide) ** 2)
        bundle = np.zeros(n, complex)
        bundle[off % n] = haze * np.sqrt((1 - steady ** 2) / (abs(haze) ** 2).sum())
        bundle[0] += steady
        voice += there * lift * brighter * (np.fft.ifft(bundle) * n * np.exp(2j * np.pi * (618 * k * t / ROUND + 20.6 * k * drift + rng.uniform()))).real
    voice *= gain(-20 - loudness(voice, 0))

    # The breath is a sleeper's, slowed down to about a third. Only the rush of the air is used, not the voice in it.
    air, rush = np.zeros(n), [(1.78, 0.95), (4.88, 1.10), (8.16, 0.88), (11.62, 0.98), (15.12, 1.05)]
    for i, (at, into, out, deep) in enumerate(breaths):
        for (a, long), seconds, begin, top, up in ((rush[i], into, at, 520, 0), (rush[(i + 2) % 5], out, at + into * 0.94, 300, -1.5)):
            x = piece("sleeper", a, long, long / seconds, under=top, over=70, rise=0.45 * seconds, fall=0.55 * seconds)
            lay(x * gain(up) * deep, begin, air)

    # the room it lies in: the crypt under Mainz Cathedral, its end faded into its beginning
    fade = 6 * RATE
    room = low(high(source["crypt"], 60), 330)[RATE:][:n + fade].copy()
    turn = np.pi / 2 * ease(fade)
    room[:fade] = room[:fade] * np.sin(turn) + room[n:] * np.cos(turn)
    room = room[:n] * gain(-20 - loudness(room[:n], 0))

    whole = voice * (0.86 + 0.22 * chest) + air * gain(-9) + room * gain(-14)
    whole = around(whole, lambda x: high(x, 30, 3))
    whole *= gain(level - loudness(np.tile(whole, 2)[:n + RATE], 0))
    spare = int(SPARE * RATE)
    return np.concatenate([whole[-spare:], whole, whole[:spare]])


# ---- files ----------------------------------------------------------------------------------------------------------
def make(own):
    yield "hum", hum(own)
    for i, how in enumerate([(3.627, 7.362, 0.82), (2.236, 5.216, 0.62), (21.286, 2.700, 0.70), (2.700, 3.022, 0.84), (19.540, 2.236, 0.90), (5.216, 21.286, 0.86)], 1):
        yield f"touch-{i}", touch(*how)
    for i, how in enumerate([(0.38, 14.522), (1.19, 20.377), (0.50, 16.187)], 1):
        yield f"press-{i}", press(*how)
    for i, how in enumerate([(0.45, 0.92), (1.30, 0.86)], 1):
        yield f"back-{i}", back(*how)
    yield "on", toggle(True)
    yield "off", toggle(False)
    yield "swallow", swallow()
    yield "thud", thud()
    yield "wake", wake()


def store(x, path):
    pcm = np.round(np.clip(x, -1, 1) * 32767).astype("<i2")
    subprocess.run(["ffmpeg", "-v", "error", "-nostdin", "-y", "-f", "s16le", "-ar", str(RATE), "-ac", "1", "-i", "-", "-map_metadata", "-1", "-fflags", "+bitexact",
                    "-flags:a", "+bitexact", "-metadata_header_padding", "0", "-c:a", "flac", "-compression_level", "12", path], input=pcm.tobytes(), check=True)
    return pcm / 32767


def report(name, x, path):
    peak = 20 * np.log10(abs(resample_poly(x, 4, 1)).max())
    power = abs(np.fft.rfft(x * np.hanning(len(x)))) ** 2
    f = np.fft.rfftfreq(len(x), 1 / RATE)
    share = [100 * power[(f >= a) & (f < b)].sum() / power.sum() for a, b in ((0, 35), (35, 120), (120, 400), (400, 1500), (1500, 24000))]
    print(f"{name:8} {len(x) / RATE:6.2f} s {loudness(x, 0 if name == 'hum' else 0.4):6.1f} LUFS, peak {peak:6.1f} dB, constant part {abs(x.mean()):.5f}, begins {x[0]:+.4f} ends {x[-1]:+.4f}, "
          + "energy below 35 Hz %2.0f%%, 120 %2.0f%%, 400 %2.0f%%, 1500 %2.0f%%, above %2.0f%%" % tuple(share) + f", {os.path.getsize(path) / 1024:5.0f} KB")


if __name__ == "__main__":
    here = os.path.dirname(os.path.abspath(__file__))
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--hum", required=True)
    p.add_argument("--recordings", required=True)
    p.add_argument("--out", default=os.path.join(here, "..", "assets", "ui", "sounds"))
    a = p.parse_args()
    fetch(a.recordings)
    os.makedirs(a.out, exist_ok=True)
    size = 0
    for name, x in make(read(a.hum)):
        path = os.path.join(a.out, name + ".flac")
        report(name, store(x, path), path)
        size += os.path.getsize(path)
    print(f"{size / 1024:.0f} KB together")
