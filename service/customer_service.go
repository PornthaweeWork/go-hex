package service

import (
	"bank/errs"
	"bank/logs"
	"bank/repository"
	"errors"

	"gorm.io/gorm"
)

type customerService struct {
	custRepo repository.CustomerRepository
}

func NewCustomerService(custRepo repository.CustomerRepository) customerService {
	return customerService{custRepo: custRepo}
}

func (s customerService) GetCustomers() ([]CustomerResponse, error) {
	customers, err := s.custRepo.GetAll()
	if err != nil {
		logs.Error(err)
		return nil, errs.NewUnexpectedError()
	}

	custResponses := []CustomerResponse{}
	for _, customers := range customers {
		custResponse := CustomerResponse{
			CustomerID: customers.CustomerID,
			Name:       customers.Name,
			Status:     customers.Status,
		}
		custResponses = append(custResponses, custResponse)
	}

	return custResponses, nil
}

func (s customerService) GetCustomer(id int) (*CustomerResponse, error) {
	customer, err := s.custRepo.GetById(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.NewNotFoundError("customer not found")
		}
		logs.Error(err)
		return nil, errs.NewUnexpectedError()
	}

	custResponse := CustomerResponse{
		CustomerID: customer.CustomerID,
		Name:       customer.Name,
		Status:     customer.Status,
	}

	return &custResponse, nil
}

func (s customerService) GetCustomerByName(name string) (*CustomerResponse, error) {
	customer, err := s.custRepo.GetByName(name)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.NewNotFoundError("customer not found")
		}
		return nil, errs.NewUnexpectedError()
	}

	custResponse := CustomerResponse{
		CustomerID: customer.CustomerID,
		Name:       customer.Name,
		Status:     customer.Status,
	}

	return &custResponse, nil
}

func (s customerService) CreateCustomer(req NewCustomerRequest) (*CustomerResponse, error) {
	customer := repository.Customer{
		Name:        req.Name,
		DateOfBirth: req.DateOfBirth,
		City:        req.City,
		ZipCode:     req.ZipCode,
		Status:      req.Status,
	}

	created, err := s.custRepo.Create(customer)
	if err != nil {
		logs.Error(err)
		return nil, err
	}

	custResponse := CustomerResponse{
		CustomerID: created.CustomerID,
		Name:       created.Name,
		Status:     created.Status,
	}

	return &custResponse, nil
}
