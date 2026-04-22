# syntax=docker/dockerfile:1.7

FROM golang:1.24-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/maxbot ./cmd/bot

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app

COPY --from=builder /out/maxbot /app/maxbot
COPY --from=builder /src/configs /app/configs

ENV MOCK_MODE=true
ENTRYPOINT ["/app/maxbot"]
