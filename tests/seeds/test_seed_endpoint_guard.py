"""TEST-SEED-GUARD-001..006: remote destinations require explicit --confirm-remote."""

import importlib.util
import os
import subprocess
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
spec = importlib.util.spec_from_file_location('seed_missions', ROOT / 'scripts/seed_missions.py')
seed = importlib.util.module_from_spec(spec)
spec.loader.exec_module(seed)

GUARD_TEXT = '--confirm-remote'


def isolated_env():
    # Dummy credentials guarantee no real write even if the guard is absent:
    # every AWS call fails authentication before touching any table.
    env = {key: value for key, value in os.environ.items() if not key.startswith('AWS_')}
    env.update(AWS_ACCESS_KEY_ID='invalid-guard-test', AWS_SECRET_ACCESS_KEY='invalid-guard-test',
               AWS_EC2_METADATA_DISABLED='true')
    return env


def run_cli(*extra):
    command = [sys.executable, '-B', str(ROOT / 'scripts/seed_missions.py'),
               '--environment', 'staging', '--table', 'hbk-missions-nonexistent-guard-test',
               '--region', 'us-east-1'] + list(extra)
    return subprocess.run(command, cwd=ROOT, env=isolated_env(), capture_output=True, text=True, timeout=60)


class RemoteClassificationTest(unittest.TestCase):
    """TEST-SEED-GUARD-001: loopback, remote, absent, and unparseable classification."""

    def test_absent_endpoint_is_remote(self):
        self.assertTrue(seed.is_remote_target(None))

    def test_loopback_endpoints_are_not_remote(self):
        for endpoint in ('http://localhost:8000', 'http://127.0.0.1:8000', 'http://[::1]:8000'):
            with self.subTest(endpoint=endpoint):
                self.assertFalse(seed.is_remote_target(endpoint))

    def test_non_loopback_endpoints_are_remote(self):
        for endpoint in ('https://dynamodb.us-east-2.amazonaws.com', 'http://192.168.1.10:8000',
                         'http://dynamodb-local.shared:8000'):
            with self.subTest(endpoint=endpoint):
                self.assertTrue(seed.is_remote_target(endpoint))

    def test_unparseable_endpoint_is_remote_fail_safe(self):
        for endpoint in ('', 'not a url', 'http://'):
            with self.subTest(endpoint=endpoint):
                self.assertTrue(seed.is_remote_target(endpoint))

    def test_malformed_loopback_endpoints_are_remote_fail_safe(self):
        for endpoint in ('http://localhost:800O', 'http://localhost:99999', 'localhost:8000',
                         '//localhost:8000', 'ftp://localhost:8000'):
            with self.subTest(endpoint=endpoint):
                self.assertTrue(seed.is_remote_target(endpoint))

    def test_wellformed_loopback_without_explicit_port_is_not_remote(self):
        self.assertFalse(seed.is_remote_target('http://localhost'))


class GuardDecisionTest(unittest.TestCase):
    """TEST-SEED-GUARD-006: only unconfirmed remote applies are rejected."""

    def test_remote_apply_without_confirmation_is_rejected(self):
        self.assertIn(GUARD_TEXT, seed.remote_guard_error(True, False, None))

    def test_remote_apply_with_confirmation_is_allowed(self):
        self.assertIsNone(seed.remote_guard_error(True, True, None))

    def test_loopback_apply_is_allowed_without_confirmation(self):
        self.assertIsNone(seed.remote_guard_error(True, False, 'http://localhost:8000'))

    def test_non_apply_modes_are_never_guarded(self):
        self.assertIsNone(seed.remote_guard_error(False, False, None))
        self.assertIsNone(seed.remote_guard_error(False, False, 'https://dynamodb.us-east-2.amazonaws.com'))


class CliRejectionTest(unittest.TestCase):
    def test_apply_without_endpoint_or_confirmation_is_rejected_before_aws(self):
        """TEST-SEED-GUARD-002: ambient AWS target requires --confirm-remote."""
        result = run_cli('--apply')
        self.assertNotEqual(result.returncode, 0)
        self.assertIn(GUARD_TEXT, result.stderr)

    def test_apply_with_non_loopback_endpoint_is_rejected_before_aws(self):
        """TEST-SEED-GUARD-003: explicit remote endpoint requires --confirm-remote."""
        result = run_cli('--apply', '--endpoint-url', 'https://dynamodb.us-east-2.amazonaws.com')
        self.assertNotEqual(result.returncode, 0)
        self.assertIn(GUARD_TEXT, result.stderr)

    def test_apply_with_loopback_endpoint_is_not_guard_rejected(self):
        """TEST-SEED-GUARD-005: loopback targets never raise the guard error."""
        result = run_cli('--apply', '--endpoint-url', 'http://localhost:59999')
        self.assertNotIn(GUARD_TEXT, result.stderr)
        self.assertIn('Seed failed: AWS query failed', result.stderr)

    def test_confirmed_remote_apply_is_not_guard_rejected(self):
        """TEST-SEED-GUARD-006 (CLI): --confirm-remote passes the guard stage.

        The out-of-range port makes the endpoint remote-classified (fail-safe
        malformed) and the AWS CLI rejects it during local validation, keeping
        the test hermetic, fast, and off the network.
        """
        result = run_cli('--apply', '--confirm-remote', '--endpoint-url', 'http://example.com:99999')
        self.assertNotIn(GUARD_TEXT, result.stderr)
        self.assertIn('Seed failed: AWS query failed', result.stderr)


if __name__ == '__main__':
    unittest.main()
