# The FleshCraft download page

A static site: plain HTML, CSS and JavaScript modules. There is no build step, no server code, no tracking, and nothing is
loaded from other sites. The folder works on any static host and can be moved to a repository of its own as it is.

Look at it on your computer with `python3 -m http.server 8000` in this folder, then open http://localhost:8000. Opening
`index.html` directly does not work, because browsers do not load modules from files.

| File | Job |
| --- | --- |
| `config.js` | **the only place** with the version, download addresses, sizes and checksums |
| `guide.js` | the install steps, the help and the credits |
| `app.js` | the four screens: home, steps, guide, credits |
| `picture.js` | the small pictures in the steps |
| `licenses.txt` | whose work is in the downloads, and where its source code is |
| `art/` | the launcher's own drawing code and letters, unchanged copies of `launcher/assets/ui` |

Addresses: `#mac-3` is the third step on a Mac, `#guide-mac` the Mac guide on one page (also `windows` and `linux`), and
`#credits` the credits.

## New version

In the pack's repository:

    launcher/tools/make-downloads.py --mod magiclives-1.0.0.jar --version 1.0.0 --sources

This makes the downloads in `launcher/dist/downloads` and rewrites `config.js` and `licenses.txt`. It publishes nothing.

## Going live

1. Run the command above with the final mod. Test all three downloads.
2. Commit the new `config.js` and `licenses.txt`.
3. On GitHub, make a release with the tag `fleshcraft-1.0.0`. Attach `FleshCraft-Windows.exe`, `FleshCraft-Mac.zip`,
   `FleshCraft-Linux.tar.gz`, `FleshCraft-Sources.zip` and `SHA256SUMS`. **Turn off "Set as the latest release"**: the
   older launcher finds its updates through "latest". With the command line:

       cd launcher/dist/downloads
       gh release create fleshcraft-1.0.0 --latest=false --title "FleshCraft 1.0.0" FleshCraft-* SHA256SUMS

4. Open every address in `config.js` once and compare the checksum of the file with the one in there.
5. Publish this folder as it is.
6. Open the site on a computer and a phone, press DOWNLOAD, and follow the steps.

If something is wrong with the downloads later, put the earlier `config.js` back and publish the folder again. Keep the
files of a release as they are: a changed file no longer has the checksum on the site.
