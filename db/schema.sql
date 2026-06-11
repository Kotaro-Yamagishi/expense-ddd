SET NAMES utf8mb4;
SET CHARACTER SET utf8mb4;

-- expense-ddd: 請求書受領ドメインのスキーマ定義（MySQL 8.0+）

-- =============================================================================
-- メンバー管理（最小構成）
-- =============================================================================

CREATE TABLE members (
    id VARCHAR(36) PRIMARY KEY COMMENT 'UUID v7',
    tenant_id VARCHAR(36) NOT NULL COMMENT 'テナントID',
    name VARCHAR(100) NOT NULL COMMENT 'メンバー名',
    email VARCHAR(254) NOT NULL COMMENT 'メールアドレス',
    role ENUM('manager','director','executive','member','viewer') NOT NULL DEFAULT 'member' COMMENT 'ロール',
    status ENUM('active','disabled') NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at DATETIME NULL COMMENT '論理削除'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE INDEX idx_members_tenant_status
    ON members(tenant_id, status);

CREATE INDEX idx_members_tenant_email
    ON members(tenant_id, email);

-- =============================================================================
-- 請求書受領ドメイン
-- =============================================================================

-- 勘定科目マスタ（会計ソフトから同期）
CREATE TABLE accounts (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    code VARCHAR(10) NOT NULL COMMENT '勘定科目コード（6100等）',
    name VARCHAR(100) NOT NULL COMMENT '勘定科目名（業務委託費等）',
    category ENUM('asset','liability','equity','revenue','expense') NOT NULL COMMENT '5分類',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at DATETIME NULL COMMENT '論理削除'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
-- 会計ソフト（freee、MF、勘定奉行等）から API で同期するマスタデータ
-- テナントごとに科目体系が異なるため tenant_id 付き
-- 仕訳行の account_code はこのマスタの code を参照するが、FK は張らない（非正規化のため）

CREATE UNIQUE INDEX idx_accounts_tenant_code
    ON accounts(tenant_id, code);

-- 請求書
CREATE TABLE invoices (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    status ENUM('received','journal_reviewing','pending_approval',
                'approved','paid','rejected') NOT NULL,
    invoice_number VARCHAR(50) NOT NULL COMMENT '請求書番号',
    vendor_name VARCHAR(100) NOT NULL COMMENT '取引先名',
    received_at DATETIME NOT NULL COMMENT '受領日',
    due_date DATE NOT NULL COMMENT '支払期日',
    registration_number VARCHAR(14) NULL COMMENT 'インボイス登録番号（T+13桁）',
    is_qualified_invoice BOOLEAN NOT NULL DEFAULT TRUE COMMENT '適格請求書か',
    total_amount_excluding_tax BIGINT NOT NULL COMMENT '税抜合計',
    total_tax_amount BIGINT NOT NULL COMMENT '消費税合計',
    total_amount_including_tax BIGINT NOT NULL COMMENT '税込合計',
    currency VARCHAR(3) NOT NULL DEFAULT 'JPY',
    required_roles JSON NULL COMMENT '必要な承認ロールリスト（承認ルールから設定）',
    version INT NOT NULL DEFAULT 0,
    deleted_at DATETIME NULL,
    created_by VARCHAR(36) NULL COMMENT '作成者のメンバーID',
    updated_by VARCHAR(36) NULL COMMENT '更新者のメンバーID',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (created_by) REFERENCES members(id),
    FOREIGN KEY (updated_by) REFERENCES members(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 請求書: テナント + ステータス（一覧画面の最頻出クエリ）
CREATE INDEX idx_invoices_tenant_status
    ON invoices(tenant_id, status, deleted_at);

-- 請求書: テナント + 支払期日（支払期日順の一覧）
CREATE INDEX idx_invoices_tenant_due_date
    ON invoices(tenant_id, due_date);

-- 承認ルール設定（企業単位）
CREATE TABLE approval_rules (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL COMMENT 'テナントID',
    min_amount BIGINT NOT NULL COMMENT '金額下限（以上）',
    max_amount BIGINT NULL COMMENT '金額上限（未満）。NULLは上限なし',
    required_roles JSON NOT NULL COMMENT '必要な承認ロールリスト（例: ["manager","director"]）',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE INDEX idx_approval_rules_tenant
    ON approval_rules(tenant_id, min_amount);

-- 請求書明細
CREATE TABLE invoice_line_items (
    id VARCHAR(36) PRIMARY KEY,
    invoice_id VARCHAR(36) NOT NULL,
    line_number INT NOT NULL COMMENT '行番号',
    description VARCHAR(255) NOT NULL COMMENT '品目',
    tax_rate DECIMAL(4,2) NOT NULL COMMENT '税率（0.10 = 10%）',
    amount_excluding_tax BIGINT NOT NULL COMMENT '税抜金額',
    tax_amount BIGINT NOT NULL COMMENT '消費税額',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (invoice_id) REFERENCES invoices(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 請求書明細: 請求書IDで引く
CREATE INDEX idx_line_items_invoice
    ON invoice_line_items(invoice_id);

-- 承認履歴（VO のリスト）
CREATE TABLE invoice_approvals (
    id VARCHAR(36) PRIMARY KEY,
    invoice_id VARCHAR(36) NOT NULL,
    approver_id VARCHAR(36) NOT NULL COMMENT '承認者ID',
    approved_at DATETIME NOT NULL,
    role VARCHAR(20) NOT NULL COMMENT '承認者ロール（manager/director/executive）',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (invoice_id) REFERENCES invoices(id),
    FOREIGN KEY (approver_id) REFERENCES members(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 承認履歴: 請求書IDで引く
CREATE INDEX idx_approvals_invoice
    ON invoice_approvals(invoice_id);

-- 差し戻し履歴（VO のリスト）
CREATE TABLE invoice_rejections (
    id VARCHAR(36) PRIMARY KEY,
    invoice_id VARCHAR(36) NOT NULL,
    rejected_by VARCHAR(36) NOT NULL COMMENT '差し戻した人のID',
    rejected_at DATETIME NOT NULL,
    reason TEXT NOT NULL COMMENT '差し戻し理由',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (invoice_id) REFERENCES invoices(id),
    FOREIGN KEY (rejected_by) REFERENCES members(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 差し戻し履歴: 請求書IDで引く
CREATE INDEX idx_rejections_invoice
    ON invoice_rejections(invoice_id);

-- 仕訳
CREATE TABLE journal_entries (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    type ENUM('accrual','clearing') NOT NULL COMMENT '費用計上 or 消込',
    source_type ENUM('invoice','expense_claim') NOT NULL COMMENT '発生元の種類',
    source_id VARCHAR(36) NOT NULL COMMENT '発生元のID（請求書ID or 経費精算ID）',
    status ENUM('auto_generated','modified','confirmed','voided') NOT NULL,
    department VARCHAR(100) NULL COMMENT '部門',
    description VARCHAR(255) NOT NULL COMMENT '摘要',
    total_debit BIGINT NOT NULL COMMENT '借方合計',
    total_credit BIGINT NOT NULL COMMENT '貸方合計（= total_debit）',
    currency VARCHAR(3) NOT NULL DEFAULT 'JPY',
    version INT NOT NULL DEFAULT 0,
    deleted_at DATETIME NULL,
    created_by VARCHAR(36) NULL COMMENT '作成者のメンバーID',
    updated_by VARCHAR(36) NULL COMMENT '更新者のメンバーID',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (created_by) REFERENCES members(id),
    FOREIGN KEY (updated_by) REFERENCES members(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 仕訳: テナント + 発生元（請求書IDから仕訳を引く）
CREATE INDEX idx_journal_tenant_source
    ON journal_entries(tenant_id, source_type, source_id);

-- 仕訳: テナント + ステータス（未確定仕訳の一覧）
CREATE INDEX idx_journal_tenant_status
    ON journal_entries(tenant_id, status);

-- 仕訳: テナント + タイプ（費用計上/消込の集計）
CREATE INDEX idx_journal_tenant_type
    ON journal_entries(tenant_id, type);

-- 仕訳行
CREATE TABLE journal_lines (
    id VARCHAR(36) PRIMARY KEY,
    journal_entry_id VARCHAR(36) NOT NULL,
    side ENUM('debit','credit') NOT NULL COMMENT '借方 or 貸方',
    account_code VARCHAR(10) NOT NULL COMMENT '勘定科目コード',
    account_name VARCHAR(100) NOT NULL COMMENT '勘定科目名',
    amount BIGINT NOT NULL COMMENT '金額',
    tax_category ENUM('taxable','non_taxable','tax_exempt','tax_free') NOT NULL COMMENT '税区分',
    line_order INT NOT NULL COMMENT '表示順',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (journal_entry_id) REFERENCES journal_entries(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 仕訳行: 仕訳IDで引く
CREATE INDEX idx_journal_lines_entry
    ON journal_lines(journal_entry_id);

-- 仕訳行: 勘定科目での集計（試算表用）
CREATE INDEX idx_journal_lines_account
    ON journal_lines(account_code);

-- 振込
CREATE TABLE bank_transfers (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    status ENUM('created','sent','completed','failed') NOT NULL,
    invoice_id VARCHAR(36) NOT NULL COMMENT '対象請求書ID',
    bank_name VARCHAR(100) NOT NULL COMMENT '振込先銀行名',
    branch_name VARCHAR(100) NOT NULL COMMENT '支店名',
    account_number VARCHAR(20) NOT NULL COMMENT '口座番号',
    account_holder VARCHAR(100) NOT NULL COMMENT '口座名義',
    amount BIGINT NOT NULL COMMENT '振込金額',
    currency VARCHAR(3) NOT NULL DEFAULT 'JPY',
    scheduled_date DATE NOT NULL COMMENT '振込予定日',
    completed_at DATETIME NULL COMMENT '振込完了日時',
    version INT NOT NULL DEFAULT 0,
    deleted_at DATETIME NULL,
    created_by VARCHAR(36) NULL COMMENT '作成者のメンバーID',
    updated_by VARCHAR(36) NULL COMMENT '更新者のメンバーID',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (invoice_id) REFERENCES invoices(id),
    FOREIGN KEY (created_by) REFERENCES members(id),
    FOREIGN KEY (updated_by) REFERENCES members(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 振込: テナント + ステータス
CREATE INDEX idx_transfers_tenant_status
    ON bank_transfers(tenant_id, status);

-- 振込: テナント + 振込予定日
CREATE INDEX idx_transfers_tenant_scheduled
    ON bank_transfers(tenant_id, scheduled_date);

-- リードモデル（CQRS: 請求書一覧画面用の非正規化テーブル）
CREATE TABLE invoice_list_view (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    invoice_number VARCHAR(50) NOT NULL,
    vendor_name VARCHAR(100) NOT NULL,
    total_amount_including_tax BIGINT NOT NULL,
    currency VARCHAR(3) NOT NULL,
    status VARCHAR(20) NOT NULL,
    due_date DATE NOT NULL,
    received_at DATETIME NOT NULL,
    journal_status VARCHAR(20) NULL COMMENT '仕訳のステータス',
    approver_name VARCHAR(100) NULL COMMENT '承認者名（非正規化）',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- リードモデル: テナント + ステータスでの検索
CREATE INDEX idx_invoice_list_tenant_status
    ON invoice_list_view(tenant_id, status);

-- =============================================================================
-- パーティション設計（将来対応メモ）
-- =============================================================================
-- 経理データは7年保存義務がある。データ量が増加した場合、以下のパーティション戦略を検討:
--
-- invoices: received_at で年度パーティション
--   ALTER TABLE invoices PARTITION BY RANGE (YEAR(received_at)) (
--     PARTITION p2024 VALUES LESS THAN (2025),
--     PARTITION p2025 VALUES LESS THAN (2026),
--     ...
--     PARTITION pmax VALUES LESS THAN MAXVALUE
--   );
--
-- journal_entries: created_at で年度パーティション（同様）
--
-- アーカイブ戦略:
--   1. 7年経過したパーティションを EXCHANGE PARTITION で別テーブルに移動
--   2. 冷ストレージ（S3等）にエクスポート
--   3. 元パーティションを DROP（高速削除）
--
-- 注意: パーティションキーは PRIMARY KEY に含める必要がある（MySQL制約）
--   → id + received_at の複合PKにする or パーティション非対応のままインデックスで対応
