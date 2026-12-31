# Changes: joining servers, one download per system, and a download site

Nothing here is published. It is meant to go live together with FleshCraft 1.0.0, after a review.

The last change to the launcher, the build scripts or the site is commit `2e0a13c2024d84e4a47c555bdc22cc4478844f21`. Commits after it only change this file.

## For players

**Joining servers (launcher 1.4.0)**

- PLAY now starts the game signed in with the player's own Microsoft account. Servers can be joined from Minecraft's own
  Multiplayer menu.
- Without internet, PLAY still starts single-player. The first start needs internet, because it fetches Minecraft.
- If Microsoft does not answer within 30 seconds, the game starts for single-player.
- If Microsoft wants the player to sign in again, the launcher says so and brings Prism's question to the front.
- The one-time sign-in is still done by Prism Launcher, on Microsoft's own page. The check that the player owns Minecraft
  is untouched, and the launcher never sees a password.
- The launcher knows no server address, joins nothing by itself and shows no server status. Its texts about being
  offline now say what is true.
- Since launcher 1.5.0, PLAY updates FleshCraft and the launcher first (see `CHANGES_AUTOUPDATE.md`).

**One download per system**

- `FleshCraft-Windows.exe`, `FleshCraft-Mac.zip` and `FleshCraft-Linux.tar.gz` hold everything: launcher, mods, Prism
  Launcher and Java. Download, open, press INSTALL.
- Only the shader is fetched during the install, from Modrinth. Its license does not allow it inside a download.
- Opening a newer download on a computer that has FleshCraft offers UPDATE. Worlds, settings and the player's own mods stay.
- The Desktop icon opens a small copy of the launcher, so the download can be deleted.

**The download site**, in `website/`

- Same dithered look as the launcher, drawn by the same code: the eye follows the mouse, the letters drip.
- One DOWNLOAD button for the visitor's own system, with buttons for the other two. Version and size are shown.
- After the click come the install steps, one at a time, each with a small picture of what to press. They include the
  warnings of Windows and macOS, and the Microsoft sign-in.
- Guides on one page each for Windows, Mac and Linux, with help for common problems. The Mac one replaces `MAC-GUIDE.md`.
- On a phone it says that FleshCraft is played on a computer, and copies the link.
- Credits, licenses, and the notice that this is not an official Minecraft product.
- It stands still for people who ask their computer for less motion, and works without 3D graphics.

**Xaero's Minimap and The Man From The Fog are gone** (from the change this one builds on)

- Ship this together with the mod version that has its own waypoints. Before that, players have no minimap and no markers
  for boss sites.
- An update moves both mods into the `replaced` folder. Worlds and other settings stay.
- The mod still has code for both. The game runs, with warnings in its log.

## What may be passed on

| Part | License | What the downloads do for it |
| --- | --- | --- |
| Prism Launcher 12.0.0 | GPL-3.0 | license text, link to its source, source also in `FleshCraft-Sources.zip` |
| What is going on (WIGO) | GPL-3.0 | the same |
| Oculus, Embeddium, Curios | LGPL-3.0 | the same. Oculus also contains parts under AGPL-3.0; that text is included |
| Java 17 (Eclipse Temurin) | GPL-2.0 with Classpath Exception | its own notices are in the archive, source in `FleshCraft-Sources.zip` |
| GeckoLib, FerriteCore | MIT | notices |
| The launcher's own parts and letters | MIT, BSD, OFL and others | `licenses/Launcher.txt` |
| Sound "Undertone singing.ogg" by Cassa342, in the mod | CC BY-SA 4.0 | credited in the licenses and on the site |
| Complementary Shaders | Complementary License Agreement 1.8 | **never inside**: section 1.2 allows it only through Modrinth or CurseForge |
| Minecraft | Mojang | **never inside**: Prism fetches it from Mojang |

Players find all of this in the `licenses` folder of their install. `licenses/READ-ME.txt` lists every part with its source.

## For whoever builds it

    cd launcher
    tools/make-downloads.py --mod path/to/magiclives-1.0.0.jar --version 1.0.0 --sources

That builds the launcher and all three downloads in about half a minute, once Prism and Java are in its cache. It also writes
the list of contents, the checksums, and the site's `config.js` and `licenses.txt`. It refuses a jar with another version, and
checks the checksum of everything it fetches. It publishes nothing.

Players are offered UPDATE when the mods or the launcher's version differ. After a change to the launcher alone, raise
`launcherVersion` in `launcher/main.go`, or players keep their old launcher.

## How it was tested

All on cloud computers, with mod 0.9.1.2.

**Launcher**
- The tests in `launcher/` pass on Linux, Windows and Mac. Five that need a stand-in for Prism run on Linux only.
- Linux: fresh install from the single download, then PLAY up to Minecraft's title screen, with FleshCraft 0.9.1.2 and a
  working Multiplayer button. **Microsoft's side was a stand-in** on the test computer. It is not in the launcher or here.
- With the same stand-in: Microsoft refuses the sign-in, and Microsoft does not answer. In the second case the game started
  for single-player after 30 seconds. Without any internet it starts too.
- Windows Server 2022: SmartScreen's warnings, install, Desktop icon, SIGN IN up to Microsoft's page, UPDATE and Later.
- macOS 26 on an Apple chip: the warnings up to the password question, install, Desktop icon, SIGN IN up to Microsoft's page,
  UPDATE and Later.
- These tests found that Prism could open hidden behind the launcher on Windows, and that Prism asked Mac players about its
  own updates. Both are fixed and were tested again, together with pressing SIGN IN a second time after canceling.
- A last fresh install from the finished Linux download, with the same stand-in, reached the title screen after 43 seconds.

**Site**
- Chrome, Firefox and WebKit (Safari's engine): DOWNLOAD picks the right file and shows the steps, Back works.
- Twelve window sizes from 320x568 to 1920x1080, half-screen windows, less motion, and no 3D graphics.
- A test compares its drawing code with the launcher's and looks for words that must not be on it.

## Not tested

- **Signing in with a real Microsoft account and joining a real online server.** No account was used. This is the most
  important thing to try before release.
- The game on Windows and Mac: there, the tests stopped at the sign-in.
- Windows 10 and 11 themselves, Intel Macs, and macOS versions other than 26.
- On the Mac, the last step after typing the password. The test computer's password was not known, so its block on the
  download was removed by hand.
- Real downloads from the site: the files are not online yet, so its addresses lead nowhere until the release exists.
- How the browsers warn about the new files. Edge's words come from the already published launcher.

## Going live

1. Try the new launcher with a real account: sign in, play, join a server.
2. Build the downloads from the final mod with the command above. Commit the new `website/config.js` and
   `website/licenses.txt`.
3. Install from each of the three downloads once.
4. Make a GitHub release on this repository with the tag `fleshcraft-1.0.0`. Attach the three downloads,
   `FleshCraft-Sources.zip` and `SHA256SUMS` from `launcher/dist/downloads`. **Do not set it as the latest release**:
   the published launcher 1.1.3 and the links in the README look for their files in "latest". The exact command is in
   `website/README.md`.
5. Compare the files online with the checksums in `website/config.js`.
6. Publish the folder `website/`. It is static and needs no build and no sign-in.
7. Open it on a computer and a phone, and follow the steps once.
8. Point the download links in `README.md` and `MAC-GUIDE.md` to the site. Then refresh `index.toml` and `pack.toml` with
   packwiz, because both files are listed there.

If the site needs a step back, put the earlier `config.js` back and publish the folder again.

## Decisions

1. **Where the site lives.** The folder works on any static host. The simplest one here is GitHub Pages.
2. **Players on launcher 1.1.3** keep updating the old way and are not told about the new launcher. Should the README and
   the release notes send them to the site?
3. **The warnings of Windows and macOS** stay as long as the launcher is not signed. Signing needs a paid certificate for
   Windows and a paid Apple developer account. The site explains the warnings.
4. **The mod's own description** in the Mods menu, and this pack's README, still have the line about everything being alive.
   The site does not use it. The mod has to change it in its own source.
5. **The README does not credit the hum** by Cassa342 yet. The site and the licenses do.
