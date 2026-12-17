FROM apache/kafka:latest AS kafka-image
USER root
RUN mkdir -p /kafka/kraft-combined-logs && chown -R 1000:1000 /kafka
USER 1000:1000

FROM golang:1.25-alpine AS build-base
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

FROM build-base AS build-gateway
RUN mkdir -p /out && CGO_ENABLED=0 go build -o /out/app ./cmd/gateway

FROM build-base AS build-meter
RUN mkdir -p /out && CGO_ENABLED=0 go build -o /out/app ./cmd/meter

FROM build-base AS build-billing
RUN mkdir -p /out && CGO_ENABLED=0 go build -o /out/app ./cmd/billing

FROM alpine:3.21 AS app-base
RUN addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY config.yaml /app/config.yaml
USER app

FROM app-base AS gateway
COPY --from=build-gateway /out/app /app/app
COPY internal/pb/openapi.swagger.json /app/openapi.swagger.json
EXPOSE 8080
ENTRYPOINT ["/app/app"]

FROM app-base AS meter
COPY --from=build-meter /out/app /app/app
EXPOSE 50051
ENTRYPOINT ["/app/app"]

FROM app-base AS billing
COPY --from=build-billing /out/app /app/app
EXPOSE 50052
ENTRYPOINT ["/app/app"]
