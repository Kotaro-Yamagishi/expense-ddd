package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/apperrors"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/journalentry"
	infraMySQL "github.com/Kotaro-Yamagishi/expense-ddd/internal/infrastructure/mysql"
)

type MySQLJournalEntryRepository struct {
	db *sql.DB
}

func NewMySQLJournalEntryRepository(db *sql.DB) *MySQLJournalEntryRepository {
	return &MySQLJournalEntryRepository{db: db}
}

func (r *MySQLJournalEntryRepository) Save(ctx context.Context, je *journalentry.JournalEntry) error {
	c := infraMySQL.GetConn(ctx, r.db)

	const defaultTenantID = "00000000-0000-7000-8000-000000000100"

	// 新規 or 更新を判定
	var exists bool
	if err := c.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM journal_entries WHERE id = ?)`, string(je.ID()),
	).Scan(&exists); err != nil {
		return err
	}

	if exists {
		// 楽観ロック: version チェック付き UPDATE
		result, err := c.ExecContext(ctx,
			`UPDATE journal_entries SET
				status = ?, department = ?, description = ?,
				total_debit = ?, total_credit = ?,
				version = version + 1, updated_at = NOW()
			WHERE id = ? AND version = ?`,
			string(je.Status()), je.Department(), je.Description(),
			je.TotalDebit(), je.TotalCredit(),
			string(je.ID()), je.Version(),
		)
		if err != nil {
			return err
		}
		rows, _ := result.RowsAffected()
		if rows == 0 {
			return apperrors.Conflict("仕訳が他のユーザーによって更新されました。再読み込みしてください。")
		}
	} else {
		// 新規 INSERT（version = 0 で開始）
		if _, err := c.ExecContext(ctx,
			`INSERT INTO journal_entries (id, tenant_id, type, source_type, source_id, status, department, description, total_debit, total_credit, currency, version, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, NOW(), NOW())`,
			string(je.ID()), defaultTenantID,
			string(je.EntryType()), string(je.SourceType()), je.SourceID(),
			string(je.Status()), je.Department(), je.Description(),
			je.TotalDebit(), je.TotalCredit(), je.TotalAmountCurrency(),
		); err != nil {
			return err
		}
	}

	// 仕訳行を DELETE + INSERT で全置換
	if _, err := c.ExecContext(ctx, `DELETE FROM journal_lines WHERE journal_entry_id = ?`, string(je.ID())); err != nil {
		return err
	}

	for i, line := range je.Lines() {
		if _, err := c.ExecContext(ctx,
			`INSERT INTO journal_lines (id, journal_entry_id, side, account_code, account_name, amount, tax_category, line_order, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW())`,
			string(line.ID()),
			string(je.ID()),
			string(line.Side()),
			line.AccountCode(),
			line.AccountName(),
			line.Amount(),
			line.TaxCategory(),
			i+1,
		); err != nil {
			return err
		}
	}

	return nil
}

func (r *MySQLJournalEntryRepository) FindByID(ctx context.Context, id journalentry.JournalEntryID) (*journalentry.JournalEntry, error) {
	var (
		jeID        string
		entryType   string
		sourceType  string
		sourceID    string
		status      string
		department  string
		description string
		totalDebit  int64
		totalCredit int64
		version     int
	)

	c := infraMySQL.GetConn(ctx, r.db)

	err := c.QueryRowContext(ctx,
		`SELECT id, type, source_type, source_id, status, COALESCE(department, ''), description, total_debit, total_credit, version
		FROM journal_entries WHERE id = ? AND deleted_at IS NULL`,
		string(id),
	).Scan(&jeID, &entryType, &sourceType, &sourceID, &status, &department, &description, &totalDebit, &totalCredit, &version)
	if err != nil {
		return nil, fmt.Errorf("仕訳が見つかりません: %s", id)
	}

	// 仕訳行を取得
	lineRows, err := c.QueryContext(ctx,
		`SELECT id, side, account_code, account_name, amount, tax_category
		FROM journal_lines WHERE journal_entry_id = ? ORDER BY line_order`,
		string(id),
	)
	if err != nil {
		return nil, err
	}
	defer lineRows.Close()

	var lines []journalentry.JournalLine
	for lineRows.Next() {
		var lineID, side, accountCode, accountName, taxCategory string
		var amount int64
		if err := lineRows.Scan(&lineID, &side, &accountCode, &accountName, &amount, &taxCategory); err != nil {
			return nil, err
		}
		lines = append(lines, journalentry.ReconstructLine(
			journalentry.JournalLineID(lineID),
			journalentry.Side(side),
			accountCode,
			accountName,
			amount,
			taxCategory,
		))
	}
	if err := lineRows.Err(); err != nil {
		return nil, err
	}

	return journalentry.Reconstruct(
		journalentry.JournalEntryID(jeID),
		journalentry.EntryType(entryType),
		journalentry.SourceType(sourceType),
		sourceID,
		journalentry.Status(status),
		description,
		department,
		lines,
		totalDebit,
		totalCredit,
		version,
	), nil
}

func (r *MySQLJournalEntryRepository) FindBySourceID(ctx context.Context, sourceType journalentry.SourceType, sourceID string) ([]*journalentry.JournalEntry, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, type, source_type, source_id, status, COALESCE(department, ''), description, total_debit, total_credit, version
		FROM journal_entries WHERE source_type = ? AND source_id = ? AND deleted_at IS NULL`,
		string(sourceType),
		sourceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*journalentry.JournalEntry
	for rows.Next() {
		var (
			jeID        string
			entryType   string
			srcType     string
			srcID       string
			status      string
			department  string
			description string
			totalDebit  int64
			totalCredit int64
			version     int
		)
		if err := rows.Scan(&jeID, &entryType, &srcType, &srcID, &status, &department, &description, &totalDebit, &totalCredit, &version); err != nil {
			return nil, err
		}

		// 仕訳行を取得
		lineRows, err := r.db.QueryContext(ctx,
			`SELECT id, side, account_code, account_name, amount, tax_category
			FROM journal_lines WHERE journal_entry_id = ? ORDER BY line_order`,
			jeID,
		)
		if err != nil {
			return nil, err
		}

		var lines []journalentry.JournalLine
		for lineRows.Next() {
			var lineID, side, accountCode, accountName, taxCategory string
			var amount int64
			if err := lineRows.Scan(&lineID, &side, &accountCode, &accountName, &amount, &taxCategory); err != nil {
				lineRows.Close()
				return nil, err
			}
			lines = append(lines, journalentry.ReconstructLine(
				journalentry.JournalLineID(lineID),
				journalentry.Side(side),
				accountCode,
				accountName,
				amount,
				taxCategory,
			))
		}
		lineRows.Close()
		if err := lineRows.Err(); err != nil {
			return nil, err
		}

		result = append(result, journalentry.Reconstruct(
			journalentry.JournalEntryID(jeID),
			journalentry.EntryType(entryType),
			journalentry.SourceType(srcType),
			srcID,
			journalentry.Status(status),
			description,
			department,
			lines,
			totalDebit,
			totalCredit,
			version,
		))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
