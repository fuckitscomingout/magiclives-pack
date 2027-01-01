// The only place with the version, the addresses, the sizes and the checksums of the downloads.
// launcher/tools/make-downloads.py writes this file.
export const config = {
  "version": "1.0.4",
  "minecraft": "1.20.1",
  "downloads": {
    "windows": {
      "file": "FleshCraft-Windows.exe",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-1.0.4/FleshCraft-Windows.exe",
      "bytes": 402444432,
      "sha256": "be4f08b12099fce3fc1ce956b626f9c81387042a3b63341e3164152ec8abbd92"
    },
    "mac": {
      "file": "FleshCraft-Mac.zip",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-1.0.4/FleshCraft-Mac.zip",
      "bytes": 457202595,
      "sha256": "a61367392839415cbd9aeaaf4b77482a61e50f16cc9ab95ffad7fd0628c0e834"
    },
    "linux": {
      "file": "FleshCraft-Linux.tar.gz",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-1.0.4/FleshCraft-Linux.tar.gz",
      "bytes": 423657640,
      "sha256": "781818c8443698c80428d4ab17f4ae9a2c4195c53225b4054c142baf41a98ffc"
    }
  }
};
