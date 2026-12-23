FROM golang:1.27.5 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o /app/meter-billing ./cmd/app

FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /app/meter-billing ./meter-billing
COPY config.yaml ./config.yaml
COPY internal/pb/swagger/meter_billing.swagger.json ./internal/pb/swagger/meter_billing.swagger.json

ENV configPath: /app/config.yaml
ENV swaggerPath=/app/internal/pb/swagger/meter_billing.swagger.json

EXPOSE 50051 50052 8080

CMD ["./meter-billing"]