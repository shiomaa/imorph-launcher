#!/usr/bin/env python3
"""Run the portable test suite and build the Windows x64 launcher and setup."""
import argparse
import gzip
import hashlib
import os
from pathlib import Path
import re
import shutil
from tools.icon_resources import make_resources, verify_resources
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parent
CORE = 'site.go view.go updateguard.go manifest.go addons.go addon_transaction.go mega.go site_links.go layout.go raster.go settings_helpers.go profiles.go selfupdate.go artwork.go paths.go locale.go diagnostic_locale.go launcher_locale.go version.go external_transaction.go'.split()
TESTS = 'site_test.go view_test.go updateguard_test.go manifest_test.go addons_test.go addon_transaction_test.go mega_test.go layout_test.go raster_test.go settings_helpers_test.go profiles_test.go selfupdate_test.go artwork_test.go locale_test.go external_transaction_test.go'.split()
WINDOWS = 'main.go native_layout.go native_icons.go native_message.go profile_windows.go selfupdate_windows.go artwork_windows.go install_lock_windows.go'.split()
FLAGS = ['-trimpath', '-ldflags=-s -w -H=windowsgui']

def run(args, cwd=ROOT, env=None):
    subprocess.run(args, cwd=cwd, env=env, check=True)

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--test-only', action='store_true')
    args = parser.parse_args()
    run(['go', 'test', '-v', *CORE, *TESTS])
    run(['go', 'test', '-v', 'paths.go', 'locale.go', 'diagnostic_locale.go', 'setup_locale.go', 'version.go', 'setup_install_files.go', 'setup_install_files_test.go'])
    run(['go', 'test', 'layout.go', 'layout_test.go', '-run', '^$', '-bench', 'BenchmarkShellLayout', '-benchmem', '-benchtime=100ms'])
    if args.test_only:
        return
    env = dict(os.environ, GOOS='windows', GOARCH='amd64', CGO_ENABLED='0', GO111MODULE='off')
    dest = ROOT / 'dist'
    dest.mkdir(exist_ok=True)
    source = (ROOT / 'version.go').read_text(encoding='utf-8')
    version = re.search(r'\blauncherVersion\s*=\s*"([0-9.]+)"', source).group(1)
    with tempfile.TemporaryDirectory(prefix='imorph-build-') as name:
        temp = Path(name)
        resource, expected_icons = make_resources(ROOT, temp)
        # Named-file Go builds omit .syso resources. Stage the exact source
        # list and build the package so the linker includes the resource.
        launcher_src = temp / 'launcher'
        launcher_src.mkdir()
        for filename in CORE + WINDOWS:
            shutil.copyfile(ROOT / filename, launcher_src / filename)
        shutil.copyfile(resource, launcher_src / 'icon.syso')
        exe = temp / 'iMorphLauncher.exe'
        run(['go', 'build', *FLAGS, '-o', str(exe), '.'], cwd=launcher_src, env=env)
        verify_resources(exe, expected_icons)
        payload = exe.read_bytes()
        digest = hashlib.sha256(payload).hexdigest()
        setup = (ROOT / 'setup/main.go').read_text(encoding='utf-8')
        setup, count = re.subn(r'const expected = "[0-9a-f]{64}"', f'const expected = "{digest}"', setup)
        if count != 1:
            raise RuntimeError('Expected exactly one installer payload hash')
        setup_src = temp / 'setup'
        setup_src.mkdir()
        (setup_src / 'main.go').write_text(setup, encoding='utf-8')
        shutil.copyfile(ROOT / 'install_lock_windows.go', setup_src / 'install_lock_windows.go')
        shutil.copyfile(ROOT / 'paths.go', setup_src / 'paths.go')
        shutil.copyfile(ROOT / 'locale.go', setup_src / 'locale.go')
        shutil.copyfile(ROOT / 'diagnostic_locale.go', setup_src / 'diagnostic_locale.go')
        shutil.copyfile(ROOT / 'version.go', setup_src / 'version.go')
        shutil.copyfile(ROOT / 'setup_locale.go', setup_src / 'setup_locale.go')
        shutil.copyfile(ROOT / 'setup_install_files.go', setup_src / 'install_files.go')
        (setup_src / 'launcher.exe.gz').write_bytes(gzip.compress(payload, mtime=0))
        shutil.copyfile(resource, setup_src / 'icon.syso')
        installer = dest / f'iMorphLauncher_Setup_{version}.exe'
        run(['go', 'build', *FLAGS, '-o', str(installer), '.'], cwd=setup_src, env=env)
        verify_resources(installer, expected_icons)
        (dest / exe.name).write_bytes(payload)
        (dest / 'SHA256SUMS.txt').write_text(''.join(f'{hashlib.sha256(p.read_bytes()).hexdigest()}  {p.name}\n' for p in (dest / exe.name, installer)), encoding='utf-8')
    print(f'Build complete: {dest}')

if __name__ == '__main__':
    main()
