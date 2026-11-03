"""Regression checks for expanding the course without losing assets or coverage."""
import importlib.util
import tempfile
import unittest
from pathlib import Path


def read_module(name):
    spec = importlib.util.spec_from_file_location(name, Path(__file__).with_name(name + '.py'))
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


class ExpansionTests(unittest.TestCase):
    def test_worker_goroutine_starter_panic_is_a_runtime_failure(self):
        checker = read_module('check_exercises')
        event = {'Action': 'output', 'Package': 'example.com/demo/exercises/b25',
                 'Test': 'TestConcurrentWrite', 'Output': 'panic: exercise not implemented\n'}
        self.assertTrue(checker.is_runtime_failure(event))
        self.assertFalse(checker.is_runtime_failure(dict(event, Output='[build failed]\n')))
        self.assertFalse(checker.is_runtime_failure(dict(event, Test='')))

    def test_reference_transplant_keeps_embed_assets_and_student_tests(self):
        solutions = read_module('check_solutions')
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            lab, exercise = root / 'labs/b22', root / 'exercises/b22'
            (lab / 'assets').mkdir(parents=True)
            exercise.mkdir(parents=True)
            (lab / 'main.go').write_text('package main\nimport "example.com/demo/labs/b22/internal/x"\n')
            (lab / 'main_test.go').write_text('reference test')
            (lab / 'assets/vi.json').write_text('{"hello":"xin chào"}')
            (exercise / 'exercise.go').write_text('old starter')
            (exercise / 'exercise_test.go').write_text('student acceptance test')
            solutions.copy_reference(lab, exercise, 'example.com/demo', 'b22')
            self.assertEqual((exercise / 'assets/vi.json').read_text(), '{"hello":"xin chào"}')
            self.assertIn('example.com/demo/exercises/b22/internal/x', (exercise / 'main.go').read_text())
            self.assertEqual((exercise / 'exercise_test.go').read_text(), 'student acceptance test')
            self.assertFalse((exercise / 'main_test.go').exists())
            self.assertFalse((exercise / 'exercise.go').exists())

    def test_outline_requires_each_of_the_fifty_items_once(self):
        validator = read_module('check_course')
        rows = '\n'.join(f'| {i:02d} | topic | lessons |' for i in range(1, 51))
        errors = []
        validator.check_outline(rows, errors)
        self.assertEqual(errors, [])
        validator.check_outline(rows.replace('| 07 |', '| 06 |'), errors)
        self.assertTrue(errors)


if __name__ == '__main__':
    unittest.main()
