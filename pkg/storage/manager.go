package storage

import (
	"context"
)

type Manager struct {
	read  Storage
	write Storage
}

func NewManager(read, write Storage, logger Logger) *Manager {
	if logger == nil {
		logger = &defaultLogger{}
	}
	return &Manager{
		read:  NewLoggingDecorator(read, logger),
		write: NewLoggingDecorator(write, logger),
	}
}

func (m *Manager) Read() Storage {
	return m.read
}

func (m *Manager) Write() Storage {
	return m.write
}

func (m *Manager) Close(ctx context.Context) error {
	if err := m.read.Close(ctx); err != nil {
		return err
	}
	return m.write.Close(ctx)
}
