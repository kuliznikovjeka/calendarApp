package storage

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"

	utils "github.com/kuliznikovjeka/calendarApp/storage/utils"
)

var ErrZipEmpty = errors.New("Архив календаря пуст")

type ZipStorage struct {
	*Storage
}

func NewZipStorage(fileName string) (*ZipStorage, error) {
	err := utils.CheckValidFileName(fileName)
	if err != nil {
		return nil, fmt.Errorf("Невозможно создать zip хранилище: %w", err)
	}

	return &ZipStorage{
		&Storage{filename: fileName},
	}, nil
}

func (storage *ZipStorage) Save(data []byte) error {
	file, err := os.Create(storage.GetFileName())
	if err != nil {
		return fmt.Errorf("Ошибка сохранения данных в хранилище: %w", err)
	}
	defer file.Close()

	zipWriter := zip.NewWriter(file)
	defer zipWriter.Close()

	fileWriter, err := zipWriter.Create("data")
	if err != nil {
		return fmt.Errorf("Ошибка создания io.Writer в zip хранилище: %w", err)
	}
	_, err = fileWriter.Write(data)
	if err != nil {
		return fmt.Errorf("Ошибка записи данных в io.Writer в zip хранилище: %w", err)
	}
	return nil
}

func (storage *ZipStorage) Load() ([]byte, error) {
	reader, err := zip.OpenReader(storage.GetFileName())
	if err != nil {
		return nil, fmt.Errorf("Ошибка загрузки данных из zip хранилища: %w", err)
	}
	defer reader.Close()

	if len(reader.File) == 0 {
		return nil, ErrZipEmpty
	}

	file := reader.File[0]
	readCloser, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("Ошибка открытия файла в zip хранилище: %w", err)
	}
	defer readCloser.Close()

	data, err := io.ReadAll(readCloser)
	if err != nil {
		return nil, fmt.Errorf("Ошибка чтения данных из файла в zip хранилище: %w", err)
	}

	return data, nil
}
