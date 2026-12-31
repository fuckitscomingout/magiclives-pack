// The only place with the version, the addresses, the sizes and the checksums of the downloads.
// launcher/tools/make-downloads.py writes this file.
export const config = {
  "version": "1.0.0",
  "minecraft": "1.20.1",
  "downloads": {
    "windows": {
      "file": "FleshCraft-Windows.exe",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-1.0.0/FleshCraft-Windows.exe",
      "bytes": 354502395,
      "sha256": "5fea6c64244c5e2d02dffabb46542da247bc64291a8874bee2a28f3f01196886"
    },
    "mac": {
      "file": "FleshCraft-Mac.zip",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-1.0.0/FleshCraft-Mac.zip",
      "bytes": 408995411,
      "sha256": "b8649a0054f455173ad9a0e8565f2bd55e6677a47ee3c66dc4ef3385cd5cd332"
    },
    "linux": {
      "file": "FleshCraft-Linux.tar.gz",
      "url": "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-1.0.0/FleshCraft-Linux.tar.gz",
      "bytes": 376191325,
      "sha256": "f5b3ce8ee94db4c7fe9b1121fb8e71a1b483527840ee7148b93857023f9f800d"
    }
  }
};
