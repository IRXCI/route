package storage

import "context"

type DBMode int

const (
	ReadMode DBMode = iota
	WriteMode
)

type dbModeKey struct{}

func WithDBMode(ctx context.Context, mode DBMode) context.Context {
	return context.WithValue(ctx, dbModeKey{}, mode)
}

func GetDBMode(ctx context.Context) DBMode {
	if mode, ok := ctx.Value(dbModeKey{}).(DBMode); ok {
		return mode
	}
	return WriteMode
}
