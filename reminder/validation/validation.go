package reminder

import (
	"errors"
	"fmt"
	"time"
)

func ValidateReminderMessage(message string) error {
	minLen := 3
	if len(message) < minLen {
		return fmt.Errorf("Длина напоминания не может быть меньше чем %d символов", minLen)
	}

	return nil
}

func ValidateReminderTime(at time.Time) error {
	now := time.Now().Local()
	if at.Before(now) {
		return errors.New("Время напоминания должно быть в будущем")
	}

	return nil
}
