"""Pack's blueprint check script, run as pack runs it: by an environment's own interpreter."""

import json
from pathlib import Path
import subprocess
import sys

import pytest

SCRIPT = Path(__file__).parents[2] / "forge-go" / "app" / "introspect" / "check_spec.py"
ECHO = "rustic_ai.core.agents.testutils.echo_agent.EchoAgent"


def run(tmp_path, **request):
    spec = {
        "name": "G",
        "description": "G",
        "agents": [{"name": "Echo", "description": "E", "class_name": ECHO, "forge_extra_deps": ["x"]}],
        "routes": {"steps": [{"agent": {"name": "Echo"}, "method_name": "nothing", "route_time": 1}]},
    }
    asked = {"spec": spec, "agents": ["Echo"], "guild": True, "known_fields": {"AgentSpec": ["forge_extra_deps"]}}
    (tmp_path / "in.json").write_text(json.dumps(asked | request))
    subprocess.run([sys.executable, "-I", SCRIPT, tmp_path / "in.json", tmp_path / "out.json"], check=True)
    return json.loads((tmp_path / "out.json").read_text())


def test_it_names_the_mistakes(tmp_path):
    pytest.importorskip("rustic_ai.core.guild.spec_check", reason="this rusticai-core has no check")
    [setting, method] = run(tmp_path)["problems"]
    assert "route_time" in setting and "route_times" in setting and "method_name" in method
    assert len(run(tmp_path, guild=False)["problems"]) == 1
    assert len(run(tmp_path, agents=[])["problems"]) == 1


def test_a_core_without_the_check_is_said_so(tmp_path):
    try:
        import rustic_ai.core.guild.spec_check  # noqa: F401
    except ModuleNotFoundError:
        assert run(tmp_path) == {"unavailable": True}
    else:
        pytest.skip("this rusticai-core has the check")
