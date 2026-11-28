"""Reusable drone capability profiles for synthetic fleet generation."""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class DroneProfile:
    name: str
    max_speed_mps: float
    battery_capacity_wh: float
    payload_capacity_kg: float
    sensor_suite: tuple[str, ...]
    supports_autonomous_navigation: bool

    def __post_init__(self) -> None:
        if not self.name:
            raise ValueError("Profile name cannot be empty")
        if min(self.max_speed_mps, self.battery_capacity_wh) <= 0:
            raise ValueError("Speed and battery capacity must be positive")
        if self.payload_capacity_kg < 0:
            raise ValueError("Payload capacity cannot be negative")


PROFILES: tuple[DroneProfile, ...] = (
    DroneProfile(
        name="light_delivery",
        max_speed_mps=12.0,
        battery_capacity_wh=180.0,
        payload_capacity_kg=1.5,
        sensor_suite=("gnss", "imu", "barometer"),
        supports_autonomous_navigation=True,
    ),
    DroneProfile(
        name="standard_delivery",
        max_speed_mps=18.0,
        battery_capacity_wh=350.0,
        payload_capacity_kg=4.0,
        sensor_suite=("gnss", "imu", "barometer", "optical_flow"),
        supports_autonomous_navigation=True,
    ),
    DroneProfile(
        name="inspection",
        max_speed_mps=10.0,
        battery_capacity_wh=420.0,
        payload_capacity_kg=2.0,
        sensor_suite=("gnss", "imu", "barometer", "camera", "rangefinder"),
        supports_autonomous_navigation=False,
    ),
)