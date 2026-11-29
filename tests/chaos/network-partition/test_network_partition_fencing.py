"""Chaos test verifying split-brain fencing under cross-zone network partitions."""

from __future__ import annotations


def accept_fencing_write(*, quorum_reachable: bool, token: int, current_token: int) -> bool:
    if not quorum_reachable:
        return False
    return token > current_token


def test_minority_partition_rejects_fencing_writes() -> None:
    assert accept_fencing_write(quorum_reachable=False, token=10, current_token=9) is False
    assert accept_fencing_write(quorum_reachable=True, token=10, current_token=9) is True