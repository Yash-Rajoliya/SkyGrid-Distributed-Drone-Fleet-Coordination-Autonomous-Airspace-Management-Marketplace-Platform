"""Weather-driven replanning policy.

Weather data must be sourced from a trusted, timestamped provider by the caller.
"""

from __future__ import annotations

from dataclasses import dataclass, replace
import math

from planner import BaselinePlanner, PlanningError, PlanningRequest, PlanningResult, validate_request


@dataclass(frozen=True)
class WeatherAssessment:
    observed_at_s: float
    max_wind_mps: float
    precipitation_mm_per_hour: float
    visibility_m: float
    max_allowed_wind_mps: float
    min_allowed_visibility_m: float
    max_allowed_precipitation_mm_per_hour: float


def assess_weather(
    weather: WeatherAssessment,
    now_s: float,
    max_age_s: float,
) -> tuple[bool, str]:
    values = (
        weather.observed_at_s,
        weather.max_wind_mps,
        weather.precipitation_mm_per_hour,
        weather.visibility_m,
        weather.max_allowed_wind_mps,
        weather.min_allowed_visibility_m,
        weather.max_allowed_precipitation_mm_per_hour,
        now_s,
        max_age_s,
    )
    if not all(math.isfinite(value) for value in values):
        raise ValueError("weather assessment values must be finite")
    if max_age_s < 0:
        raise ValueError("maximum weather age cannot be negative")
    if weather.observed_at_s > now_s:
        return False, "weather observation is from the future"
    if now_s - weather.observed_at_s > max_age_s:
        return False, "weather data is stale"
    if (
        weather.max_wind_mps < 0
        or weather.precipitation_mm_per_hour < 0
        or weather.visibility_m < 0
    ):
        return False, "invalid weather measurement"
    if weather.max_wind_mps > weather.max_allowed_wind_mps:
        return False, "wind limit exceeded"
    if weather.visibility_m < weather.min_allowed_visibility_m:
        return False, "visibility below minimum"
    if weather.precipitation_mm_per_hour > weather.max_allowed_precipitation_mm_per_hour:
        return False, "precipitation limit exceeded"
    return True, "weather within configured planning limits"


class WeatherReplanner:
    VERSION = "weather-replanner-1.0"

    def plan(
        self,
        request: PlanningRequest,
        weather: WeatherAssessment,
        now_s: float,
        max_age_s: float,
    ) -> PlanningResult:
        validate_request(request)
        safe, reason = assess_weather(weather, now_s, max_age_s)
        if not safe:
            raise PlanningError(f"planning blocked pending weather reassessment: {reason}")

        adjusted_request = request
        wind_ratio = (
            weather.max_wind_mps / weather.max_allowed_wind_mps
            if weather.max_allowed_wind_mps > 0
            else 0.0
        )
        if wind_ratio >= 0.75:
            # Reduce max speed under elevated wind conditions to preserve margin.
            derated_speed = max(1.0, request.constraints.max_speed_mps * 0.8)
            adjusted_constraints = replace(
                request.constraints,
                max_speed_mps=min(request.constraints.max_speed_mps, derated_speed),
            )
            adjusted_request = replace(request, constraints=adjusted_constraints)

        result = BaselinePlanner().plan(adjusted_request)
        return replace(result, planner_version=self.VERSION)