package cstmErr

import (
	"encoding/json"
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrOrderNotFound      = errors.New("order not found")
	ErrWeightTooHeavy     = errors.New("weight too heavy")
	ErrOrderAlreadyExists = errors.New("order already exists")
	ErrStorageExpired     = errors.New("storage expired")
	ErrValidationFailed   = errors.New("validation failed")
	ErrInvalidPackage     = errors.New("invalid package")
)

func FormatError(err error) error {
	if err == nil {
		return nil
	}

	var errorCode string
	switch {
	case errors.Is(err, ErrOrderNotFound):
		errorCode = "ORDER_NOT_FOUND"
	case errors.Is(err, ErrWeightTooHeavy):
		errorCode = "WEIGHT_TOO_HEAVY"
	case errors.Is(err, ErrInvalidPackage):
		errorCode = "INVALID_PACKAGE"
	case errors.Is(err, ErrOrderAlreadyExists):
		errorCode = "ORDER_ALREADY_EXISTS"
	case errors.Is(err, ErrStorageExpired):
		errorCode = "STORAGE_EXPIRED"
	case errors.Is(err, ErrValidationFailed):
		errorCode = "VALIDATION_FAILED"
	default:
		errorCode = "INTERNAL_ERROR"
	}

	return fmt.Errorf("ERROR: %s: %w", errorCode, err)
}

type CustomError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func GRPCError(err error) error {
	var code codes.Code
	var errorCode string

	switch {
	case errors.Is(err, ErrOrderAlreadyExists):
		code = codes.FailedPrecondition
		errorCode = "ORDER_ALREADY_EXISTS"
	case errors.Is(err, ErrOrderNotFound):
		code = codes.NotFound
		errorCode = "ORDER_NOT_FOUND"
	case errors.Is(err, ErrWeightTooHeavy):
		code = codes.InvalidArgument
		errorCode = "WEIGHT_TOO_HEAVY"
	case errors.Is(err, ErrStorageExpired):
		code = codes.FailedPrecondition
		errorCode = "STORAGE_EXPIRED"
	case errors.Is(err, ErrValidationFailed):
		code = codes.InvalidArgument
		errorCode = "VALIDATION_FAILED"
	case errors.Is(err, ErrInvalidPackage):
		code = codes.InvalidArgument
		errorCode = "INVALID_PACKAGE"
	default:
		code = codes.Internal
		errorCode = "INTERNAL_ERROR"
	}

	customErr := CustomError{}
	customErr.Error.Code = errorCode
	customErr.Error.Message = err.Error()

	jsonData, _ := json.Marshal(customErr)

	return status.Error(code, string(jsonData))
}
