package billingService

import "errors"

var (
	ErrInvalid  = errors.New("неверный запрос расчёта")
	ErrNotFound = errors.New("расчёты не найдены")
)
