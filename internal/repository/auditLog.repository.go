package repository

import (
	"context"
	"fmt"
)

func (r *Repo) CreateAuditLogRepository(ctx context.Context, userID int, action string, secretKey *string, ip string) error {
	query := `INSERT INTO audit_logs (user_id, action, secret_key, ip) VALUES ($1, $2, $3, $4)`
	_, err := r.pool.Exec(ctx, query, userID, action, secretKey, ip)
	if err != nil {
		return fmt.Errorf("failed to create audit log: %w", err)
	}

	return nil
}
