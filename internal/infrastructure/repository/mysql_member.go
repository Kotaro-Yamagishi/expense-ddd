package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/member"
	infraMySQL "github.com/Kotaro-Yamagishi/expense-ddd/internal/infrastructure/mysql"
)

type MySQLMemberRepository struct {
	db *sql.DB
}

func NewMySQLMemberRepository(db *sql.DB) *MySQLMemberRepository {
	return &MySQLMemberRepository{db: db}
}

func (r *MySQLMemberRepository) Save(ctx context.Context, m *member.Member) error {
	c := infraMySQL.GetConn(ctx, r.db)
	_, err := c.ExecContext(ctx,
		`INSERT INTO members (id, tenant_id, name, email, role, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, NOW(), NOW())
		ON DUPLICATE KEY UPDATE name = VALUES(name), role = VALUES(role), status = VALUES(status), updated_at = NOW()`,
		string(m.ID()),
		string(m.OrganizationID()),
		m.Name(),
		m.Email(),
		string(m.Role()),
		string(m.Status()),
	)
	return err
}

func (r *MySQLMemberRepository) FindByID(ctx context.Context, id member.MemberID) (*member.Member, error) {
	return nil, fmt.Errorf("TODO: MySQL FindByID not yet implemented for member %s", id)
}

func (r *MySQLMemberRepository) CountByOrgAndRole(ctx context.Context, orgID member.OrganizationID, role member.Role) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM members WHERE tenant_id = ? AND role = ? AND status = 'active' AND deleted_at IS NULL`,
		string(orgID), string(role),
	).Scan(&count)
	return count, err
}

// MemberRow は一覧取得用の軽量構造体
type MemberRow struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

func (r *MySQLMemberRepository) FindAll(ctx context.Context) ([]MemberRow, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, email, role FROM members WHERE status = 'active' AND deleted_at IS NULL ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []MemberRow
	for rows.Next() {
		var row MemberRow
		if err := rows.Scan(&row.ID, &row.Name, &row.Email, &row.Role); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, nil
}
