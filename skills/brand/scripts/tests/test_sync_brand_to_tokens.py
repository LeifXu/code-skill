"""Regression test for sync-brand-to-tokens.cjs.

The color parser required a parenthesized name in the Quick Reference row
(`#2563EB (name)`) and a bolded label in the color tables (`**Primary Blue**`),
neither of which the bundled starter template uses. As a result the base hex
came back `undefined` and `adjustBrightness(undefined)` threw a TypeError —
i.e. the script crashed on its own documented happy path. This test runs the
sync against the bundled starter template and asserts it completes and writes
the expected base colors. It is pytest-based so the existing pytest CI runs it.
"""

import json
import shutil
import subprocess
from pathlib import Path

import pytest

SCRIPTS = Path(__file__).resolve().parent.parent
SCRIPT = SCRIPTS / "sync-brand-to-tokens.cjs"
BRAND_STARTER = SCRIPTS.parent / "templates" / "brand-guidelines-starter.md"
TOKENS_STARTER = (
    SCRIPTS.parent.parent / "design-system" / "templates" / "design-tokens-starter.json"
)


def run_sync(project, script=SCRIPT):
    node = shutil.which("node")
    if not node:
        pytest.skip("node not available")

    return subprocess.run([node, str(script)], cwd=project, capture_output=True, text=True)


@pytest.fixture
def token_file(tmp_path):
    (tmp_path / "docs").mkdir()
    (tmp_path / "assets").mkdir()
    shutil.copy(BRAND_STARTER, tmp_path / "docs" / "brand-guidelines.md")
    path = tmp_path / "assets" / "design-tokens.json"
    shutil.copy(TOKENS_STARTER, path)
    return path


@pytest.mark.parametrize("brand", [None, "Acme Studio"])
def test_sync_parses_bundled_starter_template(tmp_path, token_file, brand):
    if brand is not None:
        tokens = json.loads(token_file.read_text())
        tokens["brand"] = brand
        token_file.write_text(json.dumps(tokens))

    result = run_sync(tmp_path)

    # Must not crash (the bug raised an unhandled TypeError).
    assert "TypeError" not in result.stderr, result.stderr
    assert result.returncode == 0, result.stderr + result.stdout

    tokens = json.loads(token_file.read_text())
    primitive = tokens["primitive"]["color"]
    assert primitive["primary"]["500"]["$value"] == "#2563EB"
    assert primitive["secondary"]["500"]["$value"] == "#8B5CF6"
    assert primitive["accent"]["500"]["$value"] == "#10B981"
    assert "--color-primary: #2563EB;" in token_file.with_suffix(".css").read_text()
    if brand is None:
        assert "brand" not in tokens
    else:
        assert tokens["brand"] == brand


def test_missing_generator_leaves_json_untouched(tmp_path, token_file):
    scripts = tmp_path / "brand" / "scripts"
    scripts.mkdir(parents=True)
    script = shutil.copy(SCRIPT, scripts)
    original = token_file.read_bytes()

    result = run_sync(tmp_path, script)

    assert result.returncode != 0
    assert "generate-tokens.cjs" in result.stderr
    assert token_file.read_bytes() == original
    assert not token_file.with_suffix(".css").exists()


def test_css_write_failure_reports_partial_sync(tmp_path, token_file):
    token_file.with_suffix(".css").mkdir()

    result = run_sync(tmp_path)

    assert result.returncode != 0
    assert "design-tokens.css" in result.stderr
    assert "design-tokens.json" in result.stdout
    assert "Brand sync complete" not in result.stdout
    assert json.loads(token_file.read_text())["primitive"]["color"]["primary"]["500"]["$value"] == "#2563EB"
