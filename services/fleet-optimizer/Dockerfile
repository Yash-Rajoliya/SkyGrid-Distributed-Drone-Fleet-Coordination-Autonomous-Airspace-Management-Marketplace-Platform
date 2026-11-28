
FROM python:3.12-slim

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    PYTHONPATH=/app/src \
    HTTP_HOST=0.0.0.0 \
    HTTP_PORT=8080

WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir --disable-pip-version-check -r requirements.txt

COPY src ./src
COPY tests ./tests

RUN useradd --system --uid 10001 --no-create-home optimizer
USER optimizer

EXPOSE 8080
CMD ["python", "src/main.py"]
