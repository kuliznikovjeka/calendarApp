package reminder

import "testing"

func TestValidate(t *testing.T) {
	arg := "123"
	err := ValidateReminderMessage(arg)

	if err != nil {
		t.Fatalf("Передано невалидное значение, получено сообщение длиной %d, ошибка: %v", len(arg), err)
	}
}
