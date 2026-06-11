package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/invoice"
)

type ApprovalRuleService struct {
	db *sql.DB
}

func NewApprovalRuleService(db *sql.DB) *ApprovalRuleService {
	return &ApprovalRuleService{db: db}
}

// DetermineRequiredRoles は金額から必要な承認ロールを決定する
func (s *ApprovalRuleService) DetermineRequiredRoles(ctx context.Context, tenantID string, amount int64) ([]invoice.ApproverRole, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT required_roles FROM approval_rules
		WHERE tenant_id = ? AND min_amount <= ? AND (max_amount IS NULL OR max_amount > ?)
		ORDER BY min_amount DESC LIMIT 1`,
		tenantID, amount, amount,
	)

	var rolesJSON string
	if err := row.Scan(&rolesJSON); err != nil {
		if err == sql.ErrNoRows {
			// ルールがなければ manager のみ
			return []invoice.ApproverRole{invoice.ApproverRoleManager}, nil
		}
		return nil, fmt.Errorf("承認ルールの取得に失敗: %w", err)
	}

	var roles []string
	if err := json.Unmarshal([]byte(rolesJSON), &roles); err != nil {
		return nil, fmt.Errorf("承認ロールのパースに失敗: %w", err)
	}

	result := make([]invoice.ApproverRole, len(roles))
	for i, r := range roles {
		result[i] = invoice.ApproverRole(r)
	}
	return result, nil
}
