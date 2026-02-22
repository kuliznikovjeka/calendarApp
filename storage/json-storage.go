package storage

import (
	"fmt"
	"os"

	utils "github.com/kuliznikovjeka/calendarApp/storage/utils"
)

type JsonStorage struct {
	*Storage
}

const accessCodeToWriteFile os.FileMode = 0644

func NewJsonStorage(filename string) (*JsonStorage, error) {
	err := utils.CheckValidFileName(filename)
	if err != nil {
		return nil, fmt.Errorf("Невозможно создать json хранилище: %w", err)
	}

	return &JsonStorage{
		&Storage{filename: filename},
	}, nil
}

func (storage *JsonStorage) Save(data []byte) error {
	err := os.WriteFile(storage.GetFileName(), data, accessCodeToWriteFile)

	if err != nil {
		return fmt.Errorf("Ошибка сохранения данных в json-storage: %w", err)
	}

	return nil
}

func (storage *JsonStorage) Load() ([]byte, error) {
	bytes, err := os.ReadFile(storage.GetFileName())
	if err != nil {
		return nil, fmt.Errorf("Ошибка загрузки данных из json-storage: %w", err)
	}

	return bytes, nil
}
