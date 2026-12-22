"""Regression tests for generate-tokens.cjs.

The generator used to inline resolved values (``--card-bg: #FFFFFF``), so
``.dark`` semantic overrides never reached component tokens, and an unknown
reference was emitted verbatim as an invalid CSS value.
"""

import json
import shutil
import subprocess
from pathlib import Path

import pytest

SCRIPT = Path(__file__).resolve().parent.parent / "generate-tokens.cjs"


def _run(tmp_path: Path, tokens: dict) -> subprocess.CompletedProcess:
    node = shutil.which("node")
    if not node:
        pytest.skip("node not available")
    config = tmp_path / "tokens.json"
    config.write_text(json.dumps(tokens))
    return subprocess.run(
        [node, str(SCRIPT), "--config", str(config)],
        capture_output=True,
        text=True,
    )


def _color(value: str) -> dict:
    return {"$value": value, "$type": "color"}


def test_references_emit_var_chain(tmp_path):
    tokens = {
        "primitive": {"color": {"gray": {"50": _color("#F9FAFB"), "950": _color("#030712")}}},
        "semantic": {"color": {"background": _color("{primitive.color.gray.50}")}},
        "component": {"card": {"bg": _color("{semantic.color.background}")}},
        "dark": {"semantic": {"color": {"background": _color("{primitive.color.gray.950}")}}},
    }
    result = _run(tmp_path, tokens)
    assert result.returncode == 0, result.stderr
    css = result.stdout
    assert "--primitive-color-gray-50: #F9FAFB;" in css
    assert "--color-background: var(--primitive-color-gray-50);" in css
    assert "--card-bg: var(--color-background);" in css
    assert "--color-background: var(--primitive-color-gray-950);" in css


def test_unresolved_reference_fails(tmp_path):
    tokens = {"semantic": {"color": {"primary": _color("{primitive.color.missing}")}}}
    result = _run(tmp_path, tokens)
    assert result.returncode == 1
    assert "Unresolved token reference {primitive.color.missing}" in result.stderr
