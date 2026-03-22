package repository

import (
	"context"
	"fmt"

	"pqc-platform/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TunnelRepository interface {
	List(ctx context.Context, limit, offset int) ([]domain.Tunnel, error)
	UpsertBatch(ctx context.Context, tunnels []domain.Tunnel) error
	CountActive(ctx context.Context) (int, error)
}

type tunnelRepository struct {
	pool *pgxpool.Pool
}

func NewTunnelRepository(pool *pgxpool.Pool) TunnelRepository {
	return &tunnelRepository{pool: pool}
}

func (r *tunnelRepository) List(ctx context.Context, limit, offset int) ([]domain.Tunnel, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT tunnel_id, source, destination, kem, auth, mode, data_transferred_mb,
		       sa_lifetime_remaining_s, status, updated_at
		FROM tunnels
		ORDER BY updated_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list tunnels: %w", err)
	}
	defer rows.Close()

	out := make([]domain.Tunnel, 0, limit)
	for rows.Next() {
		var t domain.Tunnel
		if err := rows.Scan(&t.TunnelID, &t.Source, &t.Destination, &t.KEM, &t.Auth, &t.Mode, &t.DataTransferredMB, &t.SALifetimeRemainingS, &t.Status, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan tunnel: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tunnels: %w", err)
	}
	return out, nil
}

func (r *tunnelRepository) UpsertBatch(ctx context.Context, tunnels []domain.Tunnel) error {
	if len(tunnels) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, t := range tunnels {
		batch.Queue(`
			INSERT INTO tunnels(tunnel_id, source, destination, kem, auth, mode, data_transferred_mb, sa_lifetime_remaining_s, status, updated_at)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			ON CONFLICT(tunnel_id) DO UPDATE SET
				source = EXCLUDED.source,
				destination = EXCLUDED.destination,
				kem = EXCLUDED.kem,
				auth = EXCLUDED.auth,
				mode = EXCLUDED.mode,
				data_transferred_mb = EXCLUDED.data_transferred_mb,
				sa_lifetime_remaining_s = EXCLUDED.sa_lifetime_remaining_s,
				status = EXCLUDED.status,
				updated_at = EXCLUDED.updated_at
		`, t.TunnelID, t.Source, t.Destination, t.KEM, t.Auth, t.Mode, t.DataTransferredMB, t.SALifetimeRemainingS, t.Status, t.UpdatedAt)
	}
	res := r.pool.SendBatch(ctx, batch)
	defer res.Close()
	for range tunnels {
		if _, err := res.Exec(); err != nil {
			return fmt.Errorf("upsert tunnels batch: %w", err)
		}
	}
	return nil
}

func (r *tunnelRepository) CountActive(ctx context.Context) (int, error) {
	var count int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM tunnels WHERE status = 'active'`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count active tunnels: %w", err)
	}
	return count, nil
}
