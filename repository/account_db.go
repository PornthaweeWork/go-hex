package repository

import "gorm.io/gorm"

type AccountRepositoryDB struct {
	db *gorm.DB
}

func NewAccountRepositoryDB(db *gorm.DB) AccountRepository {
	return AccountRepositoryDB{db: db}
}

func (r AccountRepositoryDB) Create(acc Account) (*Account, error) {
	query := r.db.Create(&acc)
	if query.Error != nil {
		return nil, query.Error
	}
	
	return &acc, nil
}

func (r AccountRepositoryDB) GetAll(customerID int) ([]Account, error) {
	accounts := []Account{}
	query := r.db.Where("customer_id = ?", customerID).Find(&accounts)

	if query.Error != nil {
		return nil, query.Error
	}
	return accounts, nil
}
