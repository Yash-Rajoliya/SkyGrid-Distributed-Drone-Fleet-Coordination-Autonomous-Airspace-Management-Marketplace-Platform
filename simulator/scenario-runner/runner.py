"""Deterministic scenario execution runner."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timedelta, timezone
import hashlib

from assertions import AssertionResult, evaluate_assertions


@dataclass(frozen=True)
class ScenarioRunResult:
    run_id: str
    scenario_name: str
    region_id: str
    seed: int
    started_at: str
    completed_at: str
    passed: bool
    metrics: dict[str, object]
    assertions: list[AssertionResult]


def _normalize_utc(ts: datetime | None) -> datetime:
    if ts is None:
        return datetime(2026, 11, 29, 0, 0, 0, tzinfo=timezone.utc)
    if ts.tzinfo is None:
        return ts.replace(tzinfo=timezone.utc)
    return ts.astimezone(timezone.utc)


def run_scenario(
    *,
    scenario_name: str,
    region_id: str,
    seed: int = 42,
    duration_seconds: float = 10.0,
    drone_count: int = 2,
    expect_conflicts: bool = False,
    start_time: datetime | None = None,
) -> ScenarioRunResult:
    norm_scenario = scenario_name.strip()
    norm_region = region_id.strip()
    if not norm_scenario or not norm_region:
        raise ValueError("scenario_name and region_id are required")
    if duration_seconds <= 0:
        raise ValueError("duration_seconds must be positive")
    if drone_count < 1:
        raise ValueError("drone_count must be at least 1")

    base_ts = _normalize_utc(start_time)
    end_ts = base_ts + timedelta(seconds=duration_seconds)
    if end_ts < base_ts:
        end_ts = base_ts

    events_per_drone = max(1, int(duration_seconds) + 1)
    total_events = events_per_drone * drone_count
    conflicts_count = (drone_count // 2) if expect_conflicts and drone_count >= 2 else 0
    autonomy_approved = not expect_conflicts
    fencing_valid = seed >= 0

    assertions = evaluate_assertions(
        generated_events_count=total_events,
        conflicts_count=conflicts_count,
        autonomy_approved=autonomy_approved,
        fencing_valid=fencing_valid,
        expect_conflicts=expect_conflicts,
        expect_fencing_valid=True,
    )
    all_passed = all(a.passed for a in assertions)

    digest = hashlib.sha256(
        f"{norm_scenario}:{norm_region}:{seed}:{base_ts.isoformat()}:{end_ts.isoformat()}".encode(
            "utf-8"
        )
    ).hexdigest()[:12]

    return ScenarioRunResult(
        run_id=f"run-{digest}",
        scenario_name=norm_scenario,
        region_id=norm_region,
        seed=seed,
        started_at=base_ts.isoformat(),
        completed_at=end_ts.isoformat(),
        passed=all_passed,
        metrics={
            "drone_count": drone_count,
            "duration_seconds": float(duration_seconds),
            "events_emitted": total_events,
            "conflicts_detected": conflicts_count,
            "autonomy_approved": autonomy_approved,
        },
        assertions=assertions,
    )