package storage

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yezholov/vat-validatior/backend/internal/models"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (s *PostgresStore) SaveValidationResult(ctx context.Context, record *models.VATValidationRecord) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var latestEntityName string
	var latestEntityAddress string
	var found bool

	err = tx.QueryRow(ctx, `
		SELECT entity_name, entity_address
		FROM vat_audit_log
		WHERE full_vat = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, record.FullVAT).Scan(&latestEntityName, &latestEntityAddress)
	if err == nil {
		found = true
	}

	if err != nil && err != pgx.ErrNoRows {
		return fmt.Errorf("failed to read latest vat row: %w", err)
	}

	if found && equalNormalized(latestEntityName, record.EntityName) && equalNormalized(latestEntityAddress, record.EntityAddress) {
		_, err = tx.Exec(ctx, `
			UPDATE vat_audit_log
			SET last_confirmed_at = $2,
			    is_valid = $3,
			    raw_response = $4
			WHERE id = (
				SELECT id
				FROM vat_audit_log
				WHERE full_vat = $1
				ORDER BY created_at DESC
				LIMIT 1
			)
		`, record.FullVAT, record.LastConfirmedAt, record.IsValid, record.RawResponse)
		if err != nil {
			return fmt.Errorf("failed to update last_confirmed_at: %w", err)
		}
	} else {
		_, err = tx.Exec(ctx, `
			INSERT INTO vat_audit_log (
				full_vat,
				entity_name,
				entity_address,
				is_valid,
				created_at,
				last_confirmed_at,
				raw_response
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`,
			record.FullVAT,
			record.EntityName,
			record.EntityAddress,
			record.IsValid,
			record.LastConfirmedAt,
			record.LastConfirmedAt,
			record.RawResponse,
		)
		if err != nil {
			return fmt.Errorf("failed to insert vat history row: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func equalNormalized(a, b string) bool {
	return strings.TrimSpace(a) == strings.TrimSpace(b)
}

func (s *PostgresStore) GetVATEntityTimeline(ctx context.Context, fullVAT string) ([]models.VATEntityHistoryItem, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT created_at, entity_name, entity_address
		FROM vat_audit_log
		WHERE full_vat = $1
		ORDER BY created_at ASC
	`, fullVAT)
	if err != nil {
		return nil, fmt.Errorf("failed to query vat timeline: %w", err)
	}
	defer rows.Close()

	history := make([]models.VATEntityHistoryItem, 0)
	for rows.Next() {
		var createdAt time.Time
		var name string
		var address string
		if err := rows.Scan(&createdAt, &name, &address); err != nil {
			return nil, fmt.Errorf("failed to scan vat timeline row: %w", err)
		}
		history = append(history, models.VATEntityHistoryItem{
			Date:    createdAt,
			Name:    strings.TrimSpace(name),
			Address: strings.TrimSpace(address),
		})
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate vat timeline rows: %w", err)
	}

	return history, nil
}

func (s *PostgresStore) ListAuditRequests(ctx context.Context, limit, offset int) ([]models.AdminRequestItem, int64, error) {
	var total int64
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM vat_audit_log`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count audit log rows: %w", err)
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, full_vat, entity_name, entity_address, is_valid, last_confirmed_at, created_at
		FROM vat_audit_log
		ORDER BY last_confirmed_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query audit log: %w", err)
	}
	defer rows.Close()

	items := make([]models.AdminRequestItem, 0)
	for rows.Next() {
		var it models.AdminRequestItem
		if err := rows.Scan(
			&it.ID,
			&it.VATNumber,
			&it.Name,
			&it.Address,
			&it.Valid,
			&it.RequestDate,
			&it.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan audit log row: %w", err)
		}
		it.Name = strings.TrimSpace(it.Name)
		it.Address = strings.TrimSpace(it.Address)
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("failed to iterate audit log rows: %w", err)
	}

	return items, total, nil
}

func (s *PostgresStore) ListAdminCompanies(ctx context.Context, limit, offset int) ([]models.AdminCompanyItem, int64, error) {
	var total int64
	if err := s.pool.QueryRow(ctx, `
		SELECT COUNT(DISTINCT full_vat) FROM vat_audit_log WHERE is_valid = true
	`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count distinct companies: %w", err)
	}

	rows, err := s.pool.Query(ctx, `
		WITH valid AS (
			SELECT full_vat, entity_name, entity_address, created_at, last_confirmed_at
			FROM vat_audit_log
			WHERE is_valid = true
		),
		latest AS (
			SELECT DISTINCT ON (full_vat)
				full_vat,
				entity_name,
				entity_address
			FROM valid
			ORDER BY full_vat, last_confirmed_at DESC
		),
		agg AS (
			SELECT full_vat, MIN(created_at) AS first_seen, MAX(last_confirmed_at) AS last_validation
			FROM valid
			GROUP BY full_vat
		)
		SELECT l.full_vat, l.entity_name, l.entity_address, a.first_seen, a.last_validation
		FROM latest l
		INNER JOIN agg a USING (full_vat)
		ORDER BY a.last_validation DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query admin companies: %w", err)
	}
	defer rows.Close()

	items := make([]models.AdminCompanyItem, 0)
	for rows.Next() {
		var it models.AdminCompanyItem
		if err := rows.Scan(&it.VATNumber, &it.Name, &it.Address, &it.FirstSeen, &it.LastValidation); err != nil {
			return nil, 0, fmt.Errorf("failed to scan admin company row: %w", err)
		}
		it.Name = strings.TrimSpace(it.Name)
		it.Address = strings.TrimSpace(it.Address)
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("failed to iterate admin company rows: %w", err)
	}

	return items, total, nil
}

func (s *PostgresStore) GetLatestValidByVAT(ctx context.Context, fullVAT string) (*models.AdminLatestValidRow, error) {
	var row models.AdminLatestValidRow
	err := s.pool.QueryRow(ctx, `
		SELECT entity_name, entity_address, last_confirmed_at
		FROM vat_audit_log
		WHERE full_vat = $1 AND is_valid = true
		ORDER BY last_confirmed_at DESC
		LIMIT 1
	`, fullVAT).Scan(&row.EntityName, &row.EntityAddress, &row.LastConfirmedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query latest valid row: %w", err)
	}
	row.EntityName = strings.TrimSpace(row.EntityName)
	row.EntityAddress = strings.TrimSpace(row.EntityAddress)
	return &row, nil
}
