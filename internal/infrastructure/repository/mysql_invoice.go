package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/apperrors"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/invoice"
	infraMySQL "github.com/Kotaro-Yamagishi/expense-ddd/internal/infrastructure/mysql"
)

type MySQLInvoiceRepository struct {
	db *sql.DB
}

func NewMySQLInvoiceRepository(db *sql.DB) *MySQLInvoiceRepository {
	return &MySQLInvoiceRepository{db: db}
}

func (r *MySQLInvoiceRepository) Save(ctx context.Context, inv *invoice.Invoice) error {
	c := infraMySQL.GetConn(ctx, r.db)

	const defaultTenantID = "00000000-0000-7000-8000-000000000100"

	// required_roles を JSON に変換
	var rolesJSON *string
	if len(inv.RequiredRoles()) > 0 {
		roles := make([]string, len(inv.RequiredRoles()))
		for i, r := range inv.RequiredRoles() {
			roles[i] = string(r)
		}
		b, _ := json.Marshal(roles)
		s := string(b)
		rolesJSON = &s
	}

	// 新規 or 更新を判定
	var exists bool
	if err := c.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM invoices WHERE id = ?)`, string(inv.ID()),
	).Scan(&exists); err != nil {
		return err
	}

	if exists {
		// 楽観ロック: version チェック付き UPDATE
		result, err := c.ExecContext(ctx,
			`UPDATE invoices SET
				status = ?, vendor_name = ?, invoice_number = ?,
				registration_number = ?, is_qualified_invoice = ?,
				total_amount_excluding_tax = ?, total_tax_amount = ?, total_amount_including_tax = ?,
				required_roles = ?, updated_by = ?, version = version + 1, updated_at = NOW()
			WHERE id = ? AND version = ?`,
			string(inv.Status()), inv.VendorName(), inv.InvoiceNumber(),
			inv.RegistrationNumber(),
			inv.CheckResult() != nil && inv.CheckResult().IsQualified,
			inv.TotalAmountExclTax().Amount(), inv.TotalTaxAmount().Amount(), inv.TotalAmountInclTax().Amount(),
			rolesJSON, string(inv.UploadedBy()),
			string(inv.ID()), inv.Version(),
		)
		if err != nil {
			return err
		}
		rows, _ := result.RowsAffected()
		if rows == 0 {
			return apperrors.Conflict("請求書が他のユーザーによって更新されました。再読み込みしてください。")
		}
	} else {
		// 新規 INSERT（version = 0 で開始）
		_, err := c.ExecContext(ctx,
			`INSERT INTO invoices (id, tenant_id, status, invoice_number, vendor_name, received_at, due_date, registration_number, is_qualified_invoice, total_amount_excluding_tax, total_tax_amount, total_amount_including_tax, currency, required_roles, version, created_by, updated_by, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, NOW(), NOW())`,
			string(inv.ID()), defaultTenantID, string(inv.Status()),
			inv.InvoiceNumber(), inv.VendorName(), inv.ReceivedAt(), inv.DueDate(),
			inv.RegistrationNumber(),
			inv.CheckResult() != nil && inv.CheckResult().IsQualified,
			inv.TotalAmountExclTax().Amount(), inv.TotalTaxAmount().Amount(), inv.TotalAmountInclTax().Amount(),
			inv.TotalAmountInclTax().Currency(), rolesJSON,
			string(inv.UploadedBy()), string(inv.UploadedBy()),
		)
		if err != nil {
			return err
		}
	}

	// invoice_line_items: DELETE + INSERT
	if _, err := c.ExecContext(ctx, `DELETE FROM invoice_line_items WHERE invoice_id = ?`, string(inv.ID())); err != nil {
		return err
	}

	for i, line := range inv.Lines() {
		if _, err := c.ExecContext(ctx,
			`INSERT INTO invoice_line_items (id, invoice_id, line_number, description, tax_rate, amount_excluding_tax, tax_amount)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			string(line.ID()),
			string(inv.ID()),
			i+1,
			line.Description(),
			float64(line.TaxRate())/100.0,
			line.AmountExcludingTax().Amount(),
			line.TaxAmount().Amount(),
		); err != nil {
			return err
		}
	}

	// invoice_approvals: 差分保存（既存にないロールのみ INSERT）
	for _, a := range inv.Approvals() {
		if _, err := c.ExecContext(ctx,
			`INSERT IGNORE INTO invoice_approvals (id, invoice_id, approver_id, approved_at, role)
			SELECT UUID(), ?, ?, NOW(), ?
			FROM DUAL
			WHERE NOT EXISTS (
				SELECT 1 FROM invoice_approvals WHERE invoice_id = ? AND role = ?
			)`,
			string(inv.ID()),
			string(a.ApproverID()),
			string(a.Role()),
			string(inv.ID()),
			string(a.Role()),
		); err != nil {
			return err
		}
	}

	return nil
}

func (r *MySQLInvoiceRepository) FindByID(ctx context.Context, id invoice.InvoiceID) (*invoice.Invoice, error) {
	var (
		invID              string
		status             string
		vendorName         string
		invoiceNumber      string
		receivedAt         time.Time
		dueDate            time.Time
		registrationNumber *string
		isQualified        bool
		totalExclTax       int64
		totalTax           int64
		totalInclTax       int64
		currency           string
		requiredRolesJSON  *string
		version            int
	)

	c := infraMySQL.GetConn(ctx, r.db)

	err := c.QueryRowContext(ctx,
		`SELECT id, status, vendor_name, invoice_number, received_at, due_date, registration_number, is_qualified_invoice, total_amount_excluding_tax, total_tax_amount, total_amount_including_tax, currency, required_roles, version
		FROM invoices WHERE id = ? AND deleted_at IS NULL`,
		string(id),
	).Scan(&invID, &status, &vendorName, &invoiceNumber, &receivedAt, &dueDate, &registrationNumber, &isQualified, &totalExclTax, &totalTax, &totalInclTax, &currency, &requiredRolesJSON, &version)
	if err != nil {
		return nil, fmt.Errorf("請求書が見つかりません: %s", id)
	}

	// 明細を取得
	lineRows, err := c.QueryContext(ctx,
		`SELECT id, description, tax_rate, amount_excluding_tax, tax_amount FROM invoice_line_items WHERE invoice_id = ? ORDER BY line_number`,
		string(id),
	)
	if err != nil {
		return nil, err
	}
	defer lineRows.Close()

	var lines []invoice.InvoiceLine
	for lineRows.Next() {
		var lineID, desc string
		var taxRateDecimal float64
		var exclTax, taxAmt int64
		if err := lineRows.Scan(&lineID, &desc, &taxRateDecimal, &exclTax, &taxAmt); err != nil {
			return nil, err
		}
		// tax_rate は DB で 0.10 形式 → int (10) へ変換
		taxRateInt := int(taxRateDecimal * 100)
		lines = append(lines, invoice.ReconstructLine(
			invoice.InvoiceLineID(lineID),
			desc,
			taxRateInt,
			invoice.ReconstructMoney(exclTax, currency),
			invoice.ReconstructMoney(taxAmt, currency),
		))
	}
	if err := lineRows.Err(); err != nil {
		return nil, err
	}

	// required_roles を JSON からパース
	var requiredRoles []invoice.ApproverRole
	if requiredRolesJSON != nil {
		var roleStrs []string
		if err := json.Unmarshal([]byte(*requiredRolesJSON), &roleStrs); err == nil {
			for _, rs := range roleStrs {
				requiredRoles = append(requiredRoles, invoice.ApproverRole(rs))
			}
		}
	}

	// 承認記録を取得
	approvalRows, err := c.QueryContext(ctx,
		`SELECT approver_id, role FROM invoice_approvals WHERE invoice_id = ? ORDER BY created_at`,
		string(id),
	)
	if err != nil {
		return nil, err
	}
	defer approvalRows.Close()

	var approvals []invoice.ApprovalRecord
	for approvalRows.Next() {
		var approverID, role string
		if err := approvalRows.Scan(&approverID, &role); err != nil {
			return nil, err
		}
		approvals = append(approvals, invoice.ReconstructApprovalRecord(
			invoice.UserID(approverID),
			invoice.ApproverRole(role),
		))
	}
	if err := approvalRows.Err(); err != nil {
		return nil, err
	}

	// checkResult の復元（受領直後以外はチェック済みとみなす）
	var checkResult *invoice.InvoiceCheckResult
	if status != string(invoice.StatusReceived) {
		checkResult = &invoice.InvoiceCheckResult{IsQualified: isQualified}
	}

	return invoice.Reconstruct(
		invoice.InvoiceID(invID),
		invoice.Status(status),
		invoice.UserID(""), // uploaded_by は FindByID では取得しない（一覧/詳細用途に不要）
		vendorName,
		invoiceNumber,
		receivedAt,
		dueDate,
		registrationNumber,
		checkResult,
		lines,
		invoice.ReconstructMoney(totalExclTax, currency),
		invoice.ReconstructMoney(totalTax, currency),
		invoice.ReconstructMoney(totalInclTax, currency),
		requiredRoles,
		approvals,
		version,
	), nil
}

func (r *MySQLInvoiceRepository) FindAllByStatus(ctx context.Context, status invoice.Status) ([]*invoice.Invoice, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, status, vendor_name, invoice_number, total_amount_excluding_tax, total_tax_amount, total_amount_including_tax, currency, version
		FROM invoices WHERE status = ? AND deleted_at IS NULL`,
		string(status),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*invoice.Invoice
	for rows.Next() {
		var invID, st, vn, num, cur string
		var exclTax, tax, inclTax int64
		var ver int
		if err := rows.Scan(&invID, &st, &vn, &num, &exclTax, &tax, &inclTax, &cur, &ver); err != nil {
			return nil, err
		}
		result = append(result, invoice.Reconstruct(
			invoice.InvoiceID(invID),
			invoice.Status(st),
			invoice.UserID(""),
			vn,
			num,
			time.Time{},
			time.Time{},
			nil,
			nil,
			nil,
			invoice.ReconstructMoney(exclTax, cur),
			invoice.ReconstructMoney(tax, cur),
			invoice.ReconstructMoney(inclTax, cur),
			nil,
			nil,
			ver,
		))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// InvoiceListRow は一覧画面用の軽量構造体
type InvoiceListRow struct {
	ID                 string `json:"id"`
	InvoiceNumber      string `json:"invoice_number"`
	VendorName         string `json:"vendor_name"`
	TotalAmountInclTax int64  `json:"total_amount_including_tax"`
	Currency           string `json:"currency"`
	Status             string `json:"status"`
	DueDate            string `json:"due_date"`
	ReceivedAt         string `json:"received_at"`
}

func (r *MySQLInvoiceRepository) FindAllList(ctx context.Context) ([]InvoiceListRow, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, invoice_number, vendor_name, total_amount_including_tax, currency, status, DATE_FORMAT(due_date, '%Y-%m-%d'), DATE_FORMAT(received_at, '%Y-%m-%d')
		FROM invoices
		WHERE deleted_at IS NULL
		ORDER BY received_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []InvoiceListRow
	for rows.Next() {
		var row InvoiceListRow
		if err := rows.Scan(&row.ID, &row.InvoiceNumber, &row.VendorName, &row.TotalAmountInclTax, &row.Currency, &row.Status, &row.DueDate, &row.ReceivedAt); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, nil
}

// InvoiceDetailRow は詳細画面用の構造体
type InvoiceDetailRow struct {
	ID                 string            `json:"id"`
	InvoiceNumber      string            `json:"invoice_number"`
	VendorName         string            `json:"vendor_name"`
	ReceivedAt         string            `json:"received_at"`
	DueDate            string            `json:"due_date"`
	Status             string            `json:"status"`
	RegistrationNumber *string           `json:"registration_number"`
	IsQualifiedInvoice bool              `json:"is_qualified_invoice"`
	TotalAmountExclTax int64             `json:"total_amount_excluding_tax"`
	TotalTaxAmount     int64             `json:"total_tax_amount"`
	TotalAmountInclTax int64             `json:"total_amount_including_tax"`
	Currency           string            `json:"currency"`
	LineItems          []InvoiceLineRow  `json:"line_items"`
	JournalEntries     []JournalEntryRow `json:"journal_entries,omitempty"`
}

type InvoiceLineRow struct {
	LineNumber    int     `json:"line_number"`
	Description   string  `json:"description"`
	TaxRate       float64 `json:"tax_rate"`
	AmountExclTax int64   `json:"amount_excluding_tax"`
	TaxAmount     int64   `json:"tax_amount"`
}

type JournalEntryRow struct {
	ID          string           `json:"id"`
	Type        string           `json:"type"`
	Status      string           `json:"status"`
	Department  *string          `json:"department"`
	Description string           `json:"description"`
	TotalDebit  int64            `json:"total_debit"`
	TotalCredit int64            `json:"total_credit"`
	Lines       []JournalLineRow `json:"lines"`
}

type JournalLineRow struct {
	Side        string `json:"side"`
	AccountCode string `json:"account_code"`
	AccountName string `json:"account_name"`
	Amount      int64  `json:"amount"`
	TaxCategory string `json:"tax_category"`
}

func (r *MySQLInvoiceRepository) FindDetailByID(ctx context.Context, id string) (*InvoiceDetailRow, error) {
	// 請求書ヘッダー
	detail := &InvoiceDetailRow{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, invoice_number, vendor_name, DATE_FORMAT(received_at, '%Y-%m-%d'), DATE_FORMAT(due_date, '%Y-%m-%d'), status, registration_number, is_qualified_invoice, total_amount_excluding_tax, total_tax_amount, total_amount_including_tax, currency
		FROM invoices WHERE id = ? AND deleted_at IS NULL`,
		id,
	).Scan(&detail.ID, &detail.InvoiceNumber, &detail.VendorName, &detail.ReceivedAt, &detail.DueDate, &detail.Status, &detail.RegistrationNumber, &detail.IsQualifiedInvoice, &detail.TotalAmountExclTax, &detail.TotalTaxAmount, &detail.TotalAmountInclTax, &detail.Currency)
	if err != nil {
		return nil, fmt.Errorf("請求書が見つかりません: %s", id)
	}

	// 明細
	lineRows, err := r.db.QueryContext(ctx,
		`SELECT line_number, description, tax_rate, amount_excluding_tax, tax_amount
		FROM invoice_line_items WHERE invoice_id = ? ORDER BY line_number`,
		id,
	)
	if err != nil {
		return nil, err
	}
	defer lineRows.Close()

	for lineRows.Next() {
		var line InvoiceLineRow
		if err := lineRows.Scan(&line.LineNumber, &line.Description, &line.TaxRate, &line.AmountExclTax, &line.TaxAmount); err != nil {
			return nil, err
		}
		detail.LineItems = append(detail.LineItems, line)
	}

	// 仕訳（source_id で紐づく）
	jeRows, err := r.db.QueryContext(ctx,
		`SELECT id, type, status, department, description, total_debit, total_credit
		FROM journal_entries WHERE source_type = 'invoice' AND source_id = ? AND deleted_at IS NULL`,
		id,
	)
	if err != nil {
		return nil, err
	}
	defer jeRows.Close()

	for jeRows.Next() {
		var je JournalEntryRow
		if err := jeRows.Scan(&je.ID, &je.Type, &je.Status, &je.Department, &je.Description, &je.TotalDebit, &je.TotalCredit); err != nil {
			return nil, err
		}

		// 仕訳行
		jlRows, err := r.db.QueryContext(ctx,
			`SELECT side, account_code, account_name, amount, tax_category
			FROM journal_lines WHERE journal_entry_id = ? ORDER BY line_order`,
			je.ID,
		)
		if err != nil {
			return nil, err
		}

		for jlRows.Next() {
			var jl JournalLineRow
			if err := jlRows.Scan(&jl.Side, &jl.AccountCode, &jl.AccountName, &jl.Amount, &jl.TaxCategory); err != nil {
				jlRows.Close()
				return nil, err
			}
			je.Lines = append(je.Lines, jl)
		}
		jlRows.Close()

		detail.JournalEntries = append(detail.JournalEntries, je)
	}

	return detail, nil
}
