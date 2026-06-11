package banktransfer

import "github.com/google/uuid"

type BankTransferID string

func NewBankTransferID() BankTransferID {
	return BankTransferID(uuid.Must(uuid.NewV7()).String())
}

type Status string

const (
	StatusCreated   Status = "created"
	StatusSent      Status = "sent"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
)

type BankAccountInfo struct {
	bankName      string
	branchName    string
	accountNumber string
	accountHolder string
}

func NewBankAccountInfo(bankName, branchName, accountNumber, accountHolder string) BankAccountInfo {
	return BankAccountInfo{
		bankName:      bankName,
		branchName:    branchName,
		accountNumber: accountNumber,
		accountHolder: accountHolder,
	}
}

func (b BankAccountInfo) BankName() string      { return b.bankName }
func (b BankAccountInfo) BranchName() string    { return b.branchName }
func (b BankAccountInfo) AccountNumber() string { return b.accountNumber }
func (b BankAccountInfo) AccountHolder() string { return b.accountHolder }

// ReconstructBankAccountInfo は DB から復元するための関数
func ReconstructBankAccountInfo(bankName, branchName, accountNumber, accountHolder string) BankAccountInfo {
	return BankAccountInfo{
		bankName:      bankName,
		branchName:    branchName,
		accountNumber: accountNumber,
		accountHolder: accountHolder,
	}
}
