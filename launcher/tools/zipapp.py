#!/usr/bin/env python3
"""Zip a macOS .app keeping file modes and symlinks: zipapp.py OUT.zip "Name.app" """
import os, stat, sys, zipfile

out, top = sys.argv[1], sys.argv[2]
DATE = (2026, 1, 1, 0, 0, 0)
with zipfile.ZipFile(out, 'w', zipfile.ZIP_DEFLATED) as z:
    for root, dirs, files in os.walk(top):
        dirs.sort()
        zi = zipfile.ZipInfo(root.rstrip('/') + '/', date_time=DATE)
        zi.create_system = 3
        zi.external_attr = (stat.S_IFDIR | 0o755) << 16
        z.writestr(zi, b'')
        for f in sorted(files):
            p = os.path.join(root, f)
            zi = zipfile.ZipInfo(p, date_time=DATE)
            zi.create_system = 3
            if os.path.islink(p):
                zi.external_attr = (stat.S_IFLNK | 0o777) << 16
                z.writestr(zi, os.readlink(p))
                continue
            zi.external_attr = (stat.S_IFREG | (os.stat(p).st_mode & 0o777)) << 16
            zi.compress_type = zipfile.ZIP_STORED if f.endswith(('.jar', '.zip', '.gz')) else zipfile.ZIP_DEFLATED
            with open(p, 'rb') as fh:
                z.writestr(zi, fh.read())
