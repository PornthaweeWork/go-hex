package repository

type Account struct {
	AccountID   int    `json:"account_id" gorm:"primaryKey;autoIncrement;column:account_id"`
	CustomerID  int    `json:"customer_id"`
	OpeningDate string `json:"opening_date"`
	AccountType string `json:"account_type"`
	Amount      int    `json:"amount"`
	Status      int    `json:"status"`
}

type AccountRepository interface {
	Create(Account) (*Account, error)
	GetAll(int) ([]Account, error)
}
