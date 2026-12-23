Set-Location (Join-Path $PSScriptRoot '..')

New-Item -ItemType Directory -Force -Path './internal/pb' | Out-Null
New-Item -ItemType Directory -Force -Path './internal/pb/swagger' | Out-Null

protoc -I ./api `
  --go_out=./internal/pb `
  --go_opt=paths=source_relative `
  --go-grpc_out=./internal/pb `
  --go-grpc_opt=paths=source_relative `
  ./api/meter_api/meter.proto `
  ./api/models/meter_models.proto `
  ./api/billing_api/billing.proto

protoc -I ./api `
  --grpc-gateway_out=./internal/pb `
  --grpc-gateway_opt=paths=source_relative `
  ./api/meter_api/meter.proto `
  ./api/billing_api/billing.proto


protoc -I ./api `
  -I ./api/google/api `
  --grpc-gateway_out=./internal/pb `
  --grpc-gateway_opt=paths=source_relative `
  ./api/meter_api/meter.proto `
  ./api/billing_api/billing.proto


protoc -I ./api `
  -I ./api/google/api `
  --openapiv2_out=./internal/pb/swagger `
  --openapiv2_opt=allow_merge=true,merge_file_name=meter_billing `
  ./api/meter_api/meter.proto `
  ./api/billing_api/billing.proto
