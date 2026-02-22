package priority

import "testing"

func TestIsLow(t *testing.T) {
	isLow := Priority.IsLow(PriorityLow)
	if !isLow {
		t.Errorf("Ошибка: для %s ожидалось true, получено %t", PriorityLow, isLow)
	}

	priorities := []Priority{PriorityHigh, PriorityMedium, "unknown", ""}
	for _, priority := range priorities {
		isLow := Priority.IsLow(priority)
		if isLow {
			t.Errorf("Ошибка: при проверке некорректных приоритетов ожидалось false, получено %t. Передан корректный аргумент %s", isLow, PriorityLow)
		}
	}
}
