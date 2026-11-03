#!/usr/bin/env python3
"""Run every lesson's main program or asserted Go Example in its own module."""
import json
import os
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def main() -> int:
    manifest = json.loads((ROOT / 'curriculum.json').read_text())
    env = dict(os.environ, GOWORK='off', GOTOOLCHAIN='local')
    total = 0
    for track in manifest['tracks']:
        base = ROOT / track['slug']
        for lesson in track['lessons']:
            lid = lesson['id'].lower()
            lab = base / 'labs' / lid
            source = '\n'.join(path.read_text() for path in lab.glob('*.go')
                               if not path.name.endswith('_test.go'))
            if re.search(r'^package main\s*$', source, re.M):
                command = ['go', 'run', './labs/' + lid]
            else:
                tests = '\n'.join(path.read_text() for path in lab.glob('*_test.go'))
                if not re.search(r'^func Example\w*\(', tests, re.M):
                    print(f'{lid}: no main or runnable Example', file=sys.stderr)
                    return 1
                command = ['go', 'test', '-count=1', '-run', '^Example', './labs/' + lid]
            result = subprocess.run(command, cwd=base, env=env, text=True,
                                    capture_output=True, timeout=60, check=False)
            if result.returncode:
                print(f'{lid}: sample execution failed\n{result.stdout}\n{result.stderr}', file=sys.stderr)
                return 1
            print(f"{lesson['id']}: {' '.join(command)} OK")
            total += 1
    print(f'Runnable examples OK: {total} lessons')
    return 0


if __name__ == '__main__':
    sys.exit(main())
