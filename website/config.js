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
      "sha256": "6aec37ec58589b8bab775c58722722d07d4d3fb1c97ce5884193c0cb8e0d7ca8"
    },
    "mac": {
      "file": "FleshCraft-Mac.zip",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-0.9.1.2/FleshCraft-Mac.zip",
      "bytes": 296563454,
      "sha256": "78193452e145fbaf52efb0ed9db8e0cac981d5cfbfe03c944ba4ba4502729560"
    },
    "linux": {
      "file": "FleshCraft-Linux.tar.gz",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-0.9.1.2/FleshCraft-Linux.tar.gz",
      "bytes": 264982606,
      "sha256": "5b3a4399eebb990bf15e3a000f46856fd8057f445f854ba5fb8a29c8477313fb"
    }
  }
};
