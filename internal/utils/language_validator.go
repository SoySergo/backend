package utils

import (
	"fmt"
	"strings"

	"github.com/SoySergo/backend/config"
	"github.com/SoySergo/backend/internal/errors"
)

var supportedLanguages map[string]bool
var supportedLanguagesList []string

// InitLanguageValidator инициализирует валидатор языков из конфига
func InitLanguageValidator(cfg *config.Config) {
	supportedLanguages = make(map[string]bool)
	supportedLanguagesList = make([]string, 0, len(cfg.App.Languages))

	for _, lang := range cfg.App.Languages {
		supportedLanguages[lang] = true
		supportedLanguagesList = append(supportedLanguagesList, lang)
	}
}

// ValidateLanguage проверяет валидность языка
func ValidateLanguage(lang string) *errors.AppError {
	if lang == "" {
		return nil // пустой язык допустим
	}

	trimmedLang := strings.TrimSpace(lang)

	if !supportedLanguages[trimmedLang] {
		var fieldErrors []errors.FieldError
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field: "language",
			Tag:   "oneof=" + strings.Join(supportedLanguagesList, " "),
		})

		appErr := errors.NewValidationError(
			nil,
			"Unsupported language",
		)
		appErr.Details = fieldErrors
		return appErr
	}

	return nil
}

// NormalizeLanguage нормализует язык (убирает пробелы)
func NormalizeLanguage(lang string) string {
	if lang == "" {
		// Возвращаем первый язык из конфига как по умолчанию
		if len(supportedLanguagesList) > 0 {
			return supportedLanguagesList[0]
		}
		fmt.Printf("use default 'es'")

		return "es" // fallback
	}
	return strings.TrimSpace(lang)
}
