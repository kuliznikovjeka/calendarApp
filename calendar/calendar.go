package calendar

import (
	"fmt"

	"github.com/kuliznikovjeka/calendarApp/events"
	"github.com/kuliznikovjeka/calendarApp/priority"
	"github.com/kuliznikovjeka/calendarApp/storage"
)

type Calendar struct {
	CalendarEvents map[string]*events.Event
	storage        storage.Store
	Notification   chan string
}

func NewCalendar(storage storage.Store) *Calendar {
	return &Calendar{
		CalendarEvents: make(map[string]*events.Event),
		storage:        storage,
		Notification:   make(chan string),
	}
}

func (calendar *Calendar) AddEvent(title string, date string, priority priority.Priority) (*events.Event, error) {
	event, err := events.NewEvent(title, date, priority)
	if err != nil {
		return nil, fmt.Errorf("Ошибка добавления события в календарь: %w", err)
	}

	calendar.CalendarEvents[event.ID] = event
	return event, nil
}

func (calendar *Calendar) DeleteEvent(id string) error {
	_, isEventExist := calendar.GetEvent(id)
	if !isEventExist {
		return fmt.Errorf("Ошибка удаления события из календаря: %w", events.ErrEventNotFound)
	}

	delete(calendar.CalendarEvents, id)

	return nil
}

func (calendar *Calendar) EditEvent(id string, title string, date string, priority priority.Priority) error {
	event, isEventExist := calendar.GetEvent(id)
	if !isEventExist {
		return fmt.Errorf("Ошибка обновления события в календаре: %w", events.ErrEventNotFound)
	}

	errUpdate := event.UpdateEvent(title, date, priority)
	if errUpdate != nil {
		return fmt.Errorf("Ошибка обновления события в календаре: %w", errUpdate)
	}

	calendar.CalendarEvents[id] = event
	return nil
}
