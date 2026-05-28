package expenseclaim

import "time"

// Receipt は領収書（内部エンティティ）
type Receipt struct {
	id                 ReceiptID
	imageURL           string
	issuedDate         time.Time
	amount             Money
	registrationNumber *string // インボイス登録番号、nullable
}

func NewReceipt(imageURL string, issuedDate time.Time, amount Money, registrationNumber *string) Receipt {
	return Receipt{
		id:                 NewReceiptID(),
		imageURL:           imageURL,
		issuedDate:         issuedDate,
		amount:             amount,
		registrationNumber: registrationNumber,
	}
}

func (r Receipt) ID() ReceiptID               { return r.id }
func (r Receipt) ImageURL() string             { return r.imageURL }
func (r Receipt) IssuedDate() time.Time        { return r.issuedDate }
func (r Receipt) Amount() Money                { return r.amount }
func (r Receipt) RegistrationNumber() *string  { return r.registrationNumber }
