# Этап сборки бинарника
FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/insurance-claims-api .

# Финальный минимальный образ
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata \
  && addgroup -S app \
  && adduser -S app -G app

WORKDIR /app

COPY --from=builder /out/insurance-claims-api /app/insurance-claims-api

USER app

EXPOSE 8080

ENTRYPOINT ["/app/insurance-claims-api"]
