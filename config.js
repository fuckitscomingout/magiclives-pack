// The only place with the version, the addresses, the sizes and the checksums of the downloads.
// launcher/tools/make-downloads.py writes this file.
export const config = {
  "version": "1.0.2",
  "minecraft": "1.20.1",
  "downloads": {
    "windows": {
      "file": "FleshCraft-Windows.exe",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-1.0.2/FleshCraft-Windows.exe",
      "bytes": 366885671,
      "sha256": "6f6e49b45ec0e0c5467e341663d13018a0c8e32a1b5415b98aef58878b6fc4a7"
    },
    "mac": {
      "file": "FleshCraft-Mac.zip",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-1.0.2/FleshCraft-Mac.zip",
      "bytes": 421378681,
      "sha256": "9a0e9eae0820e4abda495e078acea20e0bf8945fc5af26cb8b177d9bfa1e7996"
    },
    "linux": {
      "file": "FleshCraft-Linux.tar.gz",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-1.0.2/FleshCraft-Linux.tar.gz",
      "bytes": 388624959,
      "sha256": "e2b122cc28085d81aa6e44d557aaf0e3fe6ca5ccf06908a6d66643a13ca7d9da"
    }
  }
};
