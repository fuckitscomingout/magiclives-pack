// The only place with the version, the addresses, the sizes and the checksums of the downloads.
// launcher/tools/make-downloads.py writes this file.
export const config = {
  "version": "0.9.1.2",
  "minecraft": "1.20.1",
  "downloads": {
    "windows": {
      "file": "FleshCraft-Windows.exe",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-0.9.1.2/FleshCraft-Windows.exe",
      "bytes": 242063813,
      "sha256": "15e3e2d5a1e41a65638294a35252d5f2d2944c63953119344536c2f6eaecc2c3"
    },
    "mac": {
      "file": "FleshCraft-Mac.zip",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-0.9.1.2/FleshCraft-Mac.zip",
      "bytes": 296563349,
      "sha256": "1483e12db7f1620530ba0919f21519ba0a9f0cab3063afbe339b68bbd2203d78"
    },
    "linux": {
      "file": "FleshCraft-Linux.tar.gz",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-0.9.1.2/FleshCraft-Linux.tar.gz",
      "bytes": 264982632,
      "sha256": "dfad7e7951b35780e96ecc1cec01efd7cd68bfb3a679be529ce77dd63c19b8c7"
    }
  }
};
