package events

import (
	"github.com/google/uuid"
)

func getNextID() string {
	return uuid.New().String()
}
