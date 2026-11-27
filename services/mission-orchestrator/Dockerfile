FROM golang:1.24 AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" \
    -o /out/mission-orchestrator ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/mission-orchestrator /app/mission-orchestrator
USER nonroot:nonroot
EXPOSE 8084
ENTRYPOINT ["/app/mission-orchestrator"]