package repository

import (
	"context"
	"fmt"

	"pqc-platform/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SessionRepository interface {
	List(ctx context.Context, limit, offset int) ([]domain.Session, error)
	UpsertBatch(ctx context.Context, sessions []domain.Session) error
	CountActive(ctx context.Context) (int, error)
}

type sessionRepository struct {
	pool *pgxpool.Pool
}

func NewSessionRepository(pool *pgxpool.Pool) SessionRepository {
	return &sessionRepository{pool: pool}
}

func (r *sessionRepository) List(ctx context.Context, limit, offset int) ([]domain.Session, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT s.session_id,
		       s.username,
		       s.bastion_id,
		       COALESCE(b.hostname, s.bastion_id) AS bastion,
		       s.target,
		       s.auth_algo,
		       s.kex_algo,
		       s.mode,
		       s.duration_sec,
		       s.status,
		       s.started_at,
		       s.updated_at
		FROM sessions s
		LEFT JOIN bastions b ON b.id = s.bastion_id
		ORDER BY s.updated_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	out := make([]domain.Session, 0, limit)
	for rows.Next() {
		var s domain.Session
		if err := rows.Scan(&s.SessionID, &s.User, &s.BastionID, &s.Bastion, &s.Target, &s.AuthAlgo, &s.KEXAlgo, &s.Mode, &s.DurationSec, &s.Status, &s.StartedAt, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan sessions: %w", err)
		}
		s.KEX = s.KEXAlgo
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sessions: %w", err)
	}
	return out, nil
}

func (r *sessionRepository) UpsertBatch(ctx context.Context, sessions []domain.Session) error {
	if len(sessions) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, s := range sessions {
		batch.Queue(`
			INSERT INTO sessions(session_id, username, bastion_id, target, auth_algo, kex_algo, mode, duration_sec, status, started_at, updated_at)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
			ON CONFLICT(session_id) DO UPDATE SET
				username = EXCLUDED.username,
				bastion_id = EXCLUDED.bastion_id,
				target = EXCLUDED.target,
				auth_algo = EXCLUDED.auth_algo,
				kex_algo = EXCLUDED.kex_algo,
				mode = EXCLUDED.mode,
				duration_sec = EXCLUDED.duration_sec,
				status = EXCLUDED.status,
				updated_at = EXCLUDED.updated_at
		`, s.SessionID, s.User, s.BastionID, s.Target, s.AuthAlgo, s.KEXAlgo, s.Mode, s.DurationSec, s.Status, s.StartedAt, s.UpdatedAt)
	}
	res := r.pool.SendBatch(ctx, batch)
	defer res.Close()
	for range sessions {
		if _, err := res.Exec(); err != nil {
			return fmt.Errorf("upsert sessions batch: %w", err)
		}
	}
	return nil
}

func (r *sessionRepository) CountActive(ctx context.Context) (int, error) {
	var count int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM sessions WHERE status = 'active'`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count active sessions: %w", err)
	}
	return count, nil
}
