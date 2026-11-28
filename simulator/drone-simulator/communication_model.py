"""Synthetic link availability and message delivery behavior."""

from __future__ import annotations

import random
from dataclasses import dataclass


@dataclass(frozen=True)
class LinkState:
    connected: bool
    latency_ms: float
    packet_loss: bool


class CommunicationModel:
    def __init__(
        self,
        seed: int = 42,
        outage_probability: float = 0.01,
        packet_loss_probability: float = 0.02,
        min_latency_ms: float = 20.0,
        max_latency_ms: float = 120.0,
    ) -> None:
        for probability in (outage_probability, packet_loss_probability):
            if not 0 <= probability <= 1:
                raise ValueError("Probabilities must be in [0, 1]")
        if min_latency_ms < 0 or max_latency_ms < min_latency_ms:
            raise ValueError("Invalid latency range")

        self._rng = random.Random(seed)
        self.outage_probability = outage_probability
        self.packet_loss_probability = packet_loss_probability
        self.min_latency_ms = min_latency_ms
        self.max_latency_ms = max_latency_ms

    def sample(self) -> LinkState:
        connected = self._rng.random() >= self.outage_probability
        return LinkState(
            connected=connected,
            latency_ms=self._rng.uniform(self.min_latency_ms, self.max_latency_ms)
            if connected else float("inf"),
            packet_loss=not connected or self._rng.random() < self.packet_loss_probability,
        )