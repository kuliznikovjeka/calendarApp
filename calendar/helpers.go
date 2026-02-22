package calendar

import (
	"fmt"

	"github.com/kuliznikovjeka/calendarApp/events"
)

func (calendar *Calendar) GetEvent(id string) (*events.Event, bool) {
	event, isEventExist := calendar.CalendarEvents[id]
	return event, isEventExist
}

func (calendar *Calendar) ShowEvents() {
	if len(calendar.CalendarEvents) == 0 {
		fmt.Println("Календарь пуст")
		return
	}

	for key, value := range calendar.CalendarEvents {
		fmt.Println(key, "-", value)
	}
}
