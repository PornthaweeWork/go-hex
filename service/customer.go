package service

type CustomerResponse struct {
	CustomerID  int    `json:"customer_id"`
	Name        string `json:"name"`
	Status      int    `json:"status"`
}

type NewCustomerRequest struct {
	CustomerID	int    `json:"customer_id"`
	Name        string `json:"name"`
	DateOfBirth string `json:"date_of_birth"`
	City        string `json:"city"`
	ZipCode     string `json:"zipcode"`
	Status      int    `json:"status"`
}

type CustomerService interface {
	GetCustomers() ([]CustomerResponse, error)
	GetCustomer(int) (*CustomerResponse, error)
	GetCustomerByName(string) (*CustomerResponse, error)
	CreateCustomer(NewCustomerRequest) (*CustomerResponse, error)
}