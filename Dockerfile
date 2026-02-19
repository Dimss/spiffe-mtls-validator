FROM golang:1.25.5-bookworm AS builder
WORKDIR /app
COPY go.mod go.sum ./
COPY cmd ./cmd
COPY Makefile ./Makefile
RUN make build

FROM debian:bookworm-20260202-slim
WORKDIR /app
COPY --from=builder /app/server /app/server
COPY --from=builder /app/client /app/client

