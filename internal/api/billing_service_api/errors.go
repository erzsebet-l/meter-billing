package billing_service_api

import (
	"errors"

	billingSvc "github.com/erzsebet-l/meter-billing/internal/services/billingService"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func billingError(err error) error {
	switch {
	case errors.Is(err, billingSvc.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, billingSvc.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, "внутренняя ошибка службы расчётов")
	}
}
