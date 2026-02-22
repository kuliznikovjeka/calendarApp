package calendar

import (
	"fmt"

	"github.com/araddon/dateparse"
	"github.com/kuliznikovjeka/calendarApp/events"
)

const errSetEventMessage = "Ошибка установки напоминания в календаре: %w"
const errCancelEvent = "Ошибка отмены напоминания в календаре: %w"
const errRemoveEvent = "Ошибка удаления напоминания из календаря: %w"

func (calendar *Calendar) Notify(message string) {
	calendar.Notification <- message
}

func (calendar *Calendar) SetEventReminder(id string, message string, at string) error {
	event, isEventExist := calendar.GetEvent(id)
	if !isEventExist {
		return fmt.Errorf(errSetEventMessage, events.ErrEventNotFound)
	}

	_time, errDateParse := dateparse.ParseLocal(at)
	if errDateParse != nil {
		return fmt.Errorf(errSetEventMessage, errDateParse)
	}

	err := event.AddReminder(message, _time, calendar.Notify)
	if err != nil {
		return fmt.Errorf(errSetEventMessage, err)
	}
	return nil
}

func (calendar *Calendar) CancelEventReminder(id string) error {
	event, isEventExist := calendar.GetEvent(id)
	if !isEventExist {
		return fmt.Errorf(errCancelEvent, events.ErrEventNotFound)
	}

	cancelErr := event.CancelReminder()
	if cancelErr != nil {
		return fmt.Errorf(errCancelEvent, cancelErr)
	}

	removeErr := event.RemoveReminder()
	if removeErr != nil {
		return fmt.Errorf(errRemoveEvent, removeErr)
	}

	return nil
}
