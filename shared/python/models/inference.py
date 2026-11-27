"""Generic prediction value objects and guardrails."""

from dataclasses import dataclass
from typing import Any


@dataclass(frozen=True)
class Prediction:
    value: Any
    confidence: float
    model_version: str


def validate_prediction(
    prediction: Prediction,
) -> None:
    if not 0.0 <= prediction.confidence <= 1.0:
        raise ValueError(
            "confidence must be within [0, 1]"
        )

    if not prediction.model_version:
        raise ValueError(
            "model_version is required"
        )