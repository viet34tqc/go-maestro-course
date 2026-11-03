"""Behavior checks for the course validator; run with unittest discover."""
import importlib.util
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

SPEC = importlib.util.spec_from_file_location(
    'course_validator', Path(__file__).with_name('check_course.py'))
VALIDATOR = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(VALIDATOR)


class CourseValidatorTests(unittest.TestCase):
    def test_unclosed_fence_is_reported(self):
        errors = []
        VALIDATOR.strip_fences('# Intro\n```go\nfunc main() {}', Path('a.md'), errors)
        self.assertEqual(len(errors), 1)
        self.assertIn('line 2', errors[0])

    def test_shorter_fence_inside_markdown_sample_does_not_close_outer(self):
        errors = []
        text = 'before\n````markdown\n```go\nsample\n```\n````\nafter'
        result = VALIDATOR.strip_fences(text, Path('a.md'), errors)
        self.assertEqual(errors, [])
        self.assertIn('before', result)
        self.assertIn('after', result)
        self.assertNotIn('sample', result)

    def test_links_check_relative_and_absolute_source_paths(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / 'answer.md').write_text('# Answer')
            source = root / 'sample.go'
            source.write_text('package sample\n')
            page = root / 'lesson.md'
            errors = []
            with patch.object(VALIDATOR, 'ROOT', root):
                count = VALIDATOR.check_links(
                    page,
                    f'[answer](answer.md) [source]({source}:12) [docs](https://go.dev/)',
                    errors,
                )
            self.assertEqual(count, 2)
            self.assertEqual(errors, [])

    def test_missing_link_is_not_accepted(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            errors = []
            with patch.object(VALIDATOR, 'ROOT', root):
                VALIDATOR.check_links(root / 'lesson.md', '[missing](absent.md)', errors)
            self.assertEqual(len(errors), 1)
            self.assertIn('absent.md', errors[0])

    def test_inline_go_generics_are_not_links(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            errors = []
            with patch.object(VALIDATOR, 'ROOT', root):
                count = VALIDATOR.check_links(
                    root / 'lesson.md', 'Gọi `First[T](nil)` hoặc ``As[io.Reader](x)``.', errors)
            self.assertEqual(count, 0)
            self.assertEqual(errors, [])

    def test_inline_code_in_a_real_link_label_does_not_hide_link(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / 'go.mod').write_text('module example.com/demo\n')
            errors = []
            with patch.object(VALIDATOR, 'ROOT', root):
                count = VALIDATOR.check_links(
                    root / 'lesson.md', 'Đọc [`go.mod`](go.mod).', errors)
            self.assertEqual(count, 1)
            self.assertEqual(errors, [])


if __name__ == '__main__':
    unittest.main()
