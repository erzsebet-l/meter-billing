FROM apache/kafka:latest AS kafka-image
USER root
RUN mkdir -p /kafka/kraft-combined-logs && chown -R 1000:1000 /kafka
USER 1000:1000

FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN mkdir -p /out && CGO_ENABLED=0 go build -o /out/app ./cmd/app

FROM alpine:3.21 AS app
RUN addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=build /out/app /app/app
COPY internal/pb/openapi.swagger.json /app/openapi.swagger.json
COPY config.yaml /app/config.yaml
USER app
EXPOSE 8080 50051 50052
ENTRYPOINT ["/app/app"]



