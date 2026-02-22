package storage

import "testing"

func TestCheckValidFileName(t *testing.T) {
	arg := "124"
	err := CheckValidFileName(arg)
	if err != nil {
		t.Errorf("Некорректная длина названия файла, получено %d символа, ошибка: %v", len(arg), err)
	}

	correctArg := "1223"
	err = CheckValidFileName(correctArg)
	if err != nil {
		t.Errorf("Ожидалось отсутствие ошибки для корректного имени длиной %d, получена ошибка: %v", len(correctArg), err)
	}
}
