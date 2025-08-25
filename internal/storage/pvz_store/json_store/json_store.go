package jsonstore

import (
	"context"
	"encoding/json"
	"os"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"

	"github.com/google/uuid"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
)

type JSONStore struct {
	path string
	file *os.File
	data *pvzmodel.StorageData
}

func NewJsonStorage(path string) (*JSONStore, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o666)
	if err != nil {
		return nil, err
	}

	s := &JSONStore{
		path: path,
		file: f,
		data: &pvzmodel.StorageData{},
	}
	s.readDataFromFile(f)

	return s, nil
}

func (s *JSONStore) Close() error {
	if s.file != nil {
		return s.file.Close()
	}
	return nil
}

func (s *JSONStore) readDataFromFile(file *os.File) (err error) {
	decoder := json.NewDecoder(file)

	err = decoder.Decode(&s.data)
	if err != nil {
		return err
	}

	return nil
}

func (s *JSONStore) save() error {
	file, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(utils.StorageFile, file, 0644); err != nil {
		return err
	}

	return nil
}

func (s *JSONStore) LockCreatedOutboxEvents(
	ctx context.Context, limit int) ([]pvzmodel.Outbox, error) {
	return []pvzmodel.Outbox{}, nil
}

func (s *JSONStore) LockProcessingOutboxEvents(
	ctx context.Context, limit int) ([]pvzmodel.Outbox, error) {
	return []pvzmodel.Outbox{}, nil
}

func (s *JSONStore) IncrementOutboxAttempts(
	ctx context.Context, id uuid.UUID, errMsg *string) error {
	return nil
}

func (s *JSONStore) InsertOutbox(
	ctx context.Context, event *pvzmodel.Event) error {
	return nil
}

func (s *JSONStore) UpdateOutboxStatus(
	ctx context.Context, id uuid.UUID, status string, errMsg *string) error {
	return nil
}

func (s *JSONStore) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}
