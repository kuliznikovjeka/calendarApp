package events

import (
	"regexp"
	"time"

	"github.com/araddon/dateparse"
	"github.com/kuliznikovjeka/calendarApp/priority"
)

func IsValidTitleEvent(title string) bool {
	pattern := `^[a-zA-Z0-9 ,\.]{3,50}$`
	matched, err := regexp.MatchString(pattern, title)

	if err != nil {
		return false
	}

	return matched
}

func validateEvent(title string, date string, _priority priority.Priority) (string, time.Time, priority.Priority, error) {
	isValidTitle := IsValidTitleEvent(title)
	if !isValidTitle {
		return "", time.Time{}, _priority, ErrIncorrectTitleEvent
	}

	t, err := dateparse.ParseAny(date)
	if err != nil {
		return "", time.Time{}, _priority, ErrIncorrectFormatDate
	}

	errPriority := _priority.Validate(string(_priority))
	if errPriority != nil {
		return "", time.Time{}, _priority, errPriority
	}

	return title, t, _priority, nil
}
