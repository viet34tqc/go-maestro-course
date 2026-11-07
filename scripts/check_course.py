#!/usr/bin/env python3
"""Validate the course manifest, lesson contract, local links and formatting."""
from __future__ import annotations

import argparse
import json
import re
import subprocess
import sys
import unicodedata
from pathlib import Path
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parents[1]
HEADINGS = (
    'Mục tiêu', 'Cần biết trước', 'Lý thuyết', 'Code mẫu',
    'Khi nào dùng và cần chú ý gì?', 'Bài tập', 'Chạy thử',
    'Liên hệ Maestro', 'Đọc thêm',
)


def theory_programs(text: str) -> list[str]:
    match = re.search(r'^## Lý thuyết\s*\n(.*?)(?=^## |\Z)', text, re.M | re.S)
    if not match:
        return []
    return [code for code in re.findall(r'^```go\s*\n(.*?)^```\s*$', match.group(1), re.M | re.S)
            if re.search(r'^package main\s*$', code, re.M)]


def strip_fences(text: str, path: Path, errors: list[str]) -> str:
    marker = None
    output = []
    for number, line in enumerate(text.splitlines(), 1):
        match = re.match(r'^\s*(`{3,}|~{3,})', line)
        if match:
            token = match.group(1)
            if marker is None:
                marker = (token[0], len(token), number)
            elif token[0] == marker[0] and len(token) >= marker[1]:
                marker = None
            output.append('')
        elif marker is None:
            output.append(line)
    if marker:
        errors.append(f'{path}: unclosed code fence at line {marker[2]}')
    return '\n'.join(output)


def headings_in(text: str) -> set[str]:
    return {unicodedata.normalize('NFC', line[3:].strip())
            for line in text.splitlines() if line.startswith('## ')}


def check_links(path: Path, text: str, errors: list[str]) -> int:
    # Code spans can contain Go expressions such as First[T](nil), which are
    # not Markdown links. Keep a nonempty label for real [`code`](path) links.
    text = re.sub(r'(`+).*?\1', 'code', text)
    count = 0
    for match in re.finditer(r'(?<!!)\[[^\]\n]+\]\(([^)\n]+)\)', text):
        raw = match.group(1).strip()
        if raw.startswith('<'):
            raw = raw[1:raw.index('>')]
        else:
            raw = re.split(r'\s+[\"\']', raw, maxsplit=1)[0]
        parsed = urlsplit(raw)
        if parsed.scheme or raw.startswith('//'):
            continue
        target = unquote(parsed.path)
        if not target:
            continue
        target = re.sub(r':\d+(?::\d+)?$', '', target)
        destination = Path(target) if target.startswith('/') else path.parent / target
        if not destination.exists():
            errors.append(f'{path.relative_to(ROOT)}: broken link {raw}')
        count += 1
    return count


def check_format(errors: list[str]) -> int:
    files = sorted(ROOT.rglob('*.go'))
    if not files:
        errors.append('No Go files found')
        return 0
    result = subprocess.run(['gofmt', '-l', *map(str, files)], text=True,
                            capture_output=True, check=False)
    if result.returncode:
        errors.append('gofmt failed: ' + result.stderr.strip())
    if result.stdout.strip():
        errors.append('Go files need formatting:\n' + result.stdout.strip())
    return len(files)


def check_outline(text: str, errors: list[str]) -> None:
    numbers = [int(value) for value in re.findall(r'^\|\s*(\d{2})\s*\|', text, re.M)]
    if sorted(numbers) != list(range(1, 51)):
        errors.append('Outline crosswalk must contain each item 01–50 exactly once')


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--format-only', action='store_true')
    args = parser.parse_args()
    errors: list[str] = []
    if args.format_only:
        total = check_format(errors)
        if errors:
            print('\n'.join(errors), file=sys.stderr)
            return 1
        print(f'Formatting OK: {total} Go files')
        return 0

    manifest = json.loads((ROOT / 'curriculum.json').read_text())
    lessons = 0
    seen = set()
    for name in ('README.md', 'LABS.md', 'GLOSSARY.md', 'COVERAGE.md',
                 'CAPSTONE.md', 'SOURCES.md', 'VERIFICATION.md', 'OUTLINE-CROSSWALK.md',
                 'OUTLINE-SOURCE.txt'):
        if not (ROOT / name).is_file():
            errors.append(f'Missing root document: {name}')
    for track in manifest['tracks']:
        base = ROOT / track['slug']
        if len(track['lessons']) != track.get('expected_count'):
            errors.append(f"Wrong lesson count for {track['slug']}")
        for name in ('README.md', 'go.mod'):
            if not (base / name).is_file():
                errors.append(f'Missing {base / name}')
        module_file = base / 'go.mod'
        if module_file.is_file():
            module = module_file.read_text()
            if f"module {track['module']}" not in module:
                errors.append(f'Wrong module name: {module_file}')
            if not re.search(r'^go 1\.25\.0\s*$', module, re.M):
                errors.append(f'Wrong Go floor: {module_file}')
            if re.search(r'^\s*require\b', module, re.M):
                errors.append(f'External dependencies in offline module: {module_file}')
        for lesson in track['lessons']:
            lid = lesson['id'].lower()
            if lid in seen:
                errors.append(f'Duplicate lesson ID: {lid}')
            seen.add(lid)
            lessons += 1
            lesson_file = base / 'lessons' / f'{lid}.md'
            answer_file = base / 'answers' / f'{lid}.md'
            for file in (lesson_file, answer_file):
                if not file.is_file():
                    errors.append(f'Missing {file}')
            if lesson_file.is_file():
                content = lesson_file.read_text()
                actual = headings_in(content)
                for required in HEADINGS:
                    if required not in actual:
                        errors.append(f'{lid}: missing lesson heading {required}')
                if not re.search(r'```go\b', content):
                    errors.append(f'{lid}: missing actual Go sample')
                if not theory_programs(content):
                    errors.append(f'{lid}: theory needs a complete Go example')
            if answer_file.is_file():
                actual = headings_in(answer_file.read_text())
                for required in ('Đáp án bài tập 1', 'Đáp án bài tập 2'):
                    if required not in actual:
                        errors.append(f'{lid}: missing answer heading {required}')
            lab = base / 'labs' / lid
            if not list(lab.glob('*.go')) or not list(lab.glob('*_test.go')):
                errors.append(f'{lid}: missing runnable lab or tests')
            starter = base / 'exercises' / lid
            if not list(starter.glob('*.go')):
                errors.append(f'{lid}: missing exercise starter')
            tests = list(starter.glob('*_test.go'))
            if not tests:
                errors.append(f'{lid}: missing acceptance tests')
            for test in tests:
                if not re.search(r'^//go:build exercise\s*$', test.read_text(), re.M):
                    errors.append(f'{lid}: acceptance test missing exercise build tag')
    if lessons != manifest.get('expected_lesson_count'):
        errors.append(f"Expected {manifest.get('expected_lesson_count')} lessons, got {lessons}")
    outline = ROOT / 'OUTLINE-CROSSWALK.md'
    if outline.is_file():
        check_outline(outline.read_text(), errors)

    links = 0
    documents = sorted(ROOT.rglob('*.md'))
    for path in documents:
        content = strip_fences(path.read_text(), path, errors)
        links += check_links(path, content, errors)
    if errors:
        print('\n'.join(errors), file=sys.stderr)
        print(f'FAILED: {len(errors)} issues', file=sys.stderr)
        return 1
    print(f'Content OK: {lessons} lessons, {len(documents)} Markdown files, {links} local links')
    return 0


if __name__ == '__main__':
    sys.exit(main())
