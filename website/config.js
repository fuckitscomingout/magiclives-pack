// The only place with the version, the addresses, the sizes and the checksums of the downloads.
// launcher/tools/make-downloads.py writes this file.
export const config = {
  "version": "0.9.1.2",
  "minecraft": "1.20.1",
  "downloads": {
    "windows": {
      "file": "FleshCraft-Windows.exe",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-0.9.1.2/FleshCraft-Windows.exe",
      "bytes": 242061765,
      "sha256": "b69da985923f9e1dd287b805a7f14da9c9c1958f2b681c42e46c881ff46e95eb"
    },
    "mac": {
      "file": "FleshCraft-Mac.zip",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-0.9.1.2/FleshCraft-Mac.zip",
      "bytes": 296562434,
      "sha256": "3bbb42a32859e16b0327801d82c5f5fd69f28e5359a3e9648b5e99b8749b21db"
    },
    "linux": {
      "file": "FleshCraft-Linux.tar.gz",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-0.9.1.2/FleshCraft-Linux.tar.gz",
      "bytes": 264982173,
      "sha256": "021af2f4046133a3415f63da1555bf064bd349ef2c1dd661d88074e31992d78e"
    }
  }
};
