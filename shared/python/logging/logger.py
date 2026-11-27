"""Consistent logging setup for shared Python services."""

import logging
import json
from datetime import datetime, timezone


class JsonFormatter(logging.Formatter):
    def format(self, record: logging.LogRecord) -> str:
        payload = {
            "timestamp": datetime.fromtimestamp(
                record.created,
                timezone.utc,
            ).isoformat(),
            "level": record.levelname,
            "logger": record.name,
            "message": record.getMessage(),
        }

        if record.exc_info:
            payload["exception"] = self.formatException(
                record.exc_info
            )

        for key in (
            "service",
            "trace_id",
            "tenant_id",
            "request_id",
        ):
            value = getattr(record, key, None)

            if value is not None:
                payload[key] = value

        return json.dumps(payload, ensure_ascii=False)


def configure_logging(
    level: str = "INFO",
    json_output: bool = True,
) -> None:
    handler = logging.StreamHandler()

    if json_output:
        handler.setFormatter(JsonFormatter())
    else:
        handler.setFormatter(
            logging.Formatter(
                "%(asctime)s %(levelname)s "
                "[%(name)s] %(message)s"
            )
        )

    root = logging.getLogger()
    root.handlers.clear()
    root.addHandler(handler)
    root.setLevel(
        getattr(logging, level.upper(), logging.INFO)
    )


def get_logger(name: str) -> logging.Logger:
    return logging.getLogger(name)