// The only place with the version, the addresses, the sizes and the checksums of the downloads.
// launcher/tools/make-downloads.py writes this file.
export const config = {
  "version": "0.9.1.2",
  "minecraft": "1.20.1",
  "downloads": {
    "windows": {
      "file": "FleshCraft-Windows.exe",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-0.9.1.2/FleshCraft-Windows.exe",
      "bytes": 242063801,
      "sha256": "4e2467fad1ffa4432934bfa6331f5970095b066790fae03ba1b4027e3f28f468"
    },
    "mac": {
      "file": "FleshCraft-Mac.zip",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-0.9.1.2/FleshCraft-Mac.zip",
      "bytes": 296563496,
      "sha256": "fa2a821028ec5a8e8b4b14b2c2ac1da02f64700bf2ebff1ae827624d6f1b86df"
    },
    "linux": {
      "file": "FleshCraft-Linux.tar.gz",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-0.9.1.2/FleshCraft-Linux.tar.gz",
      "bytes": 264982637,
      "sha256": "189c2a019ffec320dcd16a0ca634c85c21f775b5c3fa7d60a14cec1a2ee467a7"
    }
  }
};
