FROM golang:1.26-bookworm AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /app/simmulator ./cmd/main.go

FROM gcr.io/distroless/static-debian12:nonroot AS prod

WORKDIR /app
COPY --from=builder /app/simmulator /app/simmulator

USER nonroot:nonroot
CMD ["/app/simmulator"]
