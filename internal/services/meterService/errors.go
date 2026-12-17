package meterService

import "errors"

var (
	ErrInvalid    = errors.New("неверный запрос счётчика")
	ErrNotFound   = errors.New("счётчик не найден")
	ErrNoPrevious = errors.New("нет предыдущего показания")
)
