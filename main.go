package main

import (
	"fmt"

	"github.com/kuliznikovjeka/calendarApp/calendar"
	"github.com/kuliznikovjeka/calendarApp/cmd"
	"github.com/kuliznikovjeka/calendarApp/logger"
	"github.com/kuliznikovjeka/calendarApp/storage"
)

func main() {
	logger.InitLogger("app.log")
	defer logger.CloseFile()

	logger.System("Инициализация логгера и запуск приложения")

	zipStorage, zipStorageErr := storage.NewZipStorage("calendar.zip")
	if zipStorageErr != nil {
		fmt.Println(zipStorageErr)
		logger.Error(zipStorageErr.Error())
		return
	}

	logger.System("Загрузилось хранилище")

	_calendar := calendar.NewCalendar(zipStorage)
	_calendar.Load()

	logger.System("Загрузился календарь")

	cli := cmd.NewCmd(_calendar, zipStorage)

	cli.Run()
}
