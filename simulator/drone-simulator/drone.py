"""Drone aggregate that composes flight, battery, sensors, link, and failures."""

from __future__ import annotations

from dataclasses import asdict, dataclass

try:
    from .battery_model import BatteryModel
    from .communication_model import CommunicationModel
    from .failure_model import FailureModel
    from .flight_model import FlightCommand, FlightModel, FlightState
    from .sensor_model import SensorModel
except ImportError:  # Supports direct script execution.
    from battery_model import BatteryModel
    from communication_model import CommunicationModel
    from failure_model import FailureModel
    from flight_model import FlightCommand, FlightModel, FlightState
    from sensor_model import SensorModel


@dataclass(frozen=True)
class DroneConfig:
    drone_id: str
    target_speed_mps: float = 5.0
    target_heading_deg: float = 0.0
    target_altitude_m: float = 30.0
    battery_capacity_wh: float = 250.0
    battery_reserve_percent: float = 20.0

    def __post_init__(self) -> None:
        if not self.drone_id.strip():
            raise ValueError("drone_id cannot be empty")
        if self.battery_capacity_wh <= 0:
            raise ValueError("battery_capacity_wh must be positive")
        if not 0 <= self.battery_reserve_percent <= 100:
            raise ValueError("battery_reserve_percent must be in [0, 100]")


@dataclass(frozen=True)
class DroneState:
    drone_id: str
    x_m: float
    y_m: float
    altitude_m: float
    speed_mps: float
    heading_deg: float
    battery_percent: float
    link_connected: bool
    link_latency_ms: float
    packet_loss: bool
    failure_active: bool
    battery_reserve_breached: bool


class Drone:
    def __init__(self, config: DroneConfig, seed: int = 42) -> None:
        self.config = config
        self.flight_model = FlightModel()
        self.flight_state = FlightState()
        self.battery_model = BatteryModel(capacity_wh=config.battery_capacity_wh)
        self.sensor_model = SensorModel(seed=seed)
        self.communication_model = CommunicationModel(seed=seed + 1)
        self.failure_model = FailureModel(seed=seed + 2)

    def step(self, dt_seconds: float = 1.0) -> DroneState:
        if dt_seconds <= 0:
            raise ValueError("dt_seconds must be positive")

        # Failure injection is observational. It does not authorize a real action.
        failure = self.failure_model.step()
        command = FlightCommand(
            target_speed_mps=0.0 if failure.motor_degraded else self.config.target_speed_mps,
            target_heading_deg=self.config.target_heading_deg,
            target_altitude_m=self.config.target_altitude_m,
        )
        self.flight_state = self.flight_model.step(
            self.flight_state, command, dt_seconds
        )
        battery = self.battery_model.consume(
            dt_seconds,
            self.flight_state.speed_mps,
            self.flight_state.vertical_speed_mps,
        )
        reading = self.sensor_model.read(self.flight_state)
        link = self.communication_model.sample()

        return DroneState(
            drone_id=self.config.drone_id,
            x_m=reading.x_m,
            y_m=reading.y_m,
            altitude_m=reading.altitude_m,
            speed_mps=reading.speed_mps,
            heading_deg=reading.heading_deg,
            battery_percent=battery.percentage,
            link_connected=link.connected,
            link_latency_ms=link.latency_ms,
            packet_loss=link.packet_loss,
            failure_active=failure.has_failure,
            battery_reserve_breached=(
                battery.percentage < self.config.battery_reserve_percent
            ),
        )

    def snapshot(self) -> dict[str, object]:
        """Return a compact debug snapshot for scenario diagnostics."""
        return {
            "config": asdict(self.config),
            "flight": asdict(self.flight_state),
            "battery": asdict(self.battery_model.state),
        }