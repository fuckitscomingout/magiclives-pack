#!/usr/bin/env python3
"""Join Mach-O programs into one universal (fat) file: lipo.py OUT IN1 IN2 ..."""
import struct, sys

out, ins = sys.argv[1], sys.argv[2:]
slices = []
for p in ins:
    b = open(p, 'rb').read()
    magic, cputype, cpusub = struct.unpack_from('<III', b, 0)
    if magic != 0xFEEDFACF:
        sys.exit(p + ': not a 64-bit Mach-O file')
    slices.append((cputype, cpusub & 0x00FFFFFF, b))
ALIGN = 14  # 16 KiB
HDR = 4096
off = HDR
entries = b''
body = b''
for cputype, cpusub, b in slices:
    off = (off + (1 << ALIGN) - 1) & ~((1 << ALIGN) - 1)
    entries += struct.pack('>iiIII', cputype, cpusub, off, len(b), ALIGN)
    body += b'\0' * (off - HDR - len(body)) + b
    off += len(b)
data = struct.pack('>II', 0xCAFEBABE, len(slices)) + entries
data += b'\0' * (HDR - len(data)) + body
open(out, 'wb').write(data)
