package errors

import (
	"errors"
	"fmt"
	"runtime"
	"strings"

	"github.com/go-playground/validator/v10"
)

var ErrEmptyResult = errors.New("no result found")

// ErrorType представляет тип ошибки
type ErrorType string

const (
	// ErrorTypeInternal представляет внутреннюю ошибку сервера
	ErrorTypeInternal ErrorType = "INTERNAL"

	// ErrorTypeNotFound представляет ошибку "не найдено"
	ErrorTypeNotFound ErrorType = "NOT_FOUND"

	// ErrorTypeBadRequest представляет ошибку неправильного запроса
	ErrorTypeBadRequest ErrorType = "BAD_REQUEST"

	// ErrorTypeDatabase представляет ошибку базы данных
	ErrorTypeDatabase ErrorType = "DATABASE"

	// ErrorTypeValidation представляет ошибку валидации
	ErrorTypeValidation ErrorType = "VALIDATION"

	// ErrorTypeUnauthorized представляет ошибку авторизации
	ErrorTypeUnauthorized ErrorType = "UNAUTHORIZED"

	// ErrorTypeForbidden представляет ошибку доступа
	ErrorTypeForbidden ErrorType = "FORBIDDEN"

	// ErrorTypeExternal представляет ошибку внешнего API
	ErrorTypeExternal ErrorType = "EXTERNAL_API"
)

// Для валидации
type FieldError struct {
	Field string `json:"field"`
	Tag   string `json:"tag"`
}

// AppError представляет кастомную ошибку приложения
type AppError struct {
	Type      ErrorType // Тип ошибки
	Err       error     // Исходная ошибка
	Message   string    // Сообщение об ошибке
	Module    string    // Модуль, где произошла ошибка
	Function  string    // Функция, где произошла ошибка
	Line      int       // Строка, где произошла ошибка
	RequestID string    // ID запроса (если применимо)
	Details   any       // здесь могут быть FieldError или строки
}

// Error возвращает строковое представление ошибки
func (e *AppError) Error() string {
	return fmt.Sprintf("[%s] %s: %v", e.Type, e.Message, e.Err)
}

// Unwrap возвращает оригинальную ошибку
func (e *AppError) Unwrap() error {
	return e.Err
}

func (e *AppError) WithDetails(details any) *AppError {
	e.Details = details
	return e
}

// NewError создает новую ошибку приложения
func NewError(errType ErrorType, err error, message string) *AppError {
	pc, _, line, _ := runtime.Caller(1)
	fn := runtime.FuncForPC(pc)

	return &AppError{
		Type:     errType,
		Err:      err,
		Message:  message,
		Function: fn.Name(),
		Line:     line,
	}
}

// Улучшенная версия NewError для автоматического определения модуля
func NewErrorWithContext(errType ErrorType, err error, message string) *AppError {
	pc, file, line, _ := runtime.Caller(1)
	fn := runtime.FuncForPC(pc)

	// Извлекаем имя модуля из пути к файлу
	parts := strings.Split(file, "/")
	module := "unknown"
	if len(parts) >= 2 {
		module = parts[len(parts)-2] // предпоследняя папка
	}

	return &AppError{
		Type:     errType,
		Err:      err,
		Message:  message,
		Module:   module,
		Function: fn.Name(),
		Line:     line,
	}
}

// NewInternalError создает новую внутреннюю ошибку
func NewInternalError(err error, message string) *AppError {
	return NewError(ErrorTypeInternal, err, message)
}

// NewInternalError создает новую внешнюю ошибку
func NewExternalError(err error, message string) *AppError {
	return NewError(ErrorTypeExternal, err, message)
}

// NewNotFoundError создает новую ошибку "не найдено"
func NewNotFoundError(err error, message string) *AppError {
	return NewError(ErrorTypeNotFound, err, message)
}

// NewBadRequestError создает новую ошибку неправильного запроса
func NewBadRequestError(err error, message string) *AppError {
	return NewError(ErrorTypeBadRequest, err, message)
}

// NewDatabaseError создает новую ошибку базы данных
func NewDatabaseError(err error, message string) *AppError {
	return NewError(ErrorTypeDatabase, err, message)
}

// NewValidationError создает новую ошибку валидации
func NewValidationError(err error, message string) *AppError {
	var details []FieldError

	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range ve {
			details = append(details, FieldError{
				Field: fe.Field(),
				Tag:   fe.Tag(),
			})
		}
	}

	appErr := NewError(ErrorTypeValidation, err, message)
	appErr.Details = details
	return appErr
}

// NewUnauthorizedError создает новую ошибку авторизации
func NewUnauthorizedError(err error, message string) *AppError {
	return NewError(ErrorTypeUnauthorized, err, message)
}

// NewForbiddenError создает новую ошибку доступа
func NewForbiddenError(err error, message string) *AppError {
	return NewError(ErrorTypeForbidden, err, message)
}

// NewEmptyResultError создает ошибку, когда не найден результат
func NewEmptyResultError(message string) *AppError {
	return NewErrorWithContext(ErrorTypeNotFound, ErrEmptyResult, message)
}

// Is проверяет, является ли ошибка определенного типа
func Is(err error, target error) bool {
	return errors.Is(err, target)
}

// As устанавливает target в значение первой ошибки в цепочке ошибок
func As(err error, target interface{}) bool {
	return errors.As(err, target)
}
