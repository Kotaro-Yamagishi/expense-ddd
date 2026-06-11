# expense-ddd

請求書受領→仕訳→承認→振込→消込のフルフローを DDD + Clean Architecture で実装した学習プロジェクト。

## セットアップ

### 1. リポジトリのクローン

```bash
git clone git@github.com:Kotaro-Yamagishi/expense-ddd.git
cd expense-ddd
```

### 2. 環境変数の設定

```bash
cp .env.example .env
```

### 3. MySQL の起動

```bash
make docker-up
```

スキーマ（`db/schema.sql`）がコンテナ初回起動時に自動適用される。

### 4. API サーバーの起動

```bash
make run
```

http://localhost:8080 で起動。

### 5. 動作確認

```bash
# ヘルスチェック
curl http://localhost:8080/health

# メンバー登録
curl -X POST http://localhost:8080/members \
  -H 'Content-Type: application/json' \
  -d '{"name":"田中太郎","email":"tanaka@example.com","role":"admin","organization_id":"00000000-0000-0000-0000-000000000001"}'

# 請求書受領
curl -X POST http://localhost:8080/invoices \
  -H 'Content-Type: application/json' \
  -d '{
    "uploaded_by": "user-001",
    "vendor_name": "株式会社ABC",
    "invoice_number": "INV-001",
    "due_date": "2026-06-30",
    "lines": [
      {"description":"サーバー保守費","tax_rate":10,"amount_excluding_tax":100000,"tax_amount":10000,"currency":"JPY"}
    ],
    "registration_number": "T1234567890123"
  }'

# 請求書一覧
curl http://localhost:8080/invoices

# 請求書詳細（レスポンスの invoice_id を使う）
curl http://localhost:8080/invoices/{invoice_id}
```

## Make コマンド

| コマンド | 内容 |
|---------|------|
| `make run` | API サーバー起動 |
| `make test` | テスト実行 |
| `make build` | ビルド確認 |
| `make docker-up` | MySQL 起動 |
| `make docker-down` | MySQL 停止 |
| `make docker-reset` | MySQL データ削除して再起動 |
| `make mysql` | MySQL クライアントに入る |

## API エンドポイント

| メソッド | パス | 説明 |
|---------|------|------|
| GET | /invoices | 請求書一覧 |
| GET | /invoices/{id} | 請求書詳細（明細 + 仕訳込み） |
| POST | /invoices | 請求書受領（OCR 結果を手動入力） |
| POST | /invoices/{id}/submit | 申請完了（インボイスチェック + 仕訳自動生成） |
| POST | /invoices/{id}/approve | 承認 |
| POST | /invoices/{id}/reject | 差し戻し |
| POST | /journals/{id}/confirm | 仕訳確定 |
| POST | /transfers | 振込データ生成 |
| POST | /transfers/{id}/complete | 振込完了（+ 消込仕訳自動生成） |
| POST | /members | メンバー登録 |
| GET | /members | メンバー一覧 |
| GET | /health | ヘルスチェック |

API 仕様の詳細は `docs/openapi.yaml` を参照。

## 設計プロセス

以下のフローに従い、ドメイン知識の習得からスキーマ定義・Go 実装まで一連の流れで進めた。

```
画面を見る → ユビキタス言語の整理
  → イベントストーミング
  → Example Mapping
  → コンテキスト分割
  → 集約設計（状態遷移・不変条件）
  → スキーマ設計（MySQL）
  → GWT テストケース設計
  → Go 実装
```

## アーキテクチャ

```
cmd/
└── main.go                              ← エントリポイント

internal/
├── domain/                              ← ドメイン層（業務ルール）
│   ├── invoice/                         ← 請求書集約
│   ├── journalentry/                    ← 仕訳集約（テスト核心）
│   ├── banktransfer/                    ← 振込集約
│   ├── member/                          ← メンバー集約（最小構成）
│   └── service/                         ← ドメインサービス
├── application/command/                 ← ユースケース
├── infrastructure/
│   ├── mysql/                           ← DB 接続管理
│   └── repository/                      ← MySQL リポジトリ実装
├── interface/handler/                   ← HTTP ハンドラ
├── server/                              ← サーバー + ルーティング
├── di/                                  ← 手動 DI
└── apperrors/                           ← エラー型

db/
└── schema.sql                           ← MySQL スキーマ定義
docs/
├── openapi.yaml                         ← API 仕様（Swagger）
├── event-storming.jpg                   ← 請求書受領のイベスト成果物
└── example-mapping.jpg                  ← 請求書受領の EM 成果物
```

## テーブル構成

```
members              ← メンバー管理
accounts             ← 勘定科目マスタ
invoices             ← 請求書（集約ルート）
├── invoice_line_items   ← 明細（1:1..*）
├── invoice_approvals    ← 承認履歴（1:0..*）
└── invoice_rejections   ← 差し戻し履歴（1:0..*）
journal_entries      ← 仕訳（費用計上 / 消込）
└── journal_lines        ← 仕訳行（借方/貸方）
bank_transfers       ← 振込
invoice_list_view    ← CQRS リードモデル
```

## 設計判断

| 項目 | 選択 | 理由 |
|------|------|------|
| ID | UUID v7 + BINARY(16) | 時系列順で INSERT パフォーマンス良好、アプリ側で事前生成可能 |
| 金額 | BIGINT（最小通貨単位） | 浮動小数点は丸め誤差のため不使用 |
| ロック | 楽観的ロック（version） | 同時更新が稀 |
| 削除 | 論理削除（deleted_at） | 経理データは保存義務あり |
| 仕訳の共通化 | source_type + source_id | 請求書と経費精算の両方から仕訳が生まれる |
| FK 方針 | ポリモーフィック関連は FK なし | source_type で参照先が変わるため |
| マルチテナント | tenant_id を全インデックス先頭に | Row 分離方式 |

## テスト

```bash
make test
```

GWT（Given-When-Then）形式でドメイン層のテストを実装。

## 技術スタック

- Go 1.24+
- MySQL 8.0（Docker）
- UUID v7（github.com/google/uuid）
- godotenv（環境変数管理）
- go-sql-driver/mysql
