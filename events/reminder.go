package events

import (
	"fmt"
	"time"

	"github.com/kuliznikovjeka/calendarApp/reminder"
)

func (event *Event) AddReminder(message string, at time.Time, notify func(string)) error {
	reminder, err := reminder.NewReminder(message, at)
	if err != nil {
		return fmt.Errorf("Невозможно добавить напоминание: %w", err)
	}

	if reminder.At.Before(time.Now()) {
		return ErrReminderPastTime
	}

	event.CancelReminder()

	event.Reminder = reminder
	event.Reminder.Start(notify)

	return nil
}

func (event *Event) CancelReminder() error {
	if event.Reminder == nil {
		return fmt.Errorf("Невозможно отменить напоминание: %w", ErrReminderNotFound)
	}

	err := event.Reminder.Stop()
	return err
}

func (event *Event) RemoveReminder() error {
	if event.Reminder == nil {
		return fmt.Errorf("Невозможно удалить напоминание: %w", ErrReminderNotFound)
	}

	err := event.Reminder.Stop()
	if err != nil {
		return err
	}

	event.Reminder = nil
	return nil
}
