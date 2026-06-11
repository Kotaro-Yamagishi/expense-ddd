package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/apperrors"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/banktransfer"
	infraMySQL "github.com/Kotaro-Yamagishi/expense-ddd/internal/infrastructure/mysql"
)

type MySQLBankTransferRepository struct {
	db *sql.DB
}

func NewMySQLBankTransferRepository(db *sql.DB) *MySQLBankTransferRepository {
	return &MySQLBankTransferRepository{db: db}
}

func (r *MySQLBankTransferRepository) Save(ctx context.Context, bt *banktransfer.BankTransfer) error {
	c := infraMySQL.GetConn(ctx, r.db)

	const defaultTenantID = "00000000-0000-7000-8000-000000000100"

	// 新規 or 更新を判定
	var exists bool
	if err := c.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM bank_transfers WHERE id = ?)`, string(bt.ID()),
	).Scan(&exists); err != nil {
		return err
	}

	if exists {
		// 楽観ロック: version チェック付き UPDATE
		result, err := c.ExecContext(ctx,
			`UPDATE bank_transfers SET
				status = ?, completed_at = ?,
				version = version + 1, updated_at = NOW()
			WHERE id = ? AND version = ?`,
			string(bt.Status()), bt.CompletedAt(),
			string(bt.ID()), bt.Version(),
		)
		if err != nil {
			return err
		}
		rows, _ := result.RowsAffected()
		if rows == 0 {
			return apperrors.Conflict("振込データが他のユーザーによって更新されました。再読み込みしてください。")
		}
	} else {
		// 新規 INSERT（version = 0 で開始）
		if _, err := c.ExecContext(ctx,
			`INSERT INTO bank_transfers (id, tenant_id, status, invoice_id, bank_name, branch_name, account_number, account_holder, amount, currency, scheduled_date, completed_at, version, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, NOW(), NOW())`,
			string(bt.ID()), defaultTenantID, string(bt.Status()),
			bt.InvoiceID(),
			bt.BankAccountInfo().BankName(), bt.BankAccountInfo().BranchName(),
			bt.BankAccountInfo().AccountNumber(), bt.BankAccountInfo().AccountHolder(),
			bt.Amount(), bt.Currency(), bt.ScheduledDate(), bt.CompletedAt(),
		); err != nil {
			return err
		}
	}

	return nil
}

func (r *MySQLBankTransferRepository) FindByID(ctx context.Context, id banktransfer.BankTransferID) (*banktransfer.BankTransfer, error) {
	var (
		btID          string
		status        string
		invoiceID     string
		bankName      string
		branchName    string
		accountNumber string
		accountHolder string
		amount        int64
		currency      string
		scheduledDate time.Time
		completedAt   *time.Time
		version       int
	)

	err := r.db.QueryRowContext(ctx,
		`SELECT id, status, invoice_id, bank_name, branch_name, account_number, account_holder, amount, currency, scheduled_date, completed_at, version
		FROM bank_transfers WHERE id = ? AND deleted_at IS NULL`,
		string(id),
	).Scan(&btID, &status, &invoiceID, &bankName, &branchName, &accountNumber, &accountHolder, &amount, &currency, &scheduledDate, &completedAt, &version)
	if err != nil {
		return nil, fmt.Errorf("振込が見つかりません: %s", id)
	}

	return banktransfer.Reconstruct(
		banktransfer.BankTransferID(btID),
		banktransfer.Status(status),
		invoiceID,
		amount,
		currency,
		banktransfer.ReconstructBankAccountInfo(bankName, branchName, accountNumber, accountHolder),
		scheduledDate,
		nil, // sent_at はスキーマ未定義
		completedAt,
		version,
	), nil
}

func (r *MySQLBankTransferRepository) FindByInvoiceID(ctx context.Context, invoiceID string) (*banktransfer.BankTransfer, error) {
	var (
		btID          string
		status        string
		invID         string
		bankName      string
		branchName    string
		accountNumber string
		accountHolder string
		amount        int64
		currency      string
		scheduledDate time.Time
		completedAt   *time.Time
		version       int
	)

	err := r.db.QueryRowContext(ctx,
		`SELECT id, status, invoice_id, bank_name, branch_name, account_number, account_holder, amount, currency, scheduled_date, completed_at, version
		FROM bank_transfers WHERE invoice_id = ? AND deleted_at IS NULL
		ORDER BY created_at DESC LIMIT 1`,
		invoiceID,
	).Scan(&btID, &status, &invID, &bankName, &branchName, &accountNumber, &accountHolder, &amount, &currency, &scheduledDate, &completedAt, &version)
	if err != nil {
		return nil, fmt.Errorf("振込が見つかりません（invoice_id: %s）", invoiceID)
	}

	return banktransfer.Reconstruct(
		banktransfer.BankTransferID(btID),
		banktransfer.Status(status),
		invID,
		amount,
		currency,
		banktransfer.ReconstructBankAccountInfo(bankName, branchName, accountNumber, accountHolder),
		scheduledDate,
		nil, // sent_at はスキーマ未定義
		completedAt,
		version,
	), nil
}
