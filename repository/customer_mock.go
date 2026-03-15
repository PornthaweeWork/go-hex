package repository

import "errors"

type customerRepositoryMock struct {
	customers []Customer
}

func NewCustomerRepositoryMock() customerRepositoryMock {
	customers := []Customer{
		{CustomerID: 10001, Name: "Ashish", City: "New Delhi", ZipCode: "10002", Status: 0},
		{CustomerID: 10002, Name: "Pornthawee", City: "New Delhi", ZipCode: "10002", Status: 1},
	}

	return customerRepositoryMock{customers: customers}
}

func (r customerRepositoryMock) GetAll() ([]Customer, error) {
	return r.customers, nil
}

func (r customerRepositoryMock) GetById(id int) (*Customer, error) {
	for _, customer := range r.customers {
		if customer.CustomerID == id {
			return &customer, nil
		}
	}
	return nil, errors.New("customer not found")
}

func (r customerRepositoryMock) GetByName(name string) (*Customer, error) {
	for _, customer := range r.customers {
		if customer.Name == name {
			return &customer, nil
		}
	}
	return nil, errors.New("customer not found")
}

func (r customerRepositoryMock) Create(customer Customer) (*Customer, error) {
	r.customers = append(r.customers, customer)
	return &customer, nil
}
