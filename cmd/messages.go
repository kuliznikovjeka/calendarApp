package cmd

import (
	"errors"

	"github.com/kuliznikovjeka/calendarApp/events"
	"github.com/kuliznikovjeka/calendarApp/priority"
	"github.com/kuliznikovjeka/calendarApp/storage"
)

type Message = string

const (
	msgPrompt                      Message = ">> %s\n"
	msgAvailableFormatsAndCommands Message = "Доступные форматы и команды:"
	msgFormatAdd                   Message = "Формат: %s \"название события\" \"дата и время\" \"приоритет\"\n"
	msgEventAdded                  Message = "Событие: %s добавлено\n"
	msgFormatAddRemind             Message = "Формат: %s \"идентификатор\" \"название напоминания\" \"время напоминания\"\n"
	msgReminderAdded               Message = "Напоминание добавлено"
	msgFormatRemove                Message = "Формат: %s \"идентификатор\"\n"
	msgEventDeleted                Message = "Событие с айдишником %s удалено\n"
	msgFormatUpdate                Message = "Формат: %s \"идентификатор\" \"название события\" \"дата и время\" \"приоритет\"\n"
	msgEventUpdated                Message = "Событие обновлено"
	msgFormatList                  Message = "Формат: %s\n"
	msgFormatHelp                  Message = "Формат: %s\n"
	msgUnknownCommand              Message = "Неизвестная команда:"
	msgEnterHelpForCommands        Message = "Введите %s для списка команд\n"
	msgReminder                    Message = "Напоминание %s\n"

	logCommandReceived      Message = "Получена команда: %s"
	logParseError           Message = "Ошибка парсинга команды: %v"
	logInvalidArgsAdd       Message = "Неверный формат команды add: получено %d аргументов, ожидалось 4"
	logAddingEvent          Message = "Добавление события: title=%s, date=%s, priority=%s"
	logEventAddError        Message = "Ошибка добавления события: %v"
	logEventAddedSuccess    Message = "Событие успешно добавлено: %s (ID: %s)"
	logInvalidArgsAddRemind Message = "Неверный формат команды add-remind: получено %d аргументов, ожидалось 4"
	logAddingReminder       Message = "Добавление напоминания: id=%s, message=%s, at=%s"
	logReminderAddError     Message = "Ошибка добавления напоминания: %v"
	logReminderAddedSuccess Message = "Напоминание успешно добавлено для события ID: %s"
	logInvalidArgsRemove    Message = "Неверный формат команды remove: получено %d аргументов, ожидалось 2"
	logRemovingEvent        Message = "Удаление события: id=%s"
	logEventRemoveError     Message = "Ошибка удаления события: %v"
	logEventRemovedSuccess  Message = "Событие успешно удалено: ID=%s"
	logInvalidArgsUpdate    Message = "Неверный формат команды update: получено %d аргументов, ожидалось 5"
	logUpdatingEvent        Message = "Обновление события: id=%s, title=%s, date=%s, priority=%s"
	logEventUpdateError     Message = "Ошибка обновления события: %v"
	logEventUpdatedSuccess  Message = "Событие успешно обновлено: ID=%s"
	logInvalidArgsList      Message = "Неверный формат команды list: получено %d аргументов, ожидалось 1"
	logShowingList          Message = "Показ списка событий"
	logInvalidArgsHelp      Message = "Неверный формат команды help: получено %d аргументов, ожидалось 1"
	logShowingHelp          Message = "Показ справки"
	logExitStarted          Message = "Завершение работы приложения"
	logCalendarSaveError    Message = "Ошибка сохранения календаря при выходе: %v"
	logCalendarSaved        Message = "Календарь успешно сохранен"
	logAppTerminated        Message = "Приложение завершено"
	logUnknownCommand       Message = "Неизвестная команда: %s"
	logCmdInterfaceStarted  Message = "Запуск CMD интерфейса"
	logReminderSent         Message = "Отправлено напоминание: %s"
)

func getUserFriendlyMessage(err error) string {
	switch {
	case errors.Is(err, events.ErrEventNotFound):
		return "Событие не найдено."
	case errors.Is(err, events.ErrIncorrectTitleEvent):
		return "Название события невалидно. Используйте от 3 до 50 символов (буквы, цифры, пробелы, запятые, точки)."
	case errors.Is(err, events.ErrIncorrectFormatDate):
		return "Неверный формат даты. Укажите дату и время в поддерживаемом формате."
	case errors.Is(err, events.ErrReminderPastTime):
		return "Нельзя установить напоминание на прошедшее время."
	case errors.Is(err, priority.ErrInvalidPriority):
		return "Некорректный приоритет. Допустимы: low, medium, high."
	case errors.Is(err, storage.ErrZipEmpty):
		return "Файл календаря пуст или повреждён."
	default:
		return "Произошла ошибка. Попробуйте ещё раз."
	}
}
