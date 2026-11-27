"""Coordinate validation and geospatial distance helpers."""

from dataclasses import dataclass
from math import radians, sin, cos, asin, sqrt


@dataclass(frozen=True)
class Coordinate:
    latitude: float
    longitude: float

    def validate(self) -> None:
        if not -90 <= self.latitude <= 90:
            raise ValueError(
                "latitude must be between -90 and 90"
            )

        if not -180 <= self.longitude <= 180:
            raise ValueError(
                "longitude must be between -180 and 180"
            )


def haversine_km(
    a: Coordinate,
    b: Coordinate,
) -> float:
    a.validate()
    b.validate()

    lat1 = radians(a.latitude)
    lat2 = radians(b.latitude)

    dlat = lat2 - lat1
    dlon = radians(
        b.longitude - a.longitude
    )

    h = (
        sin(dlat / 2) ** 2
        + cos(lat1)
        * cos(lat2)
        * sin(dlon / 2) ** 2
    )

    return (
        6371.0088
        * 2
        * asin(sqrt(min(1.0, h)))
    )