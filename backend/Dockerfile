FROM golang:1.26-bookworm AS dev

RUN apt-get update && apt-get install -y --no-install-recommends \
    libmosquitto-dev \
    pkg-config \
    && rm -rf /var/lib/apt/lists/*

RUN go install github.com/air-verse/air@latest

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

EXPOSE 8080

CMD ["air", "-c", ".air.toml"]

FROM dev AS builder

COPY . .
RUN CGO_ENABLED=1 go build -o /app/server ./cmd/main.go

FROM debian:bookworm-slim AS prod

RUN apt-get update && apt-get install -y --no-install-recommends \
    libmosquitto1 \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /app/server /app/server

EXPOSE 8080

CMD ["/app/server"]
