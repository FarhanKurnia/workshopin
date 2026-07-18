# Stage 1: Builder
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o workshopin-api ./cmd/api/

# Stage 2: Runtime
FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/workshopin-api .
COPY --from=builder /app/config.yaml .

RUN mkdir -p public/banners

EXPOSE 8080

CMD ["./workshopin-api"]
