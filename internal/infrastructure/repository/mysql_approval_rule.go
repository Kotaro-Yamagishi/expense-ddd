package repository

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/google/uuid"
)

type ApprovalRuleRow struct {
	ID            string   `json:"id"`
	TenantID      string   `json:"tenant_id"`
	MinAmount     int64    `json:"min_amount"`
	MaxAmount     *int64   `json:"max_amount"`
	RequiredRoles []string `json:"required_roles"`
}

type MySQLApprovalRuleRepository struct {
	db *sql.DB
}

func NewMySQLApprovalRuleRepository(db *sql.DB) *MySQLApprovalRuleRepository {
	return &MySQLApprovalRuleRepository{db: db}
}

func (r *MySQLApprovalRuleRepository) FindAll(ctx context.Context) ([]ApprovalRuleRow, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, tenant_id, min_amount, max_amount, required_roles FROM approval_rules ORDER BY min_amount ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []ApprovalRuleRow
	for rows.Next() {
		var row ApprovalRuleRow
		var rolesJSON string
		if err := rows.Scan(&row.ID, &row.TenantID, &row.MinAmount, &row.MaxAmount, &rolesJSON); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(rolesJSON), &row.RequiredRoles) //nolint:errcheck
		result = append(result, row)
	}
	return result, nil
}

func (r *MySQLApprovalRuleRepository) Create(ctx context.Context, tenantID string, minAmount int64, maxAmount *int64, roles []string) (string, error) {
	id := uuid.Must(uuid.NewV7()).String()
	rolesJSON, _ := json.Marshal(roles)
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO approval_rules (id, tenant_id, min_amount, max_amount, required_roles) VALUES (?, ?, ?, ?, ?)`,
		id, tenantID, minAmount, maxAmount, string(rolesJSON),
	)
	return id, err
}

func (r *MySQLApprovalRuleRepository) Update(ctx context.Context, id string, minAmount int64, maxAmount *int64, roles []string) error {
	rolesJSON, _ := json.Marshal(roles)
	_, err := r.db.ExecContext(ctx,
		`UPDATE approval_rules SET min_amount = ?, max_amount = ?, required_roles = ? WHERE id = ?`,
		minAmount, maxAmount, string(rolesJSON), id,
	)
	return err
}

func (r *MySQLApprovalRuleRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM approval_rules WHERE id = ?`, id)
	return err
}
