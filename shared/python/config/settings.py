"""Environment-driven settings without external dependencies."""

from dataclasses import dataclass
import os


@dataclass(frozen=True)
class Settings:
    service_name: str = "dgcm-python-service"
    environment: str = "development"
    log_level: str = "INFO"
    telemetry_enabled: bool = True
    telemetry_endpoint: str = "http://localhost:9090/metrics"
    request_timeout_seconds: float = 10.0

    @classmethod
    def from_env(cls, prefix: str = "DGCM_") -> "Settings":
        def boolean(name: str, default: bool) -> bool:
            raw = os.getenv(prefix + name)

            if raw is None:
                return default

            normalized = raw.strip().lower()

            if normalized in {"1", "true", "yes", "on"}:
                return True

            if normalized in {"0", "false", "no", "off"}:
                return False

            raise ValueError(
                f"{prefix + name} must be a boolean"
            )

        timeout = float(
            os.getenv(
                prefix + "REQUEST_TIMEOUT_SECONDS",
                "10"
            )
        )

        if timeout <= 0:
            raise ValueError(
                "request timeout must be positive"
            )

        return cls(
            service_name=os.getenv(
                prefix + "SERVICE_NAME",
                cls.service_name,
            ),
            environment=os.getenv(
                prefix + "ENVIRONMENT",
                cls.environment,
            ),
            log_level=os.getenv(
                prefix + "LOG_LEVEL",
                cls.log_level,
            ).upper(),
            telemetry_enabled=boolean(
                "TELEMETRY_ENABLED",
                cls.telemetry_enabled,
            ),
            telemetry_endpoint=os.getenv(
                prefix + "TELEMETRY_ENDPOINT",
                cls.telemetry_endpoint,
            ),
            request_timeout_seconds=timeout,
        )


def load_settings(prefix: str = "DGCM_") -> Settings:
    return Settings.from_env(prefix)