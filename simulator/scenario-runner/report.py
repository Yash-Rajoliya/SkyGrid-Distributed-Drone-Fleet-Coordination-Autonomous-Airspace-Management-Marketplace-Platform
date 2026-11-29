"""Deterministic report formatting for scenario execution runs."""

from __future__ import annotations

from dataclasses import asdict
import json

from runner import ScenarioRunResult


def format_json_report(result: ScenarioRunResult) -> str:
    payload = asdict(result)
    payload["assertions"] = sorted(
        payload.get("assertions", []),
        key=lambda item: str(item.get("name", "")),
    )
    return json.dumps(payload, indent=2, sort_keys=False)


def format_markdown_report(result: ScenarioRunResult) -> str:
    status_label = "PASSED" if result.passed else "FAILED"
    lines = [
        f"# Scenario Execution Report: {result.scenario_name}",
        "",
        f"- **Run ID:** `{result.run_id}`",
        f"- **Region:** `{result.region_id}`",
        f"- **Seed:** `{result.seed}`",
        f"- **Status:** **{status_label}**",
        f"- **Window:** `{result.started_at}` -> `{result.completed_at}`",
        "",
        "## Metrics",
        "",
    ]
    for k, v in sorted(result.metrics.items()):
        lines.append(f"- **{k}:** `{v}`")

    ordered_assertions = sorted(result.assertions, key=lambda item: item.name)
    lines.extend(["", "## Assertions", ""])
    for a in ordered_assertions:
        mark = "PASS" if a.passed else "FAIL"
        lines.append(f"- **[{mark}] `{a.name}`:** {a.message}")

    return "\n".join(lines)