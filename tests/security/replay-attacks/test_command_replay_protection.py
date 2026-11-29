"""Security tests preventing duplicate or expired command/event replays."""

from __future__ import annotations


class ReplayGuard:
    def __init__(self, max_skew_seconds: int = 30) -> None:
        self.max_skew_seconds = max_skew_seconds
        self.seen_nonces: set[str] = set()

    def accept(self, *, nonce: str, event_ts: int, now_ts: int) -> tuple[bool, str]:
        if abs(now_ts - event_ts) > self.max_skew_seconds:
            return (False, "expired_or_future_timestamp")
        if nonce in self.seen_nonces:
            return (False, "replay_detected")
        self.seen_nonces.add(nonce)
        return (True, "ok")


def test_replay_guard_blocks_duplicate_and_stale_nonces() -> None:
    guard = ReplayGuard(max_skew_seconds=30)
    assert guard.accept(nonce="nonce-1", event_ts=1000, now_ts=1005) == (True, "ok")
    assert guard.accept(nonce="nonce-1", event_ts=1006, now_ts=1006) == (False, "replay_detected")
    assert guard.accept(nonce="nonce-2", event_ts=900, now_ts=1006) == (False, "expired_or_future_timestamp")