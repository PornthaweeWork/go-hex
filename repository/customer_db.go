package repository

import (
	"gorm.io/gorm"
)

type customerRepositoryDB struct {
	db *gorm.DB
}

func NewCustomerRepositoryDB(db *gorm.DB) customerRepositoryDB {
	return customerRepositoryDB{db: db}
}

func (r customerRepositoryDB) GetAll() ([]Customer, error) {
	customers := []Customer{}
	query := r.db.Select("customer_id", "name", "date_of_birth", "city", "zip_code", "status").Find(&customers)

	if query.Error != nil {
		return nil, query.Error
	}

	return customers, nil
}

func (r customerRepositoryDB) GetById(id int) (*Customer, error) {
	customer := Customer{}
	query := r.db.Where(
		"customer_id = ?", id,
	).First(&customer)

	if query.Error != nil {
		return nil, query.Error
	}
	return &customer, nil
}

func (r customerRepositoryDB) GetByName(name string) (*Customer, error) {
	customer := Customer{}
	query := r.db.Where(
		"name = ?", name,
	).First(&customer)

	if query.Error != nil {
		return nil, query.Error
	}
	return &customer, nil
}

func (r customerRepositoryDB) Create(customer Customer) (*Customer, error) {
	result := r.db.Create(&customer)
	if result.Error != nil {
		return nil, result.Error
	}
	return &customer, nil
}
