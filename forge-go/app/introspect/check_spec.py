"""Checks a blueprint for its author's mistakes, for forge app pack.

Usage: check_spec.py <input.json> <output.json>

The input holds the blueprint's "spec", the names of the "agents" this environment runs, whether to
check the "guild" as well (what needs no agent class, so it is done once), and Forge's own settings,
by model, under "known_fields". The check itself is rustic-ai's.

The output is {"problems": [...]}, or {"unavailable": true} when the environment's rustic-ai has no check.
It goes to a file, since an agent module may print while it is imported.
"""

import json
import sys


def check(request):
    try:
        from rustic_ai.core.guild.spec_check import SpecCheck
    except ModuleNotFoundError as exc:
        if exc.name != "rustic_ai.core.guild.spec_check":
            raise
        return {"unavailable": True}
    found = SpecCheck(request["spec"], request["known_fields"])
    problems = found.guild_problems() if request["guild"] else []
    problems += found.agent_problems(request["agents"])
    return {"problems": [str(problem) for problem in problems]}


if __name__ == "__main__":
    with open(sys.argv[1], encoding="utf-8") as handle:
        request = json.load(handle)
    result = check(request)
    with open(sys.argv[2], "w", encoding="utf-8") as handle:
        json.dump(result, handle)
