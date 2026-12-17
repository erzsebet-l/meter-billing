#!/usr/bin/env sh
set -eu

mkdir -p internal/pb
protoc -I api -I /usr/include \
  --go_out=. --go_opt=module=github.com/erzsebet-l/meter-billing \
  --go-grpc_out=. --go-grpc_opt=module=github.com/erzsebet-l/meter-billing \
  --grpc-gateway_out=. --grpc-gateway_opt=module=github.com/erzsebet-l/meter-billing \
  --openapiv2_out=allow_merge=true,merge_file_name=openapi:internal/pb \
  api/meter.proto api/billing.proto
