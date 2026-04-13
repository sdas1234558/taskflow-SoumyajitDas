FROM golang:1.25-alpine AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.21

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 appuser

COPY --from=builder --chown=appuser:appuser /out/api /app/api
COPY --chown=appuser:appuser migrations /app/migrations
COPY --chown=appuser:appuser seed /app/seed

USER appuser

EXPOSE 8080

CMD ["/app/api"]
