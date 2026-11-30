"""Security tests for command replay protection, nonce scoping, and skew/sequence edge cases."""

from __future__ import annotations


class ReplayGuard:
    def __init__(self, max_skew_seconds: int = 30) -> None:
        self.max_skew_seconds = max_skew_seconds
        self.seen_nonces: set[tuple[str, str]] = set()
        self.last_seq_by_drone: dict[str, int] = {}

    def accept(
        self,
        *,
        drone_id: str,
        nonce: str,
        sequence_num: int,
        event_ts: int,
        now_ts: int,
    ) -> tuple[bool, str]:
        if not nonce.strip() or not drone_id.strip():
            return (False, "invalid_identifier")
        if abs(now_ts - event_ts) > self.max_skew_seconds:
            return (False, "expired_or_future_timestamp")
        key = (drone_id, nonce)
        if key in self.seen_nonces:
            return (False, "replay_detected")
        prev_seq = self.last_seq_by_drone.get(drone_id, 0)
        if sequence_num <= prev_seq:
            return (False, "stale_sequence_replay")

        self.seen_nonces.add(key)
        self.last_seq_by_drone[drone_id] = sequence_num
        return (True, "ok")


def test_replay_guard_edge_cases_and_per_drone_nonces() -> None:
    guard = ReplayGuard(max_skew_seconds=30)

    assert guard.accept(drone_id="d-1", nonce="n-1", sequence_num=1, event_ts=1000, now_ts=1005) == (True, "ok")
    # Same nonce & timestamp on same drone is a replay
    assert guard.accept(drone_id="d-1", nonce="n-1", sequence_num=2, event_ts=1005, now_ts=1005) == (
        False,
        "replay_detected",
    )
    # Same nonce on a distinct drone with advancing sequence is valid
    assert guard.accept(drone_id="d-2", nonce="n-1", sequence_num=1, event_ts=1005, now_ts=1005) == (True, "ok")
    # Stale sequence number is rejected even with a fresh nonce
    assert guard.accept(drone_id="d-1", nonce="n-2", sequence_num=1, event_ts=1005, now_ts=1005) == (
        False,
        "stale_sequence_replay",
    )
    # Exact skew boundary passes; outside skew boundary fails
    assert guard.accept(drone_id="d-1", nonce="n-3", sequence_num=2, event_ts=975, now_ts=1005) == (True, "ok")
    assert guard.accept(drone_id="d-1", nonce="n-4", sequence_num=3, event_ts=974, now_ts=1005) == (
        False,
        "expired_or_future_timestamp",
    )