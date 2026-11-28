
FROM golang:1.24-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" \
    -o /out/telemetry-processor ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /
COPY --from=builder /out/telemetry-processor /telemetry-processor
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/telemetry-processor"]
