package service

import "time"

type OutboxConfig struct {
	BatchSize int
	MaxAttempts int
	PollInterval time.Duration
}

func DefaultOutboxConfig() *OutboxConfig {
	return &OutboxConfig{
		BatchSize:    10,
		MaxAttempts:  3,
		PollInterval: 2 * time.Second,
	}
}
