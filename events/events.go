package events

import (
	"fmt"
	"time"

	"github.com/kuliznikovjeka/calendarApp/priority"
	"github.com/kuliznikovjeka/calendarApp/reminder"
)

type Event struct {
	ID       string             `json:"id"`
	Title    string             `json:"title"`
	StartAt  time.Time          `json:"startAt"`
	Priority priority.Priority  `json:"priority"`
	Reminder *reminder.Reminder `json:"reminder"`
}

func NewEvent(title string, dateStr string, priority priority.Priority) (*Event, error) {
	validatedTitle, validatedDate, validatedPriority, validationError := validateEvent(title, dateStr, priority)

	if validationError != nil {
		return nil, fmt.Errorf("Невозможно создать событие: %w", validationError)
	}

	return &Event{
		ID:       getNextID(),
		Title:    validatedTitle,
		StartAt:  validatedDate,
		Priority: validatedPriority,
		Reminder: nil,
	}, nil
}

func (event *Event) UpdateEvent(title string, dateStr string, priority priority.Priority) error {
	validatedTitle, validatedDate, validatedPriority, validationError := validateEvent(title, dateStr, priority)

	if validationError != nil {
		return fmt.Errorf("Невозможно обновить событие: %w", validationError)
	}

	event.Title = validatedTitle
	event.StartAt = validatedDate
	event.Priority = validatedPriority

	return nil
}
