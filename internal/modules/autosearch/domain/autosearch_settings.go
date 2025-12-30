package autoSearchDomain

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/SoySergo/backend/internal/errors"
)

// DeliveryMethod представляет метод доставки
type ChannelType string

const (
	ChannelTypeWS       ChannelType = "ws"
	ChannelTypeTelegram ChannelType = "telegram"
)

// DeliveryTiming представляет тип времени доставки
type SendType string

const (
	SendTypeImmediate       SendType = "immediately"
	SendTypeTimingInterval  SendType = "interval"
	SendTypeTimingRegularly SendType = "regularly"
)

func (ct ChannelType) IsValid() bool {
	switch ct {
	case ChannelTypeWS, ChannelTypeTelegram:
		return true
	default:
		return false
	}
}

func (st SendType) IsValid() bool {
	switch st {
	case SendTypeImmediate, SendTypeTimingInterval, SendTypeTimingRegularly:
		return true
	default:
		return false
	}
}

type UserSettings struct {
	ID          int         `json:"id"`
	ChannelType ChannelType `json:"channel_type"`
	ChannelName string      `json:"channel_name"` // Нужно добавить в бд
	Lang        string      `json:"lang"`         // Нужно добавить в бд
	SendType    SendType    `json:"send_type"`
	Interval    *string     `json:"interval,omitempty"`       // Например: "10 minutes"
	Regularly   *string     `json:"regularly_time,omitempty"` // Например: "10:00, 13:00, 19:00"
	IsActive    bool        `json:"is_active"`
	UserID      int         `json:"user_id,omitempty"`
	FilterID    int         `json:"filter_id"`
	DateCreate  time.Time   `json:"date_create"`
	DateUpdate  *time.Time  `json:"date_update,omitempty"`
}

func (s *UserSettings) ParsedRegularly() []string {
	if s.Regularly == nil || *s.Regularly == "" {
		return nil
	}

	parts := strings.Split(*s.Regularly, ",")
	for i, part := range parts {
		parts[i] = strings.TrimSpace(part)
	}

	return parts
}

func (s *UserSettings) Validate() error {
	var fieldErrors []string

	if !s.ChannelType.IsValid() {
		fieldErrors = append(fieldErrors, fmt.Sprintf("invalid channel_type: %s", s.ChannelType))
	}

	if !s.SendType.IsValid() {
		fieldErrors = append(fieldErrors, fmt.Sprintf("invalid send_type: %s", s.SendType))
	}

	switch s.SendType {
	case SendTypeTimingInterval:
		if s.Interval == nil || *s.Interval == "" {
			fieldErrors = append(fieldErrors, "interval must be provided for send_type 'interval'")
		} else if !isValidInterval(*s.Interval) {
			fieldErrors = append(fieldErrors, fmt.Sprintf("invalid interval format: '%s' (only X hours/minutes/seconds allowed)", *s.Interval))
		}

	case SendTypeTimingRegularly:
		if s.Regularly == nil || *s.Regularly == "" {
			fieldErrors = append(fieldErrors, "regularly_time must be provided for send_type 'regularly'")
		} else {
			times := s.ParsedRegularly()
			for _, t := range times {
				if !isValidHHMM(t) {
					fieldErrors = append(fieldErrors, fmt.Sprintf("invalid time format in regularly: '%s' (expected HH:MM)", t))
				}
			}
		}
	}

	if len(fieldErrors) > 0 {
		appErr := errors.NewValidationError(
			fmt.Errorf("validation failed for %d fields", len(fieldErrors)),
			"UserSettings validation failed",
		)
		appErr.Details = fieldErrors
		return appErr
	}

	return nil
}

// Проверка формата HH:MM
func isValidHHMM(s string) bool {
	_, err := time.Parse("15:04", s)
	return err == nil
}

// Проверка, что строка — интервал (например, "10 minutes")
var intervalPattern = regexp.MustCompile(`^\d+\s+(hours?|minutes?|seconds?)$`)

func isValidInterval(s string) bool {
	return intervalPattern.MatchString(strings.ToLower(strings.TrimSpace(s)))
}

type UserSettingsUpdate struct {
	ChannelType *ChannelType `json:"channel_type,omitempty"`
	SendType    *SendType    `json:"send_type,omitempty"`
	Interval    *string      `json:"interval,omitempty"`       // Например: "10 minutes | 30 seconds"
	Regularly   *string      `json:"regularly_time,omitempty"` // Например: "10:00, 13:00, 19:00"
	IsActive    *bool        `json:"is_active,omitempty"`
	FilterID    *int         `json:"filter_id,omitempty"`
}

func (s *UserSettingsUpdate) IsEmptyUpdate() error {
	var fieldErrors []string

	hasAny := false

	if s.ChannelType != nil {
		hasAny = true
		if !s.ChannelType.IsValid() {
			fieldErrors = append(fieldErrors, fmt.Sprintf("channel_type '%s' is invalid", *s.ChannelType))
		}
	}

	if s.SendType != nil {
		hasAny = true
		if !s.SendType.IsValid() {
			fieldErrors = append(fieldErrors, fmt.Sprintf("send_type '%s' is invalid", *s.SendType))
		}
	}

	if s.IsActive != nil {
		hasAny = true
	}

	if s.FilterID != nil {
		hasAny = true
	}

	// Валидация в зависимости от SendType
	if s.SendType != nil {
		switch *s.SendType {
		case SendTypeTimingInterval:
			hasAny = true
			if s.Interval == nil || *s.Interval == "" {
				fieldErrors = append(fieldErrors, "interval must be provided for send_type 'interval'")
			} else if !isValidInterval(*s.Interval) {
				fieldErrors = append(fieldErrors, fmt.Sprintf("invalid interval format: '%s' (only X hours/minutes/seconds allowed)", *s.Interval))
			}

		case SendTypeTimingRegularly:
			hasAny = true
			if s.Regularly == nil || *s.Regularly == "" {
				fieldErrors = append(fieldErrors, "regularly_time must be provided for send_type 'regularly'")
			} else {
				times := s.ParsedRegularly()
				for _, t := range times {
					if !isValidHHMM(t) {
						fieldErrors = append(fieldErrors, fmt.Sprintf("invalid time format in regularly: '%s' (expected HH:MM)", t))
					}
				}
			}
		}
	}

	// Просто указали interval/regularly без send_type
	if s.Interval != nil && s.SendType == nil {
		hasAny = true
		fieldErrors = append(fieldErrors, "send_type must be provided with interval")
	}
	if s.Regularly != nil && s.SendType == nil {
		hasAny = true
		fieldErrors = append(fieldErrors, "send_type must be provided with regularly_time")
	}

	if !hasAny {
		appErr := errors.NewValidationError(
			fmt.Errorf("validation failed: no fields to update"),
			"Update validation failed",
		)
		appErr.Details = []string{"at least one field must be provided for update"}
		return appErr
	}

	if len(fieldErrors) > 0 {
		appErr := errors.NewValidationError(
			fmt.Errorf("validation failed for %d fields", len(fieldErrors)),
			"Update validation failed",
		)
		appErr.Details = fieldErrors
		return appErr
	}

	return nil
}
func (s *UserSettingsUpdate) ParsedRegularly() []string {
	if s.Regularly == nil {
		return nil
	}
	times := strings.Split(*s.Regularly, ",")
	for i := range times {
		times[i] = strings.TrimSpace(times[i])
	}
	return times
}
