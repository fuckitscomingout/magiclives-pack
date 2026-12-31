# Automatic updates (launcher 1.5.0)

## What players see

- **PLAY updates first, then starts the game.** There is no extra button and no question. The launcher looks for an
  update for up to 6 seconds, then:
  - **A newer launcher:** it downloads it (about 9 to 17 MB), replaces the copy that the Desktop icon opens, and
    restarts itself. The new launcher goes on with PLAY by itself.
  - **A newer FleshCraft:** the screen "Growing it here" shows the percentage and, for example, "Updating FleshCraft
    1.0.1: 41 of 157 MB". Only files that changed are downloaded, normally just the FleshCraft jar. Then the game starts.
  - **Nothing new, no internet, or no update published yet:** the game starts as before.
- **If an update is known but cannot be downloaded,** the player sees "Update failed: FleshCraft 1.0.1 is out, but it
  did not download. Check your internet, then try again. Nothing was changed." with TRY AGAIN. So nobody plays an old
  version against the server without knowing it.
- After an update there is exactly one FleshCraft jar. Worlds, settings, the player's own mods and their shader choice
  stay. Pack mods that were removed are moved to the `replaced` folder, as before. Only the last replaced FleshCraft jar
  is kept there.
- An older download from the site installs, and the first PLAY brings it up to date.

## How it works

- The update channel is one file, `channel.json`, in a GitHub release called `fleshcraft-channel` in this repository.
  It names the current FleshCraft and the newest launcher. Each file it lists has its size, SHA-256 and address in the
  release of its version, for example `fleshcraft-1.0.1`.
- It does not depend on where the website is, and it does not touch "latest": both releases are created with
  `--latest=false`, and the channel release is a pre-release. Launcher 1.1.3 and the README keep using "latest".
- Only HTTPS addresses on github.com and GitHub's download hosts are followed. Every file must match its SHA-256.
- Files are downloaded into `<install folder>/update` first. Only when all of them are complete and correct are they
  installed. If the computer is turned off during the install, the next PLAY finishes it, even without the internet.
- The game is never updated while it runs.
- No server address, no joining, and no server status. Sign-in with Microsoft and the shader from Modrinth are as before.

## Publishing

You need the GitHub CLI (`gh`), signed in to an account that may write to this repository.

### The first release (1.0.0)

1. In `launcher/`, with the mod jar:

       tools/make-downloads.py --mod path/to/magiclives-1.0.0+1.20.1-forge.jar --sources

   The version is read from the jar. Everything lands in `launcher/dist/downloads`: the three downloads, the
   sources, the bare mod jar for the server, `SHA256SUMS`, the update channel in `channel/`, and `PUBLISH.sh`.
2. Publish the release and the update channel:

       dist/downloads/PUBLISH.sh

   It creates the release `fleshcraft-1.0.0` (not latest), then creates `fleshcraft-channel` once and uploads
   `channel.json` to it.
3. Commit the new `website/config.js` and `website/licenses.txt`, then put the site online (below).

### A patch (for example 1.0.1)

Do the same three steps with the new jar. The release is then `fleshcraft-1.0.1`. Launchers pick it up at their next
PLAY, and the server needs the same jar (below).

From 1.0.3 on there are two jars. Add the second one with `--window path/to/fleshcraft-window-1.0.3.jar`: it is the
window in which the game starts, and it is built together with the mod. Servers don't need it.

### A fix to the launcher alone

Raise `launcherVersion` in `launcher/main.go`, commit, and run step 1 with the jar that is current, plus a tag of
its own, for example `--tag fleshcraft-1.0.1-b`. Then run `PUBLISH.sh`. Players download only the new launcher.

### Rolling back

Put an earlier version's `channel.json` back into the channel. Every version's release keeps a copy:

    gh release download fleshcraft-1.0.0 -R fuckitscomingout/magiclives-pack -p channel.json -D /tmp/rollback
    gh release upload fleshcraft-channel -R fuckitscomingout/magiclives-pack /tmp/rollback/channel.json --clobber

At their next PLAY, launchers go back to that version's files. The launcher itself is never made older. To fix a bad
launcher, publish a newer one.

### The website

GitHub Pages serves the branch `site`: the contents of `website/` at its root, and an empty `.nojekyll`. To refresh it:

    git fetch origin site && git worktree add /tmp/site origin/site
    rsync -a --delete --exclude .git --exclude .nojekyll website/ /tmp/site/
    cd /tmp/site && git add -A && git commit -m "Site: FleshCraft 1.0.1" && git push origin HEAD:site

To switch Pages on once: Settings, Pages, "Deploy from a branch", branch `site`, folder `/ (root)`. Or:

    gh api -X POST repos/fuckitscomingout/magiclives-pack/pages -f "source[branch]=site" -f "source[path]=/"

The site is then at https://fuckitscomingout.github.io/magiclives-pack/.

### The server

Put the same jar into the server's `mods` folder and remove the older FleshCraft jar. In the release it is called
`magiclives-1.0.0.jar` (a plain name, which GitHub keeps as it is), and its SHA-256 is in `SHA256SUMS`. Publish to players and
update the server at the same time, because a player whose jar differs from the server's may be refused.

## How it was tested

All on cloud computers, against a stand-in for GitHub's releases that served HTTPS on this computer.

- **Linux, the real launcher and game:** an install made from the new Linux download, signed in with a stand-in for
  Microsoft. One press of PLAY did all of this: launcher 1.5.0 downloaded 1.5.1, replaced itself and restarted. 1.5.1
  downloaded only the changed FleshCraft jar (157 MB), installed it, moved the old jar to `replaced`, and started the
  game. A second patch did the same, with the progress on screen (`update-in-progress.png`).
- **Automatic tests** (`update_test.go`, on every system): no channel yet, no internet, a patch that downloads only the
  changed file, worlds, settings, the player's own mods and the shader setting staying, a damaged download (error, nothing
  changed, then TRY AGAIN works), a deliberate rollback, an update interrupted after the download (finished without the
  internet), the launcher updating itself and an older launcher not putting itself back, and refusing addresses that
  are not HTTPS on GitHub. All of the launcher's other tests pass on Linux.
- `make-downloads.py` was run with the 0.9.1.2 jar. It made the downloads, the channel and `PUBLISH.sh`.

## Not tested

- **Real GitHub releases.** Nothing could be published from here, so the channel has not been read from GitHub yet,
  and GitHub's redirect to its download host has not been followed for real. Try one PLAY right after publishing.
- **Windows and Mac.** The update code is the same on every system, but the launcher replacing and restarting itself
  was only run on Linux. On Windows it renames the running copy out of the way, as the Desktop icon's copy already does.
  On a Mac it is the same signed program as in the app.
- A slow or very unreliable connection. A download that breaks off starts that file again from the beginning.
- With a real Microsoft account and a real server.

## Decisions for Idir

1. **Every patch downloads the whole FleshCraft jar** (about 160 to 270 MB), because only changed files are downloaded
   and the jar is one file. Smaller patches would need the jar split or binary differences. That is a bigger change.
2. **Updates are trusted because they come from this repository over HTTPS.** Anyone who can publish releases here can
   send players a launcher. A signing key held only by you would protect against a stolen GitHub account. Not done.
3. **Players on launcher 1.1.3** do not get this. They need the new download once.
4. **Prism Launcher and Java** are not updated by the channel. A new version of either needs a new download.
