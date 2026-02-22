package reminder

import (
	"errors"
	"fmt"
	"time"

	validation "github.com/kuliznikovjeka/calendarApp/reminder/validation"
)

type Reminder struct {
	Message string
	At      time.Time
	Sent    bool
	Timer   *time.Timer `json:"-"`
}

const incorrectReminderArgs = "Не возможно создать напоминание: %w"

func NewReminder(message string, at time.Time) (*Reminder, error) {
	errMessage := validation.ValidateReminderMessage(message)
	if errMessage != nil {
		return nil, fmt.Errorf(incorrectReminderArgs, errMessage)
	}

	errAt := validation.ValidateReminderTime(at)
	if errAt != nil {
		return nil, fmt.Errorf(incorrectReminderArgs, errAt)
	}

	return &Reminder{
		Message: message,
		At:      at,
		Sent:    false,
		Timer:   nil,
	}, nil
}

func (reminder *Reminder) Start(notify func(string)) {
	duration := time.Until(reminder.At)

	sendHandler := func() {
		reminder.Send(notify)
	}

	timer := time.AfterFunc(duration, sendHandler)
	reminder.Timer = timer
}

func (reminder *Reminder) Send(notify func(string)) {
	if reminder.Sent {
		return
	}

	notify(reminder.Message)
	reminder.Sent = true
}

func (reminder *Reminder) Stop() error {
	if reminder.Timer == nil {
		return errors.New("Невозможно остановить напоминания, таймер не найден")
	}

	reminder.Sent = false
	isStopped := reminder.Timer.Stop()

	if isStopped {
		fmt.Println("Напоминание выключено")
	} else {
		fmt.Println("Напоминание уже сработало или выключено")
	}

	return nil
}
