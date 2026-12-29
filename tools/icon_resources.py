"""Generate Windows x64 icon resources with Go and GNU windres.
Windres is build-time only; no new runtime dependencies.
"""
import os
import hashlib
from pathlib import Path
import struct
import subprocess

SIZES = (16, 24, 32, 48, 64, 128, 256)
GROUP_ID = 101

def pack(fmt, *values):
    return struct.pack('<' + fmt, *values)

def make_resources(root, temp):
    source = root / 'assets/imorph_icon.jpg'
    if hashlib.sha256(source.read_bytes()).hexdigest() != '3b4d11764bbd802f1b46c942d029118460b5691c5c71d08853865f6ba635efb7':
        raise RuntimeError('Icon source does not match the supplied JPEG')
    env = dict(os.environ, GO111MODULE='off')
    env.pop('GOOS', None)
    env.pop('GOARCH', None)
    subprocess.run(['go', 'run', str(root / 'tools/icon_pixels.go'),
                    str(root / 'assets/imorph_icon.jpg'), str(temp)],
                   cwd=root, env=env, check=True)
    images = {i: (temp / f'{size}.bin').read_bytes()
              for i, size in enumerate(SIZES, 1)}
    group = pack('HHH', 0, 1, len(SIZES)) + b''.join(
        pack('BBBBHHIH', size % 256, size % 256, 0, 0, 1, 32,
             len(images[i]), i) for i, size in enumerate(SIZES, 1))
    types = {3: images, 14: {GROUP_ID: group}}  # RT_ICON and RT_GROUP_ICON
    # Use the standard Windows resource compiler instead of a handwritten
    # COFF directory. A .res stream needs no C preprocessor or SDK headers.
    def res_entry(kind, ident, language, data):
        header = pack('IIHHHHIHHII', len(data), 32,
                      0xffff, kind, 0xffff, ident, 0, 0x1030, language, 0, 0)
        return header + data + bytes(-len(data) % 4)

    # Required null resource header has all metadata fields zero.
    null_header = pack('IIHHHHIHHII', 0, 32, 0xffff, 0, 0xffff, 0,
                       0, 0, 0, 0, 0)
    res = temp / 'icon.res'
    res.write_bytes(null_header + b''.join(
        res_entry(kind, ident, 1033, data)
        for kind, items in types.items() for ident, data in items.items()))
    path = temp / 'icon.syso'
    compiler = os.environ.get('WINDRES', 'x86_64-w64-mingw32-windres')
    subprocess.run([compiler, '-J', 'res', '-O', 'coff', '-F', 'pe-x86-64',
                    '-i', str(res), '-o', str(path)], check=True)
    return path, types

def verify_resources(exe, expected):
    """Check linked PE resource directory and every frame, not just file bytes."""
    data = exe.read_bytes()
    def read(fmt, at):
        return struct.unpack_from('<'+fmt, data, at)
    pe, = read('I', 60)
    if data[pe:pe+4] != b'PE\x00\x00':
        raise RuntimeError('Invalid PE signature')
    machine, count, _, _, _, optsize, _ = read('HHIIIHH', pe+4)
    optional = pe+24
    if machine != 0x8664 or read('H', optional)[0] != 0x20b:
        raise RuntimeError('Expected Windows x64 PE')
    rva, resource_size = read('II', optional+112+2*8)
    sections = []
    for i in range(count):
        at = optional+optsize+i*40
        virtual_size, address, raw_size, raw_at = read('IIII', at+8)
        sections.append((address, raw_size, raw_at))
    def raw(address, size):
        for start, n, offset in sections:
            if start <= address and address+size <= start+n:
                return offset+address-start
        raise RuntimeError('Invalid PE resource RVA')
    if not rva or not resource_size:
        raise RuntimeError('Missing PE resources')
    base = raw(rva, resource_size)
    def entries(offset):
        _, _, _, _, named, ids = read('IIHHHH', base+offset)
        return dict(read('II', base+offset+16+i*8) for i in range(named+ids))
    def directory(value):
        if not value & 0x80000000:
            raise RuntimeError('Expected resource directory')
        return value & 0x7fffffff
    root = entries(0)
    for kind, items in expected.items():
        children = entries(directory(root[kind]))
        for ident, want in items.items():
            langs = entries(directory(children[ident]))
            leaf = langs[1033]
            address, length, _, _ = read('IIII', base+leaf)
            at = raw(address, length)
            if data[at:at+length] != want:
                raise RuntimeError(f'Incorrect icon resource: {kind}/{ident}')
    print(f'PASS: {exe.name} contains all {len(SIZES)} embedded icon sizes')
