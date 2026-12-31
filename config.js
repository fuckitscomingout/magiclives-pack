// The only place with the version, the addresses, the sizes and the checksums of the downloads.
// launcher/tools/make-downloads.py writes this file.
export const config = {
  "version": "1.0.1",
  "minecraft": "1.20.1",
  "downloads": {
    "windows": {
      "file": "FleshCraft-Windows.exe",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-1.0.1/FleshCraft-Windows.exe",
      "bytes": 357091740,
      "sha256": "774fd426a4871bf53902bd82afb9a7004787927d5a27edbddbe73cb6e70125dc"
    },
    "mac": {
      "file": "FleshCraft-Mac.zip",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-1.0.1/FleshCraft-Mac.zip",
      "bytes": 411584749,
      "sha256": "e2edca3a7d3eaafd4b488488278899ff726fb87c5915b8239e3072ba4f2d21a8"
    },
    "linux": {
      "file": "FleshCraft-Linux.tar.gz",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-1.0.1/FleshCraft-Linux.tar.gz",
      "bytes": 379009756,
      "sha256": "f7fc1a9d9e6387773f771e8e2b21112b41df32c3b44638819cdce993939b3cb7"
    }
  }
};
