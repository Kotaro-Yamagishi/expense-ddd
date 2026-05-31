-- expense-ddd: 経費精算申請のスキーマ定義（MySQL 8.0+）

-- 経費精算申請（集約ルート）
CREATE TABLE expense_claims (
    id BINARY(16) PRIMARY KEY COMMENT 'UUID v7',
    status ENUM('draft','submitted','confirmed','approved',
                'accounting_checked','completed','rejected','expired') NOT NULL,
    applicant_id BINARY(16) NOT NULL COMMENT '申請者のユーザーID',
    amount BIGINT NOT NULL COMMENT '金額（最小通貨単位）',
    currency VARCHAR(3) NOT NULL COMMENT '通貨コード（JPY等）',
    purpose VARCHAR(255) NOT NULL COMMENT '用途',
    applied_at DATETIME NULL COMMENT '申請日時（Submit時に設定）',
    tenant_id BINARY(16) NOT NULL COMMENT 'テナントID（マルチテナント）',
    version INT NOT NULL DEFAULT 0 COMMENT '楽観的ロック用バージョン',
    deleted_at DATETIME NULL COMMENT '論理削除日時',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by BINARY(16) NOT NULL COMMENT '作成者',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    updated_by BINARY(16) NOT NULL COMMENT '更新者'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 領収書（内部エンティティ）
CREATE TABLE expense_claim_receipts (
    id BINARY(16) PRIMARY KEY COMMENT 'UUID v7',
    expense_claim_id BINARY(16) NOT NULL,
    image_url VARCHAR(512) NOT NULL COMMENT '領収書画像URL',
    issued_date DATE NOT NULL COMMENT '発行日',
    amount BIGINT NOT NULL COMMENT '金額（最小通貨単位）',
    currency VARCHAR(3) NOT NULL COMMENT '通貨コード',
    registration_number VARCHAR(14) NULL COMMENT 'インボイス登録番号（T+13桁）',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (expense_claim_id) REFERENCES expense_claims(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 承認記録（VO のリスト。確認も含む）
CREATE TABLE expense_claim_approvals (
    id BINARY(16) PRIMARY KEY COMMENT 'UUID v7',
    expense_claim_id BINARY(16) NOT NULL,
    approver_id BINARY(16) NOT NULL COMMENT '承認者のユーザーID',
    approved_at DATETIME NOT NULL,
    role ENUM('confirmer','manager','director','executive') NOT NULL COMMENT '承認者ロール',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (expense_claim_id) REFERENCES expense_claims(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 差し戻し記録（VO のリスト。履歴として複数保持）
CREATE TABLE expense_claim_rejections (
    id BINARY(16) PRIMARY KEY COMMENT 'UUID v7',
    expense_claim_id BINARY(16) NOT NULL,
    rejected_by BINARY(16) NOT NULL COMMENT '差し戻した人のユーザーID',
    rejected_at DATETIME NOT NULL,
    reason TEXT NOT NULL COMMENT '差し戻し理由',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (expense_claim_id) REFERENCES expense_claims(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- リードモデル（CQRS: 一覧画面用の非正規化テーブル）
CREATE TABLE expense_claim_list_view (
    id BINARY(16) PRIMARY KEY,
    tenant_id BINARY(16) NOT NULL,
    applied_at DATETIME NULL,
    applicant_name VARCHAR(100) NOT NULL COMMENT '申請者名（非正規化）',
    amount BIGINT NOT NULL,
    currency VARCHAR(3) NOT NULL,
    purpose VARCHAR(255) NOT NULL,
    status VARCHAR(20) NOT NULL,
    approver_names JSON NULL COMMENT '承認者名リスト（非正規化）',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =============================================================================
-- インデックス
-- =============================================================================

-- 経費精算申請: テナント + ステータスでの検索（最頻出）
CREATE INDEX idx_claims_tenant_status
    ON expense_claims(tenant_id, status, deleted_at);

-- 経費精算申請: テナント + 申請者での検索
CREATE INDEX idx_claims_tenant_applicant
    ON expense_claims(tenant_id, applicant_id);

-- 経費精算申請: テナント + 申請日での並べ替え
CREATE INDEX idx_claims_tenant_applied
    ON expense_claims(tenant_id, applied_at DESC);

-- 領収書: 申請IDで引く
CREATE INDEX idx_receipts_claim
    ON expense_claim_receipts(expense_claim_id);

-- 承認記録: 申請IDで引く
CREATE INDEX idx_approvals_claim
    ON expense_claim_approvals(expense_claim_id);

-- 差し戻し記録: 申請IDで引く
CREATE INDEX idx_rejections_claim
    ON expense_claim_rejections(expense_claim_id);

-- リードモデル: テナント + ステータスでの検索
CREATE INDEX idx_claim_list_tenant_status
    ON expense_claim_list_view(tenant_id, status);

-- =============================================================================
-- ユーザー管理ドメイン
-- =============================================================================

-- 招待（集約ルート）
CREATE TABLE invitations (
    id BINARY(16) PRIMARY KEY COMMENT 'UUID v7',
    organization_id BINARY(16) NOT NULL COMMENT '組織ID',
    status ENUM('pending','sent','accepted','cancelled','expired','failed') NOT NULL,
    name VARCHAR(100) NOT NULL COMMENT '招待するメンバー名',
    email VARCHAR(254) NOT NULL COMMENT '招待するメールアドレス',
    initial_role ENUM('admin','member','viewer') NOT NULL COMMENT '初期ロール',
    invited_by BINARY(16) NOT NULL COMMENT '招待した管理者のID',
    expires_at DATETIME NOT NULL COMMENT '有効期限',
    version INT NOT NULL DEFAULT 0 COMMENT '楽観的ロック',
    deleted_at DATETIME NULL COMMENT '論理削除',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- メンバー（集約ルート）
CREATE TABLE members (
    id BINARY(16) PRIMARY KEY COMMENT 'UUID v7',
    organization_id BINARY(16) NOT NULL COMMENT '組織ID',
    name VARCHAR(100) NOT NULL COMMENT 'メンバー名',
    email VARCHAR(254) NOT NULL COMMENT 'メールアドレス',
    role ENUM('admin','member','viewer') NOT NULL COMMENT 'ロール',
    status ENUM('active','disabled') NOT NULL DEFAULT 'active',
    version INT NOT NULL DEFAULT 0 COMMENT '楽観的ロック',
    deleted_at DATETIME NULL COMMENT '論理削除',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 招待: 組織 + ステータスでの検索
CREATE INDEX idx_invitations_org_status
    ON invitations(organization_id, status, deleted_at);

-- 招待: 組織 + メールでの重複チェック
CREATE INDEX idx_invitations_org_email
    ON invitations(organization_id, email);

-- 招待: 組織 + 有効期限（期限切れバッチ用）
CREATE INDEX idx_invitations_org_expires
    ON invitations(organization_id, expires_at);

-- メンバー: 組織 + ステータスでの検索
CREATE INDEX idx_members_org_status
    ON members(organization_id, status, deleted_at);

-- メンバー: 組織 + メールでの検索
CREATE INDEX idx_members_org_email
    ON members(organization_id, email);

-- メンバー: 組織 + ロールでの管理者数カウント
CREATE INDEX idx_members_org_role
    ON members(organization_id, role);
