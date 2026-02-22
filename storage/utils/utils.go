package storage

import "fmt"

const minLenFileName int = 3

func CheckValidFileName(filename string) error {
	if len(filename) < minLenFileName {
		return fmt.Errorf("Слишком короткое название файла, необходимо минимум %d cимволов", minLenFileName)
	}

	return nil
}
