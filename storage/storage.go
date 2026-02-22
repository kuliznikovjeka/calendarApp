package storage

type Store interface {
	Save(data []byte) error
	Load() ([]byte, error)
	GetFileName() string
}

type Storage struct {
	filename string
}

func (storage *Storage) GetFileName() string {
	return storage.filename
}
