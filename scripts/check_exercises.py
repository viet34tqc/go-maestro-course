#!/usr/bin/env python3
"""Prove pristine starter suites fail at test runtime, not during compilation."""
from __future__ import annotations

import json
import os
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def is_runtime_failure(event: dict) -> bool:
    # A panic in a worker goroutine terminates the test binary without the
    # usual per-test Action=fail. go test still attributes its output to the
    # active test. Recognize only the deliberate starter panic in that case.
    if not event.get('Test'):
        return False
    return (event.get('Action') == 'fail' or
            (event.get('Action') == 'output' and
             event.get('Output', '').startswith('panic: exercise not implemented')))


def main() -> int:
    manifest = json.loads((ROOT / 'curriculum.json').read_text())
    env = dict(os.environ, GOWORK='off', GOTOOLCHAIN='local')
    errors = []
    total = 0
    for track in manifest['tracks']:
        expected = {f"{track['module']}/exercises/{lesson['id'].lower()}"
                    for lesson in track['lessons']}
        command = ['go', 'test', '-p', '2', '-json', '-tags', 'exercise',
                   '-count=1', './exercises/...']
        result = subprocess.run(command, cwd=ROOT / track['slug'], env=env,
                                text=True, capture_output=True, check=False)
        failed_tests = set()
        failed_packages = set()
        passed_packages = set()
        build_failure = False
        for line in result.stdout.splitlines():
            try:
                event = json.loads(line)
            except json.JSONDecodeError:
                continue
            package = event.get('Package', '')
            if is_runtime_failure(event):
                failed_tests.add(package)
            if event.get('Action') == 'fail':
                (failed_tests if event.get('Test') else failed_packages).add(package)
            if event.get('Action') == 'pass' and not event.get('Test'):
                passed_packages.add(package)
            if event.get('Action') == 'build-fail':
                build_failure = True
        if build_failure or '[build failed]' in result.stdout or '[setup failed]' in result.stdout:
            errors.append(f"{track['slug']}: build/setup failure is not an expected exercise failure")
        for package in sorted(expected):
            if package not in failed_tests or package not in failed_packages:
                errors.append(f'{package}: expected a failing acceptance test and package')
        if passed_packages & expected:
            errors.append(f"{track['slug']}: starters already pass: {sorted(passed_packages & expected)}")
        if result.returncode == 0:
            errors.append(f"{track['slug']}: pristine exercise suites unexpectedly green")
        if expected - failed_tests or build_failure:
            print(result.stderr[-4000:], file=sys.stderr)
            print(result.stdout[-6000:], file=sys.stderr)
        total += len(expected & failed_tests & failed_packages)
        print(f"{track['slug']}: {len(expected & failed_tests & failed_packages)}/{len(expected)} starters fail at test runtime")
    if errors:
        print('\n'.join(errors), file=sys.stderr)
        return 1
    print(f'Exercise contracts OK: {total} intentionally unfinished starters')
    return 0


if __name__ == '__main__':
    sys.exit(main())
