package priority

import (
	"fmt"
)

type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)


var ErrInvalidPriority = fmt.Errorf("Некорректный приоритет, допустимы %s, %s, %s", PriorityHigh, PriorityMedium, PriorityLow)

func (priority Priority) Validate(value string) error {
	switch priority {
	case PriorityLow, PriorityMedium, PriorityHigh:
		return nil
	default:
		return ErrInvalidPriority
	}
}

func (priority Priority) IsLow() bool {
	return priority == PriorityLow
}

func (priority Priority) IsMedium() bool {
	return priority == PriorityMedium
}

func (priority Priority) IsHigh() bool {
	return priority == PriorityHigh
}

func (priority Priority) IsValid() bool {
	switch priority {
	case PriorityLow, PriorityMedium, PriorityHigh:
		return true
	default:
		return false
	}
}

func (priority Priority) All() [3]Priority {
	return [3]Priority{PriorityLow, PriorityMedium, PriorityHigh}
}

func (priority Priority) Next() Priority {
	switch priority {
	case PriorityLow:
		return PriorityMedium
	case PriorityMedium:
		return PriorityHigh
	default:
		return PriorityLow
	}
}
