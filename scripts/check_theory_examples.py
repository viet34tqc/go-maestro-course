#!/usr/bin/env python3
"""Run standalone theory programs and compare their documented output."""
from concurrent.futures import ThreadPoolExecutor
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
from check_course import ROOT, theory_programs


def expected_output(code):
    lines = code.splitlines()
    for i, line in enumerate(lines):
        m = re.match(r'^\s*// Output:\s?(.*)$', line)
        if not m:
            continue
        result = [m.group(1)] if m.group(1) else []
        for line in lines[i+1:]:
            m = re.match(r'^\s*// ?(.*)$', line)
            if not m:
                break
            result.append(m.group(1))
        return '\n'.join(result).rstrip('\n') + '\n'
    return None


def run_example(task):
    path, number, code = task
    label = f'{path.relative_to(ROOT)}:{number}'
    expected = expected_output(code)
    if expected is None:
        return label, 'missing // Output: comment'
    env = dict(os.environ, GOWORK='off', GOTOOLCHAIN='local', GOPROXY='off')
    with tempfile.TemporaryDirectory(prefix='go-course-theory-') as tmp:
        source = Path(tmp)/'main.go'
        source.write_text(code)
        try:
            result = subprocess.run(['go','run','-buildvcs=false',str(source)],cwd=tmp,
                                    env=env,text=True,capture_output=True,timeout=45)
        except subprocess.TimeoutExpired:
            return label, 'timed out after 45s'
    if result.returncode:
        return label, 'go run failed: '+result.stderr
    if result.stdout != expected:
        return label, f'expected {expected!r}; got {result.stdout!r}'
    return label, None


def main():
    manifest = json.loads((ROOT/'curriculum.json').read_text())
    tasks, failures = [], []
    for track in manifest['tracks']:
        for lesson in track['lessons']:
            path = ROOT/track['slug']/'lessons'/(lesson['id'].lower()+'.md')
            programs = theory_programs(path.read_text())
            if not programs:
                failures.append((str(path.relative_to(ROOT)),'no standalone theory program'))
            tasks.extend((path,i,code) for i,code in enumerate(programs,1))
    with ThreadPoolExecutor(max_workers=4) as pool:
        for label,error in pool.map(run_example,tasks):
            if error:
                failures.append((label,error))
    for label,error in failures:
        print(f'{label}: {error}')
    if failures:
        print(f'FAILED: {len(failures)} theory example issues')
        return 1
    print(f'Theory examples OK: {len(tasks)} programs across {manifest["expected_lesson_count"]} lessons; output matched')
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
