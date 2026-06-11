package journalentry

// JournalLine は仕訳行（内部エンティティ）
type JournalLine struct {
	id          JournalLineID
	side        Side
	accountCode string
	accountName string
	amount      int64
	taxCategory string
}

func NewJournalLine(side Side, accountCode, accountName string, amount int64, taxCategory string) (JournalLine, error) {
	if accountCode == "" {
		return JournalLine{}, ErrEmptyAccountCode
	}
	if amount <= 0 {
		return JournalLine{}, ErrInvalidAmount
	}
	return JournalLine{
		id:          NewJournalLineID(),
		side:        side,
		accountCode: accountCode,
		accountName: accountName,
		amount:      amount,
		taxCategory: taxCategory,
	}, nil
}

// ReconstructLine は DB から読み取ったデータで仕訳行を復元する
func ReconstructLine(id JournalLineID, side Side, accountCode, accountName string, amount int64, taxCategory string) JournalLine {
	return JournalLine{
		id:          id,
		side:        side,
		accountCode: accountCode,
		accountName: accountName,
		amount:      amount,
		taxCategory: taxCategory,
	}
}

func (l JournalLine) ID() JournalLineID   { return l.id }
func (l JournalLine) Side() Side          { return l.side }
func (l JournalLine) AccountCode() string { return l.accountCode }
func (l JournalLine) AccountName() string { return l.accountName }
func (l JournalLine) Amount() int64       { return l.amount }
func (l JournalLine) TaxCategory() string { return l.taxCategory }
