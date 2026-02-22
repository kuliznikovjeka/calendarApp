package events

import "errors"

var (
	ErrReminderNotFound    = errors.New("Напоминания не существует")
	ErrEventNotFound       = errors.New("Событие не найдено")
	ErrIncorrectTitleEvent = errors.New("Название события невалидно")
	ErrIncorrectFormatDate = errors.New("Неверный формат даты")
	ErrReminderPastTime    = errors.New("Напоминание не может быть установлено на прошедшее время")
)

type ErrorMessages struct {
	CreateEvent         string
	DeleteEvent         string
	IncorrectFormatDate string
	IncorrectTitleEvent string
	EventNotFound       string
}

var EventErrorMessages = ErrorMessages{
	CreateEvent:         "Ошибка создания события:",
	DeleteEvent:         "Ошибка удаления:",
	IncorrectFormatDate: "Неверный формат даты",
	IncorrectTitleEvent: "Название события невалидно",
	EventNotFound:       "Событие не найдено",
}
