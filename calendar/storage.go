package calendar

import "encoding/json"

func (calendar *Calendar) Load() error {
	data, err := calendar.storage.Load()
	if err != nil {
		return err
	}

	return json.Unmarshal(data, &calendar.CalendarEvents)
}

func (calendar *Calendar) Save() error {
	data, err := json.Marshal(calendar.CalendarEvents)
	if err != nil {
		return err
	}

	return calendar.storage.Save(data)
}
