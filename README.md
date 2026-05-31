# expense-ddd

経費精算申請のドメインを題材に、DDD の設計プロセスを一気通貫で実践した学習プロジェクト。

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

## Event Storming

経費精算申請のドメインイベント・コマンド・集約・ポリシーを洗い出した。

![Event Storming](docs/event-storming.jpg)

## Example Mapping

イベントストーミングで出たコマンドを起点に、ビジネスルール・具体例・疑問を深掘りした。ここで洗い出した不変条件が集約設計のインプットになる。

![Example Mapping](docs/example-mapping.jpg)

## ユビキタス言語

経費精算ドメインで使用する用語の定義。コード上の命名もここに統一する。

### 経費精算コンテキスト

| 日本語 | 英語（コード） | 定義 |
|--------|-------------|------|
| 経費精算申請 | ExpenseClaim | 従業員が立て替えた費用の払い戻しを求める申請 |
| 申請者 | Applicant | 経費精算申請を起票する従業員 |
| 領収書 | Receipt | 代金を受け取ったことを証明する書類。申請の証拠 |
| 承認 | Approval | 上長が申請内容を確認し、実行を許可すること |
| 承認者 | Approver | 承認を行う権限者（課長/部長/役員） |
| 承認ルート | ApprovalRoute | 金額に応じた承認者ロールのリスト |
| 差し戻し | Rejection | 不備のある申請を申請者に返すこと。理由は必須 |
| 稟議 | ApprovalRequest | 支払いや購買の承認を上長に求めるプロセス |
| 金額 | Money | 最小通貨単位で保持する値オブジェクト（amount + currency） |

### 会計コンテキスト

| 日本語 | 英語（コード） | 定義 |
|--------|-------------|------|
| 仕訳 | JournalEntry | 取引を借方/貸方に分けて帳簿に記録する処理 |
| 消込 | Reconciliation | 支払い完了後、帳簿上の負債を消す処理 |
| 買掛金 | AccountsPayable | 取引先に対する未払いの債務 |
| 未払金 | AccruedExpenses | 従業員等に対する未払いの債務 |
| 勘定科目 | Account | 取引を分類するための項目名 |

### 支払コンテキスト

| 日本語 | 英語（コード） | 定義 |
|--------|-------------|------|
| 振込 | BankTransfer | 銀行口座への送金処理 |
| 振込データ | TransferData | 銀行に送信する振込指示の標準形式 |

### 税務・制度

| 日本語 | 英語（コード） | 定義 |
|--------|-------------|------|
| 適格請求書 | QualifiedInvoice | インボイス制度の6要件を満たした請求書 |
| 登録番号 | RegistrationNumber | 適格請求書発行事業者の識別番号（T＋13桁） |
| インボイスチェック | InvoiceValidation | 領収書が適格請求書の要件を満たしているか検証する処理 |

## Bounded Context

| コンテキスト | 集約 | 責務 |
|------------|------|------|
| 経費精算 | 経費精算申請 | 申請・確認・承認・差し戻し・修正 |
| 会計 | 仕訳、消込 | 仕訳作成、消込処理（TODO） |
| 支払 | 振込 | 振込データ生成（TODO） |

分割基準: 用語の世界と変更理由が異なるかどうか。

## アーキテクチャ

```
internal/
├── domain/           ← ドメイン層（業務ルール）
│   ├── event.go      ← ドメインイベント基盤
│   └── expenseclaim/ ← 経費精算申請 集約
│       ├── expense_claim.go  ← 集約ルート（5コマンド + 不変条件7つ）
│       ├── values.go         ← 値オブジェクト（Money, Status, ApproverRole）
│       ├── receipt.go        ← 領収書（内部エンティティ）
│       ├── events.go         ← ドメインイベント定義
│       ├── errors.go         ← エラー定義
│       └── repository.go    ← リポジトリIF
├── application/      ← アプリケーション層（TODO）
├── infrastructure/   ← インフラ層（TODO）
└── interface/        ← インターフェース層（TODO）

db/
└── schema.sql        ← MySQL スキーマ定義
```

## 設計判断

| 項目 | 選択 | 理由 |
|------|------|------|
| ID | UUID v7 + BINARY(16) | 時系列順で INSERT パフォーマンス良好、アプリ側で事前生成可能 |
| 金額 | BIGINT（最小通貨単位） | 浮動小数点は丸め誤差のため不使用 |
| ロック | 楽観的ロック（version） | 経費精算申請の同時更新は稀。頻繁なら悲観的ロック |
| 削除 | 論理削除（deleted_at） | 経理データは7年保存義務 |
| マルチテナント | Row 分離（tenant_id） | 全インデックスの先頭に tenant_id を配置 |

## 不変条件

| # | ルール | 違反時 |
|---|--------|--------|
| 1 | 必須項目（日付・用途・金額・領収書）が揃わないと申請不可 | 申請拒否 |
| 2 | 同じ領収書で二重申請不可 | 申請拒否 |
| 3 | セルフ承認禁止（申請者 ≠ 承認者） | 承認拒否 |
| 4 | 差し戻し理由は必須 | 差し戻し拒否 |
| 5 | 修正は差し戻し状態でのみ可能 | 修正拒否 |
| 6 | 修正は申請者本人のみ | 修正拒否 |
| 7 | 承認済より後は差し戻し不可 | 差し戻し拒否 |

## テスト

```bash
go test ./...
```

GWT（Given-When-Then）形式で 13 ケース実装済み。


---

## ユーザー管理ドメイン

経費精算に加え、SaaS のユーザー管理ドメインも同じ設計プロセスで実践した。

### Event Storming

組織作成 → 招待 → 承認/却下 → メンバー追加 → ロール変更 / 無効化のフローを洗い出した。

![Event Storming](docs/user-management/event-storming.jpg)

### Example Mapping

#### メンバーを招待する

必須項目、メールアドレスバリデーション、重複招待防止のルールを深掘り。

![Example Mapping - Invite](docs/user-management/example-mapping-invite.jpg)

#### メンバーのロールを変更する / 無効化する

管理者0人問題、セルフ操作禁止、楽観ロックの考慮を深掘り。

![Example Mapping - Role & Disable](docs/user-management/example-mapping-role-disable.jpg)

### 集約設計

#### 招待集約（Invitation）

状態遷移: pending → sent → accepted / cancelled / expired / failed

![Aggregate - Invitation](docs/user-management/aggregate-invitation.jpg)

#### メンバー集約（Member）

状態遷移: active → disabled

![Aggregate - Member](docs/user-management/aggregate-member.jpg)

### ユビキタス言語

| 日本語 | 英語（コード） | 定義 |
|--------|-------------|------|
| 組織 | Organization | メンバーが所属するテナント |
| 招待 | Invitation | 組織にメンバーを追加申請すること。独自のライフサイクルを持つ |
| メンバー | Member | 組織に所属するユーザー。招待承認後に作成される |
| ロール | Role | メンバーの権限（admin / member / viewer） |
| 無効化 | Disable | メンバーのステータスを無効にすること |

### 設計判断

| 判断 | 選択 | 理由 |
|------|------|------|
| 招待とメンバーを分離 | 別集約 | ライフサイクルが独立。招待を削除してもメンバーは消えない |
| メンバー作成タイミング | 招待承認後 | 招待中はメンバーではない。ロール変更・無効化の対象にならない |
| 重複招待チェック | アプリ層 | MySQL に部分ユニーク制約がないため、アクティブなステータスをアプリ層でチェック |
| 管理者0人チェック | ドメインサービス | 他メンバーを参照する必要があり、集約内で完結しない |

## 技術スタック

- Go 1.24+
- MySQL 8.0+
- UUID v7（github.com/google/uuid）
