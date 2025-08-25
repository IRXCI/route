package sqlstore

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
)

func (s *SQLStore) InsertOutbox(ctx context.Context, event *pvzmodel.Event) error {
	id := uuid.New()
	payload, err := json.Marshal(event)

	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	_, err = s.db.Exec(ctx,
		`INSERT INTO outbox (id, payload, status, created_at, attempts) 
		VALUES ($1, $2, 'CREATED', NOW(), 0)`,
		id, payload)
	return err
}

func (s *SQLStore) LockCreatedOutboxEvents(ctx context.Context, limit int) ([]pvzmodel.Outbox, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, payload, status, error, created_at, sent_at, attempts, last_attempt_at
		 FROM outbox
		 WHERE status = 'CREATED'
		 ORDER BY created_at
		 LIMIT $1
		 FOR UPDATE SKIP LOCKED`,
		limit)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	outboxes, err := pgx.CollectRows(rows, pgx.RowToStructByName[pvzmodel.Outbox])
	if err != nil || len(outboxes) == 0 {
		return outboxes, err
	}

	ids := make([]uuid.UUID, 0, len(outboxes))
	for _, o := range outboxes {
		ids = append(ids, o.ID)
	}

	_, err = s.db.Exec(ctx,
		`UPDATE outbox SET status = 'PROCESSING' WHERE id = ANY($1)`,
		ids)
	if err != nil {
		return nil, err
	}

	return outboxes, nil
}

func (s *SQLStore) UpdateOutboxStatus(ctx context.Context,
	id uuid.UUID, status string, errMsg *string) error {
	var sentAt *time.Time
	if status == "COMPLETED" {
		now := time.Now()
		sentAt = &now
	}
	_, err := s.db.Exec(ctx,
		`UPDATE outbox SET status = $1, error = $2, sent_at = $3 
		WHERE id = $4`,
		status, errMsg, sentAt, id)
	return err
}

func (s *SQLStore) IncrementOutboxAttempts(ctx context.Context, id uuid.UUID, errMsg *string) error {
	now := time.Now()
	_, err := s.db.Exec(ctx,
		`UPDATE outbox SET attempts = attempts + 1, last_attempt_at = $1, error = $2 
		WHERE id = $3`,
		now, errMsg, id)
	return err
}

func (s *SQLStore) LockProcessingOutboxEvents(ctx context.Context, limit int) ([]pvzmodel.Outbox, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, payload, status, error, created_at, sent_at, attempts, last_attempt_at
		 FROM outbox
		 WHERE status = 'PROCESSING'
		 AND (last_attempt_at IS NULL OR last_attempt_at < NOW() - INTERVAL '2 seconds')
		 ORDER BY created_at
		 LIMIT $1
		 FOR UPDATE SKIP LOCKED`,
		limit)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	outboxes, err := pgx.CollectRows(rows, pgx.RowToStructByName[pvzmodel.Outbox])
	if err != nil || len(outboxes) == 0 {
		return outboxes, err
	}

	ids := make([]uuid.UUID, 0, len(outboxes))
	for _, o := range outboxes {
		ids = append(ids, o.ID)
	}

	_, err = s.db.Exec(ctx,
		`UPDATE outbox SET last_attempt_at = NOW() WHERE id = ANY($1)`,
		ids)
	if err != nil {
		return nil, err
	}

	return outboxes, nil
}
