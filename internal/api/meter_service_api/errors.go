package meter_service_api

import (
	"errors"

	meterSvc "github.com/erzsebet-l/meter-billing/internal/services/meterService"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func meterError(err error) error {
	switch {
	case errors.Is(err, meterSvc.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, meterSvc.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, meterSvc.ErrNoPrevious):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, "внутренняя ошибка службы учёта показаний")
	}
}
