package expenseclaim

import (
	"time"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
)

// Approval は承認記録（値オブジェクト）
type Approval struct {
	approverID UserID
	approvedAt time.Time
	role       ApproverRole
}

func (a Approval) ApproverID() UserID    { return a.approverID }
func (a Approval) ApprovedAt() time.Time { return a.approvedAt }
func (a Approval) Role() ApproverRole    { return a.role }

// Rejection は差し戻し記録（値オブジェクト）
type Rejection struct {
	rejectedBy UserID
	rejectedAt time.Time
	reason     string
}

func (r Rejection) RejectedBy() UserID    { return r.rejectedBy }
func (r Rejection) RejectedAt() time.Time { return r.rejectedAt }
func (r Rejection) Reason() string        { return r.reason }

// ExpenseClaim は経費精算申請（集約ルート）
type ExpenseClaim struct {
	id                ExpenseClaimID
	status            Status
	applicantID       UserID
	amount            Money
	purpose           string
	appliedAt         time.Time
	receipts          []Receipt
	approvals         []Approval
	rejections        []Rejection
	version           int
	uncommittedEvents []domain.Event
}

// Create は経費精算申請を新規作成する（下書き状態）
func Create(applicantID UserID, amount Money, purpose string, receipts []Receipt) (*ExpenseClaim, error) {
	if purpose == "" {
		return nil, ErrEmptyPurpose
	}
	if amount.Amount() <= 0 {
		return nil, ErrInvalidAmount
	}
	if len(receipts) == 0 {
		return nil, ErrNoReceipts
	}

	return &ExpenseClaim{
		id:          NewExpenseClaimID(),
		status:      StatusDraft,
		applicantID: applicantID,
		amount:      amount,
		purpose:     purpose,
		receipts:    receipts,
		approvals:   []Approval{},
		rejections:  []Rejection{},
		version:     0,
	}, nil
}

// Submit は経費精算申請を提出する
func (c *ExpenseClaim) Submit() error {
	if c.status != StatusDraft {
		return ErrInvalidStatus
	}
	c.status = StatusSubmitted
	c.appliedAt = time.Now()
	c.addEvent(NewExpenseClaimSubmitted(
		string(c.id), string(c.applicantID),
		c.amount.Amount(), c.amount.Currency(), c.purpose,
	))
	return nil
}

// Confirm は課長が経費精算申請を確認する
func (c *ExpenseClaim) Confirm(confirmerID UserID) error {
	if c.status != StatusSubmitted {
		return ErrInvalidStatus
	}
	c.status = StatusConfirmed
	c.addEvent(NewExpenseClaimConfirmed(string(c.id), string(confirmerID)))
	return nil
}

// Approve は承認者が経費精算申請を承認する
func (c *ExpenseClaim) Approve(approverID UserID, role ApproverRole) error {
	if c.status != StatusConfirmed {
		return ErrInvalidStatus
	}
	// セルフ承認禁止
	if approverID == c.applicantID {
		return ErrSelfApproval
	}
	c.approvals = append(c.approvals, Approval{
		approverID: approverID,
		approvedAt: time.Now(),
		role:       role,
	})
	c.status = StatusApproved
	c.addEvent(NewExpenseClaimApproved(string(c.id), string(approverID), role))
	return nil
}

// Reject は経費精算申請を差し戻す
func (c *ExpenseClaim) Reject(rejectedBy UserID, reason string) error {
	if reason == "" {
		return ErrEmptyRejectionReason
	}
	// 承認済みより後は差し戻し不可
	if c.status == StatusApproved || c.status == StatusAccountingChecked ||
		c.status == StatusCompleted {
		return ErrCannotRejectAfterApproval
	}
	if c.status != StatusSubmitted && c.status != StatusConfirmed {
		return ErrInvalidStatus
	}
	c.rejections = append(c.rejections, Rejection{
		rejectedBy: rejectedBy,
		rejectedAt: time.Now(),
		reason:     reason,
	})
	c.status = StatusRejected
	c.addEvent(NewExpenseClaimRejected(string(c.id), string(rejectedBy), reason))
	return nil
}

// Revise は差し戻された申請を修正して再提出する
func (c *ExpenseClaim) Revise(operatorID UserID, amount Money, purpose string, receipts []Receipt) error {
	if c.status != StatusRejected {
		return ErrInvalidStatus
	}
	if operatorID != c.applicantID {
		return ErrNotApplicant
	}
	if purpose == "" {
		return nil // purpose は変更しない場合もある
	}
	c.amount = amount
	c.purpose = purpose
	c.receipts = receipts
	c.status = StatusSubmitted
	c.appliedAt = time.Now()
	c.addEvent(NewExpenseClaimRevised(string(c.id)))
	return nil
}

// アクセサ
func (c *ExpenseClaim) ID() ExpenseClaimID      { return c.id }
func (c *ExpenseClaim) Status() Status          { return c.status }
func (c *ExpenseClaim) ApplicantID() UserID     { return c.applicantID }
func (c *ExpenseClaim) Amount() Money           { return c.amount }
func (c *ExpenseClaim) Purpose() string         { return c.purpose }
func (c *ExpenseClaim) AppliedAt() time.Time    { return c.appliedAt }
func (c *ExpenseClaim) Receipts() []Receipt     { return c.receipts }
func (c *ExpenseClaim) Approvals() []Approval   { return c.approvals }
func (c *ExpenseClaim) Rejections() []Rejection { return c.rejections }
func (c *ExpenseClaim) Version() int            { return c.version }

// イベント管理
func (c *ExpenseClaim) UncommittedEvents() []domain.Event { return c.uncommittedEvents }
func (c *ExpenseClaim) ClearEvents()                      { c.uncommittedEvents = nil }

func (c *ExpenseClaim) addEvent(event domain.Event) {
	c.uncommittedEvents = append(c.uncommittedEvents, event)
}
