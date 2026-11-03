#!/usr/bin/env python3
"""Check that reference implementations satisfy the student acceptance suites.

Work only on temporary module copies. Original lessons and student work are never
overwritten. This verifies the relationship between solutions and exercises,
not just the reference implementation's own tests.
"""
from __future__ import annotations

import json
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def copy_reference(source: Path, destination: Path, module: str, lid: str) -> None:
    """Transplant code and embed fixtures while keeping acceptance tests intact."""
    for path in destination.rglob('*.go'):
        if not path.name.endswith('_test.go'):
            path.unlink()
    for path in source.rglob('*'):
        if not path.is_file() or path.name.endswith('_test.go') or '__pycache__' in path.parts:
            continue
        target = destination / path.relative_to(source)
        target.parent.mkdir(parents=True, exist_ok=True)
        if path.suffix == '.go':
            content = path.read_text().replace(
                f'"{module}/labs/{lid}/', f'"{module}/exercises/{lid}/')
            target.write_text(content)
        else:
            shutil.copy2(path, target)


def main() -> int:
    manifest = json.loads((ROOT / 'curriculum.json').read_text())
    env = dict(os.environ, GOWORK='off', GOTOOLCHAIN='local')
    total = 0
    with tempfile.TemporaryDirectory(prefix='go-maestro-solutions-') as temporary:
        for track in manifest['tracks']:
            module = Path(temporary) / track['slug']
            shutil.copytree(ROOT / track['slug'], module,
                            ignore=shutil.ignore_patterns('__pycache__', '*.out', '*.test'))
            for lesson in track['lessons']:
                lid = lesson['id'].lower()
                source = module / 'labs' / lid
                destination = module / 'exercises' / lid
                references = [path for path in source.rglob('*.go')
                              if not path.name.endswith('_test.go')]
                if not references:
                    print(f'{lid}: no reference source', file=sys.stderr)
                    return 1
                copy_reference(source, destination, track['module'], lid)
            command = ['go', 'test', '-p', '2', '-tags', 'exercise',
                       '-count=1', './exercises/...']
            result = subprocess.run(command, cwd=module, env=env, text=True,
                                    capture_output=True, check=False)
            if result.returncode:
                print(f"{track['slug']}: reference does not satisfy acceptance tests", file=sys.stderr)
                print(result.stdout[-12000:], file=sys.stderr)
                print(result.stderr[-4000:], file=sys.stderr)
                return 1
            total += len(track['lessons'])
            print(f"{track['slug']}: {len(track['lessons'])} reference solutions satisfy acceptance suites")
    print(f'Solution contracts OK: {total} lessons; original student files unchanged')
    return 0


if __name__ == '__main__':
    sys.exit(main())
