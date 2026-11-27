# syntax=docker/dockerfile:1.7

FROM golang:1.24-alpine AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/identity \
    ./cmd

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /

COPY --from=builder /out/identity /identity

USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/identity"]