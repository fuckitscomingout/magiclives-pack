# FleshCraft launcher

One program for Windows, macOS and Linux. It installs FleshCraft from the files it brings along, sets how much memory the
game gets, and starts the game.

**The launcher itself uses the internet for two things.** While it installs, it downloads the shader, Complementary
Reimagined, from Modrinth (`shader.go`). Without the internet it installs everything else and the game starts without a
shader. And when its window opens, and again before every start, it brings FleshCraft and the launcher up to date from
this repository's GitHub releases (`update.go`, below). It has no server status and no server address, and it never joins a server by itself.

**PLAY starts the game signed in.** The launcher hands the start to Prism Launcher, which signs the player in with
Microsoft. So Minecraft's own Multiplayer menu works, like in any other launcher. Without the internet, PLAY starts the
game for one player.

## What a player sees

| Screen | What it does |
| --- | --- |
| Home | PLAY, Memory, Options |
| Install | installs from the files in the download. A newer download that is opened later offers itself here as an update |
| Memory | Automatic, 3, 4, 6 or 8 GB |
| Options | start right away, full or calm motion, sound on or off, repair or update from files, open the game folder, Desktop icon, account, copy details |
| Sign in | opens Prism for the player's Microsoft account, only when there is none yet |
| Loading | the real start of the game, read from Prism's log and the game's log, with a Stop button |

## The downloads for players

    tools/make-downloads.py --mod magiclives-1.0.3.jar --window fleshcraft-window-1.0.3.jar --sources

makes one file for each system in `dist/downloads`, with the launcher and everything it installs, and writes the version,
addresses, sizes and checksums into `website/config.js`. It publishes nothing. `--help` explains the rest.

| Download | What it is |
| --- | --- |
| `FleshCraft-Windows.exe` | the launcher, with its files behind it in the same file as a zip |
| `FleshCraft-Mac.zip` | the app, with its files in `Contents/Resources/FleshCraft-Files` |
| `FleshCraft-Linux.tar.gz` | a folder with the launcher, made like the one for Windows |
| `FleshCraft-Sources.zip` | the source code that some licenses ask for. It belongs next to the others in the release |

`--window` is the first window of the game, a small file that is built together with the mod from FleshCraft 1.0.3 on (see
"From the launcher into the game" below). The tools refuse a mod that needs it when it is missing.

`own.go` finds these files. The copy that the Desktop icon opens is the launcher alone, so the download can be deleted.
Whose work is inside, and where its source code is, stands in `licenses/READ-ME.txt`. When a version of Prism, Java or a
mod changes, change that file and the tables in `make-downloads.py` too.

A launcher without files looks for a `FleshCraft-Files` folder or zip next to it (`tools/make-kit.py`), or asks for one.

## Updates

When the window opens, and again before each start, the launcher reads `channel.json` from the release
`fleshcraft-channel` of this repository. It names the current FleshCraft, every file of the pack with its size, SHA-256
and address, and the newest launcher for each system. The window does not wait for it.

- What is newer than an installed FleshCraft is fetched at once. INSTALL installs the files at hand and goes straight on
  to the current ones, and an older download does not offer its own files while the channel has newer ones.
- A newer launcher is downloaded, checked, put where the Desktop icon finds it, and started. When PLAY found it, it goes
  on with PLAY.
- The pack follows the channel, also back to an earlier version. Only files that differ are downloaded, into
  `<install folder>/update`. They are installed (`kit.go`) only when all of them have arrived and match. An update
  that was interrupted after that is finished at the next PLAY, without the internet.
- No internet, or no channel yet: the game starts as it is, after at most 6 seconds. A newer FleshCraft that the channel
  names, or named before, and that cannot be had is an error with TRY AGAIN. Back, then PLAY, starts what is there.
- The footer shows the FleshCraft version that is installed, or else the one INSTALL brings.
- Only HTTPS addresses on github.com and GitHub's download hosts are followed.

`tools/make-downloads.py` writes the channel next to the downloads. How to publish it is in `CHANGES_AUTOUPDATE.md` at
the top of the repository.

## What a new computer needs

1. **The download**: the mods and configs, Prism Launcher and Java 17.
2. **One sign-in with Microsoft in Prism.** Only Prism can do this. The launcher opens it, and an empty Prism shows one
   button, Add Microsoft account. When the account is there, the launcher closes Prism and moves on by itself.
3. **Minecraft's own files.** Prism fetches them from Mojang on the first PLAY, which therefore needs the internet. A kit
   made with `--minecraft` already has them, but such a kit is for your own computers only: Minecraft may not be passed on.

**The shader is not in the kit, and must never be.** Its license (Complementary License Agreement 1.8, section 1.2) lets
modpacks use it only through Modrinth or CurseForge, unmodified. The kit's list holds its Modrinth address and SHA-512,
taken from `shaderpacks/complementary-reimagined.pw.toml`. The pack has no settings file for it either. A new install has
it turned on in `config/oculus.properties`. If the file is missing, Oculus runs without a shader and leaves that setting
alone, so the shader is on as soon as the file is there: after a repair with the internet, or from the game.

An update adds the file but never changes the player's shader settings, and never removes anything from `shaderpacks`.

Settings files that a player may have changed are kept (`preserve = true` in `index.toml`). One old default is changed
once in an existing install: `transparency` in `config/wigo.json` goes from 0 to 50 (`clearPanels` in `kit.go`),
at the first install or PLAY.

## Where it installs

| System | Folder |
| --- | --- |
| Windows | `%LOCALAPPDATA%\MagicLives` |
| macOS | `~/Library/Application Support/MagicLives` |
| Linux | `~/.local/share/FleshCraft` |

These are the folders of the older launchers, so an existing install is taken over as it is.

**The exception on Windows:** Java 17 only reads folder names whose letters belong to the alphabet Windows is set to. A
player with a Russian user name on an English Windows has no such folder, so FleshCraft goes to a folder like
`C:\ProgramData\MagicLives-1001` instead (`layout_windows.go`). The number is the player's own, and nobody else on the
computer may open that folder, because Prism keeps the account's keys in it. If somebody else made a folder with that name
first, the launcher does not use it. Java also unpacks parts of the game into the temporary folder, so for these players
that one is `temp` in the same place (`startPrism` in `sys_windows.go`). An install that already has worlds is never moved.

## Build and test

    ./build.sh        # needs Go, Python 3, go-winres and rcodesign; writes dist/
    go test ./...     # includes the checks that keep network code out of everything but shader.go

The files are called `FleshCraft-Launcher*`, so they cannot be mistaken for the published `FleshCraft-Setup*` downloads.

For scripts and tests:

| Variable | Meaning |
| --- | --- |
| `ML_ROOT`, `ML_DESKTOP` | use this folder instead of the normal install folder / Desktop |
| `ML_NO_GUI=install` or `play` | do the job without a window |
| `ML_UI_PORT` | fixed port for the page |
| `ML_UPDATE_URL` | another HTTPS address for `channel.json`, for testing against a stand-in |
| `ML_NO_WEBVIEW2=1` (Windows), `ML_NO_WEBVIEW=1` (macOS) | use a browser window instead of the built-in one |
| `ML_BROWSER_FLAGS` | extra options for that browser window |

## How it fits together

| File | Job |
| --- | --- |
| `launcher.go` | what the launcher is doing now, settings, error messages, log |
| `kit.go` | the files to install: find them, check every one by SHA-256, install, repair, update |
| `own.go` | the files that came in the same download as the launcher |
| `shader.go` | download the shader from Modrinth during an install |
| `update.go` | the updates before each start, from the pack's GitHub releases. With `shader.go` the only files that may use the internet |
| `engine.go` | unpack Prism and Java, write the game's settings |
| `profile.go` | the offline profile (below) |
| `launch.go` | start the game and follow the two logs for the loading bar |
| `handoff.go` | the note for the game's own window, so that it goes on with the same picture (below) |
| `ui.go` | hands the page to our own window on 127.0.0.1; every request needs a secret made at start |
| `window_*.go` | the window: WebView2 on Windows, WKWebView on macOS, a browser app window on Linux |
| `message.go` | a message that has to work without the page, as one picture in the same look |
| `nonetwork.go` | options that stop the browser engine from contacting anything by itself |

**What PLAY does** (`launch.go`): it starts Prism with the player's own profile (`--launch`, `--profile`) and reads Prism's
log. There are three ways on:

- Prism has signed the player in: the game starts. On the first start Prism fetches Minecraft and puts Forge together.
- Nobody answered, or Microsoft's servers have trouble: the launcher closes that Prism and starts the game again in the
  offline profile, for single-player. After 30 seconds without an answer it does the same.
- Microsoft answered no, for example after months without playing: Prism asks the player to sign in again, and the
  launcher says which button to press.

Whether somebody owns Minecraft is decided by Microsoft and Prism alone. Without an account that owns it, there is no PLAY.

**The offline profile** is a second Prism folder, `<install folder>/offline`. Its proxy is a dead end (`deadEnd` in
`profile.go`: port 9 of this computer, on Windows the address 0.0.0.0), so whatever Prism tries by itself stops there.
Its big folders are links to the ones the game already has: nothing is stored twice and the worlds are the same. It
knows the player's name but holds no account keys. **Never delete it with `os.RemoveAll`:** the links lead to the
player's worlds.

**From the launcher into the game** (`handoff.go`): `fleshcraft-window-….jar` in the game's `mods` folder replaces Forge's red
loading window. It draws the same throat and letters as the page. While the game starts, the page tells several times a
second where its window is and where everything in the picture is (`look` in `app.js`), and the launcher writes that into
`fleshcraft-handoff.txt` in the game folder. The game's window opens in that place, with that picture, and the launcher closes
450 ms later. From there on the game shows its own progress, so the launcher's bar only goes to 18% (50% on the first
start). Without that file, or if Forge's window opens after all, everything is as before: the light opens and the page
dissolves. The note also says whether Motion is calm, for the picture when the game closes.

**The page** is `assets/ui`. Everything you see is drawn in square cells about 3 screen pixels wide:

- `glsl.js` has the shared parts. `bayer8` is the fixed 8 by 8 threshold pattern; `ramp` uses it to pick one of two
  neighbouring colours for a cell. The pattern never moves, only the brightness under it does. That is why it reads as
  a dithered picture and not as noise.
- `scene.js` draws the flesh, the eye, the letters FLESH and CRAFT with their blood, and the throat. `veil.js` draws the
  four screen changes, one small shader each. `pixel.js` draws everything that is written, the buttons and the loading
  vein.
- `glyphs.js` holds every letter as a finished pattern of dots, so text looks the same on every system.
  `tools/make-glyphs.py` makes it from the fonts in `tools/fonts`: Redaction for titles, big numbers and the main button,
  New Century Schoolbook Bold for sentences and Times Bold for small print. A letter that is not in the table, in a
  folder's name for example, is cut to dots when it is needed (`letterOf` in `pixel.js`).
- `plain.js` is the still version for a computer without WebGL2.
- `sound.js` is everything you hear: a low hum under all of it, and a small wet answer to what is touched and pressed. It
  watches the buttons itself, so a new button needs nothing for it. `tools/make-sounds.py` makes the files in `sounds`,
  each as loud as it is played. Sound can be off (Options). It is silent while nobody sees the window, and when "Start
  right away" starts the game. The hum begins with the window, not with the first click, because of `mayHum` in
  `nonetwork.go` (WebView2, Edge, Chrome) and a line in `window.js` (WKWebView).
- `keys.js` keeps a browser that serves as the window from opening its own search, print window, zoom, tabs and menus.
- Motion can be full or calm (Options). Calm holds the eye and the blood still and fades from screen to screen. Until the
  player chooses, it follows the system: calm when "Show animations in Windows" is off or "Reduce motion" is on on a Mac.

**How to write something.** In `index.html`, give the element `data-px="text"`, `"small"` or `"title"`. `pixel.js` turns it
into dots, and keeps the words for screen readers. Letters have three colours (`INK`), from white at the top to brown at
the foot, and the dither pattern decides cell by cell between two neighbouring ones. The light that moves over FLESH
CRAFT moves over them too (`glow`).

## Rules

- No network code outside `shader.go` and `update.go`, and no address but Modrinth's and the pack's releases in them. Signing in is Prism's job. `TestNoNetworkCode` and `TestPageUsesNothingFromOutside` fail when some appears.
- No smooth text. The browser and the system would each draw letters in their own smooth way, so neither gets to write
  anything: no fonts, no tooltips, no message boxes. `text_test.go` fails when one appears, or when a sentence is too long
  for its place. Only the title bar and the window for choosing a file belong to the system.
- No sound without a line in `sounds/licenses.txt` and `licenses/Launcher.txt` about where it comes from, and none of
  Minecraft's own.
- Keep shaders cheap: a computer without a graphics card works through every branch for every cell.
- The pack's own `README.md`, `MAC-GUIDE.md` and `README-hosting.txt` are part of the live pack. This folder is not
  (`.packwizignore`).
