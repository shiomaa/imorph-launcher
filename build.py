#!/usr/bin/env python3
"""Run the portable test suite and build the Windows x64 launcher and setup."""
import argparse
import gzip
import hashlib
import os
from pathlib import Path
import re
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parent
CORE = 'site.go view.go updateguard.go manifest.go addons.go mega.go site_links.go layout.go raster.go settings_helpers.go profiles.go selfupdate.go'.split()
TESTS = 'site_test.go view_test.go updateguard_test.go manifest_test.go addons_test.go mega_test.go layout_test.go raster_test.go settings_helpers_test.go profiles_test.go selfupdate_test.go'.split()
WINDOWS = 'main.go native_layout.go native_icons.go native_message.go profile_windows.go selfupdate_windows.go'.split()
FLAGS = ['-trimpath', '-ldflags=-s -w -H=windowsgui']

def run(args, cwd=ROOT, env=None):
    subprocess.run(args, cwd=cwd, env=env, check=True)

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--test-only', action='store_true')
    args = parser.parse_args()
    run(['go', 'test', '-v', *CORE, *TESTS])
    run(['go', 'test', 'layout.go', 'layout_test.go', '-run', '^        return
    env = dict(os.environ, GOOS='windows', GOARCH='amd64', CGO_ENABLED='0')
    dest = ROOT / 'dist'
    dest.mkdir(exist_ok=True)
    source = (ROOT / 'selfupdate.go').read_text(encoding='utf-8')
    version = re.search(r'\blauncherVersion\s*=\s*"([0-9.]+)"', source).group(1)
    with tempfile.TemporaryDirectory(prefix='imorph-build-') as name:
        temp = Path(name)
        exe = temp / 'iMorphLauncher.exe'
        run(['go', 'build', *FLAGS, '-o', str(exe), *CORE, *WINDOWS], env=env)
        payload = exe.read_bytes()
        digest = hashlib.sha256(payload).hexdigest()
        setup = (ROOT / 'setup/main.go').read_text(encoding='utf-8')
        setup, count = re.subn(r'const expected = "[0-9a-f]{64}"', f'const expected = "{digest}"', setup)
        if count != 1:
            raise RuntimeError('Expected exactly one installer payload hash')
        (temp / 'main.go').write_text(setup, encoding='utf-8')
        (temp / 'launcher.exe.gz').write_bytes(gzip.compress(payload, mtime=0))
        installer = dest / f'iMorphLauncher_Setup_{version}.exe'
        run(['go', 'build', *FLAGS, '-o', str(installer), 'main.go'], cwd=temp, env=env)
        (dest / exe.name).write_bytes(payload)
        (dest / 'SHA256SUMS.txt').write_text(''.join(f'{hashlib.sha256(p.read_bytes()).hexdigest()}  {p.name}\n' for p in (dest / exe.name, installer)), encoding='utf-8')
    print(f'Build complete: {dest}')

if __name__ == '__main__':
    main()
, '-bench', 'BenchmarkShellLayout', '-benchmem', '-benchtime=100ms'])
    if args.test_only:
        return
    env = dict(os.environ, GOOS='windows', GOARCH='amd64', CGO_ENABLED='0')
    dest = ROOT / 'dist'
    dest.mkdir(exist_ok=True)
    source = (ROOT / 'selfupdate.go').read_text(encoding='utf-8')
    version = re.search(r'\blauncherVersion\s*=\s*"([0-9.]+)"', source).group(1)
    with tempfile.TemporaryDirectory(prefix='imorph-build-') as name:
        temp = Path(name)
        exe = temp / 'iMorphLauncher.exe'
        run(['go', 'build', *FLAGS, '-o', str(exe), *CORE, *WINDOWS], env=env)
        payload = exe.read_bytes()
        digest = hashlib.sha256(payload).hexdigest()
        setup = (ROOT / 'setup/main.go').read_text(encoding='utf-8')
        setup, count = re.subn(r'const expected = "[0-9a-f]{64}"', f'const expected = "{digest}"', setup)
        if count != 1:
            raise RuntimeError('Expected exactly one installer payload hash')
        (temp / 'main.go').write_text(setup, encoding='utf-8')
        (temp / 'launcher.exe.gz').write_bytes(gzip.compress(payload, mtime=0))
        installer = dest / f'iMorphLauncher_Setup_{version}.exe'
        run(['go', 'build', *FLAGS, '-o', str(installer), 'main.go'], cwd=temp, env=env)
        (dest / exe.name).write_bytes(payload)
        (dest / 'SHA256SUMS.txt').write_text(''.join(f'{hashlib.sha256(p.read_bytes()).hexdigest()}  {p.name}\n' for p in (dest / exe.name, installer)), encoding='utf-8')
    print(f'Build complete: {dest}')

if __name__ == '__main__':
    main()
